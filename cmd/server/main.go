package main

import (
  "context"
  "database/sql"
  "log"
  "net/http"
  "os"
  "path/filepath"
  "strconv"
  "strings"
  "time"

  "logs-management/internal/parser"
  "logs-management/internal/reader"
  "logs-management/internal/retention"
  "logs-management/internal/storage"
  "logs-management/internal/web"

  _ "modernc.org/sqlite"
)

type Config struct {
  ContainersDir string
  ContainerNames []string
  ContainerIDs   []string
  DBPath        string
  SchemaPath    string
  HTTPAddr      string
  RetentionDays int
  StartAtEnd    bool
  PollInterval  time.Duration
  LogsLimit     int
  UIDir         string
  UIUser        string
  UIPassword    string
}

func main() {
  cfg := Config{
    ContainersDir:  env("CONTAINERS_DIR", "/containers"),
    ContainerNames: envList("LOG_CONTAINER_NAMES", "LOG_CONTAINER_NAME"),
    ContainerIDs:   envList("LOG_CONTAINER_IDS", "LOG_CONTAINER_ID"),
    DBPath:         env("DB_PATH", "/data/logs.db"),
    SchemaPath:     env("SCHEMA_PATH", "/app/migrations/schema.sql"),
    HTTPAddr:       env("HTTP_ADDR", ":8080"),
    RetentionDays:  envInt("RETENTION_DAYS", 14),
    StartAtEnd:     envBool("START_AT_END", true),
    PollInterval:   envDuration("POLL_INTERVAL", 500*time.Millisecond),
    LogsLimit:      envInt("LOGS_LIMIT", 500),
    UIDir:          env("UI_DIR", "/app/ui"),
    UIUser:         env("UI_USER", ""),
    UIPassword:     env("UI_PASSWORD", ""),
  }

  if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
    log.Fatalf("mkdir db dir: %v", err)
  }

  db, err := sql.Open("sqlite", cfg.DBPath)
  if err != nil {
    log.Fatalf("open db: %v", err)
  }
  defer db.Close()

  if err := storage.InitSchema(db, cfg.SchemaPath); err != nil {
    log.Fatalf("init schema: %v", err)
  }

  if len(cfg.ContainerNames) == 0 && len(cfg.ContainerIDs) == 0 {
    log.Fatalf("missing container filter: set LOG_CONTAINER_NAME(S) or LOG_CONTAINER_ID(S)")
  }

  sourceMap := map[string]reader.LogSource{}
  for _, name := range cfg.ContainerNames {
    sources, err := reader.ResolveLogFiles(cfg.ContainersDir, reader.ContainerFilter{Name: name})
    if err != nil {
      log.Fatalf("resolve log files: %v", err)
    }
    for _, source := range sources {
      sourceMap[source.Path] = source
    }
  }
  for _, id := range cfg.ContainerIDs {
    sources, err := reader.ResolveLogFiles(cfg.ContainersDir, reader.ContainerFilter{ID: id})
    if err != nil {
      log.Fatalf("resolve log files: %v", err)
    }
    for _, source := range sources {
      sourceMap[source.Path] = source
    }
  }

  sources := make([]reader.LogSource, 0, len(sourceMap))
  for _, source := range sourceMap {
    sources = append(sources, source)
  }
  if len(sources) == 0 {
    log.Fatalf("no log files found")
  }

  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  for _, source := range sources {
    label := source.ContainerID
    if source.ContainerName != "" {
      label = source.ContainerName
    }
    log.Printf("tailing: %s (%s)", source.Path, label)
    go func(src reader.LogSource) {
      err := reader.TailFile(ctx, src.Path, cfg.StartAtEnd, cfg.PollInterval, func(line string) {
        entry, ok := parser.ParseDockerLogLine(line)
        if !ok {
          return
        }
        if err := storage.InsertLog(db, entry); err != nil {
          log.Printf("insert log: %v", err)
        }
      })
      if err != nil {
        log.Printf("tail error: %v", err)
      }
    }(source)
  }

  go retention.Run(ctx, db, cfg.RetentionDays, 6*time.Hour)

  mux := http.NewServeMux()
  web.Register(mux, web.Handler{
    DB:     db,
    Limit:  cfg.LogsLimit,
    UIDir:  cfg.UIDir,
    AuthUser: cfg.UIUser,
    AuthPass: cfg.UIPassword,
  })

  log.Printf("http server on %s", cfg.HTTPAddr)
  if err := http.ListenAndServe(cfg.HTTPAddr, mux); err != nil {
    log.Fatalf("http server: %v", err)
  }
}

func env(key, def string) string {
  if v := os.Getenv(key); v != "" {
    return v
  }
  return def
}

func envList(primaryKey, fallbackKey string) []string {
  raw := os.Getenv(primaryKey)
  if raw == "" {
    raw = os.Getenv(fallbackKey)
  }
  if raw == "" {
    return nil
  }
  parts := strings.Split(raw, ",")
  out := make([]string, 0, len(parts))
  for _, part := range parts {
    value := strings.TrimSpace(part)
    if value != "" {
      out = append(out, value)
    }
  }
  return out
}

func envInt(key string, def int) int {
  if v := os.Getenv(key); v != "" {
    if i, err := strconv.Atoi(v); err == nil && i > 0 {
      return i
    }
  }
  return def
}

func envBool(key string, def bool) bool {
  if v := os.Getenv(key); v != "" {
    if b, err := strconv.ParseBool(v); err == nil {
      return b
    }
  }
  return def
}

func envDuration(key string, def time.Duration) time.Duration {
  if v := os.Getenv(key); v != "" {
    if d, err := time.ParseDuration(v); err == nil {
      return d
    }
  }
  return def
}

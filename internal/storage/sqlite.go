package storage

import (
  "database/sql"
  "encoding/json"
  "os"
  "strings"
  "time"

  "logs-management/internal/parser"
)

type LogRecord struct {
  ID        int64          `json:"id"`
  Timestamp string         `json:"timestamp"`
  Level     string         `json:"level"`
  Message   string         `json:"message"`
  Meta      map[string]any `json:"meta,omitempty"`
}

type QueryFilter struct {
  Level string
  Range string
  Date  string
  Limit int
}

func InitSchema(db *sql.DB, schemaPath string) error {
  data, err := os.ReadFile(schemaPath)
  if err != nil {
    return err
  }
  if _, err := db.Exec(string(data)); err != nil {
    return err
  }

  if err := ensureColumn(db, "meta TEXT"); err != nil {
    return err
  }
  return nil
}

func InsertLog(db *sql.DB, entry parser.ParsedLog) error {
  meta := map[string]any{}
  for key, value := range entry.Meta {
    meta[key] = value
  }

  metaText := ""
  if len(meta) > 0 {
    payload, err := json.Marshal(meta)
    if err != nil {
      return err
    }
    metaText = string(payload)
  }

  _, err := db.Exec(
    `INSERT INTO logs (timestamp, level, message, meta) VALUES (?, ?, ?, ?)`,
    entry.Timestamp,
    entry.Level,
    entry.Message,
    metaText,
  )
  return err
}

func QueryLogs(db *sql.DB, filter QueryFilter) ([]LogRecord, error) {
  query := `SELECT id, timestamp, level, message, meta FROM logs WHERE 1=1`
  args := []any{}

  if filter.Level == "info" || filter.Level == "warn" || filter.Level == "error" {
    query += " AND level = ?"
    args = append(args, filter.Level)
  }

  if filter.Range == "today" {
    start := time.Now().UTC().Truncate(24 * time.Hour).Format(time.RFC3339)
    query += " AND timestamp >= ?"
    args = append(args, start)
  } else if filter.Range == "week" {
    start := time.Now().UTC().AddDate(0, 0, -7).Format(time.RFC3339)
    query += " AND timestamp >= ?"
    args = append(args, start)
  } else if filter.Range == "date" && filter.Date != "" {
    date, err := time.Parse("2006-01-02", filter.Date)
    if err == nil {
      start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
      end := start.Add(24 * time.Hour)
      query += " AND timestamp >= ? AND timestamp < ?"
      args = append(args, start.Format(time.RFC3339), end.Format(time.RFC3339))
    }
  }

  query += " ORDER BY id DESC"
  if filter.Limit > 0 {
    query += " LIMIT ?"
    args = append(args, filter.Limit)
  }

  rows, err := db.Query(query, args...)
  if err != nil {
    return nil, err
  }
  defer rows.Close()

  var out []LogRecord
  for rows.Next() {
    var row LogRecord
    var meta sql.NullString
    if err := rows.Scan(
      &row.ID,
      &row.Timestamp,
      &row.Level,
      &row.Message,
      &meta,
    ); err != nil {
      return nil, err
    }
    if meta.Valid && meta.String != "" {
      var payload map[string]any
      if err := json.Unmarshal([]byte(meta.String), &payload); err == nil && len(payload) > 0 {
        row.Meta = payload
      }
    }
    out = append(out, row)
  }

  return out, nil
}

func ensureColumn(db *sql.DB, columnDef string) error {
  _, err := db.Exec("ALTER TABLE logs ADD COLUMN " + columnDef)
  if err != nil {
    if strings.Contains(err.Error(), "duplicate column") {
      return nil
    }
    return err
  }
  return nil
}

package parser

import (
  "encoding/json"
  "strings"
  "time"
)

type DockerLogLine struct {
  Log    string `json:"log"`
  Stream string `json:"stream"`
  Time   string `json:"time"`
}

type ParsedLog struct {
  Timestamp string
  Level     string
  Message   string
  Meta      map[string]any
}

func ParseDockerLogLine(line string) (ParsedLog, bool) {
  line = strings.TrimSpace(line)
  if line == "" {
    return ParsedLog{}, false
  }

  var dl DockerLogLine
  if err := json.Unmarshal([]byte(line), &dl); err != nil {
    return ParsedLog{}, false
  }

  msg := strings.TrimSpace(dl.Log)

  if structured, ok := parseStructuredLog(msg); ok {
    return structured, true
  }

  level, cleaned := ParseLevel(msg)

  ts := time.Now().UTC()
  if dl.Time != "" {
    if t, err := time.Parse(time.RFC3339Nano, dl.Time); err == nil {
      ts = t.UTC()
    }
  }

  return ParsedLog{
    Timestamp: ts.Format(time.RFC3339),
    Level:     level,
    Message:   cleaned,
    Meta:      nil,
  }, true
}

func ParseLevel(msg string) (string, string) {
  trimmed := strings.TrimSpace(msg)

  if strings.HasPrefix(trimmed, "[INFO]") {
    return "info", strings.TrimSpace(strings.TrimPrefix(trimmed, "[INFO]"))
  }
  if strings.HasPrefix(trimmed, "[WARN]") {
    return "warn", strings.TrimSpace(strings.TrimPrefix(trimmed, "[WARN]"))
  }
  if strings.HasPrefix(trimmed, "[ERROR]") {
    return "error", strings.TrimSpace(strings.TrimPrefix(trimmed, "[ERROR]"))
  }

  return "info", trimmed
}

func parseStructuredLog(msg string) (ParsedLog, bool) {
  trimmed := strings.TrimSpace(msg)
  if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
    return ParsedLog{}, false
  }

  var payload map[string]any
  if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
    return ParsedLog{}, false
  }

  if len(payload) == 0 {
    return ParsedLog{}, false
  }

  level := normalizeLevel(readString(payload, "level"))
  if level == "" {
    level = "info"
  }

  message := readString(payload, "message")
  if message == "" {
    message = readString(payload, "msg")
  }
  if message == "" {
    message = trimmed
  }

  ts := time.Now().UTC()
  if parsed := parseTimestamp(readString(payload, "time")); !parsed.IsZero() {
    ts = parsed
  } else if parsed := parseTimestamp(readString(payload, "timestamp")); !parsed.IsZero() {
    ts = parsed
  }

  meta := stripStructuredKeys(payload)

  return ParsedLog{
    Timestamp: ts.Format(time.RFC3339),
    Level:     level,
    Message:   strings.TrimSpace(message),
    Meta:      meta,
  }, true
}

func normalizeLevel(level string) string {
  lower := strings.ToLower(strings.TrimSpace(level))
  switch lower {
  case "info", "warn", "warning", "error":
    if lower == "warning" {
      return "warn"
    }
    return lower
  case "danger", "fatal", "panic":
    return "error"
  default:
    return ""
  }
}

func parseTimestamp(raw string) time.Time {
  if raw == "" {
    return time.Time{}
  }
  if ts, err := time.Parse(time.RFC3339Nano, raw); err == nil {
    return ts.UTC()
  }
  if ts, err := time.Parse(time.RFC3339, raw); err == nil {
    return ts.UTC()
  }
  return time.Time{}
}

func readString(payload map[string]any, key string) string {
  value, ok := payload[key]
  if !ok || value == nil {
    return ""
  }
  switch v := value.(type) {
  case string:
    return v
  default:
    return ""
  }
}

func stripStructuredKeys(payload map[string]any) map[string]any {
  if len(payload) == 0 {
    return nil
  }
  meta := map[string]any{}
  for key, value := range payload {
    switch key {
    case "time", "timestamp", "level", "message", "msg":
      continue
    default:
      meta[key] = value
    }
  }
  if len(meta) == 0 {
    return nil
  }
  return meta
}

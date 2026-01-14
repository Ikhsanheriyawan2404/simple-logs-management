package web

import (
  "database/sql"
  "encoding/base64"
  "encoding/json"
  "net/http"
  "os"
  "path/filepath"
  "strings"

  "logs-management/internal/storage"
)

type Handler struct {
  DB       *sql.DB
  Limit    int
  UIDir    string
  AuthUser string
  AuthPass string
}

func (h Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
  path := filepath.Join(h.UIDir, "index.html")
  data, err := os.ReadFile(path)
  if err != nil {
    http.Error(w, "missing index", http.StatusInternalServerError)
    return
  }
  w.Header().Set("Content-Type", "text/html; charset=utf-8")
  _, _ = w.Write(data)
}

func (h Handler) ServeCSS(w http.ResponseWriter, r *http.Request) {
  path := filepath.Join(h.UIDir, "style.css")
  data, err := os.ReadFile(path)
  if err != nil {
    http.Error(w, "missing css", http.StatusInternalServerError)
    return
  }
  w.Header().Set("Content-Type", "text/css; charset=utf-8")
  _, _ = w.Write(data)
}

func (h Handler) ServeLogs(w http.ResponseWriter, r *http.Request) {
  if !h.authorized(r) {
    http.Error(w, "unauthorized", http.StatusUnauthorized)
    return
  }

  filter := storage.QueryFilter{
    Level: r.URL.Query().Get("level"),
    Range: r.URL.Query().Get("range"),
    Date:  r.URL.Query().Get("date"),
    Limit: h.Limit,
  }

  logs, err := storage.QueryLogs(h.DB, filter)
  if err != nil {
    http.Error(w, "db error", http.StatusInternalServerError)
    return
  }

  w.Header().Set("Content-Type", "application/json")
  _ = json.NewEncoder(w).Encode(logs)
}

func (h Handler) authorized(r *http.Request) bool {
  if h.AuthUser == "" && h.AuthPass == "" {
    return true
  }

  auth := r.Header.Get("Authorization")
  if !strings.HasPrefix(auth, "Basic ") {
    return false
  }

  payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "Basic "))
  if err != nil {
    return false
  }

  parts := strings.SplitN(string(payload), ":", 2)
  if len(parts) != 2 {
    return false
  }

  return parts[0] == h.AuthUser && parts[1] == h.AuthPass
}

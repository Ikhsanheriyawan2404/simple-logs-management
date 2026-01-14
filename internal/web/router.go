package web

import "net/http"

func Register(mux *http.ServeMux, h Handler) {
  mux.HandleFunc("/", h.ServeIndex)
  mux.HandleFunc("/style.css", h.ServeCSS)
  mux.HandleFunc("/logs", h.ServeLogs)
}

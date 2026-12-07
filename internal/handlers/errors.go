package handlers

import (
    "log"
    "net/http"
)

func renderError(w http.ResponseWriter, status int) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.WriteHeader(status)
    name := "error_500"
    if status == http.StatusNotFound {
        name = "error_404"
    }
    templates.ExecuteTemplate(w, name, nil)
}

func serverError(w http.ResponseWriter, err error) {
    log.Println("ошибка:", err)
    renderError(w, http.StatusInternalServerError)
}
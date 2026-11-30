package handlers

import (
    "encoding/json"
    "log"
    "net/http"
    "strconv"
    "time"
)

func StatsPageHandler(w http.ResponseWriter, r *http.Request) {
    templates.ExecuteTemplate(w, "stats", nil)
}

func StatsByCategoryAPIHandler(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    stats, err := repo.StatsByCategory(currentUserID(r), q.Get("from"), q.Get("to"))
    if err != nil {
        http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
        return
    }
    writeJSON(w, stats)
}

func StatsByMonthAPIHandler(w http.ResponseWriter, r *http.Request) {
    year := time.Now().Year()
    if y := r.URL.Query().Get("year"); y != "" {
        parsed, err := strconv.Atoi(y)
        if err != nil {
            http.Error(w, "Некорректный год", http.StatusBadRequest)
            return
        }
        year = parsed
    }

    stats, err := repo.StatsByMonth(currentUserID(r), year)
    if err != nil {
        http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
        return
    }
    writeJSON(w, stats)
}

func writeJSON(w http.ResponseWriter, v any) {
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(v); err != nil {
        log.Println("json encode:", err)
    }
}
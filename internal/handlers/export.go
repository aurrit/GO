package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"

	"go-simple-server/internal/models"
)

func ExportCSVHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	q := r.URL.Query()
	categoryID, err := strconv.Atoi(q.Get("category"))
	if q.Get("category") == "" {
		categoryID = 0
	} else if err != nil || categoryID < 0 {
		http.Error(w, "Некорректная категория", http.StatusBadRequest)
		return
	}
	filter := models.ExpenseFilter{
		CategoryID: categoryID,
		DateFrom:   q.Get("from"),
		DateTo:     q.Get("to"),
	}
	expenses, err := repo.GetAll(currentUserID(r), filter)
	if err != nil {
		serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)
	w.WriteHeader(http.StatusOK)

	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"Дата", "Сумма", "Описание", "Категория"}); err != nil {
		return
	}
	for _, expense := range expenses {
		record := []string{
			expense.Date,
			strconv.FormatFloat(expense.Amount, 'f', 2, 64),
			expense.Description,
			expense.CategoryName,
		}
		if err := writer.Write(record); err != nil {
			return
		}
	}
	writer.Flush()
}

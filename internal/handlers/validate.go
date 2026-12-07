package handlers

import (
    "math"
    "net/http"
    "strconv"
    "strings"
    "time"
    "unicode/utf8"

    "go-simple-server/internal/models"
)

func parseExpenseForm(r *http.Request) (models.Expense, string) {
    amountStr := strings.Replace(strings.TrimSpace(r.FormValue("amount")), ",", ".", 1)
    description := strings.TrimSpace(r.FormValue("description"))
    date := strings.TrimSpace(r.FormValue("date"))
    categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

    e := models.Expense{Description: description, Date: date, CategoryID: categoryID}

    amount, err := strconv.ParseFloat(amountStr, 64)
    if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
        return e, "Сумма должна быть числом"
    }
    e.Amount = amount
    if amount <= 0 {
        return e, "Сумма должна быть больше нуля"
    }
    if description == "" {
        return e, "Введите описание траты"
    }
    if utf8.RuneCountInString(description) > 200 {
        return e, "Описание слишком длинное (максимум 200 символов)"
    }
    if _, err := time.Parse("2006-01-02", date); err != nil {
        return e, "Укажите корректную дату"
    }
    if !categoryExists(categoryID) {
        return e, "Выберите категорию из списка"
    }
    return e, ""
}

func categoryExists(id int) bool {
    if id == 0 { // «Без категории»
        return true
    }
    categories, err := categoryRepo.GetAll()
    if err != nil {
        return false
    }
    for _, c := range categories {
        if c.ID == id {
            return true
        }
    }
    return false
}
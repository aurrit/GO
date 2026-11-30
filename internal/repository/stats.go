package repository

import (
    "fmt"

    "go-simple-server/internal/models"
)

func (r *ExpenseRepository) StatsByCategory(userID int, from, to string) ([]models.CategoryStat, error) {
    query := `
        SELECT COALESCE(c.name, 'Без категории'), SUM(e.amount)
        FROM expenses e
        LEFT JOIN categories c ON c.id = e.category_id
        WHERE e.user_id = ?`
    args := []any{userID}

    if from != "" {
        query += " AND e.date >= ?"
        args = append(args, from)
    }
    if to != "" {
        query += " AND e.date <= ?"
        args = append(args, to)
    }
    query += " GROUP BY c.id, c.name ORDER BY SUM(e.amount) DESC"

    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    stats := []models.CategoryStat{}
    for rows.Next() {
        var s models.CategoryStat
        if err := rows.Scan(&s.Category, &s.Total); err != nil {
            return nil, err
        }
        stats = append(stats, s)
    }
    return stats, rows.Err()
}

func (r *ExpenseRepository) StatsByMonth(userID int, year int) ([]models.MonthStat, error) {
    rows, err := r.db.Query(`
        SELECT CAST(strftime('%m', date) AS INTEGER), SUM(amount)
        FROM expenses
        WHERE user_id = ? AND strftime('%Y', date) = ?
        GROUP BY strftime('%m', date)
        ORDER BY 1`, userID, fmt.Sprintf("%04d", year))
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    stats := []models.MonthStat{}
    for rows.Next() {
        var s models.MonthStat
        if err := rows.Scan(&s.Month, &s.Total); err != nil {
            return nil, err
        }
        stats = append(stats, s)
    }
    return stats, rows.Err()
}
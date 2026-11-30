package models

type CategoryStat struct {
    Category string  `json:"category"`
    Total    float64 `json:"total"`
}

type MonthStat struct {
    Month int     `json:"month"` // 1..12
    Total float64 `json:"total"`
}
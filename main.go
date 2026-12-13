package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"go-simple-server/internal/database"
	"go-simple-server/internal/handlers"
	"go-simple-server/internal/repository"
)

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key != "" && os.Getenv(key) == "" {
			if err := os.Setenv(key, value); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func main() {
	if err := loadDotEnv(".env"); err != nil {
		log.Fatalf("Ошибка чтения .env: %v", err)
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "expenses.db"
	}
	dsn := dbPath
	if strings.Contains(dsn, "?") {
		dsn += "&_pragma=foreign_keys(1)"
	} else {
		dsn += "?_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("Ошибка открытия базы данных: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db, "migrations"); err != nil {
		log.Fatalf("Ошибка миграций: %v", err)
	}

	sessionSecret := os.Getenv("SESSION_SECRET")
	if len(sessionSecret) < 32 {
		log.Fatal("SESSION_SECRET должен содержать не менее 32 символов; задайте его в .env")
	}

	handlers.SetRepositories(
		repository.NewExpenseRepository(db),
		repository.NewCategoryRepository(db),
	)
	handlers.SetSessionRepository(repository.NewSessionRepository(db))
	handlers.SetUserRepository(repository.NewUserRepository(db))
	handlers.SetSessionSecret(sessionSecret)

	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/", handlers.RequireAuth(handlers.IndexHandler))
	http.HandleFunc("/add", handlers.RequireAuth(handlers.AddExpenseHandler))
	http.HandleFunc("/delete", handlers.RequireAuth(handlers.DeleteExpenseHandler))
	http.HandleFunc("/edit", handlers.RequireAuth(handlers.EditExpenseFormHandler))
	http.HandleFunc("/update", handlers.RequireAuth(handlers.UpdateExpenseHandler))
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/stats", handlers.RequireAuth(handlers.StatsPageHandler))
	http.HandleFunc("/api/stats/by-category", handlers.RequireAuth(handlers.StatsByCategoryAPIHandler))
	http.HandleFunc("/api/stats/by-month", handlers.RequireAuth(handlers.StatsByMonthAPIHandler))
	http.HandleFunc("/export.csv", handlers.RequireAuth(handlers.ExportCSVHandler))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	port := strings.TrimPrefix(os.Getenv("PORT"), ":")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	fmt.Printf("Сервер запущен на http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handlers.Logging(handlers.Recover(http.DefaultServeMux))); err != nil {
		log.Printf("Ошибка запуска сервера: %v", err)
	}
}

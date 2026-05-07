package main

import (
	"log/slog"
	"net/http"
	"os"

	"library-app/internal/handlers"
	"library-app/internal/storage"

	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil {
		slog.Warn("файл .env не найден")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "library.db"
	}

	db, err := storage.New(dbPath)
	if err != nil {
		slog.Error("не удалось подключиться к бд", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	mux := http.NewServeMux()
	h := handlers.New(db)
	h.RegisterRoutes(mux)

	slog.Info("сервер запущен", "port", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("ошибка сервера", "error", err)
		os.Exit(1)
	}
}

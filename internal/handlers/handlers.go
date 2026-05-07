package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"library-app/internal/auth"
	"library-app/internal/storage"
)

type Handler struct {
	db *storage.DB
}

func New(db *storage.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /books", h.AdminOnly(h.handleCreateBook))
	mux.HandleFunc("GET /books", h.AuthMiddleware(h.handleGetBooks))
	mux.HandleFunc("GET /books/{id}", h.AuthMiddleware(h.handleGetBookByID))
	mux.HandleFunc("PUT /books/{id}", h.AdminOnly(h.handleUpdateBook))

	//mux.HandleFunc("POST /users", h.AdminOnly(h.handleCreateUser))
	//для удобства пока вот так, но по сути всех пользователей должен делать библиотекарь (наверное. Я НЕ РАБОТАЛ В БИБЛИОТЕКЕ)
	mux.HandleFunc("POST /users", h.handleCreateUser)
	mux.HandleFunc("GET /users/{id}/books", h.AuthMiddleware(h.handleGetUserBooks))

	mux.HandleFunc("POST /issues", h.AdminOnly(h.handleIssueBook))
	mux.HandleFunc("POST /returns", h.AdminOnly(h.handleReturnBook))

	mux.HandleFunc("POST /login", h.handleLogin)
}

//книги

func (h *Handler) handleCreateBook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title  string `json:"title"`
		Author string `json:"author"`
		ISBN   string `json:"isbn"`
		Year   int    `json:"year"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := h.db.CreateBook(req.Title, req.Author, req.ISBN, req.Year)
	if err != nil {
		slog.Error("ошибка создания книги", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id, "status": "Available"})
}

func (h *Handler) handleGetBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	offset, _ := strconv.Atoi(q.Get("offset"))
	author := q.Get("author")
	status := q.Get("status")

	books, err := h.db.GetBooks(limit, offset, author, status)
	if err != nil {
		slog.Error("ошибка получения списка книг", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	if books == nil {
		books = []storage.Book{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

func (h *Handler) handleGetBookByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	book, err := h.db.GetBookByID(id)
	if err != nil {
		if err.Error() == "книга не найдена" {
			http.Error(w, "книга не найдена", http.StatusNotFound)
			return
		}
		slog.Error("ошибка получения книги", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

func (h *Handler) handleUpdateBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Title  string `json:"title"`
		Author string `json:"author"`
		ISBN   string `json:"isbn"`
		Year   int    `json:"year"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := h.db.UpdateBook(id, req.Title, req.Author, req.ISBN, req.Year)
	if err != nil {
		if err.Error() == "книги нет или изменений не произошло" {
			http.Error(w, "книга не найдена или ничего не изменилось", http.StatusNotFound)
			return
		}
		slog.Error("ошибка обновления книги", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "данные книги обновлены"})
}

//читатели

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "ошибка 400, все перепроверь", http.StatusBadRequest)
		return
	}

	userID, _, err := h.db.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "пользователь не найден. может сначала зарегистрируетесь?", http.StatusUnauthorized)
		return
	}

	//потом уберу
	role := "user"
	if strings.Contains(req.Email, "admin") {
		role = "admin"
	}

	token, err := auth.GenerateToken(userID, role)
	if err != nil {
		http.Error(w, "ошибка генерации токена", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *Handler) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := h.db.CreateUser(req.Name, req.Email)
	if err != nil {
		slog.Error("ошибка создания читателя", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id, "message": "читатель зарегистрирован"})
}

func (h *Handler) handleGetUserBooks(w http.ResponseWriter, r *http.Request) {
	idFromPath := r.PathValue("id")

	role := r.Context().Value(RoleKey).(string)
	userIDFromToken := r.Context().Value(UserIDKey).(string)

	if role != "admin" && idFromPath != userIDFromToken {
		http.Error(w, "доступ запрещен, нельзя смотреть чужие выдачи", http.StatusForbidden)
		return
	}

	books, err := h.db.GetUserBooks(idFromPath)
	if err != nil {
		slog.Error("ошибка получения книг читателя", "error", err)
		http.Error(w, "смотри логи сервера", http.StatusInternalServerError)
		return
	}

	if books == nil {
		books = []storage.Book{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

//ишьюсы

func (h *Handler) handleIssueBook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookID string `json:"book_id"`
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.db.IssueBook(req.BookID, req.UserID); err != nil {
		slog.Error("ошибка выдачи книги", "error", err)
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "книга успешно выдана на 14 дней"})
}

func (h *Handler) handleReturnBook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookID string `json:"book_id"`
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.db.ReturnBook(req.BookID, req.UserID); err != nil {
		slog.Error("ошибка возврата книги", "error", err)
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "книга успешно возвращена в библиотеку"})
}

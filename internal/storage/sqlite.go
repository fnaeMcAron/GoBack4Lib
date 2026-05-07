package storage

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Year   int    `json:"year"`
	Status string `json:"status"`
}

func GenerateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func New(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS books (
		id TEXT PRIMARY KEY, title TEXT, author TEXT, isbn TEXT, year INTEGER, status TEXT
	);
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY, name TEXT, email TEXT, registration_date DATETIME
	);
	CREATE TABLE IF NOT EXISTS issues (
		book_id TEXT, user_id TEXT, issue_date DATETIME, due_date DATETIME, return_date DATETIME,
		PRIMARY KEY (book_id, user_id, issue_date)
	);`

	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	slog.Info("бд инициализирована")
	return &DB{db}, nil
}

func (db *DB) CreateBook(title, author, isbn string, year int) (string, error) {
	id := GenerateID()
	_, err := db.Exec("INSERT INTO books (id, title, author, isbn, year, status) VALUES (?, ?, ?, ?, ?, ?)",
		id, title, author, isbn, int64(year), "Available")
	return id, err
}

func (db *DB) GetBooks(limit, offset int, author, status string) ([]Book, error) {
	query := "SELECT id, title, author, isbn, year, status FROM books WHERE 1=1"
	var args []any

	if author != "" {
		query += " AND author = ?"
		args = append(args, author)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (db *DB) GetBookByID(id string) (*Book, error) {
	var b Book
	err := db.QueryRow("SELECT id, title, author, isbn, year, status FROM books WHERE id = ?", id).
		Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("книга не найдена")
		}
		return nil, err
	}
	return &b, nil
}

func (db *DB) UpdateBook(id, title, author, isbn string, year int) error {
	res, err := db.Exec("UPDATE books SET title=?, author=?, isbn=?, year=? WHERE id=?", title, author, isbn, year, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil || rows == 0 {
		return fmt.Errorf("книги нет или изменений не произошло")
	}
	return nil
}

func (db *DB) CreateUser(name, email string) (string, error) {
	id := GenerateID()
	_, err := db.Exec("INSERT INTO users (id, name, email, registration_date) VALUES (?, ?, ?, ?)", id, name, email, time.Now())
	return id, err
}

func (db *DB) GetUserBooks(userID string) ([]Book, error) {
	query := `
		SELECT b.id, b.title, b.author, b.isbn, b.year, b.status 
		FROM books b
		JOIN issues i ON b.id = i.book_id
		WHERE i.user_id = ? AND i.return_date IS NULL
	`
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (db *DB) GetUserByEmail(email string) (string, string, error) {
	var id, name string
	err := db.QueryRow("SELECT id, name FROM users WHERE email = ?", email).Scan(&id, &name)
	if err != nil {
		return "", "", err
	}
	return id, name, nil
}

func (db *DB) IssueBook(bookID, userID string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	err = tx.QueryRow("SELECT status FROM books WHERE id = ?", bookID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("книга не найдена")
		}
		return err
	}
	if status != "Available" {
		return fmt.Errorf("книга недоступна (ее статус: %s)", status)
	}

	now := time.Now()
	dueDate := now.AddDate(0, 0, 14)

	_, err = tx.Exec("INSERT INTO issues (book_id, user_id, issue_date, due_date) VALUES (?, ?, ?, ?)",
		bookID, userID, now, dueDate)
	if err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE books SET status = ? WHERE id = ?", "Issued", bookID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (db *DB) ReturnBook(bookID, userID string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec("UPDATE issues SET return_date = ? WHERE book_id = ? AND user_id = ? AND return_date IS NULL", time.Now(), bookID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("активные ишью не найдены для этой книги и пользователя")
	}

	_, err = tx.Exec("UPDATE books SET status = 'Available' WHERE id = ?", bookID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

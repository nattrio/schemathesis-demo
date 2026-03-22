package todo

import (
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) InitDB() error {
	createTable := `
	CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		completed BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := r.db.Exec(createTable)
	return err
}

func (r *Repository) GetAll() ([]Todo, error) {
	rows, err := r.db.Query("SELECT id, title, completed, created_at FROM todos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *Repository) GetByID(id string) (*Todo, error) {
	var t Todo
	err := r.db.QueryRow("SELECT id, title, completed, created_at FROM todos WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) Create(title string, completed bool) (*Todo, error) {
	now := time.Now()
	result, err := r.db.Exec(
		"INSERT INTO todos (title, completed, created_at) VALUES (?, ?, ?)",
		title, completed, now,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	return &Todo{
		ID:        id,
		Title:     title,
		Completed: completed,
		CreatedAt: now,
	}, nil
}

func (r *Repository) Update(id string, title string, completed bool) (*Todo, error) {
	_, err := r.db.Exec("UPDATE todos SET title = ?, completed = ? WHERE id = ?", title, completed, id)
	if err != nil {
		return nil, err
	}

	var t Todo
	err = r.db.QueryRow("SELECT id, title, completed, created_at FROM todos WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) Delete(id string) (bool, error) {
	result, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

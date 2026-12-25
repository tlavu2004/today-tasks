package repository

import (
	"database/sql"
	"github.com/tlavu2004/today-tasks/internal/model"
	_ "modernc.org/sqlite"
)

type Tasks struct{ db *sql.DB }

func Open(path string) (*Tasks, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS tasks (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 title TEXT NOT NULL,
 completed BOOLEAN NOT NULL DEFAULT FALSE
 )`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Tasks{db}, nil
}

func (r *Tasks) Close() error { return r.db.Close() }

func readTask(row interface{ Scan(...any) error }) (model.Task, error) {
	var t model.Task
	err := row.Scan(&t.ID, &t.Title, &t.Completed)
	return t, err
}

func (r *Tasks) List() ([]model.Task, error) {
	rows, err := r.db.Query("SELECT id,title,completed FROM tasks ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []model.Task{}
	for rows.Next() {
		t, err := readTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *Tasks) Create(title string) (model.Task, error) {
	return readTask(r.db.QueryRow("INSERT INTO tasks(title) VALUES(?) RETURNING id,title,completed", title))
}

func (r *Tasks) Update(id int64, c model.Changes) (model.Task, error) {
	return readTask(r.db.QueryRow(`UPDATE tasks SET title=COALESCE(?,title),
 completed=COALESCE(?,completed) WHERE id=? RETURNING id,title,completed`, c.Title, c.Completed, id))
}

func (r *Tasks) Delete(id int64) error {
	return r.db.QueryRow("DELETE FROM tasks WHERE id=? RETURNING id", id).Scan(&id)
}

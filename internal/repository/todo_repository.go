package repository

import (
	"database/sql"

	"github.com/harshdasila/go-todo/internal/model"
)

type TodoRepository struct {
	DB *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{DB: db}
}

func (todo *TodoRepository) GetAll() ([]model.Todo, error) {
	rows, err := todo.DB.Query("SELECT id, title, done from todos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var todos []model.Todo
	for rows.Next() {
		var temp model.Todo
		if err := rows.Scan(&temp.ID, &temp.Title, &temp.Done); err != nil {
			return nil, err
		}
		todos = append(todos, temp)
	}
	return todos, err
}

func (todo *TodoRepository) Create(title string) (model.Todo, error) {
	var newTodo model.Todo
	query := `INSERT INTO todos (title) VALUES ($1) RETURNING id, title, done`
	err := todo.DB.QueryRow(query, title).Scan(&newTodo.ID, &newTodo.Title, &newTodo.Done)
	return newTodo, err
}

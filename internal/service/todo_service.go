package service

import (
	"github.com/harshdasila/go-todo/internal/model"
	"github.com/harshdasila/go-todo/internal/repository"
)

type TodoService struct {
	Repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{Repo: repo}
}

func (s *TodoService) GetAll() ([]model.Todo, error) {
	return s.Repo.GetAll()
}

func (s *TodoService) Create(title string) (model.Todo, error) {
	return s.Repo.Create(title)
}

package main

import (
	"log"
	"net/http"

	"github.com/harshdasila/go-todo/internal/config"
	"github.com/harshdasila/go-todo/internal/handler"
	"github.com/harshdasila/go-todo/internal/repository"
	"github.com/harshdasila/go-todo/internal/service"
)

func main() {
	db := config.ConnectDb()
	repo := repository.NewTodoRepository(db)
	service := service.NewTodoService(repo)
	handler := handler.CreateNewHandler(service)

	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetTodos(w, r)
		case http.MethodPost:
			handler.CreateTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

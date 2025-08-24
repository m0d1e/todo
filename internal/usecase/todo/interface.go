package todo

import "todoapp/internal/domain"

type TodoUsecase interface {
	SaveTodo(todo domain.Todo) (domain.Todo, error)
	GetTodoById(id int) (domain.Todo, error)
	GetAllTodo() ([]domain.Todo, error)
	UpdateTodo(id int, newTodo domain.Todo) (int, error)
	DeleteTodoById(id int) (int, error)
}

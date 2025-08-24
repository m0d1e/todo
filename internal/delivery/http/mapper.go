package http

import (
	"todoapp/internal/delivery/http/dto"
	"todoapp/internal/domain"
)

func reqToTodo(req *dto.CreateTodoRequest) domain.Todo {
	return domain.Todo{
		Description: req.Description,
		Done:        req.Done,
	}
}

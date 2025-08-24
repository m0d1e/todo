package domain

import "time"

type Todo struct {
	ID          int       `json:"id,omitempty"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"createdAt,omitempty"`
}

type TodoRepository interface {
	Save(todo Todo) (Todo, error)
	GetById(id int) (Todo, error)
	GetAll() ([]Todo, error)
	Update(id int, newTodo Todo) (int, error)
	DeleteById(id int) (int, error)
}

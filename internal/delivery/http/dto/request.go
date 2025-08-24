package dto

type CreateTodoRequest struct {
	Description string `json:"description"`
	Done        bool   `json:"done,omitempty"`
}

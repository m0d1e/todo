package todo

import (
	"fmt"
	"log/slog"
	// "os/user"
	"todoapp/internal/domain"
	"todoapp/internal/logger"
)

type todoUsecase struct {
	todoRepo domain.TodoRepository
	logs     *logger.Logger
}

func NewTodoUsecase(repo domain.TodoRepository, log *logger.Logger) TodoUsecase {
	return &todoUsecase{todoRepo: repo, logs: log}
}

func (usecase *todoUsecase) SaveTodo(todo domain.Todo) (domain.Todo, error) {
	usecase.logs.Info("SaveTodo called",
		slog.Bool("done", todo.Done),
		slog.Int("description len", len(todo.Description)),
	)
	if isDescriptionEmpty(todo.Description) {
		usecase.logs.Warn("SaveTodo validation failed",
			slog.String("reason", "empty description"),
		)
		return domain.Todo{}, fmt.Errorf("failed to save todo. description cant be empty")
	}
	if !isCorrectStatus(todo.Done) {
		usecase.logs.Warn("SaveTodo validation failed",
			slog.String("reason", "done is true"),
		)
		return domain.Todo{}, fmt.Errorf("failed to save todo. firstly status 'done' must be false")
	}

	cratedTodo, err := usecase.todoRepo.Save(todo)
	if err != nil {
		usecase.logs.Warn("failed in repository to save todo",
			slog.Any("error", err))
			return cratedTodo, err
	}

	usecase.logs.Info("SaveTodo succeeded")
	return cratedTodo, err
}

func (usecase *todoUsecase) GetTodoById(id int) (domain.Todo, error) {
	usecase.logs.Info("GetTodoById called",
		slog.Int("id", id),
	)
	if !isCorrectId(id) {
		usecase.logs.Warn("GetTodoById validation failed",
			slog.String("reason", "incorrect id"),
		)
		return domain.Todo{}, fmt.Errorf("failed to get todo. incorrect ID")
	}
	
	todo, err := usecase.todoRepo.GetById(id)
	if err != nil {
		usecase.logs.Warn("failed in repository to get todo by id",
			slog.Any("error", err))
			return todo,  err
	}

	usecase.logs.Info("GetTodoById succeeded")
	return todo, err
}
func (usecase *todoUsecase) GetAllTodo() ([]domain.Todo, error) {
	usecase.logs.Info("GetAllTodo called")


	
	todos, err := usecase.todoRepo.GetAll()
	if err != nil {
		usecase.logs.Warn("failed in repository to get all todos",
			slog.Any("error", err))
			return nil, err
	}

	usecase.logs.Info("GetAllTodo succeeded")
	return todos, err
}

func (usecase *todoUsecase) UpdateTodo(id int, newTodo domain.Todo) (int, error) {
	usecase.logs.Info("UpdateTodo called",
		slog.Int("id", id),
		slog.Bool("done", newTodo.Done),
		slog.Int("description len", len(newTodo.Description)),
	)
	todo, err := usecase.todoRepo.GetById(id)
	if err != nil {
		usecase.logs.Warn("UpdateTodo failed",
			slog.Int("id", id),
			slog.Any("error", err),
		)
		return 0, fmt.Errorf("failed to update todo. incorrect ID")
	}
	if todo.Done {
		return 0, fmt.Errorf("failed to update todo. you cannot update completed todo")
	}

	
	id, err = usecase.todoRepo.Update(id, newTodo)
	if err != nil {
		usecase.logs.Warn("failed in repository to update todo",
			slog.Any("error", err))
			return id, err
	}

	usecase.logs.Info("UpdateTodo succeeded")
	return id, err
}

func (usecase *todoUsecase) DeleteTodoById(id int) (int, error) {
	usecase.logs.Info("DeleteTodoById called",
		slog.Int("id", id),
	)
	if !isCorrectId(id) {
		usecase.logs.Warn("DeleteTodoById validation failed",
			slog.String("reason", "incorrect id"),
			slog.Int("id", id),
		)
		return 0, fmt.Errorf("failed to delete todo. incorrect ID")
	}

	deleteId, err := usecase.todoRepo.DeleteById(id)
	if err != nil {
		usecase.logs.Warn("failed in repository to update todo",
			slog.Any("error", err))
			return deleteId, err
	}

	usecase.logs.Info("DeleteTodoById succeeded")
	return id, err
}

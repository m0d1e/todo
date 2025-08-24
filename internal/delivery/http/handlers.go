package http

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"todoapp/internal/domain"
	"todoapp/internal/logger"
	
	"github.com/go-chi/chi/v5"
	
	_ "todoapp/api/docs"
	
	"net/http"
	"todoapp/internal/delivery/http/dto"
	"todoapp/internal/delivery/http/helpers"
	"todoapp/internal/usecase/todo"
)

type Handler struct {
	usecase todo.TodoUsecase
	logs    *logger.Logger
}

func NewHandler(usecase todo.TodoUsecase, log *logger.Logger) *Handler {
	return &Handler{usecase: usecase, logs: log}
}

// GetAllTodos godoc
//
//	@Summary		Get todos
//	@Description	Get list of all todos
//	@Tags			todos
//	@Produce		json
//	@Success		201		{object}	dto.SendResponse{data=[]domain.Todo}	"Todos received successfully"
//	@Failure		400		{object}	dto.SendResponse	"Bad request"
//	@Failure		500		{object}	dto.SendResponse	"Internal server error"
//	@Router			/todos [get]
func (h *Handler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	h.logs.Info("GetAllTodos called",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	todos, err := h.usecase.GetAllTodo()
	if err != nil {
		h.logs.Error("failed to get all todos",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	h.logs.Info("GetAllTodos succeeded")
	helpers.WriteJSON(w, http.StatusOK, dto.SendResponse{
		Data: todos,
	})
}

// SetTodo godoc
//
//	@Summary		Create a new todo
//	@Description	Creates a new todo item based on the provided data
//	@Tags			todos
//	@Accept			json
//	@Produce		json
//	@Param			todo	body		dto.CreateTodoRequest	true	"Todo data"
//	@Success		201		{object}	dto.SendResponse{data=domain.Todo}	"Todo created successfully"
//	@Failure		400		{object}	dto.SendResponse	"Bad request, invalid input data"
//	@Failure		500		{object}	dto.SendResponse	"Internal server error"
//	@Router			/todos [post]
func (h *Handler) SetTodo(w http.ResponseWriter, r *http.Request) {
	h.logs.Info("SetTodo called",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	var req dto.CreateTodoRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logs.Error("failed to decode request",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	newTodo := reqToTodo(&req)
	
	createdTodo, err := h.usecase.SaveTodo(newTodo)
	if err != nil {
		h.logs.Error("failed to save todo",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	h.logs.Info("SetTodo succeeded")
	helpers.WriteJSON(w, http.StatusCreated, dto.SendResponse{
		Data:    createdTodo,
		Message: "todo added successfully",
	})
}

// GetByID godoc
//
//	@Summary		Get todo by ID
//	@Description	Retrieves a specific todo item by its ID
//	@Tags			todos
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Todo ID"
//	@Success		200		{object}	dto.SendResponse{data=domain.Todo}	"Todo received successfully"
//	@Failure		400		{object}	dto.SendResponse	"Bad request, invalid ID format"
//	@Failure		500		{object}	dto.SendResponse	"Internal server error"
//	@Router			/todos/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	h.logs.Info("GetByID called",
		slog.String("mthod", r.Method),
		slog.String("path", r.URL.Path),
	)
	
	id := chi.URLParam(r, "id")
	newID, err := strconv.Atoi(id)
	if err != nil {
		h.logs.Error("bad request",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusBadRequest, dto.SendResponse{
			Message: "invalid ID",
		})
		return
	}
	
	td, err := h.usecase.GetTodoById(newID)
	if err != nil {
		h.logs.Error("failed get todo by id",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	h.logs.Info("GetByID succeeded")
	helpers.WriteJSON(w, http.StatusOK, dto.SendResponse{
		Data: td,
	})
}

// DeleteByID godoc
//
//	@Summary		Delete todo by ID
//	@Description	Deletes a specific todo item by its ID
//	@Tags			todos
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Todo ID"
//	@Success		200		{object}	dto.SendResponse	"Todo deleted successfully"
//	@Failure		400		{object}	dto.SendResponse	"Bad request, invalid ID format"
//	@Failure		500		{object}	dto.SendResponse	"Internal server error"
//	@Router			/todos/{id} [delete]
func (h *Handler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	h.logs.Info("DeleteByID called",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	
	idParam := chi.URLParam(r, "id")
	
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.logs.Info("bad request",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusBadRequest, dto.SendResponse{
			Message: "invalid ID",
		})
		return
	}
	
	id, err = h.usecase.DeleteTodoById(id)
	if err != nil {
		h.logs.Error("failed to delete todo by id",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	h.logs.Info("DeleteById succeeded")
	msg := fmt.Sprintf("Todo with ID %d: deleted succesfully", id)
	helpers.WriteJSON(w, http.StatusOK, dto.SendResponse{
		Message: msg,
	})
}

// UpdateByID godoc
//
//	@Summary		Update todo by ID
//	@Description	Updates a specific todo item by its ID with new data
//	@Tags			todos
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int			true	"Todo ID"
//	@Param			todo	body		dto.CreateTodoRequest	true	"Updated todo data"
//	@Success		200		{object}	dto.SendResponse	"Todo updated successfully"
//	@Failure		400		{object}	dto.SendResponse	"Bad request, invalid ID format or data"
//	@Failure		500		{object}	dto.SendResponse	"Internal server error"
//	@Router			/todos/{id} [patch]
func (h *Handler) UpdateByID(w http.ResponseWriter, r *http.Request) {
	h.logs.Info("UpdateByID called",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.logs.Error("bad request",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusBadRequest, dto.SendResponse{
			Message: "invalid ID",
		})
		return
	}
	
	var td domain.Todo
	err = json.NewDecoder(r.Body).Decode(&td)
	if err != nil {
		h.logs.Error("failed to decode todo",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	id, err = h.usecase.UpdateTodo(id, td)
	if err != nil {
		h.logs.Error("failed to update todo by id",
			slog.Any("error", err),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		helpers.WriteJSON(w, http.StatusInternalServerError, dto.SendResponse{
			Message: err.Error(),
		})
		return
	}
	
	h.logs.Info("UpdateByID succeeded")
	msg := fmt.Sprintf("Todo with ID %d: updated succesfully", id)
	helpers.WriteJSON(w, http.StatusOK, dto.SendResponse{
		Message: msg,
	})
}

package http

import (
	"todoapp/internal/delivery/http/middlewares"
	"todoapp/internal/logger"
	
	"github.com/go-chi/chi/v5"
)

type Router struct {
	handler *Handler
	logs    *logger.Logger
}

func NewRouter(h *Handler) *Router {
	return &Router{handler: h, logs: h.logs}
}

func (router *Router) InitRoutes(mux *chi.Mux) {
	for _, m := range middlewares.Common(router.logs) {
		mux.Use(m)
	}
	
	mux.Get("/todos", router.handler.GetAllTodos)
	mux.Get("/todos/{id}", router.handler.GetByID)
	mux.Post("/todos", router.handler.SetTodo)
	mux.Patch("/todos/{id}", router.handler.UpdateByID)
	mux.Delete("/todos/{id}", router.handler.DeleteByID)
}

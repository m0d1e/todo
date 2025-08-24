package middlewares

import (
	slogchi "github.com/samber/slog-chi"
	"net/http"
	"todoapp/internal/logger"
	
	"github.com/go-chi/chi/v5/middleware"
)

func Common(log *logger.Logger) []func(http.Handler) http.Handler {
	return []func(http.Handler) http.Handler{
		middleware.RequestID,
		middleware.RealIP,
		//middleware.Logger,
		slogchi.New(log.Logger),
		middleware.Recoverer,
	}
}
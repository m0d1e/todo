package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"todoapp/internal/config"
	myhttp "todoapp/internal/delivery/http"
	"todoapp/internal/logger"
	"todoapp/internal/repository/database"
	"todoapp/internal/usecase/todo"
	
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
	
	_ "todoapp/api/docs"
)

type App struct {
	config *config.Config
	logger *logger.Logger
	router http.Handler
}

func NewApp(cfg *config.Config, log *logger.Logger) (*App, error) {
	connStr := fmt.Sprintf(
		"%s://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DataBase.Driver,
		cfg.DataBase.User,
		cfg.DataBase.Password,
		cfg.DataBase.Host,
		cfg.DataBase.Port,
		cfg.DataBase.Name,
	)
	log.Info("connecting to database",
		slog.String("driver", cfg.DataBase.Driver),
		slog.String("user", cfg.DataBase.User),
		slog.String("password", "/*DELETED*/"),
		slog.String("host", cfg.DataBase.Host),
		slog.String("port", cfg.DataBase.Port),
		slog.String("name", cfg.DataBase.Name),
	)
	
	storage, err := database.NewDataBase(connStr)
	if err != nil {
		return nil, fmt.Errorf("db init error: %w", err)
	}

	todoUsecase := todo.NewTodoUsecase(storage, log)
	todoHandler := myhttp.NewHandler(todoUsecase, log)
	todoRouter := myhttp.NewRouter(todoHandler)
	httpRouter := chi.NewRouter()
	todoRouter.InitRoutes(httpRouter)
	
	httpRouter.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("doc.json"),
	))
	
	return &App{
		config: cfg,
		logger: log,
		router: httpRouter,
	}, nil
}

func (app *App) Run() error {
	addr := fmt.Sprintf("%s:%d", app.config.Server.Host, app.config.Server.Port)
	//app.log.Info("Starting server", "addr", addr)
	return http.ListenAndServe(addr, app.router)
}

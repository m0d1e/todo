package main

import (
	// "log/slog"
	"os"
	// "time"
	"todoapp/internal/app"
	"todoapp/internal/config"
	"todoapp/internal/logger"
)

//	@title			TODO API
//	@version		1.0
//	@description	A simple REST API for managing TODO lists.
//	@contact.email	samsungg1106@gmail.com

//	@license.name	MIT License
//	@license.url	https://opensource.org/licenses/MIT

//	@host		localhost:8081
//	@BasePath	/

func main() {
	cfg := config.LoadConfig()
	log := logger.New(cfg.Logger.Level)
	defer log.Info("Server stopped")
	
	log.Info("Server started")
	application, err := app.NewApp(cfg, log)
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
	
	err = application.Run()
	if err != nil {
		log.Error("Application stopped", "err", err)
	}
}
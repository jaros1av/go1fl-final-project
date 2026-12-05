package server

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jaros1av/final-project/internal/config"
	"github.com/jaros1av/final-project/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	Http   *http.Server
}

func InitServer(logger *log.Logger, conf config.Config) *Server {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	handlers.RegisterRoutes(router)

	server := &http.Server{
		Addr:         ":" + conf.Port,
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{Logger: logger, Http: server}
}

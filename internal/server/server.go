package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

func New(logger *log.Logger) *Server {
	router := http.NewServeMux()

	handler := handlers.New(logger)

	router.HandleFunc("/", handler.Index)
	router.HandleFunc("/upload", handler.Upload)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger:     logger,
		HTTPServer: httpServer,
	}
}

func NewServer(logger *log.Logger) *Server {
	return New(logger)
}

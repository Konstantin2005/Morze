package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server структура сервера
type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// New создаёт и настраивает новый HTTP-сервер
func New(logger *log.Logger) *Server {

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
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

func (s *Server) Start() error {
	s.Logger.Println("Сервер запущен на порту 8080")
	return s.HTTPServer.ListenAndServe()
}

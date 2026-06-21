package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	log    *log.Logger
	server *http.Server
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

func NewServer(log *log.Logger) *Server {
	r := http.NewServeMux()
	r.HandleFunc("/", handlers.IndexHandler)
	r.HandleFunc("/upload", handlers.UploadHandler)
	server := http.Server{
		Addr:         ":8080",
		Handler:      r,
		ErrorLog:     log,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	return &Server{log: log, server: &server}
}

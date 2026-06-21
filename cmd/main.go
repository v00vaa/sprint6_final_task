package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	s := server.NewServer(logger)
	err := s.Start()
	if err != nil {
		logger.Fatal(err)
	}
}

package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(
		os.Stdout,
		"morse-server: ",
		log.Ldate|log.Ltime|log.Lshortfile,
	)

	srv := server.New(logger)

	logger.Printf(
		"server started at http://localhost%s",
		srv.HTTPServer.Addr,
	)

	err := srv.HTTPServer.ListenAndServe()
	if err != nil {
		logger.Fatalf("failed to start server: %v", err)
	}

}

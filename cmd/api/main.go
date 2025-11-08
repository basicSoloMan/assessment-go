package main

import (
	"log"
	"net/http"

	"assessment-go/internal/handler"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/publish", handler.HandlePublish)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Listening on port 8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

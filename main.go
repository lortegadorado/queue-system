package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("POST /queues", handleQueueCreation)
	log.Fatal(http.ListenAndServe(":9324", mux))
}

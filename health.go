package main

import (
	"net/http"
)

func handleHealth(responseWriter http.ResponseWriter, request *http.Request) {
	responseWriter.WriteHeader(http.StatusOK)
	responseWriter.Write([]byte("Queue API is up!"))
}

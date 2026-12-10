package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sync"
	"time"
)

var queueNameRegexCharacters = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var queueNameRegexLength = regexp.MustCompile(`^.{1,80}$`)

type Queue struct {
	mu        sync.Mutex
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateQueueRequest struct {
	Name string `json:"name"`
}

var (
	queues   = make(map[string]*Queue)
	queuesMu sync.RWMutex
)

func handleQueueCreation(responseWriter http.ResponseWriter, request *http.Request) {
	defer request.Body.Close()

	// Body JSON Decoding & Name Validation

	var body CreateQueueRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte("The sent body could not be decoded, please ensure you are using JSON."))
		return
	}

	if body.Name == "" {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte("Please send the \"name\" parameter for the queue."))
		return
	}

	if !(queueNameRegexCharacters.MatchString(body.Name)) {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte("Please ensure that queue names only use letters, numbers, and hyphens or underscores."))
		return
	}

	if !(queueNameRegexLength.MatchString(body.Name)) {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte("Please ensure that the length of the queue name is between 1-80 characters."))
		return
	}

	// Queue Existing Check & Creation

	queuesMu.Lock()
	defer queuesMu.Unlock()

	if _, exists := queues[body.Name]; exists {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte("Queue already exists."))
		return
	}

	queues[body.Name] = &Queue{
		Name:      body.Name,
		CreatedAt: time.Now().UTC(),
	}

	responseWriter.WriteHeader(http.StatusCreated)
	responseWriter.Write([]byte("Your queue was created."))
}

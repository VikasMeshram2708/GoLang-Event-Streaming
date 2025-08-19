package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Response struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

func main() {
	fmt.Println("hello world")

	router := http.NewServeMux()

	// Use correct route patterns without method prefix
	router.HandleFunc("/", homeController)
	router.HandleFunc("/stream", homePostController)

	http.ListenAndServe(":8080", router)
}

func homeController(w http.ResponseWriter, r *http.Request) {
	fmt.Println("This is from home route")

	response := Response{
		Message: "Hello, World from server!!!",
		Success: true,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func homePostController(w http.ResponseWriter, r *http.Request) {
	// Check the request type
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set the headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	tokens := []string{"hello", "world", "this", "is", "vikas", "meshram"}

	for _, t := range tokens {
		content := fmt.Sprintf("data: %s\n\n", t)
		_, err := w.Write([]byte(content))
		if err != nil {
			return // client disconnected
		}

		flusher.Flush()
		time.Sleep(1 * time.Second)
	}
}

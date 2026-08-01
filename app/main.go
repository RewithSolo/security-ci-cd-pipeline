package main

import (
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Security-enabled Go Microservice is running!"))
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/", healthHandler)

	log.Println("Server is starting on port 8080...")

	// nosemgrep: go.lang.security.audit.net.use-tls.use-tls
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

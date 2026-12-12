// cmd/api/main.go
package main

import (
	"log"
	"net/http"

	"library/cmd/internal/book"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /books", book.BooksHandler)
	
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

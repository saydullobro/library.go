package book

import (
	"fmt"
	"encoding/json"
	"net/http"
)

func BooksHandler(w http.ResponseWriter, r *http.Request) {
	book := NewMockBooks()
	fmt.Println("BooksHandler called")
	fmt.Println("Request", r.URL.Query().Get("q"))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

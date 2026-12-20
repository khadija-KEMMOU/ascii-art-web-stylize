package main

import (
	"asciiweb/handlers"
	"fmt"
	"net/http"
)

func main() {
	// path -> function that answers it
	http.HandleFunc("/", handlers.Home)
	http.HandleFunc("/ascii-art", handlers.Art)
	http.HandleFunc("/static/style.css", handlers.Style)

	fmt.Println("Server running on http://localhost:8080")

	// start listening on port 8080, this keeps running until we stop it
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("error:", err)
	}
}

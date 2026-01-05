package main

import (
	"fmt"
	"net/http"

	"url-shortener/handlers"
)

func main() {
	// Setup routes
	http.HandleFunc("/", handlers.RootPage)
	http.HandleFunc("/shorten", handlers.ShortenURL)
	http.HandleFunc("/redirect/", handlers.RedirectURL)

	// Start the HTTP server
	fmt.Println("Server is running at http://localhost:8000")
	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		fmt.Println("Error on starting server:", err)
	}
}

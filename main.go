package main

import (
	"fmt"
	"net/http"
)

// Το Struct που μεταφέρει τα δεδομένα στο HTML
type PageData struct {
	Result string
	Error  string
}

func main() {
	// Σύνδεση με τα static αρχεία (CSS, JS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Τα Handlers
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/ascii-art", asciiHandler)

	fmt.Println("Server starts at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}

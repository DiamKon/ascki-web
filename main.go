package main

import (
	"fmt"
	"net/http"
	"stylize/utils"
)

func main() {
	// Σύνδεση με τα static αρχεία (CSS, JS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Τα Handlers
	http.HandleFunc("/", utils.MainHandler)
	http.HandleFunc("/ascii-art", utils.AsciiHandler)

	fmt.Println("Server starts at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}

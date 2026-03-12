package main

import (
	"html/template"
	"net/http"
)

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("templates/index.html")

	// Έλεγχος αν το URL είναι λάθος (404 Feedback)
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		tmpl.Execute(w, PageData{Error: "404 Page Not Found"})
		return
	}

	// Αρχική φόρτωση χωρίς σφάλματα ή αποτέλεσμα
	tmpl.Execute(w, PageData{})
}

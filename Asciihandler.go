package main

import (
	"html/template"
	"net/http"
	"os"
	"strings"
)

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("templates/index.html")

	// Έλεγχος αν η μέθοδος είναι σωστή (405 Feedback)
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		tmpl.Execute(w, PageData{Error: "405 Method Not Allowed"})
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Έλεγχος αν υπάρχει το αρχείο banner (404 Feedback)
	content, err := os.ReadFile("banners/" + banner + ".txt")
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		tmpl.Execute(w, PageData{Error: "404 Banner Not Found"})
		return
	}

	bannerLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")

	// Έλεγχος αν το αρχείο είναι έγκυρο (500 Feedback)
	if len(bannerLines) < 855 {
		w.WriteHeader(http.StatusInternalServerError)
		tmpl.Execute(w, PageData{Error: "500 Internal Server Error: Invalid Banner File"})
		return
	}

	// Εδώ καλείς τη δική σου buildAscii
	output, status := buildAscii(text, bannerLines)

	// Έλεγχος για Bad Request (400 Feedback - π.χ. ελληνικά)
	if status == 400 {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, PageData{Error: "400 Bad Request: " + output})
		return
	}

	// Επιτυχία: Εμφάνιση του ASCII μέσα στο design
	tmpl.Execute(w, PageData{Result: output})
}

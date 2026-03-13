package utils

import (
	"html/template"
	"net/http"
	"os"
	"strings"
)

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Φόρτωση Template με ασφάλεια
	paths := []string{"templates/index.html", "../templates/index.html"}
	var tmpl *template.Template
	var err error
	for _, path := range paths {
		tmpl, err = template.ParseFiles(path)
		if err == nil {
			break
		}
	}

	// ΑΝ το template δεν βρεθεί, σταμάτα εδώ με ένα απλό error αντί για panic
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}

	// 2. Έλεγχος Method
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		tmpl.Execute(w, PageData{Error: "405 Method Not Allowed"})
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// 3. Εύρεση Banner Path
	bannerPath := "banners/" + banner + ".txt"
	if _, err := os.Stat(bannerPath); os.IsNotExist(err) {
		bannerPath = "../" + bannerPath
	}

	content, err := os.ReadFile(bannerPath)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		tmpl.Execute(w, PageData{Error: "404 Banner Not Found"})
		return
	}

	// 4. Επεξεργασία και Build
	bannerLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
	output, status := BuildAscii(text, bannerLines)

	if status != 200 {
		w.WriteHeader(status)
		tmpl.Execute(w, PageData{Error: output})
		return
	}

	// Επιτυχία
	tmpl.Execute(w, PageData{Result: output})
}

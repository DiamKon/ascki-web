package utils

import (
	"html/template"
	"net/http"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	// Δοκιμάζει δύο paths για να δουλεύει και στο test και στο go run
	paths := []string{"templates/index.html", "../templates/index.html"}
	var tmpl *template.Template
	var err error

	for _, path := range paths {
		tmpl, err = template.ParseFiles(path)
		if err == nil {
			break
		}
	}

	if err != nil {
		http.Error(w, "Template not found", 500)
		return
	}

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		tmpl.Execute(w, PageData{Error: "404 Page Not Found"})
		return
	}

	tmpl.Execute(w, PageData{})
}

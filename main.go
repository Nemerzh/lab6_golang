package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"html/template"

	"pw6/internal/handler"
)

//go:embed templates/*
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	tmplData, err := fs.Sub(templateFS, "templates")
	if err != nil {
		log.Fatal(err)
	}
	tmpl, err := template.New("").ParseFS(tmplData, "*.html")
	if err != nil {
		log.Fatal(err)
	}

	staticContent, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(staticContent))
	http.Handle("/static/", http.StripPrefix("/static", fileServer))

	calc := &handler.Calculator{Tmpl: tmpl}
	http.Handle("/", calc)
	http.Handle("/submit", calc)

	log.Println("Listening on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

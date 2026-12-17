package main

import (
	"art-interface/internal/rle"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type PageData struct {
	Input    string
	Output   string
	Error    string
	Status   string
	Optimize bool
}

func main() {
	tmplPath := filepath.Join("web", "templates", "index.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		log.Fatalf("failed to parse template: %v", err)
	}

	mux := http.NewServeMux()
	staticDir := http.Dir("web/static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(staticDir)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err := tmpl.Execute(w, PageData{Status: "200 OK Second"}); err != nil {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			log.Printf("template execution error: %v", err)
			return
		}
	})

	mux.HandleFunc("/decoder", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		input := r.FormValue("input")
		action := r.FormValue("action")
		optimize := r.FormValue("optimize") == "on"
		output := ""
		var err error

		switch action {
		case "decode":
			output, err = rle.Decode(input)
		case "encode":
			output, err = rle.Encode(input, optimize)

		}

		data := PageData{Input: input, Optimize: optimize}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err != nil {
			data.Error = err.Error()
			data.Status = "400 Bad Request"
			w.WriteHeader(http.StatusBadRequest)
		} else {
			data.Output = output
			data.Status = "202 Accepted"
			w.WriteHeader(http.StatusAccepted)
		}

		if execErr := tmpl.Execute(w, data); execErr != nil {
			log.Printf("template execution error: %v", execErr)
		}

	})

	addr := ":8080"
	log.Printf("listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

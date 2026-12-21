package main

import (
	"embed"
	"fsm-quest/pkg/adventure"
	"html/template"
	"log"
	"net/http"
	"sync"
)

//go:embed *.html static
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "*.html"))

func main() {
	def, err := adventure.ParseYAML("data/adventure-3.yaml")
	if err != nil {
		log.Fatal(err)
	}

	machine, store, err := adventure.LoadAdventure(def)
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/static/", http.FileServer(http.FS(assets)))

	var mu sync.Mutex

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		mu.Lock()
		screen := adventure.BuildScreen(machine, store, "", "")
		mu.Unlock()

		render(w, "index.html", screen)
	})

	http.HandleFunc("POST /choose", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}

		event := r.PostFormValue("choice")
		choice := adventure.Choice{Event: event}

		mu.Lock()

		result, ok := adventure.ExecuteChoice(machine, store, choice)
		notice := ""
		if !ok {
			notice = "Invalid choice"
		}
		screen := adventure.BuildScreen(machine, store, notice, result)

		mu.Unlock()

		render(w, "screen.html", screen)
	})

	http.HandleFunc("POST /restart", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()

		machine, store, err = adventure.LoadAdventure(def)
		if err != nil {
			log.Fatal(err)
		}

		screen := adventure.BuildScreen(machine, store, "", "")

		mu.Unlock()

		render(w, "screen.html", screen)
	})

	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func render(w http.ResponseWriter, name string, screen adventure.Screen) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := page.ExecuteTemplate(w, name, screen); err != nil {
		log.Printf("render template: %v", err)
	}
}

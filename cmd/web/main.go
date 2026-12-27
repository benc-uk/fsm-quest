package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"fsm-quest/pkg/adventure"
)

//go:embed *.html static
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "*.html"))

type server struct {
	*http.ServeMux
	def               *adventure.AdventureDefinition
	mu                sync.Mutex
	sessions          map[string]*session
	lastSessionNumber uint64
}

func main() {
	// adventure filename as arg
	if len(os.Args) < 2 {
		log.Fatal("Usage: web <adventure-file>")
	}
	adventureFile := os.Args[1]

	def, err := adventure.ParseYAML(adventureFile)
	if err != nil {
		log.Fatal(err)
	}

	handler, err := newHandler(def)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		for now := range time.Tick(5 * time.Minute) {
			handler.expireSessions(now)
		}
	}()

	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func newHandler(def *adventure.AdventureDefinition) (*server, error) {
	// Reject a broken adventure at startup, before accepting any players.
	if _, _, err := adventure.Compile(def); err != nil {
		return nil, err
	}

	s := &server{
		ServeMux: http.NewServeMux(),
		def:      def,
		sessions: make(map[string]*session),
	}
	s.Handle("/static/", http.FileServer(http.FS(assets)))
	s.HandleFunc("GET /{$}", s.index)
	s.HandleFunc("GET /map", s.showMap)
	s.HandleFunc("POST /choose", s.choose)
	s.HandleFunc("POST /restart", s.restart)
	return s, nil
}

func (s *server) startGame(w http.ResponseWriter, r *http.Request, template, notice string) {
	p, err := s.start(w, r)
	if err != nil {
		log.Printf("start adventure: %v", err)
		http.Error(w, "Could not start the adventure", http.StatusInternalServerError)
		return
	}
	log.Printf("Session %d created via %s %s", p.number, r.Method, r.URL.Path)
	p.mu.Lock()
	screen := adventure.BuildView(p.machine, p.store, notice, "")
	p.mu.Unlock()
	render(w, template, screen)
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	p := s.lookup(r)
	if p == nil {
		s.startGame(w, r, "index.html", "")
		return
	}
	p.mu.Lock()
	screen := adventure.BuildView(p.machine, p.store, "", "")
	p.mu.Unlock()
	render(w, "index.html", screen)
}

func (s *server) showMap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p := s.lookup(r)
	if p == nil {
		http.Error(w, "This adventure has expired", http.StatusGone)
		return
	}
	p.mu.Lock()
	view := p.trail.snapshot(s.def)
	p.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(view); err != nil {
		log.Printf("render player map: %v", err)
	}
}

func (s *server) choose(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	p := s.lookup(r)
	if p == nil {
		// Never replay a choice from an expired page against a fresh machine.
		s.startGame(w, r, "screen.html", "Your session expired. A new adventure has started.")
		return
	}

	choice := adventure.Choice{Event: r.PostFormValue("choice")}
	p.mu.Lock()
	result, ok := adventure.ExecuteChoice(p.machine, p.store, choice)
	notice := ""
	if ok {
		p.trail.visit(p.machine.Current().Name)
	} else {
		notice = "Invalid choice"
	}
	screen := adventure.BuildView(p.machine, p.store, notice, result)
	p.mu.Unlock()
	render(w, "screen.html", screen)
}

func (s *server) restart(w http.ResponseWriter, r *http.Request) {
	p := s.lookup(r)
	if p == nil {
		s.startGame(w, r, "screen.html", "")
		return
	}
	p.mu.Lock()
	if err := p.reset(s.def); err != nil {
		p.mu.Unlock()
		log.Printf("restart adventure: %v", err)
		http.Error(w, "Could not restart the adventure", http.StatusInternalServerError)
		return
	}
	screen := adventure.BuildView(p.machine, p.store, "", "")
	p.mu.Unlock()
	log.Printf("Session %d: player restarted the adventure", p.number)
	render(w, "screen.html", screen)
}

func render(w http.ResponseWriter, name string, screen adventure.View) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := page.ExecuteTemplate(w, name, screen); err != nil {
		log.Printf("render template: %v", err)
	}
}

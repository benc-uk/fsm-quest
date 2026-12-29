package main

import (
	"crypto/rand"
	"net/http"
	"sync"
	"time"

	"fsm-quest/pkg/adventure"
	"fsm-quest/pkg/fsm"
)

const (
	sessionCookie  = "fsm_quest"
	sessionTimeout = 2 * time.Hour
)

type session struct {
	number   uint64    // For logs only; never log the session cookie.
	lastSeen time.Time // Protected by server.mu, not the playthrough lock below.

	mu      sync.Mutex
	def     *adventure.AdventureDefinition
	machine *fsm.FSM
	store   *adventure.StringStore
	trail   journey
}

func (p *session) reset(adventureFile string) error {
	// Compilation rewrites the definition in place, so each game needs its own.
	def, err := adventure.ParseYAML(adventureFile)
	if err != nil {
		return err
	}
	machine, store, err := adventure.Compile(def)
	if err != nil {
		return err
	}
	p.def = def
	p.machine = machine
	p.store = store
	p.trail = newJourney(machine.Current().Name)
	return nil
}

func (s *server) lookup(r *http.Request) *session {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.sessions[cookie.Value]
	if p == nil {
		return nil
	}
	now := time.Now()
	if now.Sub(p.lastSeen) >= sessionTimeout {
		delete(s.sessions, cookie.Value)
		return nil
	}
	p.lastSeen = now
	return p
}

func (s *server) start(w http.ResponseWriter, r *http.Request) (*session, error) {
	p := &session{}
	if err := p.reset(s.adventureFile); err != nil {
		return nil, err
	}

	id := rand.Text()
	s.mu.Lock()
	s.lastSessionNumber++
	p.number = s.lastSessionNumber
	p.lastSeen = time.Now()
	s.sessions[id] = p
	s.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	return p, nil
}

func (s *server) expireSessions(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, p := range s.sessions {
		if now.Sub(p.lastSeen) >= sessionTimeout {
			delete(s.sessions, id)
		}
	}
}

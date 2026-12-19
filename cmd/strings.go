package main

import "fsm-quest/pkg/fsm"

type stringStore struct {
	entries map[string]string
}

func NewStringStore() *stringStore {
	return &stringStore{
		entries: make(map[string]string),
	}
}

func (s *stringStore) GetOk(key string) (string, bool) {
	val, ok := s.entries[key]
	return val, ok
}

func (s *stringStore) Get(key string) string {
	val, _ := s.entries[key]
	return val
}

func (s *stringStore) Set(key, value string) {
	s.entries[key] = value
}

// Game specific helpers to look up titles, texts, and event descriptions for states

func (s *stringStore) GetStateTitle(state fsm.State) string {
	return s.Get(state.Name + ".title")
}

func (s *stringStore) GetStateText(state fsm.State) string {
	return s.Get(state.Name + ".text")
}

func (s *stringStore) GetEventText(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event)
}

func (s *stringStore) GetEventResult(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event + ".result")
}

func (s *stringStore) GetEventDescription(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event + ".description")
}

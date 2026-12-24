package adventure

import "fsm-quest/pkg/fsm"

type StringStore struct {
	entries      map[string]string
	memoryLabels map[string]map[string]string
	memoryKeys   []string
}

func NewStringStore() *StringStore {
	return &StringStore{
		entries:      make(map[string]string),
		memoryLabels: make(map[string]map[string]string),
		memoryKeys:   []string{},
	}
}

func (s *StringStore) Get(key string) string {
	val, _ := s.entries[key]
	return val
}

func (s *StringStore) set(key, value string) {
	s.entries[key] = value
}

// Game specific helpers to look up titles, texts, and event descriptions for states

func (s *StringStore) GetStateTitle(state fsm.State) string {
	return s.Get(state.Name + ".title")
}

func (s *StringStore) GetStateText(state fsm.State) string {
	return s.Get(state.Name + ".text")
}

func (s *StringStore) GetEventText(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event)
}

func (s *StringStore) GetEventResult(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event + ".result")
}

func (s *StringStore) GetEventDescription(state fsm.State, event string) string {
	return s.Get(state.Name + ".events." + event + ".description")
}

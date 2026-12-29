package adventure

import (
	"fsm-quest/pkg/fsm"
)

type StringStore struct {
	entries    map[string]string
	labels     map[string]map[string]string
	memoryKeys []string
}

func NewStringStore() *StringStore {
	return &StringStore{
		entries:    make(map[string]string),
		labels:     make(map[string]map[string]string),
		memoryKeys: []string{},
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

// event key might be either a state-specific event or a shared event.
func (s *StringStore) eventKey(state fsm.State, event string) string {
	key := state.Name + ".events." + event
	if _, ok := s.entries[key]; ok {
		return key
	}

	return SHARED_PREFIX + ".events." + event
}

func (s *StringStore) GetStateTitle(state fsm.State) string {
	return s.Get(state.Name + ".title")
}

func (s *StringStore) GetStateText(state fsm.State) string {
	return s.Get(state.Name + ".text")
}

func (s *StringStore) GetEventText(state fsm.State, event string) string {
	return s.Get(s.eventKey(state, event))
}

func (s *StringStore) GetEventResult(state fsm.State, event string) string {
	return s.Get(s.eventKey(state, event) + ".result")
}

func (s *StringStore) GetEventDescription(state fsm.State, event string) string {
	return s.Get(s.eventKey(state, event) + ".description")
}

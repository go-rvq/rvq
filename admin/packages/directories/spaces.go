package directories

import (
	"fmt"
	"slices"
	"sync"
)

// Space is a set of models filed together: its name (an application's:
// "publications"), its models (their ids, as the items name them).
type Space struct {
	Name   string
	Models []string
}

var (
	spacesMu sync.RWMutex
	spaces   = map[string]Space{}
)

// Register registers the space s (again: replaced).
func Register(s Space) {
	spacesMu.Lock()
	defer spacesMu.Unlock()
	spaces[s.Name] = s
}

// SpaceOf is the space name (false: none registered).
func SpaceOf(name string) (Space, bool) {
	spacesMu.RLock()
	defer spacesMu.RUnlock()
	s, ok := spaces[name]
	return s, ok
}

// allows says the space of k files the model.
func allows(k Key, model string) error {
	s, ok := SpaceOf(k.Space)
	if !ok {
		return fmt.Errorf("%w: %q", ErrSpace, k.Space)
	}
	if !slices.Contains(s.Models, model) {
		return fmt.Errorf("%w: %q of %q", ErrModel, model, k.Space)
	}
	return nil
}

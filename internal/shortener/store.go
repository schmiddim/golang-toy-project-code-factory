// Package shortener implements a small in-memory URL shortener.
package shortener

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"sync"
)

var (
	// ErrInvalidURL is returned for anything but an absolute http(s) URL.
	ErrInvalidURL = errors.New("invalid URL")
	// ErrNotFound is returned for an unknown code.
	ErrNotFound = errors.New("code not found")
)

// Store maps short codes to URLs. It is safe for concurrent use.
type Store struct {
	mu   sync.RWMutex
	next uint64
	urls map[string]string
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{urls: make(map[string]string)}
}

// Add saves target and returns its new short code.
func (s *Store) Add(target string) (string, error) {
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", fmt.Errorf("%w: %q", ErrInvalidURL, target)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	code := strconv.FormatUint(s.next, 36)
	s.urls[code] = target
	return code, nil
}

// Lookup returns the URL saved under code.
func (s *Store) Lookup(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target, ok := s.urls[code]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrNotFound, code)
	}
	return target, nil
}

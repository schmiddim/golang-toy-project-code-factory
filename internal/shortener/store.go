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
	urls map[string]string // code -> URL
	// codes maps a URL to its code, so repeated Adds are idempotent.
	codes map[string]string
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{urls: make(map[string]string), codes: make(map[string]string)}
}

// Add saves target and returns its short code. If target (compared as an
// exact string) was added before, the existing code is returned.
func (s *Store) Add(target string) (string, error) {
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", fmt.Errorf("%w: %q", ErrInvalidURL, target)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if code, ok := s.codes[target]; ok {
		return code, nil
	}
	s.next++
	code := strconv.FormatUint(s.next, 36)
	s.urls[code] = target
	s.codes[target] = code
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

// Gegenprobe

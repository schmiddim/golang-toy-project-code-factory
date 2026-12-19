package shortener

import (
	"errors"
	"sync"
	"testing"
)

func TestStoreAddAndLookup(t *testing.T) {
	s := NewStore()
	code, err := s.Add("https://example.com/a?b=c")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Lookup(code)
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://example.com/a?b=c"; got != want {
		t.Errorf("Lookup(%q) = %q, want %q", code, got, want)
	}
}

func TestStoreRejectsInvalidURLs(t *testing.T) {
	for _, target := range []string{"", "example.com", "/path", "ftp://example.com", "https://", "javascript:alert(1)", "http://%"} {
		t.Run(target, func(t *testing.T) {
			if _, err := NewStore().Add(target); !errors.Is(err, ErrInvalidURL) {
				t.Errorf("Add(%q) error = %v, want ErrInvalidURL", target, err)
			}
		})
	}
}

func TestStoreLookupUnknown(t *testing.T) {
	if _, err := NewStore().Lookup("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestStoreConcurrentAddsGetUniqueCodes(t *testing.T) {
	const n = 100
	s := NewStore()
	codes := make(chan string, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			code, err := s.Add("https://example.com")
			if err != nil {
				t.Error(err)
			}
			codes <- code
		})
	}
	wg.Wait()
	close(codes)

	seen := map[string]bool{}
	for code := range codes {
		if seen[code] {
			t.Errorf("duplicate code %q", code)
		}
		seen[code] = true
	}
}

package shortener

import (
	"errors"
	"fmt"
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
	for i := range n {
		wg.Go(func() {
			code, err := s.Add(fmt.Sprintf("https://example.com/%d", i))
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

func TestStoreAddSameURLReturnsSameCode(t *testing.T) {
	s := NewStore()
	first, err := s.Add("https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Add("https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}
	if again != first {
		t.Errorf("second Add = %q, want %q", again, first)
	}
}

func TestStoreRepeatedAddConsumesNoCode(t *testing.T) {
	s := NewStore()
	a, _ := s.Add("https://example.com/a")
	s.Add("https://example.com/a")
	s.Add("https://example.com/a")
	b, _ := s.Add("https://example.com/b")
	if a != "1" || b != "2" {
		t.Errorf("codes = %q, %q; want \"1\", \"2\"", a, b)
	}
}

func TestStoreAddComparesExactString(t *testing.T) {
	s := NewStore()
	a, _ := s.Add("https://example.com")
	b, _ := s.Add("https://example.com/")
	c, _ := s.Add("https://EXAMPLE.com")
	if a == b || a == c || b == c {
		t.Errorf("codes should differ: %q %q %q", a, b, c)
	}
}

func TestStoreInvalidURLConsumesNoCode(t *testing.T) {
	s := NewStore()
	if _, err := s.Add("nope"); !errors.Is(err, ErrInvalidURL) {
		t.Errorf("error = %v, want ErrInvalidURL", err)
	}
	if code, _ := s.Add("https://example.com"); code != "1" {
		t.Errorf("code = %q, want \"1\"", code)
	}
}

func TestStoreConcurrentAddsSameURLGetSameCode(t *testing.T) {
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

	for code := range codes {
		if code != "1" {
			t.Errorf("code = %q, want \"1\"", code)
		}
	}
	if next, _ := s.Add("https://example.com/other"); next != "2" {
		t.Errorf("next code = %q, want \"2\"", next)
	}
}

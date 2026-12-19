//go:build e2e

// Package e2e tests an already running server over HTTP.
// The server address comes from E2E_BASE_URL.
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const healthTimeout = 30 * time.Second

var (
	baseURL string
	// runID makes the URLs of this run unique, so the tests do not depend on an empty server.
	runID = fmt.Sprintf("%d", time.Now().UnixNano())
	// client does not follow redirects: the redirect itself is under test.
	client = &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
)

func TestMain(m *testing.M) {
	baseURL = strings.TrimRight(os.Getenv("E2E_BASE_URL"), "/")
	if baseURL == "" {
		fmt.Fprintln(os.Stderr, "FAIL: E2E_BASE_URL is not set")
		os.Exit(1)
	}
	if err := waitHealthy(); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func waitHealthy() error {
	deadline := time.Now().Add(healthTimeout)
	var last string
	for {
		resp, err := client.Get(baseURL + "/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusNoContent {
				return nil
			}
			last = "status " + resp.Status
		} else {
			last = err.Error()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s/healthz not healthy after %s: %s", baseURL, healthTimeout, last)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func uniqueURL(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("https://example.com/e2e/%s/%s", runID, strings.ReplaceAll(t.Name(), "/", "_"))
}

func postLink(t *testing.T, url string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"url": url})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Post(baseURL+"/links", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return resp.StatusCode, ""
	}
	var out struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	return resp.StatusCode, out.Code
}

func createLink(t *testing.T, url string) string {
	t.Helper()
	status, code := postLink(t, url)
	if status != http.StatusCreated {
		t.Fatalf("POST /links status = %d, want 201", status)
	}
	if code == "" {
		t.Fatal("POST /links returned empty code")
	}
	return code
}

func TestCreateAndRedirect(t *testing.T) {
	target := uniqueURL(t)
	code := createLink(t, target)

	resp, err := client.Get(baseURL + "/" + code)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("GET /%s status = %d, want 302", code, resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != target {
		t.Fatalf("Location = %q, want %q", got, target)
	}
}

func TestGetLink(t *testing.T) {
	target := uniqueURL(t)
	code := createLink(t, target)

	resp, err := client.Get(baseURL + "/links/" + code)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /links/%s status = %d, want 200", code, resp.StatusCode)
	}
	var out struct {
		Code string `json:"code"`
		URL  string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Code != code || out.URL != target {
		t.Fatalf("got %+v, want code=%q url=%q", out, code, target)
	}
}

func TestSameURLSameCode(t *testing.T) {
	target := uniqueURL(t)
	first := createLink(t, target)
	second := createLink(t, target)
	if first != second {
		t.Fatalf("codes differ for same URL: %q vs %q", first, second)
	}
	other := createLink(t, target+"/other")
	if other == first {
		t.Fatalf("different URLs share code %q", first)
	}
}

func TestInvalidURL(t *testing.T) {
	for _, bad := range []string{"", "not a url", "/relative/path"} {
		if status, _ := postLink(t, bad); status != http.StatusBadRequest {
			t.Errorf("POST /links url=%q status = %d, want 400", bad, status)
		}
	}
}

func TestUnknownCode(t *testing.T) {
	code := "does-not-exist-" + runID
	for _, path := range []string{"/" + code, "/links/" + code} {
		resp, err := client.Get(baseURL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, resp.StatusCode)
		}
	}
}

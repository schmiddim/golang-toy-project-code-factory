//go:build integration

// Package integration tests the built server binary over real HTTP.
package integration

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// startServer builds and starts the server on a free port and returns its URL.
// The test fails if the server does not shut down cleanly on SIGTERM.
func startServer(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "server")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/server").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "-addr", "127.0.0.1:0")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	addr := make(chan string, 1)
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			if _, a, ok := strings.Cut(sc.Text(), "listening on "); ok {
				addr <- a
			}
		}
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		kill := time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() })
		defer kill.Stop()
		<-drained
		if err := cmd.Wait(); err != nil {
			t.Errorf("server did not shut down cleanly: %v", err)
		}
	})

	select {
	case a := <-addr:
		return "http://" + a
	case <-drained:
		t.Fatal("server exited before listening")
	case <-time.After(10 * time.Second):
		t.Fatal("server did not start in time")
	}
	return ""
}

func TestCreateAndFollowLink(t *testing.T) {
	base := startServer(t)
	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	resp, err := client.Post(base+"/links", "application/json", strings.NewReader(`{"url":"https://example.com/x"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("create: status %d: %s", resp.StatusCode, body)
	}
	var created struct{ Code string }
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	redirect, err := client.Get(base + "/" + created.Code)
	if err != nil {
		t.Fatal(err)
	}
	defer redirect.Body.Close()
	if redirect.StatusCode != http.StatusFound {
		t.Errorf("redirect: status %d, want %d", redirect.StatusCode, http.StatusFound)
	}
	if got := redirect.Header.Get("Location"); got != "https://example.com/x" {
		t.Errorf("Location = %q", got)
	}
}

func TestGetLinkInfo(t *testing.T) {
	base := startServer(t)
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Post(base+"/links", "application/json", strings.NewReader(`{"url":"https://example.com/y"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var created struct{ Code string }
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	info, err := client.Get(base + "/links/" + created.Code)
	if err != nil {
		t.Fatal(err)
	}
	defer info.Body.Close()
	if info.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want %d", info.StatusCode, http.StatusOK)
	}
	var got struct{ Code, URL string }
	if err := json.NewDecoder(info.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Code != created.Code || got.URL != "https://example.com/y" {
		t.Errorf("body = %+v", got)
	}

	missing, err := client.Get(base + "/links/unknown")
	if err != nil {
		t.Fatal(err)
	}
	defer missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		t.Errorf("unknown code: status %d, want %d", missing.StatusCode, http.StatusNotFound)
	}
}

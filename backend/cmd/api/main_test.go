package main

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestRunServesAndShutsDown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	var out syncBuffer
	go func() { done <- run(ctx, env(map[string]string{"PORT": "0"}), &out, ready) }()

	var addr string
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("run exited early: %v\n%s", err, out.String())
	case <-time.After(10 * time.Second):
		t.Fatal("server did not start")
	}
	port := addr[strings.LastIndex(addr, ":"):]
	res, err := http.Get("http://127.0.0.1" + port + "/health")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("health: %d", res.StatusCode)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	logs := out.String()
	for _, want := range []string{"khởi động", "đã dừng", "E2"} {
		if !strings.Contains(logs, want) {
			t.Errorf("log missing %q:\n%s", want, logs)
		}
	}
}

func TestRunFailsOnBadCatalog(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "catalog.yaml")
	if err := os.WriteFile(bad, []byte("meta: {nope: 1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out syncBuffer
	err := run(context.Background(), env(map[string]string{"EDUMETRICS_CATALOG": bad}), &out, nil)
	if err == nil || !strings.Contains(out.String(), "không nạp được") {
		t.Fatalf("want catalog error, got %v\n%s", err, out.String())
	}
}

func TestCatalogPathSearchesParents(t *testing.T) {
	p, err := catalogPath("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("found path does not exist: %s", p)
	}
	if got, _ := catalogPath("/x/y.yaml"); got != "/x/y.yaml" {
		t.Fatalf("configured path must win, got %s", got)
	}

	t.Chdir(t.TempDir())
	if _, err := catalogPath(""); err == nil {
		t.Fatal("want error outside the repo")
	}
}

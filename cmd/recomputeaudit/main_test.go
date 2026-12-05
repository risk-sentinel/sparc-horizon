package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A malformed date is a usage error, a server that offers no personas is a
// run that compared nothing, and neither is a pass.
func TestRunRefusesWhatProvesNothing(t *testing.T) {
	if rc := run("http://127.0.0.1:1", "not-a-date", time.Second, nil); rc != 2 {
		t.Errorf("bad -today: rc %d, want 2", rc)
	}
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer empty.Close()
	if rc := run(empty.URL, "2026-10-15", 10*time.Second, nil); rc != 1 {
		t.Errorf("no personas: rc %d, want 1", rc)
	}
	if rc := run("http://127.0.0.1:1", "2026-10-15", 2*time.Second, nil); rc != 1 {
		t.Errorf("unreachable server: rc %d, want 1", rc)
	}
}

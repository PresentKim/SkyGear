package perf

import (
	"strings"
	"testing"
	"time"
)

func TestToggle(t *testing.T) {
	if Shown("a") || !Toggle("a") || !Shown("a") || Toggle("a") || Shown("a") {
		t.Fatal("toggle")
	}
}

func TestClientLine(t *testing.T) {
	if l := ClientLine("nobody"); l != "" {
		t.Fatalf("line without a report: %q", l)
	}
	SetClient("op", 24.4, 12.34)
	l := ClientLine("op")
	if !strings.Contains(l, "§c24") || !strings.Contains(l, "12.3ms") {
		t.Fatalf("line %q", l)
	}
	clientsMu.Lock()
	c := clients["op"]
	c.At = time.Now().Add(-clientStale - time.Second)
	clients["op"] = c
	clientsMu.Unlock()
	if l := ClientLine("op"); l != "" {
		t.Fatalf("stale report shown: %q", l)
	}
	ForgetClient("op")
	if _, ok := ClientOf("op"); ok {
		t.Fatal("report kept after ForgetClient")
	}
}

package domain

import (
	"testing"
	"time"
)

func TestRemainingSeconds(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

	if got := RemainingSeconds(now, now.Add(90*time.Second)); got != 90 {
		t.Fatalf("future expiry: got %d", got)
	}
	if got := RemainingSeconds(now, now); got != 0 {
		t.Fatalf("exact expiry: got %d", got)
	}
	if got := RemainingSeconds(now, now.Add(-time.Second)); got != 0 {
		t.Fatalf("past expiry: got %d", got)
	}
}

func TestExtensionsRemaining(t *testing.T) {
	if got := ExtensionsRemaining(true, 2, 0); got != 2 {
		t.Fatalf("unused allowance: got %d", got)
	}
	if got := ExtensionsRemaining(true, 2, 2); got != 0 {
		t.Fatalf("allowance used up: got %d", got)
	}
	if got := ExtensionsRemaining(true, 2, 5); got != 0 {
		t.Fatalf("over allowance: got %d", got)
	}
	if got := ExtensionsRemaining(false, 2, 0); got != 0 {
		t.Fatalf("extension disabled: got %d", got)
	}
}

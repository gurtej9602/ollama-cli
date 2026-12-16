package state

import (
	"testing"
	"time"
)

func TestDeriveTitle(t *testing.T) {
	msgs := []ChatMessage{
		{Role: "assistant", Content: "hi"},
		{Role: "user", Content: "   Build   a   Go web server\nwith routing   "},
	}
	got := DeriveTitle(msgs)
	if got != "Build a Go web server" {
		t.Fatalf("got %q, want %q", got, "Build a Go web server")
	}

	longMsgs := []ChatMessage{
		{Role: "user", Content: "This is a very long prompt that should definitely be truncated cleanly at fifty six characters"},
	}
	longTitle := DeriveTitle(longMsgs)
	if len([]rune(longTitle)) != 56 {
		t.Fatalf("expected 56 runes, got %d (%q)", len([]rune(longTitle)), longTitle)
	}
}

func TestSaveAndListSessionsSorted(t *testing.T) {
	dir := t.TempDir()
	t1 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 16, 11, 0, 0, 0, time.UTC)

	s1 := Session{
		ID:        "older",
		Model:     "llama3.2",
		CreatedAt: t1,
		UpdatedAt: t1,
		Messages:  []ChatMessage{{Role: "user", Content: "First chat"}},
	}
	s2 := Session{
		ID:        "newer",
		Model:     "qwen2.5-coder:7b",
		CreatedAt: t2,
		UpdatedAt: t2,
		Messages: []ChatMessage{
			{Role: "user", Content: "Second chat"},
			{Role: "assistant", Content: "Hello!"},
		},
	}

	if err := SaveSessionToDir(dir, s1); err != nil {
		t.Fatalf("SaveSessionToDir s1 failed: %v", err)
	}
	if err := SaveSessionToDir(dir, s2); err != nil {
		t.Fatalf("SaveSessionToDir s2 failed: %v", err)
	}

	list, err := ListSessionsFromDir(dir)
	if err != nil {
		t.Fatalf("ListSessionsFromDir failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(list))
	}
	if list[0].ID != "newer" || list[1].ID != "older" {
		t.Fatalf("expected [newer, older], got [%s, %s]", list[0].ID, list[1].ID)
	}
	if list[0].Title != "Second chat" {
		t.Fatalf("unexpected title: %q", list[0].Title)
	}
}

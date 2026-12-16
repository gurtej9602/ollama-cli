package state

import (
	"path/filepath"
	"testing"
)

func TestLoadFromMissingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "missing.json")
	s, err := LoadFrom(p)
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
	if s.LastModel != "" {
		t.Fatalf("expected empty LastModel, got %q", s.LastModel)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nested", "state.json")
	want := AppState{LastModel: "qwen2.5-coder:7b"}
	if err := SaveTo(p, want); err != nil {
		t.Fatalf("SaveTo failed: %v", err)
	}
	got, err := LoadFrom(p)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}
	if got.LastModel != want.LastModel {
		t.Fatalf("got %q, want %q", got.LastModel, want.LastModel)
	}
}

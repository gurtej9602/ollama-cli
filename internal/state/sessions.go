package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ChatMessage mirrors a conversation turn for persistence.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Session represents a persisted chat conversation.
type Session struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Model       string        `json:"model"`
	ProjectRoot string        `json:"project_root,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Messages    []ChatMessage `json:"messages"`
}

// NewSessionID generates a sortable unique session ID.
func NewSessionID() string {
	return fmt.Sprintf("%s_%04d", time.Now().Format("20060102_150405"), time.Now().Nanosecond()/1e5)
}

// DeriveTitle creates a short single-line title from the first user message.
func DeriveTitle(messages []ChatMessage) string {
	for _, msg := range messages {
		if msg.Role == "user" {
			line := strings.TrimSpace(msg.Content)
			if idx := strings.IndexAny(line, "\r\n"); idx != -1 {
				line = strings.TrimSpace(line[:idx])
			}
			line = strings.Join(strings.Fields(line), " ")
			if line == "" {
				continue
			}
			runes := []rune(line)
			if len(runes) > 56 {
				return string(runes[:53]) + "..."
			}
			return line
		}
	}
	return "Untitled conversation"
}

func defaultSessionsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ollamacli_sessions"), nil
}

// SaveSession writes a session to ~/.ollamacli_sessions/<id>.json.
func SaveSession(s Session) error {
	dir, err := defaultSessionsDir()
	if err != nil {
		return err
	}
	return SaveSessionToDir(dir, s)
}

// SaveSessionToDir writes a session JSON file into dir.
func SaveSessionToDir(dir string, s Session) error {
	if strings.TrimSpace(s.ID) == "" || len(s.Messages) == 0 {
		return nil
	}
	if s.Title == "" {
		s.Title = DeriveTitle(s.Messages)
	}
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}
	if s.UpdatedAt.IsZero() {
		s.UpdatedAt = time.Now()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, s.ID+".json"), data, 0o600)
}

// ListSessions returns all saved sessions sorted by UpdatedAt descending.
func ListSessions() ([]Session, error) {
	dir, err := defaultSessionsDir()
	if err != nil {
		return nil, err
	}
	return ListSessionsFromDir(dir)
}

// ListSessionsFromDir reads and sorts all valid session files from dir.
func ListSessionsFromDir(dir string) ([]Session, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var sessions []Session
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var s Session
		if err := json.Unmarshal(data, &s); err != nil || len(s.Messages) == 0 {
			continue
		}
		if s.ID == "" {
			s.ID = strings.TrimSuffix(entry.Name(), ".json")
		}
		if s.Title == "" {
			s.Title = DeriveTitle(s.Messages)
		}
		sessions = append(sessions, s)
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})
	return sessions, nil
}

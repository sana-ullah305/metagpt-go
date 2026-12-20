package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// Session captures the full state of one interactive run: the user's idea,
// chosen provider/model, workspace, and the message/role history produced by
// the agent team. Sessions are persisted as JSON files so they can be listed,
// switched, resumed, and deleted — similar to OpenCode sessions.
type Session struct {
	ID         string            `json:"id"`
	Idea       string            `json:"idea"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	Workspace  string            `json:"workspace"`
	Provider   string            `json:"provider"`
	Model      string            `json:"model"`
	Messages   []message.Message `json:"messages"`
	RoleStatus map[string]string `json:"role_status"`
}

// Store persists sessions as JSON files in a directory.
type Store struct {
	dir string
}

// NewStore creates a session store at dir (creating it if needed).
func NewStore(dir string) *Store {
	_ = os.MkdirAll(dir, 0o755)
	return &Store{dir: dir}
}

// defaultStoreDir returns ~/.local/share/metagpt-go/sessions (or XDG equivalent).
func defaultStoreDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "metagpt-go-sessions")
	}
	// XDG_DATA_HOME override
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "metagpt-go", "sessions")
	}
	return filepath.Join(home, ".local", "share", "metagpt-go", "sessions")
}

// DefaultStore returns the default session store.
func DefaultStore() *Store {
	return NewStore(defaultStoreDir())
}

// newID creates a short random session id.
func newID() string {
	b := make([]byte, 8)
	if _, err := randRead(b); err != nil {
		return time.Now().Format("20060102150405")
	}
	return strings.ToLower(hexEncode(b))
}

func randRead(b []byte) (int, error) { return osReadFull(b) }

func osReadFull(b []byte) (int, error) {
	f, err := os.Open("/dev/urandom")
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := f.Read(b)
	return n, err
}

func hexEncode(b []byte) string {
	const hex = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hex[v>>4]
		out[i*2+1] = hex[v&0xf]
	}
	return string(out)
}

// Create makes a new session and saves it.
func (s *Store) Create(idea, workspace, provider, model string) (*Session, error) {
	sess := &Session{
		ID:         newID(),
		Idea:       idea,
		Workspace:  workspace,
		Provider:   provider,
		Model:      model,
		RoleStatus: map[string]string{},
	}
	sess.CreatedAt = time.Now()
	sess.UpdatedAt = sess.CreatedAt
	if err := s.Save(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// Save writes a session to disk.
func (s *Store) Save(sess *Session) error {
	sess.UpdatedAt = time.Now()
	path := filepath.Join(s.dir, sess.ID+".json")
	b, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// Load reads a session by id.
func (s *Store) Load(id string) (*Session, error) {
	path := filepath.Join(s.dir, id+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sess Session
	if err := json.Unmarshal(b, &sess); err != nil {
		return nil, err
	}
	if sess.RoleStatus == nil {
		sess.RoleStatus = map[string]string{}
	}
	return &sess, nil
}

// List returns all sessions sorted by updated time (newest first).
func (s *Store) List() ([]*Session, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []*Session
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		sess, err := s.Load(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil {
			continue // skip corrupt sessions
		}
		out = append(out, sess)
	}
	// newest first
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].UpdatedAt.After(out[i].UpdatedAt) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

// Delete removes a session by id.
func (s *Store) Delete(id string) error {
	path := filepath.Join(s.dir, id+".json")
	return os.Remove(path)
}

// Path returns the file path for a session id.
func (s *Store) Path(id string) string { return filepath.Join(s.dir, id+".json") }

// Exists reports whether a session id exists.
func (s *Store) Exists(id string) bool {
	_, err := os.Stat(s.Path(id))
	return err == nil
}

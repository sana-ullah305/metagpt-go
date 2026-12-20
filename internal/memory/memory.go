package memory

import (
	"sync"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

const IgnoredMessageID = "IGNORED"

// Memory is the basic in-memory store (MetaGPT Memory equivalent).
type Memory struct {
	mu       sync.RWMutex
	storage  []message.Message
	index    map[string][]message.Message
	ignoreID bool
}

func New() *Memory { return &Memory{index: map[string][]message.Message{}} }
func NewWithIgnoreID(ignore bool) *Memory {
	return &Memory{index: map[string][]message.Message{}, ignoreID: ignore}
}

func (m *Memory) Add(msg message.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ignoreID {
		msg.ID = IgnoredMessageID
	}
	for _, ex := range m.storage {
		if ex.ID == msg.ID && ex.Content == msg.Content && ex.CauseBy == msg.CauseBy && ex.SentFrom == msg.SentFrom {
			return
		}
	}
	m.storage = append(m.storage, msg)
	if msg.CauseBy != "" {
		m.index[msg.CauseBy] = append(m.index[msg.CauseBy], msg)
	}
}

func (m *Memory) AddBatch(msgs []message.Message) {
	for _, msg := range msgs {
		m.Add(msg)
	}
}

func (m *Memory) Get(k int) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if k <= 0 || k >= len(m.storage) {
		return append([]message.Message{}, m.storage...)
	}
	out := make([]message.Message, k)
	copy(out, m.storage[len(m.storage)-k:])
	return out
}

func (m *Memory) All() []message.Message { return m.Get(0) }

func (m *Memory) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.storage)
}

func (m *Memory) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.storage = nil
	m.index = map[string][]message.Message{}
}

func (m *Memory) GetByRole(role string) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []message.Message
	for _, msg := range m.storage {
		if msg.Role == role {
			out = append(out, msg)
		}
	}
	return out
}

func (m *Memory) GetByContent(content string) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []message.Message
	for _, msg := range m.storage {
		if contains(msg.Content, content) {
			out = append(out, msg)
		}
	}
	return out
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	// small helper to avoid importing strings in this core file; simple scan
	n := len(sub)
	for i := 0; i+n <= len(s); i++ {
		if s[i:i+n] == sub {
			return i
		}
	}
	return -1
}

func (m *Memory) DeleteNewest() *message.Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.storage) == 0 {
		return nil
	}
	newest := m.storage[len(m.storage)-1]
	m.storage = m.storage[:len(m.storage)-1]
	m.reindexLocked()
	return &newest
}

func (m *Memory) Delete(msg message.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.storage[:0]
	for _, it := range m.storage {
		if it.ID == msg.ID {
			continue
		}
		out = append(out, it)
	}
	m.storage = out
	m.reindexLocked()
}

func (m *Memory) reindexLocked() {
	m.index = map[string][]message.Message{}
	for _, msg := range m.storage {
		if msg.CauseBy != "" {
			m.index[msg.CauseBy] = append(m.index[msg.CauseBy], msg)
		}
	}
}

func (m *Memory) GetByAction(action string) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]message.Message{}, m.index[action]...)
}

func (m *Memory) GetByActions(actions []string) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seen := map[string]bool{}
	var out []message.Message
	for _, a := range actions {
		for _, msg := range m.index[a] {
			if seen[msg.ID] {
				continue
			}
			seen[msg.ID] = true
			out = append(out, msg)
		}
	}
	return out
}

func (m *Memory) TryRemember(keyword string) []message.Message { return m.GetByContent(keyword) }

func (m *Memory) FindNews(observed []message.Message, k int) []message.Message {
	already := m.Get(k)
	seen := map[string]bool{}
	for _, msg := range already {
		seen[msg.ID+":"+msg.Content] = true
	}
	var news []message.Message
	for _, msg := range observed {
		key := msg.ID + ":" + msg.Content
		if seen[key] {
			continue
		}
		news = append(news, msg)
	}
	return news
}

func (m *Memory) Last(k int) []message.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if k <= 0 || len(m.storage) == 0 {
		return nil
	}
	if k > len(m.storage) {
		k = len(m.storage)
	}
	out := make([]message.Message, k)
	copy(out, m.storage[len(m.storage)-k:])
	return out
}

func (m *Memory) ByCause(cause string) []message.Message { return m.GetByAction(cause) }

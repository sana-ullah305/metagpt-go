package message

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

const (
	RouteAll      = "<all>"
	RouteSelf     = "<self>"
	RouteCauseBy  = "cause_by"
	RouteFrom     = "sent_from"
	RouteTo       = "send_to"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
)

type Message struct {
	ID        string            `json:"id"`
	Content   string            `json:"content"`
	Role      string            `json:"role,omitempty"`      // system/user/assistant
	CauseBy   string            `json:"cause_by,omitempty"`  // action/type that produced it
	SentFrom  string            `json:"sent_from,omitempty"` // role name
	SendTo    []string          `json:"send_to,omitempty"`   // role names; empty means broadcast
	Metadata  map[string]any    `json:"metadata,omitempty"`
	Meta      map[string]string `json:"meta,omitempty"` // compatibility
	CreatedAt time.Time         `json:"created_at"`
	Instruct  any               `json:"instruct_content,omitempty"`
}

func newID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b)
}

func New(content string) Message {
	return Message{
		ID:        newID(),
		Content:   content,
		CreatedAt: time.Now(),
	}
}

func (m Message) WithCause(cause string) Message { m.CauseBy = cause; return m }
func (m Message) WithFrom(from string) Message   { m.SentFrom = from; return m }
func (m Message) WithRole(role string) Message   { m.Role = role; return m }
func (m Message) WithTo(to ...string) Message {
	m.SendTo = append([]string{}, to...)
	return m
}
func (m Message) WithMeta(k, v string) Message {
	if m.Meta == nil {
		m.Meta = map[string]string{}
	}
	m.Meta[k] = v
	return m
}
func (m Message) WithMetadata(k string, v any) Message {
	if m.Metadata == nil {
		m.Metadata = map[string]any{}
	}
	m.Metadata[k] = v
	return m
}

func (m Message) IsSendTo(name string, addresses ...string) bool {
	if len(m.SendTo) == 0 {
		return true
	}
	addr := map[string]bool{name: true, RouteAll: true}
	for _, a := range addresses {
		addr[a] = true
	}
	for _, t := range m.SendTo {
		if addr[t] {
			return true
		}
	}
	return false
}

func (m Message) Dump() map[string]any {
	return map[string]any{
		"id": m.ID, "content": m.Content, "role": m.Role, "cause_by": m.CauseBy,
		"sent_from": m.SentFrom, "send_to": m.SendTo, "meta": m.Meta, "metadata": m.Metadata,
	}
}

// Queue is a simple async-safe message buffer.
type Queue struct {
	mu    sync.Mutex
	items []Message
}

func NewQueue() *Queue { return &Queue{} }

func (q *Queue) Push(msgs ...Message) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, msgs...)
}

func (q *Queue) PopAll() []Message {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	out := append([]Message{}, q.items...)
	q.items = nil
	return out
}

func (q *Queue) Len() int {
	if q == nil {
		return 0
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

type UserMessage = Message
type AIMessage = Message
type SystemMessage = Message

func NewUserMessage(content string) Message   { return New(content).WithRole(RoleUser) }
func NewAIMessage(content string) Message     { return New(content).WithRole(RoleAssistant) }
func NewSystemMessage(content string) Message { return New(content).WithRole(RoleSystem) }

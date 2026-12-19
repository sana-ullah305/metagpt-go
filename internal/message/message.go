package message

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Message struct {
	ID        string            `json:"id"`
	Content   string            `json:"content"`
	Role      string            `json:"role,omitempty"`      // system/user/assistant
	CauseBy   string            `json:"cause_by,omitempty"`  // action/type that produced it
	SentFrom  string            `json:"sent_from,omitempty"` // role name
	SendTo    []string          `json:"send_to,omitempty"`   // role names; empty means broadcast
	Meta      map[string]string `json:"meta,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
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
func (m Message) WithTo(to ...string) Message    { m.SendTo = append([]string{}, to...); return m }
func (m Message) WithMeta(k, v string) Message {
	if m.Meta == nil {
		m.Meta = map[string]string{}
	}
	m.Meta[k] = v
	return m
}

func (m Message) IsSendTo(name string) bool {
	if len(m.SendTo) == 0 {
		return true
	}
	for _, t := range m.SendTo {
		if t == name || t == "<all>" {
			return true
		}
	}
	return false
}

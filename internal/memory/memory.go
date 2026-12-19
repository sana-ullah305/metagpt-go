package memory

import "github.com/sana-ullah305/metagpt-go/internal/message"

type Memory struct {
	items []message.Message
}

func (m *Memory) Add(msgs ...message.Message) {
	m.items = append(m.items, msgs...)
}

func (m *Memory) All() []message.Message {
	out := make([]message.Message, len(m.items))
	copy(out, m.items)
	return out
}

func (m *Memory) Last(n int) []message.Message {
	if n <= 0 || len(m.items) == 0 {
		return nil
	}
	if n > len(m.items) {
		n = len(m.items)
	}
	out := make([]message.Message, n)
	copy(out, m.items[len(m.items)-n:])
	return out
}

func (m *Memory) ByCause(cause string) []message.Message {
	var out []message.Message
	for _, it := range m.items {
		if it.CauseBy == cause {
			out = append(out, it)
		}
	}
	return out
}

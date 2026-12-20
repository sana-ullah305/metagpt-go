package command

import (
	"fmt"
	"strings"
)

// Command is a parsed slash command.
type Command struct {
	Name string   // e.g. "models", "new", "session", "help", "exit"
	Args []string // remaining arguments
	Raw  string   // original input line
}

// Parse parses an input line. Returns (cmd, true) if it starts with '/',
// otherwise (cmd, false) where cmd.Name is empty.
func Parse(input string) (Command, bool) {
	input = strings.TrimSpace(input)
	if !strings.HasPrefix(input, "/") {
		return Command{}, false
	}
	rest := strings.TrimSpace(input[1:])
	parts := strings.Fields(rest)
	if len(parts) == 0 {
		return Command{Name: "help", Raw: input}, true
	}
	cmd := Command{Name: strings.ToLower(parts[0]), Args: parts[1:], Raw: input}
	return cmd, true
}

// Handler handles a slash command. Return message to show to user.
// Return errStop to exit the REPL.
type Handler func(args []string) (string, error)

// ErrStop signals the REPL to exit.
var ErrStop = fmt.Errorf("stop repl")

// Registry holds slash command handlers.
type Registry struct {
	cmds map[string]Handler
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{cmds: map[string]Handler{}}
}

// Register adds a handler for a command name.
func (r *Registry) Register(name string, h Handler) {
	r.cmds[strings.ToLower(name)] = h
}

// Dispatch looks up and runs a command.
func (r *Registry) Dispatch(cmd Command) (string, error) {
	h, ok := r.cmds[cmd.Name]
	if !ok {
		return "", fmt.Errorf("unknown command: /%s. Type /help for available commands", cmd.Name)
	}
	return h(cmd.Args)
}

// HelpText returns a formatted list of registered commands.
func (r *Registry) HelpText() string {
	names := make([]string, 0, len(r.cmds))
	for n := range r.cmds {
		names = append(names, n)
	}
	// sort for stable output
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	var b strings.Builder
	b.WriteString("Available slash commands:\n")
	for _, n := range names {
		b.WriteString(fmt.Sprintf("  /%-12s", n))
	}
	b.WriteString("\n\nExamples:\n  /models          - list/select LLM providers\n  /new             - create a new session\n  /session         - show current session\n  /session list    - list all sessions\n  /session switch <id>\n  /session delete <id>\n  /help            - this help\n  /exit or /quit   - leave the REPL\n")
	return b.String()
}

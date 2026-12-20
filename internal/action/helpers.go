package action

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// Shared helpers for all migrated actions. The Python implementation uses
// pydantic models; Go actions exchange plain strings carried by messages.

// LastContent returns the newest non-empty message content.
func LastContent(msgs []message.Message) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content
		}
	}
	return ""
}

// FindByCause returns the newest content produced by the named action.
func FindByCause(msgs []message.Message, cause string) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].CauseBy == cause {
			return msgs[i].Content
		}
	}
	return ""
}

// FindByCauses returns the newest content for each requested cause, separated
// by headings. Missing causes are reported as empty sections.
func FindByCauses(msgs []message.Message, causes ...string) string {
	var b strings.Builder
	for _, cause := range causes {
		fmt.Fprintf(&b, "## %s\n%s\n\n", cause, FindByCause(msgs, cause))
	}
	return b.String()
}

// WriteFile writes a workspace-relative file, creating parent directories.
func WriteFile(workspace, rel, content string) (string, error) {
	path := filepath.Join(workspace, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// Chat sends one system/user pair to the configured LLM and returns the text.
func Chat(ctx context.Context, ac Context, system, user string) (string, error) {
	_, req := Prompt(ac, system, user)
	resp, err := ac.LLM.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

// Chatf is Chat with a formatted user prompt.
func Chatf(ctx context.Context, ac Context, system, userFormat string, args ...any) (string, error) {
	return Chat(ctx, ac, system, fmt.Sprintf(userFormat, args...))
}

// Result builds a message produced by an action.
func Result(content, cause string) message.Message {
	return message.New(content).WithCause(cause)
}

// SaveWorkspace writes optional artifact and returns the action result message.
func SaveWorkspace(ac Context, rel, content, cause string) (message.Message, error) {
	if ac.Workspace != "" && rel != "" {
		if _, err := WriteFile(ac.Workspace, rel, content); err != nil {
			return message.Message{}, err
		}
	}
	return Result(content, cause), nil
}

var fileMarker = regexp.MustCompile(`(?m)^===\s*FILE:\s*(.+?)\s*===\s*$`)

// ParseFiles parses the "=== FILE: path ===" format used by the code actions.
func ParseFiles(s string) map[string]string {
	out := map[string]string{}
	matches := fileMarker.FindAllStringSubmatchIndex(s, -1)
	for i, m := range matches {
		name := strings.TrimSpace(s[m[2]:m[3]])
		name = strings.TrimPrefix(name, "./")
		clean := filepath.Clean(name)
		if clean == "." || clean == "" || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			continue
		}
		end := len(s)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		out[clean] = strings.Trim(s[m[1]:end], "\n")
	}
	return out
}

// ParseCodeBlocks extracts fenced code blocks, optionally for a language.
func ParseCodeBlocks(s, lang string) []string {
	re := regexp.MustCompile("(?s)```([A-Za-z0-9_+-]*)\\s*\\n(.*?)```")
	var out []string
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if lang != "" && !strings.EqualFold(m[1], lang) {
			continue
		}
		out = append(out, strings.TrimRight(m[2], "\n"))
	}
	return out
}

// StripCodeFence removes one surrounding markdown code fence if present.
func StripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if blocks := ParseCodeBlocks(s, ""); len(blocks) > 0 {
		return blocks[0]
	}
	return s
}

// RunCommand executes a shell command in workspace with a timeout, returning
// combined stdout/stderr. This is the Go counterpart of the Python tool-backed
// command execution actions.
func RunCommand(workspace, command string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = workspace
	if cmd.Dir == "" {
		cmd.Dir = "."
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// JoinInputs concatenates all message contents, optionally filtered by causes.
func JoinInputs(msgs []message.Message, causes ...string) string {
	if len(causes) == 0 {
		var parts []string
		for _, m := range msgs {
			if strings.TrimSpace(m.Content) != "" {
				parts = append(parts, m.Content)
			}
		}
		return strings.Join(parts, "\n\n")
	}
	set := map[string]bool{}
	for _, c := range causes {
		set[c] = true
	}
	var parts []string
	for _, m := range msgs {
		if set[m.CauseBy] && strings.TrimSpace(m.Content) != "" {
			parts = append(parts, m.Content)
		}
	}
	return strings.Join(parts, "\n\n")
}

// ExtractJSON finds the first JSON array/object in a string and unmarshals it
// into T. It tolerates markdown fences and surrounding prose, matching the
// Python OutputParser.extract_struct behavior used throughout MetaGPT.
func ExtractJSON[T any](s string) (T, error) {
	var out T
	text := StripCodeFence(s)
	start := strings.IndexAny(text, "[{")
	if start < 0 {
		return out, fmt.Errorf("no JSON value found in %q", Truncate(s, 120))
	}
	open := text[start]
	close := byte(']')
	if open == '{' {
		close = '}'
	}
	depth, end, inString, escaped := 0, -1, false, false
	for i := start; i < len(text); i++ {
		c := text[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end >= 0 {
			break
		}
	}
	if end < 0 {
		return out, fmt.Errorf("unterminated JSON value in %q", Truncate(s, 120))
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &out); err != nil {
		return out, err
	}
	return out, nil
}

// JSONStringList parses a JSON array of strings, falling back to simple lines.
func JSONStringList(s string, fallback []string) []string {
	list, err := ExtractJSON[[]string](s)
	if err == nil {
		return list
	}
	var out []string
	for _, line := range strings.Split(StripCodeFence(s), "\n") {
		line = strings.TrimSpace(strings.Trim(line, "-*0123456789. "))
		if line != "" {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

// Truncate limits a string to n runes (used to keep prompts bounded).
func Truncate(s string, n int) string {
	r := []rune(s)
	if n > 0 && len(r) > n {
		return string(r[:n]) + "\n...[truncated]"
	}
	return s
}

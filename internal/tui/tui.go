package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/config"
	"github.com/sana-ullah305/metagpt-go/internal/llm"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/mock"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/openai"
	"github.com/sana-ullah305/metagpt-go/internal/role"
	"github.com/sana-ullah305/metagpt-go/internal/team"
)

// ---- styles ----

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	panelBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#626262")).
			Padding(0, 1)

	activePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#626262")).
			Padding(0, 0, 1, 0)

	roleColor = map[string]lipgloss.Color{
		"ProductManager": lipgloss.Color("#7D56F4"),
		"Architect":      lipgloss.Color("#F28E2B"),
		"ProjectManager": lipgloss.Color("#59A14F"),
		"Engineer":       lipgloss.Color("#E15759"),
	}

	statusColor = map[string]lipgloss.Color{
		"idle":    lipgloss.Color("#8A8A8A"),
		"working": lipgloss.Color("#7D56F4"),
		"done":    lipgloss.Color("#59A14F"),
		"error":   lipgloss.Color("#E15759"),
	}
)

// ---- messages for the tea program ----

type runStarted struct{}
type runFinished struct{ err error }
type roleAction struct {
	role   string
	cause  string
	status string
}
type logMsg struct{ text string }

type messageEntry struct {
	time  time.Time
	role  string
	cause string
	text  string
}

// ---- model ----

type Model struct {
	width  int
	height int

	// input
	input textinput.Model

	// state
	showInput  bool
	running    bool
	idea       string
	messages   []messageEntry
	logs       []string
	roleStatus map[string]string // role name -> status

	// last run result
	lastErr error

	quit bool
}

func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Enter your project idea... (e.g. 'Create a 2048 game')"
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 60

	return Model{
		input:      ti,
		messages:   []messageEntry{},
		logs:       []string{},
		roleStatus: map[string]string{},
		showInput:  true,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.input.Focus(),
		m.log("Welcome to MetaGPT-Go TUI"),
		m.log("Type an idea below and press Enter to run the agent team."),
	)
}

func (m Model) log(text string) tea.Cmd {
	return func() tea.Msg {
		return logMsg{text: fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), text)}
	}
}

// ---- update ----

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			if m.running {
				return m, nil
			}
			m.quit = true
			return m, tea.Quit
		case "enter":
			if m.running {
				return m, nil
			}
			idea := strings.TrimSpace(m.input.Value())
			if idea == "" {
				return m, m.log("Please enter an idea first.")
			}
			m.idea = idea
			m.running = true
			m.input.Blur()
			m.input.SetValue("")
			m.logs = []string{}
			m.messages = []messageEntry{}
			m.roleStatus = map[string]string{}
			return m, m.runTeam(idea)
		case "tab":
			m.showInput = !m.showInput
			if m.showInput {
				m.input.Focus()
			} else {
				m.input.Blur()
			}
			return m, nil
		}

	case runStarted:
		m.running = true
		m.log("Run started: " + m.idea)
		return m, nil

	case runFinished:
		m.running = false
		m.lastErr = msg.err
		if msg.err != nil {
			m.log("Run failed: " + msg.err.Error())
		} else {
			m.log("Run completed successfully.")
		}
		return m, nil

	case roleAction:
		m.roleStatus[msg.role] = msg.status
		m.messages = append(m.messages, messageEntry{
			time:  time.Now(),
			role:  msg.role,
			cause: msg.cause,
			text:  fmt.Sprintf("%s -> %s", msg.role, msg.cause),
		})
		m.log(fmt.Sprintf("[%s] %s", msg.role, msg.cause))
		return m, nil

	case logMsg:
		m.logs = append(m.logs, msg.text)
		if len(m.logs) > 200 {
			m.logs = m.logs[len(m.logs)-200:]
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// ---- run team ----

func (m Model) runTeam(idea string) tea.Cmd {
	return func() tea.Msg {
		cfg, err := config.Load("")
		if err != nil {
			return runFinished{err: err}
		}
		p, err := llm.New(cfg.LLM.Provider, map[string]any{
			"base_url": cfg.LLM.BaseURL,
			"api_key":  cfg.LLM.APIKey,
		})
		if err != nil {
			return runFinished{err: err}
		}

		absOut, err := m.workspaceDir()
		if err != nil {
			return runFinished{err: err}
		}
		if err := os.MkdirAll(absOut, 0o755); err != nil {
			return runFinished{err: err}
		}

		ac := action.Context{
			LLM:       p,
			Model:     cfg.LLM.Model,
			Temp:      cfg.LLM.Temperature,
			MaxTokens: cfg.LLM.MaxTokens,
			Project:   filepath.Base(absOut),
			Workspace: absOut,
		}

		t := team.New()
		t.NRound = 5
		t.Hire(
			role.NewProductManager(),
			role.NewArchitect(),
			role.NewProjectManager(),
			role.NewEngineer(),
		)
		t.RunProject(idea)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		for i := 0; i < t.NRound; i++ {
			n, err := t.Env.RunRound(ctx, ac)
			if err != nil {
				return runFinished{err: err}
			}
			if n == 0 {
				break
			}
		}
		return runFinished{err: nil}
	}
}

func (m Model) workspaceDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, ".metagpt-go", "tui-workspace"), nil
}

// ---- view ----

func (m Model) View() string {
	if m.quit {
		return ""
	}

	// header
	header := titleStyle.Render("MetaGPT-Go — Interactive Agent Dashboard") + "\n"
	header += lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render(
		"Tab: focus input | Enter: run | q/esc/Ctrl+C: quit") + "\n\n"

	body := lipgloss.JoinHorizontal(lipgloss.Top, m.leftPanel(), m.rightPanel())

	var inputView string
	if m.showInput {
		prompt := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render("idea > ")
		inputView = "\n" + prompt + m.input.View() + "\n"
		if m.running {
			inputView += lipgloss.NewStyle().Foreground(lipgloss.Color("#59A14F")).Render("● running...")
		}
	} else {
		inputView = "\n(press Tab to focus input)\n"
	}

	footer := "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A")).Render(
		fmt.Sprintf("messages: %d  |  logs: %d", len(m.messages), len(m.logs)))

	return lipgloss.JoinVertical(lipgloss.Top, header, body, inputView, footer)
}

func (m Model) leftPanel() string {
	lines := []string{headerStyle.Render("Message Log")}
	if len(m.messages) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A")).Render("  (no messages yet)"))
	} else {
		start := len(m.messages) - 12
		if start < 0 {
			start = 0
		}
		for _, me := range m.messages[start:] {
			rc := lipgloss.Color("#8A8A8A")
			if c, ok := roleColor[me.role]; ok {
				rc = c
			}
			lines = append(lines,
				fmt.Sprintf("  %s [%s] %s → %s",
					lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A")).Render(me.time.Format("15:04:05")),
					lipgloss.NewStyle().Foreground(rc).Render(me.role),
					me.cause,
					truncate(me.text, 40)))
		}
	}

	width := 52
	if m.width > 0 {
		width = m.width/2 - 4
		if width < 30 {
			width = 30
		}
	}
	panel := lipgloss.NewStyle().Width(width).Height(m.height - 6)
	return panelBorder.Render(panel.Render(lipgloss.JoinVertical(lipgloss.Top, lines...)))
}

func (m Model) rightPanel() string {
	lines := []string{headerStyle.Render("Role Status")}
	roles := []struct {
		name  string
		label string
	}{
		{"ProductManager", "Product Manager"},
		{"Architect", "Architect"},
		{"ProjectManager", "Project Manager"},
		{"Engineer", "Engineer"},
	}
	for _, r := range roles {
		status := m.roleStatus[r.name]
		color := statusColor["idle"]
		if c, ok := statusColor[status]; ok {
			color = c
		}
		dot := "●"
		if status == "" {
			dot = "○"
			status = "idle"
		}
		lines = append(lines,
			fmt.Sprintf("  %s %s — %s",
				lipgloss.NewStyle().Foreground(color).Render(dot),
				lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A")).Render(r.label),
				lipgloss.NewStyle().Foreground(color).Render(status)))
	}
	lines = append(lines, "")
	lines = append(lines, headerStyle.Render("Last Idea"))
	lines = append(lines, "  "+truncate(m.idea, 60))
	lines = append(lines, "")
	lines = append(lines, headerStyle.Render("Logs"))
	if len(m.logs) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A")).Render("  (no logs yet)"))
	} else {
		start := len(m.logs) - 10
		if start < 0 {
			start = 0
		}
		for _, l := range m.logs[start:] {
			lines = append(lines, "  "+truncate(l, 50))
		}
	}

	width := 44
	if m.width > 0 {
		width = m.width/2 - 2
		if width < 30 {
			width = 30
		}
	}
	return activePanel.Render(lipgloss.NewStyle().Width(width).Height(m.height - 6).Render(lipgloss.JoinVertical(lipgloss.Top, lines...)))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

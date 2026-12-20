package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/command"
	"github.com/sana-ullah305/metagpt-go/internal/config"
	"github.com/sana-ullah305/metagpt-go/internal/llm"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/mock"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/openai"
	"github.com/sana-ullah305/metagpt-go/internal/role"
	"github.com/sana-ullah305/metagpt-go/internal/session"
	"github.com/sana-ullah305/metagpt-go/internal/team"
	"github.com/sana-ullah305/metagpt-go/internal/tui"
)

const appName = "metagpt-go"

func main() {
	args := os.Args[1:]

	// Known subcommands that handle their own flags
	subcommands := map[string]bool{
		"run": true, "tui": true, "version": true, "help": true,
		"-h": true, "--help": true, "interactive": true, "repl": true, "shell": true,
	}

	firstArg := ""
	if len(args) > 0 {
		firstArg = args[0]
	}

	// If no subcommand (or first arg is a flag), run interactive mode with global flags
	if len(args) == 0 || !subcommands[firstArg] || strings.HasPrefix(firstArg, "-") {
		// Parse global flags from all args
		globalCfgPath := ""
		globalProvider := ""
		globalModel := ""
		globalBaseURL := ""

		nonFlagArgs := []string{}
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch a {
			case "--config":
				if i+1 < len(args) {
					globalCfgPath = args[i+1]
					i++
				}
			case "--provider":
				if i+1 < len(args) {
					globalProvider = args[i+1]
					i++
				}
			case "--model":
				if i+1 < len(args) {
					globalModel = args[i+1]
					i++
				}
			case "--base-url":
				if i+1 < len(args) {
					globalBaseURL = args[i+1]
					i++
				}
			default:
				if strings.HasPrefix(a, "-") && strings.Contains(a, "=") {
					parts := strings.SplitN(a, "=", 2)
					switch parts[0] {
					case "--config":
						globalCfgPath = parts[1]
					case "--provider":
						globalProvider = parts[1]
					case "--model":
						globalModel = parts[1]
					case "--base-url":
						globalBaseURL = parts[1]
					default:
						nonFlagArgs = append(nonFlagArgs, a)
					}
				} else {
					nonFlagArgs = append(nonFlagArgs, a)
				}
			}
		}

		// If there's a known subcommand among non-flag args, dispatch to it
		if len(nonFlagArgs) > 0 && subcommands[nonFlagArgs[0]] {
			switch nonFlagArgs[0] {
			case "run":
				// Re-parse original args for runCmd (it has its own --config flag)
				runCmd(args[1:])
			case "tui":
				if err := tea.NewProgram(tui.NewModel()).Start(); err != nil {
					fmt.Fprintln(os.Stderr, "tui error:", err)
					os.Exit(1)
				}
			case "version":
				fmt.Println(appName + " v0.2.0")
			case "help", "-h", "--help":
				usage()
			case "interactive", "repl", "shell":
				if err := interactiveCmd(globalCfgPath, globalProvider, globalModel, globalBaseURL); err != nil {
					fmt.Fprintln(os.Stderr, "error:", err)
					os.Exit(1)
				}
			}
			return
		}

		// Interactive mode
		if err := interactiveCmd(globalCfgPath, globalProvider, globalModel, globalBaseURL); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	// Known subcommand
	switch firstArg {
	case "run":
		runCmd(args[1:])
	case "tui":
		if err := tea.NewProgram(tui.NewModel()).Start(); err != nil {
			fmt.Fprintln(os.Stderr, "tui error:", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println(appName + " v0.2.0")
	case "help", "-h", "--help":
		usage()
	default:
		// allow: metagpt "idea"
		runCmd(args)
	}
}

func usage() {
	fmt.Printf(`%s - a Go multi-agent framework (MetaGPT-inspired)

Usage:
  %s run "<idea>" [--out DIR] [--config FILE] [--provider NAME] [--model NAME] [--n-round N]
  %s tui
  %s              (interactive REPL with slash commands)
  %s version
  %s help

Examples:
  %s run "Create a 2048 game" --out ./workspace/2048
  %s run "Build a CLI todo app" --provider mock --out ./workspace/todo
  %s tui
  %s
Slash commands (in interactive mode):
  /models          - list/select LLM providers
  /new             - create a new session
  /session         - show current session
  /session list    - list all sessions
  /session switch <id>
  /session delete <id>
  /help            - this help
  /exit or /quit   - leave the REPL
`, appName, appName, appName, appName, appName, appName,
		appName, appName, appName, appName)
}

// ---- interactive REPL with slash commands ----

func interactiveCmd(cfgPath, outerProvider, outerModel, outerBaseURL string) error {
	store := session.DefaultStore()
	reg := command.NewRegistry()

	ctx := context.Background()

	// current session state
	var cur *session.Session
	switchSession := func(s *session.Session) {
		cur = s
	}

	providerFor := func(s *session.Session) string {
		if s.Provider == "" {
			return "openai"
		}
		return s.Provider
	}
	modelFor := func(s *session.Session) string {
		if s.Model == "" {
			return "gpt-4o-mini"
		}
		return s.Model
	}

	runIdea := func(idea string) error {
		if cur == nil {
			return fmt.Errorf("no active session. Use /new to create one")
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}
		provider := providerFor(cur)
		model := modelFor(cur)
		if outerProvider != "" {
			provider = outerProvider
		}
		if outerModel != "" {
			model = outerModel
		}
		if outerBaseURL != "" {
			cfg.LLM.BaseURL = outerBaseURL
		}
		cfg.LLM.Provider = provider
		cfg.LLM.Model = model

		p, err := llm.New(cfg.LLM.Provider, map[string]any{
			"base_url": cfg.LLM.BaseURL,
			"api_key":  cfg.LLM.APIKey,
		})
		if err != nil {
			return err
		}

		absOut := cur.Workspace
		if absOut == "" {
			wd, _ := os.Getwd()
			absOut = filepath.Join(wd, ".metagpt-go", "sessions", cur.ID, "workspace")
			if err := os.MkdirAll(absOut, 0o755); err != nil {
				return err
			}
			cur.Workspace = absOut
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

		runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()

		for i := 0; i < t.NRound; i++ {
			n, err := t.Env.RunRound(runCtx, ac)
			if err != nil {
				return err
			}
			if n == 0 {
				break
			}
		}

		// persist results into session
		cur.Idea = idea
		cur.Provider = provider
		cur.Model = model
		cur.Messages = t.Env.History()
		cur.RoleStatus = map[string]string{
			"ProductManager": "done",
			"Architect":      "done",
			"ProjectManager": "done",
			"Engineer":       "done",
		}
		if err := store.Save(cur); err != nil {
			return err
		}
		fmt.Println("\nDone. Artifacts saved to:", absOut)
		return nil
	}

	// register slash commands
	reg.Register("models", func(args []string) (string, error) {
		providers := llm.Providers()
		if len(providers) == 0 {
			return "No LLM providers registered.", nil
		}
		var b strings.Builder
		b.WriteString("Available LLM providers:\n")
		for i, p := range providers {
			mark := "  "
			if cur != nil && providerFor(cur) == p {
				mark = "-> "
			}
			b.WriteString(fmt.Sprintf("%s%d) %s\n", mark, i+1, p))
		}
		b.WriteString("\nUsage: /models <number>  (select a provider for the current session)\n")
		return b.String(), nil
	})

	reg.Register("model", func(args []string) (string, error) {
		if cur == nil {
			return "No active session. Use /new first.", nil
		}
		if len(args) == 0 {
			return fmt.Sprintf("Current provider: %s, model: %s\nUsage: /model <provider> <model>\n  Example: /model openai gpt-4o-mini\n", providerFor(cur), modelFor(cur)), nil
		}
		prov := args[0]
		model := ""
		if len(args) > 1 {
			model = args[1]
		}
		// validate provider exists
		ok := false
		for _, p := range llm.Providers() {
			if p == prov {
				ok = true
				break
			}
		}
		if !ok {
			return "", fmt.Errorf("unknown provider %q. Available: %v", prov, llm.Providers())
		}
		cur.Provider = prov
		if model != "" {
			cur.Model = model
		}
		if err := store.Save(cur); err != nil {
			return "", err
		}
		return fmt.Sprintf("Session %s set to provider=%s model=%s", cur.ID, prov, modelFor(cur)), nil
	})

	reg.Register("new", func(args []string) (string, error) {
		idea := strings.Join(args, " ")
		if idea == "" {
			idea = "untitled"
		}
		// inherit provider/model from config (respects env vars like METAGPT_PROVIDER)
		cfg0, err0 := config.Load("")
		prov := "openai"
		model := "gpt-4o-mini"
		if err0 == nil {
			if cfg0.LLM.Provider != "" {
				prov = cfg0.LLM.Provider
			}
			if cfg0.LLM.Model != "" {
				model = cfg0.LLM.Model
			}
		}
		wd, _ := os.Getwd()
		ws := filepath.Join(wd, ".metagpt-go", "sessions", "new-session")
		sess, err := store.Create(idea, ws, prov, model)
		if err != nil {
			return "", err
		}
		switchSession(sess)
		return fmt.Sprintf("Created session %s (idea: %s, provider=%s, model=%s)", sess.ID, idea, prov, model), nil
	})

	reg.Register("session", func(args []string) (string, error) {
		if len(args) == 0 {
			// show current session
			if cur == nil {
				return "No active session. Use /new to create one.", nil
			}
			return fmt.Sprintf("Current session: %s\n  Idea:    %s\n  Provider:%s\n  Model:   %s\n  Workspace:%s\n  Messages:%d\n  Updated: %s",
				cur.ID, cur.Idea, cur.Provider, cur.Model, cur.Workspace, len(cur.Messages), cur.UpdatedAt.Format("2006-01-02 15:04:05")), nil
		}
		sub := strings.ToLower(args[0])
		switch sub {
		case "list":
			sessList, err := store.List()
			if err != nil {
				return "", err
			}
			if len(sessList) == 0 {
				return "No sessions found.", nil
			}
			var b strings.Builder
			b.WriteString("Sessions:\n")
			for _, s := range sessList {
				mark := "  "
				if cur != nil && s.ID == cur.ID {
					mark = "-> "
				}
				b.WriteString(fmt.Sprintf("%s%s  %s  provider=%s model=%s idea=%s\n",
					mark, s.ID, s.UpdatedAt.Format("2006-01-02 15:04"), s.Provider, s.Model, truncate(s.Idea, 40)))
			}
			return b.String(), nil
		case "switch":
			if len(args) < 2 {
				return "Usage: /session switch <id>", nil
			}
			id := args[1]
			if !store.Exists(id) {
				return "", fmt.Errorf("session %s not found", id)
			}
			sess, err := store.Load(id)
			if err != nil {
				return "", err
			}
			switchSession(sess)
			return fmt.Sprintf("Switched to session %s (idea: %s)", sess.ID, sess.Idea), nil
		case "delete":
			if len(args) < 2 {
				return "Usage: /session delete <id>", nil
			}
			id := args[1]
			if cur != nil && cur.ID == id {
				return "Cannot delete the active session. Switch sessions first.", nil
			}
			if err := store.Delete(id); err != nil {
				return "", err
			}
			return fmt.Sprintf("Deleted session %s", id), nil
		default:
			return "", fmt.Errorf("unknown subcommand: /session %s", sub)
		}
	})

	reg.Register("sessions", func(args []string) (string, error) {
		out, err := reg.Dispatch(command.Command{Name: "session", Args: append([]string{"list"}, args...)})
		if err != nil {
			return "", err
		}
		return out, nil
	})

	reg.Register("help", func(args []string) (string, error) {
		return reg.HelpText(), nil
	})

	reg.Register("exit", func(args []string) (string, error) {
		return "", command.ErrStop
	})
	reg.Register("quit", func(args []string) (string, error) {
		return "", command.ErrStop
	})

	// If a default session exists, load the most recent one.
	sessList, _ := store.List()
	if len(sessList) > 0 {
		switchSession(sessList[0])
		fmt.Printf("Resumed session %s (idea: %s)\n", cur.ID, truncate(cur.Idea, 50))
	} else {
		fmt.Println("No existing sessions. Use /new to create one, or type an idea to run.")
	}

	fmt.Printf("%s interactive REPL. Type /help for commands.\n", appName)

	reader := bufio.NewReader(os.Stdin)
	for {
		if cur != nil {
			fmt.Printf("\n[%s] %s> ", providerFor(cur), modelFor(cur))
		} else {
			fmt.Printf("\n%s> ", appName)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				fmt.Println()
				return nil
			}
			return err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		cmd, isCmd := command.Parse(line)
		if isCmd {
			out, err := reg.Dispatch(cmd)
			if err != nil {
				if err == command.ErrStop {
					fmt.Println("Goodbye.")
					return nil
				}
				fmt.Println("Error:", err)
				continue
			}
			if out != "" {
				fmt.Println(out)
			}
			continue
		}

		// not a command: treat as an idea and run
		if err := runIdea(line); err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

// ---- existing run command (unchanged logic) ----

func runCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	out := fs.String("out", "./workspace/project", "output workspace directory")
	cfgPath := fs.String("config", "", "config JSON file path")
	provider := fs.String("provider", "", "LLM provider (openai|mock)")
	model := fs.String("model", "", "model name")
	baseURL := fs.String("base-url", "", "LLM base URL (openai-compatible)")
	nRound := fs.Int("n-round", 4, "max rounds")

	var ideaParts []string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				name := strings.TrimLeft(a, "-")
				switch name {
				case "out", "config", "provider", "model", "base-url", "n-round":
					flagArgs = append(flagArgs, args[i+1])
					i++
				}
			}
		} else {
			ideaParts = append(ideaParts, a)
		}
	}
	_ = fs.Parse(flagArgs)
	if len(ideaParts) == 0 {
		ideaParts = fs.Args()
	}
	if len(ideaParts) == 0 {
		fmt.Fprintln(os.Stderr, "error: idea is required")
		usage()
		os.Exit(2)
	}
	idea := strings.Join(ideaParts, " ")

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}
	if *provider != "" {
		cfg.LLM.Provider = *provider
	}
	if *model != "" {
		cfg.LLM.Model = *model
	}
	if *baseURL != "" {
		cfg.LLM.BaseURL = *baseURL
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}

	p, err := llm.New(cfg.LLM.Provider, map[string]any{
		"base_url": cfg.LLM.BaseURL,
		"api_key":  cfg.LLM.APIKey,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "llm error:", err)
		os.Exit(1)
	}

	absOut, _ := filepath.Abs(*out)
	if err := os.MkdirAll(absOut, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir error:", err)
		os.Exit(1)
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
	t.NRound = *nRound
	t.Hire(
		role.NewProductManager(),
		role.NewArchitect(),
		role.NewProjectManager(),
		role.NewEngineer(),
	)
	t.RunProject(idea)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	fmt.Println("MetaGPT-Go starting...")
	fmt.Println("Provider:", p.Name())
	fmt.Println("Model:", cfg.LLM.Model)
	fmt.Println("Workspace:", absOut)
	fmt.Println("Idea:", idea)
	fmt.Println()

	if err := t.Run(ctx, ac); err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("Done. Artifacts saved to:", absOut)
}

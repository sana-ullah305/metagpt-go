package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/config"
	"github.com/sana-ullah305/metagpt-go/internal/llm"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/mock"
	_ "github.com/sana-ullah305/metagpt-go/internal/provider/openai"
	"github.com/sana-ullah305/metagpt-go/internal/role"
	"github.com/sana-ullah305/metagpt-go/internal/team"
	"github.com/sana-ullah305/metagpt-go/internal/tui"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		runCmd(os.Args[2:])
	case "tui":
		m := tui.NewModel()
		if err := tea.NewProgram(m).Start(); err != nil {
			fmt.Fprintln(os.Stderr, "tui error:", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println("metagpt-go v0.1.0")
	case "help", "-h", "--help":
		usage()
	default:
		// allow: metagpt "idea"
		runCmd(os.Args[1:])
	}
}

func usage() {
	fmt.Println(`MetaGPT-Go - a Go multi-agent framework (MetaGPT-inspired)

Usage:
  metagpt run "<idea>" [--out DIR] [--config FILE] [--provider NAME] [--model NAME] [--n-round N]
  metagpt tui
  metagpt version

Examples:
  metagpt run "Create a 2048 game" --out ./workspace/2048
  metagpt run "Build a CLI todo app" --provider mock --out ./workspace/todo
  metagpt tui`)
}

func runCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	out := fs.String("out", "./workspace/project", "output workspace directory")
	cfgPath := fs.String("config", "", "config JSON file path")
	provider := fs.String("provider", "", "LLM provider (openai|mock)")
	model := fs.String("model", "", "model name")
	baseURL := fs.String("base-url", "", "LLM base URL (openai-compatible)")
	nRound := fs.Int("n-round", 4, "max rounds")

	// allow flags before or after the idea
	var ideaParts []string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			// include value for non-bool flags if next is not a flag
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				// best-effort: treat next as value for known flags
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
		// maybe flags consumed everything? check remaining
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

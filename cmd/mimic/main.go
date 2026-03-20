package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aetherseal/mimic/internal/config"
	"github.com/aetherseal/mimic/internal/db"
	"github.com/aetherseal/mimic/internal/llm"
	"github.com/aetherseal/mimic/internal/mcp"
	"github.com/aetherseal/mimic/internal/setup"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if len(os.Args) > 1 && os.Args[1] == "setup" {
		runSetup()
		return
	}

	runMCP()
}

func runSetup() {
	args := os.Args[2:]
	if len(args) == 0 {
		printSetupUsage()
		return
	}

	setupCmd := args[0]
	scope := setup.ScopeAsk
	binaryPath := ""

	flags := flag.NewFlagSet("mimic setup", flag.ExitOnError)
	globalFlag := flags.Bool("global", false, "Install globally (user home)")
	localFlag := flags.Bool("local", false, "Install locally (project directory)")
	pathFlag := flags.String("path", "", "Path to mimic binary")
	flags.BoolVar(globalFlag, "g", false, "Shortcut for --global")
	flags.BoolVar(localFlag, "l", false, "Shortcut for --local")
	flags.Parse(args[1:])

	if *globalFlag {
		scope = setup.ScopeGlobal
	} else if *localFlag {
		scope = setup.ScopeLocal
	}

	if *pathFlag != "" {
		binaryPath = *pathFlag
	}

	cfg := setup.SetupConfig{
		Scope:      scope,
		BinaryPath: binaryPath,
	}

	switch setupCmd {
	case "opencode":
		if err := setup.SetupOpenCode(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "claude-code":
		if err := setup.SetupClaudeCode(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "vscode":
		fmt.Println(setup.GetVSCodeInstructions(binaryPath))
	default:
		fmt.Fprintf(os.Stderr, "Unknown setup command: %s\n", setupCmd)
		printSetupUsage()
		os.Exit(1)
	}
}

func printSetupUsage() {
	fmt.Print(`Mimic Setup

Usage: mimic setup <agent> [options]

Agents:
  opencode      Setup OpenCode MCP integration
  claude-code   Setup Claude Code MCP integration
  vscode        Print VS Code MCP setup instructions

Options:
  -g, --global    Install globally (default: ask)
  -l, --local     Install locally to project directory
  --path <path>   Path to mimic binary (auto-detected if not specified)

Examples:
  mimic setup opencode --global        Install for all OpenCode projects
  mimic setup opencode --local         Install for current project only
  mimic setup opencode --path /usr/bin/mimic
  mimic setup vscode                   Print VS Code instructions
`)
}

func runMCP() {
	listDeletedFlag := flag.Bool("list-deleted", false, "List soft-deleted memories")
	restoreIDFlag := flag.Int64("restore", 0, "Restore a soft-deleted memory by ID")
	purgeFlag := flag.Bool("purge", false, "Permanently delete soft-deleted memories")
	flag.Parse()

	cfg := config.LoadConfig()

	database, err := db.NewDB(cfg.DBPath, cfg.DedupeWindowMins)
	if err != nil {
		slog.Error("Failed to initialize database", "path", cfg.DBPath, "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if *listDeletedFlag {
		listDeleted(database)
		return
	}
	if *restoreIDFlag > 0 {
		restore(database, *restoreIDFlag)
		return
	}
	if *purgeFlag {
		purge(database)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var extractor *llm.Extractor
	if cfg.APIKey != "" {
		e, err := llm.NewExtractor(ctx, cfg)
		if err != nil {
			slog.Error("Failed to initialize LLM Extractor", "error", err)
			os.Exit(1)
		}
		extractor = e
		defer extractor.Close()
	} else {
		slog.Warn("No LLM API Key provided. Continuing without metadata extraction (save_context will fail until configured).")
	}

	mcpServer := mcp.NewServer(database, extractor, cfg)
	if err := mcpServer.Start(); err != nil {
		slog.Error("MCP Server encountered an error", "error", err)
		os.Exit(1)
	}
}

func listDeleted(database *db.DB) {
	fmt.Fprintf(os.Stderr, "Fetching deleted memories...\n\n")
	memories, err := database.ListDeletedMemories()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if len(memories) == 0 {
		fmt.Printf("No deleted memories found.\n")
		return
	}
	for _, m := range memories {
		fmt.Printf("[%d] Category: %s | Tags: %s | Deleted On: %s\n", m.ID, m.Category, m.Tags, m.Timestamp)
		fmt.Printf("Summary: %s\n---\n", m.Summary)
	}
}

func restore(database *db.DB, id int64) {
	fmt.Fprintf(os.Stderr, "Restoring memory ID %d...\n", id)
	if err := database.RestoreMemory(id); err != nil {
		fmt.Fprintf(os.Stderr, "Error restoring memory: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully restored memory ID %d. It is now active and searchable.\n", id)
}

func purge(database *db.DB) {
	fmt.Fprintf(os.Stderr, "Purging soft-deleted memories permanently...\n")
	count, err := database.Purge()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error purging memory: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully purged %d deleted memories. Disk space reclaimed.\n", count)
}

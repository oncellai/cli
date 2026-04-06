package main

import (
	"fmt"
	"os"

	"github.com/oncellai/cli/internal/auth"
	"github.com/oncellai/cli/internal/cells"
	"github.com/oncellai/cli/internal/config"
	"github.com/oncellai/cli/internal/deploy"
	"github.com/oncellai/cli/internal/logs"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg := config.Load()

	switch os.Args[1] {
	case "login":
		auth.Login(cfg)
	case "logout":
		auth.Logout(cfg)
	case "whoami":
		auth.WhoAmI(cfg)
	case "publish", "deploy":
		deploy.Run(cfg, os.Args[2:])
	case "cells":
		if len(os.Args) < 3 {
			cells.List(cfg)
		} else {
			switch os.Args[2] {
			case "list", "ls":
				cells.List(cfg)
			case "inspect":
				if len(os.Args) < 4 {
					fatal("usage: oncell cells inspect <cell_id>")
				}
				cells.Inspect(cfg, os.Args[3])
			case "pause":
				if len(os.Args) < 4 {
					fatal("usage: oncell cells pause <cell_id>")
				}
				cells.Pause(cfg, os.Args[3])
			case "resume":
				if len(os.Args) < 4 {
					fatal("usage: oncell cells resume <cell_id>")
				}
				cells.Resume(cfg, os.Args[3])
			case "delete":
				if len(os.Args) < 4 {
					fatal("usage: oncell cells delete <cell_id>")
				}
				cells.Delete(cfg, os.Args[3])
			default:
				fatal("unknown cells command: " + os.Args[2])
			}
		}
	case "logs":
		logs.Run(cfg, os.Args[2:])
	case "secrets":
		if len(os.Args) < 3 {
			fatal("usage: oncell secrets <set|list>")
		}
		switch os.Args[2] {
		case "set":
			if len(os.Args) < 4 {
				fatal("usage: oncell secrets set KEY=VALUE")
			}
			auth.SetSecret(cfg, os.Args[3])
		case "list":
			auth.ListSecrets(cfg)
		default:
			fatal("unknown secrets command: " + os.Args[2])
		}
	case "version":
		fmt.Printf("oncell %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`oncell — per-customer isolated compute for AI agents

Usage:
  oncell <command> [arguments]

Commands:
  login              Authenticate with oncell.ai
  logout             Clear stored credentials
  whoami             Show current developer info
  publish            Publish agent (build + push + register)
  cells list         List all cells
  cells inspect <id> Show cell details
  cells pause <id>   Pause a cell
  cells resume <id>  Resume a cell
  cells delete <id>  Delete a cell
  logs <cell_id>     Stream cell logs
  secrets set K=V    Set an encrypted secret
  secrets list       List secret keys
  version            Print version
  help               Show this message

`)
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

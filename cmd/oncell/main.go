package main

import (
	"fmt"
	"os"

	"github.com/oncellai/cli/internal/auth"
	"github.com/oncellai/cli/internal/cells"
	"github.com/oncellai/cli/internal/config"
	"github.com/oncellai/cli/internal/deploy"
	"github.com/oncellai/cli/internal/domains"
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
	case "domains":
		if len(os.Args) < 3 {
			domains.List(cfg)
		} else {
			switch os.Args[2] {
			case "list", "ls":
				domains.List(cfg)
			case "add":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains add <domain> --cell <cell_id>")
				}
				cellID := flagValue(os.Args[4:], "--cell")
				if cellID == "" {
					fatal("usage: oncell domains add <domain> --cell <cell_id>")
				}
				domains.Add(cfg, os.Args[3], cellID)
			case "status":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains status <domain>")
				}
				domains.Status(cfg, os.Args[3])
			case "verify":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains verify <domain>")
				}
				domains.Verify(cfg, os.Args[3])
			case "ssl":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains ssl <domain>")
				}
				domains.SSL(cfg, os.Args[3])
			case "reassign":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains reassign <domain> --cell <cell_id>")
				}
				cellID := flagValue(os.Args[4:], "--cell")
				if cellID == "" {
					fatal("usage: oncell domains reassign <domain> --cell <cell_id>")
				}
				domains.Reassign(cfg, os.Args[3], cellID)
			case "delete":
				if len(os.Args) < 4 {
					fatal("usage: oncell domains delete <domain>")
				}
				domains.Delete(cfg, os.Args[3])
			default:
				fatal("unknown domains command: " + os.Args[2])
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
  domains list              List all custom domains
  domains add <d> --cell <id>  Add a custom domain to a cell
  domains status <domain>  Check domain status
  domains verify <domain>  Verify DNS configuration
  domains ssl <domain>     Provision SSL certificate
  domains reassign <d> --cell <id>  Point domain to different cell
  domains delete <domain>  Remove a custom domain
  logs <cell_id>     Stream cell logs
  secrets set K=V    Set an encrypted secret
  secrets list       List secret keys
  version            Print version
  help               Show this message

`)
}

func flagValue(args []string, flag string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

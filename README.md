# oncell CLI

Command-line tool for deploying and managing AI agents on oncell.ai.

## Install

```bash
go install github.com/oncellai/cli/cmd/oncell@latest
```

## Usage

```bash
oncell login                   # Authenticate
oncell deploy                  # Build + push + register agent
oncell cells list              # List all cells
oncell cells inspect <id>      # Cell details
oncell cells pause <id>        # Pause a cell
oncell cells resume <id>       # Resume a cell
oncell cells delete <id>       # Delete a cell
oncell logs <id>               # Stream cell logs
oncell logs <id> --follow      # Follow mode
oncell secrets set KEY=VALUE   # Set encrypted secret
oncell secrets list            # List secret keys
oncell whoami                  # Current developer info
oncell version                 # Print version
```

## Configuration

Stored at `~/.oncell/config.json`. Environment overrides:

| Env var | Description |
|---------|-------------|
| `ONCELL_API_URL` | API base URL (default: https://api.oncell.ai) |
| `ONCELL_API_KEY` | API key (overrides stored credentials) |

## Deploy Flow

```
oncell deploy:
  1. Detect agent file (agent.py or agent.ts)
  2. Generate Dockerfile (if not present)
  3. Build container image (docker build)
  4. Push to registry (ECR)
  5. Register deploy with API Server
```

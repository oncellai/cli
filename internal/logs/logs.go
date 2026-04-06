package logs

import (
	"bufio"
	"fmt"
	"net/http"
	"os"

	"github.com/oncellai/cli/internal/config"
)

func Run(cfg *config.Config, args []string) {
	if !cfg.IsLoggedIn() {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: oncell login")
		os.Exit(1)
	}

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: oncell logs <cell_id> [--follow]")
		os.Exit(1)
	}

	cellID := args[0]
	follow := len(args) > 1 && (args[1] == "--follow" || args[1] == "-f")

	path := fmt.Sprintf("/api/v1/cells/%s/logs", cellID)
	if follow {
		path += "?follow=true"
	}

	req, _ := http.NewRequest("GET", cfg.APIBase+path, nil)
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch logs: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "logs failed (HTTP %d)\n", resp.StatusCode)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}

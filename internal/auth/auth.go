package auth

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"syscall"

	"github.com/oncellai/cli/internal/config"
	"golang.org/x/term"
)

func Login(cfg *config.Config) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	fmt.Print("Password: ")
	pw, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	resp, err := http.Post(cfg.APIBase+"/auth/login", "application/json",
		strings.NewReader(fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, string(pw))))
	if err != nil {
		fmt.Fprintf(os.Stderr, "login failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "login failed (HTTP %d)\n", resp.StatusCode)
		os.Exit(1)
	}

	var result struct {
		DeveloperID  string `json:"developer_id"`
		SessionToken string `json:"session_token"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	cfg.Email = email
	cfg.DevID = result.DeveloperID
	cfg.APIKey = result.SessionToken
	cfg.Save()

	fmt.Printf("Logged in as %s (%s)\n", email, result.DeveloperID)
}

func Logout(cfg *config.Config) {
	cfg.Clear()
	fmt.Println("Logged out")
}

func WhoAmI(cfg *config.Config) {
	if !cfg.IsLoggedIn() {
		fmt.Println("Not logged in. Run: oncell login")
		os.Exit(1)
	}
	fmt.Printf("Email: %s\nDeveloper ID: %s\nAPI: %s\n", cfg.Email, cfg.DevID, cfg.APIBase)
}

func SetSecret(cfg *config.Config, kv string) {
	requireLogin(cfg)

	parts := strings.SplitN(kv, "=", 2)
	if len(parts) != 2 {
		fmt.Fprintln(os.Stderr, "usage: oncell secrets set KEY=VALUE")
		os.Exit(1)
	}

	req, _ := http.NewRequest("PUT", cfg.APIBase+"/developer/secrets", strings.NewReader(
		fmt.Sprintf(`{"%s":"%s"}`, parts[0], parts[1])))
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "failed to set secret: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Secret %s set\n", parts[0])
}

func ListSecrets(cfg *config.Config) {
	requireLogin(cfg)
	fmt.Println("(secrets list not yet implemented)")
}

func requireLogin(cfg *config.Config) {
	if !cfg.IsLoggedIn() {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: oncell login")
		os.Exit(1)
	}
}

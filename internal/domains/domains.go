package domains

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/oncellai/cli/internal/config"
)

func Add(cfg *config.Config, domain, cellID string) {
	requireLogin(cfg)

	body, _ := json.Marshal(map[string]string{
		"domain":  domain,
		"cell_id": cellID,
	})
	apiPost(cfg, "/api/v1/domains", string(body))
	fmt.Printf("Domain %s added to cell %s\n", domain, cellID)
}

func List(cfg *config.Config) {
	requireLogin(cfg)

	resp := apiGet(cfg, "/api/v1/domains")
	var result struct {
		Domains []map[string]interface{} `json:"domains"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	if len(result.Domains) == 0 {
		fmt.Println("No custom domains.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DOMAIN\tCELL ID\tSTATUS\tSSL\tCREATED")
	for _, d := range result.Domains {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			str(d, "domain"), str(d, "cell_id"),
			str(d, "domain_status"), str(d, "ssl_status"), str(d, "created_at"))
	}
	w.Flush()
}

func Status(cfg *config.Config, domain string) {
	requireLogin(cfg)

	resp := apiGet(cfg, "/api/v1/domains/"+domain)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var pretty bytes.Buffer
	json.Indent(&pretty, data, "", "  ")
	fmt.Println(pretty.String())
}

func Verify(cfg *config.Config, domain string) {
	requireLogin(cfg)

	resp := apiPost(cfg, "/api/v1/domains/"+domain+"/verify", "")
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	verified, _ := result["dns_verified"].(bool)
	if verified {
		fmt.Printf("Domain %s verified successfully.\n", domain)
	} else {
		fmt.Printf("Domain %s not yet verified.\n", domain)
		if instructions, ok := result["dns_instructions"]; ok {
			fmt.Printf("\nDNS configuration required:\n%s\n", fmt.Sprint(instructions))
		}
	}
}

func SSL(cfg *config.Config, domain string) {
	requireLogin(cfg)

	resp := apiPost(cfg, "/api/v1/domains/"+domain+"/provision-ssl", "")
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	status := str(result, "ssl_status")
	fmt.Printf("SSL for %s: %s\n", domain, status)
}

func Reassign(cfg *config.Config, domain, cellID string) {
	requireLogin(cfg)

	body, _ := json.Marshal(map[string]string{
		"cell_id": cellID,
	})

	req, _ := http.NewRequest("PATCH", cfg.APIBase+"/api/v1/domains/"+domain, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "API request failed: %v\n", err)
		os.Exit(1)
	}
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "API error (HTTP %d): %s\n", resp.StatusCode, string(data))
		os.Exit(1)
	}
	fmt.Printf("Domain %s reassigned to cell %s\n", domain, cellID)
}

func Delete(cfg *config.Config, domain string) {
	requireLogin(cfg)

	req, _ := http.NewRequest("DELETE", cfg.APIBase+"/api/v1/domains/"+domain, nil)
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || (resp.StatusCode != 200 && resp.StatusCode != 204) {
		fmt.Fprintf(os.Stderr, "Delete failed\n")
		os.Exit(1)
	}
	fmt.Printf("Domain %s deleted\n", domain)
}

func apiGet(cfg *config.Config, path string) *http.Response {
	req, _ := http.NewRequest("GET", cfg.APIBase+path, nil)
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "API request failed: %v\n", err)
		os.Exit(1)
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "API error (HTTP %d): %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}
	return resp
}

func apiPost(cfg *config.Config, path, body string) *http.Response {
	req, _ := http.NewRequest("POST", cfg.APIBase+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "API request failed: %v\n", err)
		os.Exit(1)
	}
	return resp
}

func requireLogin(cfg *config.Config) {
	if !cfg.IsLoggedIn() {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: oncell login")
		os.Exit(1)
	}
}

func str(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	return fmt.Sprint(v)
}

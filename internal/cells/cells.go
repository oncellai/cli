package cells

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

func List(cfg *config.Config) {
	requireLogin(cfg)

	resp := apiGet(cfg, "/api/v1/cells")
	var result struct {
		Cells []map[string]interface{} `json:"cells"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	if len(result.Cells) == 0 {
		fmt.Println("No cells.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CELL ID\tCUSTOMER\tSTATUS\tCREATED")
	for _, c := range result.Cells {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			str(c, "cell_id"), str(c, "customer_id"),
			str(c, "status"), str(c, "created_at"))
	}
	w.Flush()
}

func Inspect(cfg *config.Config, cellID string) {
	requireLogin(cfg)

	resp := apiGet(cfg, "/api/v1/cells/"+cellID)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var pretty bytes.Buffer
	json.Indent(&pretty, data, "", "  ")
	fmt.Println(pretty.String())
}

func Pause(cfg *config.Config, cellID string) {
	requireLogin(cfg)
	apiPost(cfg, "/api/v1/cells/"+cellID+"/pause", "")
	fmt.Printf("Cell %s paused\n", cellID)
}

func Resume(cfg *config.Config, cellID string) {
	requireLogin(cfg)
	apiPost(cfg, "/api/v1/cells/"+cellID+"/resume", "")
	fmt.Printf("Cell %s resumed\n", cellID)
}

func Delete(cfg *config.Config, cellID string) {
	requireLogin(cfg)

	req, _ := http.NewRequest("DELETE", cfg.APIBase+"/api/v1/cells/"+cellID, nil)
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || (resp.StatusCode != 200 && resp.StatusCode != 204) {
		fmt.Fprintf(os.Stderr, "Delete failed\n")
		os.Exit(1)
	}
	fmt.Printf("Cell %s deleted\n", cellID)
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

package deploy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/oncellai/cli/internal/config"
)

type deployCredentials struct {
	Registry   string `json:"registry"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	ImageRef   string `json:"image_ref"`
	Credentials *struct {
		AccessKeyID     string `json:"access_key_id"`
		SecretAccessKey string `json:"secret_access_key"`
		SessionToken    string `json:"session_token"`
	} `json:"credentials"`
}

func Run(cfg *config.Config, args []string) {
	if !cfg.IsLoggedIn() {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: oncell login")
		os.Exit(1)
	}

	fmt.Println("Deploying agent...")

	// Step 1: Detect agent file
	agentFile := detectAgent()
	fmt.Printf("  Found: %s\n", agentFile)

	// Step 2: Get push credentials from API server
	fmt.Println("  Getting registry credentials...")
	creds := getCredentials(cfg)

	// Step 3: Build container image
	fmt.Printf("  Building image: %s\n", creds.Tag)
	buildImage(creds)

	// Step 4: Push to registry
	fmt.Println("  Pushing image...")
	pushImage(creds)

	// Step 5: Register deploy with API Server
	fmt.Println("  Registering deploy...")
	deployID := registerDeploy(cfg, creds.ImageRef)

	fmt.Printf("\n✓ Deployed: %s\n", deployID)
	fmt.Printf("✓ Image: %s\n", creds.ImageRef)
	fmt.Printf("✓ Endpoint: %s/api/v1/agents/\n", cfg.APIBase)
}

func detectAgent() string {
	for _, name := range []string{"agent.py", "agent.ts", "src/agent.py", "src/agent.ts"} {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	fmt.Fprintln(os.Stderr, "No agent file found. Expected agent.py or agent.ts")
	os.Exit(1)
	return ""
}

func getCredentials(cfg *config.Config) deployCredentials {
	req, _ := http.NewRequest("POST", cfg.APIBase+"/deploy/credentials", nil)
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get credentials: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Failed to get credentials (HTTP %d): %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	var creds deployCredentials
	json.NewDecoder(resp.Body).Decode(&creds)
	return creds
}

func buildImage(creds deployCredentials) {
	// Generate Dockerfile using oncell/runtime as base
	if _, err := os.Stat("Dockerfile"); os.IsNotExist(err) {
		dockerfile := fmt.Sprintf("FROM %s/oncell/runtime:latest\nCOPY . /app\n", creds.Registry)
		os.WriteFile("Dockerfile", []byte(dockerfile), 0644)
		fmt.Println("  Generated Dockerfile")
	}

	// ECR login to pull base image
	ecrLogin(creds)

	cmd := exec.Command("docker", "build", "--platform", "linux/amd64", "-t", creds.ImageRef, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Build failed: %v\n", err)
		os.Exit(1)
	}
}

func ecrLogin(creds deployCredentials) {
	if creds.Credentials != nil {
		// Use temporary credentials from API server
		getPass := exec.Command("aws", "ecr", "get-login-password", "--region", "us-east-1")
		getPass.Env = append(os.Environ(),
			"AWS_ACCESS_KEY_ID="+creds.Credentials.AccessKeyID,
			"AWS_SECRET_ACCESS_KEY="+creds.Credentials.SecretAccessKey,
			"AWS_SESSION_TOKEN="+creds.Credentials.SessionToken,
		)
		password, err := getPass.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ECR login failed: %v\n", err)
			os.Exit(1)
		}

		login := exec.Command("docker", "login", "--username", "AWS", "--password-stdin", creds.Registry)
		login.Stdin = strings.NewReader(string(password))
		login.Stderr = os.Stderr
		if err := login.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "ECR login failed: %v\n", err)
			os.Exit(1)
		}
	} else {
		// MVP fallback: use local AWS credentials
		getPass := exec.Command("aws", "ecr", "get-login-password", "--region", "us-east-1")
		login := exec.Command("docker", "login", "--username", "AWS", "--password-stdin", creds.Registry)

		pipe, _ := getPass.StdoutPipe()
		login.Stdin = pipe
		login.Stderr = os.Stderr

		getPass.Start()
		login.Run()
		getPass.Wait()
	}
}

func pushImage(creds deployCredentials) {
	cmd := exec.Command("docker", "push", creds.ImageRef)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Image push failed: %v\n", err)
		os.Exit(1)
	}
}

func registerDeploy(cfg *config.Config, imageRef string) string {
	body, _ := json.Marshal(map[string]interface{}{
		"image_ref": imageRef,
		"cell_spec": map[string]interface{}{
			"compute": "4cpu-8gb",
			"storage": "50gb",
		},
	})

	req, _ := http.NewRequest("POST", cfg.APIBase+"/deploy", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Deploy registration failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		respBody, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Deploy failed (HTTP %d): %s\n", resp.StatusCode, string(respBody))
		os.Exit(1)
	}

	var result struct {
		DeployID string `json:"deploy_id"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.DeployID
}

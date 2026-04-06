package deploy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/oncellai/cli/internal/config"
)

func Run(cfg *config.Config, args []string) {
	if !cfg.IsLoggedIn() {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: oncell login")
		os.Exit(1)
	}

	fmt.Println("Deploying agent...")

	// Step 1: Detect agent file
	agentFile := detectAgent()
	fmt.Printf("  Found: %s\n", agentFile)

	// Step 2: Build container image
	tag := fmt.Sprintf("oncell-agent:%d", time.Now().Unix())
	fmt.Printf("  Building image: %s\n", tag)
	buildImage(tag)

	// Step 3: Push to registry (ECR)
	fmt.Println("  Pushing image...")
	imageRef := pushImage(cfg, tag)

	// Step 4: Register deploy with API Server
	fmt.Println("  Registering deploy...")
	deployID := registerDeploy(cfg, imageRef)

	fmt.Printf("\n✓ Deployed: %s\n", deployID)
	fmt.Printf("✓ Image: %s\n", imageRef)
	fmt.Printf("✓ Endpoint: %s/api/v1/agents/\n", cfg.APIBase)
}

func detectAgent() string {
	// Check for agent.py or agent.ts
	for _, name := range []string{"agent.py", "agent.ts", "src/agent.py", "src/agent.ts"} {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	fmt.Fprintln(os.Stderr, "No agent file found. Expected agent.py or agent.ts")
	os.Exit(1)
	return ""
}

func buildImage(tag string) {
	// Generate Dockerfile if not present
	if _, err := os.Stat("Dockerfile"); os.IsNotExist(err) {
		generateDockerfile()
	}

	cmd := exec.Command("docker", "build", "-t", tag, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Build failed: %v\n", err)
		os.Exit(1)
	}
}

func generateDockerfile() {
	// Detect language and generate appropriate Dockerfile
	if _, err := os.Stat("requirements.txt"); err == nil {
		os.WriteFile("Dockerfile", []byte(`FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
CMD ["python", "-m", "oncell.runtime"]
`), 0644)
	} else if _, err := os.Stat("package.json"); err == nil {
		os.WriteFile("Dockerfile", []byte(`FROM node:22-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
CMD ["node", "dist/index.js"]
`), 0644)
	} else {
		fmt.Fprintln(os.Stderr, "Cannot detect language. Add a Dockerfile or requirements.txt/package.json")
		os.Exit(1)
	}
	fmt.Println("  Generated Dockerfile")
}

func pushImage(cfg *config.Config, tag string) string {
	// MVP: just return the tag. Real impl pushes to ECR.
	// TODO: aws ecr get-login-password, docker tag, docker push
	return tag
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

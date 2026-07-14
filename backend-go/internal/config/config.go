// Package config loads settings from the repo-root .env file (no external
// dependency - just a small line parser, since the only thing we need is
// KEY=VALUE pairs).
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	NvidiaAPIBaseURL string
	TextModel        string
	TextAPIKey       string

	GoPort          string
	PythonWorkerURL string

	UploadDir string
	OutputDir string
	RepoRoot  string
}

func loadDotEnv(path string) map[string]string {
	values := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return values
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		values[key] = val
	}
	return values
}

func getenv(env map[string]string, key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	if v, ok := env[key]; ok && v != "" {
		return v
	}
	return fallback
}

// Load finds the repo root (two levels up from backend-go/cmd/server) and
// reads .env from there, falling back to real OS env vars taking priority.
func Load() Config {
	wd, _ := os.Getwd()
	repoRoot := findRepoRoot(wd)
	env := loadDotEnv(filepath.Join(repoRoot, ".env"))

	uploadDir := getenv(env, "UPLOAD_DIR", "uploads")
	outputDir := getenv(env, "OUTPUT_DIR", "outputs")
	if !filepath.IsAbs(uploadDir) {
		uploadDir = filepath.Join(repoRoot, uploadDir)
	}
	if !filepath.IsAbs(outputDir) {
		outputDir = filepath.Join(repoRoot, outputDir)
	}

	return Config{
		NvidiaAPIBaseURL: getenv(env, "NVIDIA_API_BASE_URL", "https://integrate.api.nvidia.com/v1"),
		TextModel:        getenv(env, "NVIDIA_TEXT_MODEL", "nvidia/llama-3.3-nemotron-super-49b-v1"),
		TextAPIKey:       getenv(env, "NVIDIA_TEXT_API_KEY", ""),
		GoPort:           getenv(env, "GO_PORT", "8000"),
		PythonWorkerURL:  getenv(env, "PYTHON_WORKER_URL", "http://127.0.0.1:8001"),
		UploadDir:        uploadDir,
		OutputDir:        outputDir,
		RepoRoot:         repoRoot,
	}
}

// findRepoRoot walks up from wd looking for task.txt, which lives at the
// repo root; falls back to wd if not found within 5 levels.
func findRepoRoot(wd string) string {
	dir := wd
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(filepath.Join(dir, "task.txt")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return wd
}

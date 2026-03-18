package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// EnvVars are the keys we forward into containers.
var EnvVars = []string{
	"ANTHROPIC_API_KEY",
	"GH_TOKEN",
	"AWS_ACCESS_KEY_ID",
	"AWS_SECRET_ACCESS_KEY",
	"AWS_REGION",
}

// BaseDir returns ~/.devcontainers, creating it if needed.
func BaseDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".devcontainers")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// LoadEnv reads ~/.devcontainers/.env and merges with host env.
// Host env takes precedence.
func LoadEnv() (map[string]string, error) {
	result := make(map[string]string)

	base, err := BaseDir()
	if err != nil {
		return nil, err
	}

	envFile := filepath.Join(base, ".env")
	if f, err := os.Open(envFile); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			result[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}

	// Host env overrides .env file
	for _, key := range EnvVars {
		if val := os.Getenv(key); val != "" {
			result[key] = val
		}
	}

	return result, nil
}

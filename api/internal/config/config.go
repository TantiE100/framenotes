package config

import (
	"bufio"
	"os"
	"strings"
)

const DefaultModel = "claude-haiku-5-5"

type Config struct {
	Port            string
	DBFile          string
	WebDir          string
	MediaDir        string
	AnthropicAPIKey string
	AnthropicModel  string
}

func Load(envFile string) Config {
	loadEnvFile(envFile)
	return Config{
		Port:            value("PORT", "3000"),
		DBFile:          value("DB_FILE", "data/framenotes.db"),
		WebDir:          value("WEB_DIR", "../web/dist/framenotes-angular-poc/browser"),
		MediaDir:        value("MEDIA_DIR", "../web/public/media"),
		AnthropicAPIKey: value("ANTHROPIC_API_KEY", ""),
		AnthropicModel:  value("ANTHROPIC_MODEL", DefaultModel),
	}
}

func value(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}

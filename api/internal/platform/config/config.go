package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const databaseStatementTimeMs = 5000

type Config struct {
	Port              int
	DatabaseURL       string
	AnthropicAPIKey   string
	MediaDir          string
	WhisperModel      string
	SegmentationModel string
	EmbeddingModel    string
}

var databaseKeys = []string{"POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"}

func read(keys ...string) (map[string]string, error) {
	values := map[string]string{}
	var missing []string
	for _, key := range keys {
		value := os.Getenv(key)
		if strings.TrimSpace(value) == "" {
			missing = append(missing, key)
		}
		values[key] = value
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing environment variables: %v", missing)
	}
	return values, nil
}

func LoadDatabaseURL() (string, error) {
	values, err := read(databaseKeys...)
	if err != nil {
		return "", err
	}
	return databaseURL(values["POSTGRES_HOST"], values["POSTGRES_USER"], values["POSTGRES_PASSWORD"], values["POSTGRES_DB"]), nil
}

func LoadPort() (int, error) {
	values, err := read("PORT")
	if err != nil {
		return 0, err
	}
	return parsePort("PORT", values["PORT"])
}

func Load() (Config, error) {
	values, err := read(append([]string{"PORT", "ANTHROPIC_API_KEY", "MEDIA_DIR", "WHISPER_MODEL", "DIARIZATION_SEGMENTATION_MODEL", "DIARIZATION_EMBEDDING_MODEL"}, databaseKeys...)...)
	if err != nil {
		return Config{}, err
	}

	port, err := parsePort("PORT", values["PORT"])
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:              port,
		DatabaseURL:       databaseURL(values["POSTGRES_HOST"], values["POSTGRES_USER"], values["POSTGRES_PASSWORD"], values["POSTGRES_DB"]),
		AnthropicAPIKey:   values["ANTHROPIC_API_KEY"],
		MediaDir:          values["MEDIA_DIR"],
		WhisperModel:      values["WHISPER_MODEL"],
		SegmentationModel: values["DIARIZATION_SEGMENTATION_MODEL"],
		EmbeddingModel:    values["DIARIZATION_EMBEDDING_MODEL"],
	}, nil
}

func parsePort(name, value string) (int, error) {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be a number between 1 and 65535, got %q", name, value)
	}
	return port, nil
}

func databaseURL(host, user, password, name string) string {
	query := url.Values{}
	query.Set("sslmode", "disable")
	query.Set("statement_timeout", strconv.Itoa(databaseStatementTimeMs))
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     host,
		Path:     "/" + name,
		RawQuery: query.Encode(),
	}
	return address.String()
}

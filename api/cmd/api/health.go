package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"framenotes/api/internal/platform/config"
)

const healthcheckTimeout = 3 * time.Second

func healthcheck(ctx context.Context) error {
	port, err := config.LoadPort()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://localhost:%d/ready", port), nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("not ready: /ready answered %d", response.StatusCode)
	}
	return nil
}

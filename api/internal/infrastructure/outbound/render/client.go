package render

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/wire"
)

const (
	requestTimeout = 60 * time.Second
	maxResponse    = 60 << 20
)

var ErrUnavailable = errors.New("the render service is not available")

type Client struct {
	url  string
	http *http.Client
}

func NewClient(url string) *Client {
	return &Client{url: strings.TrimRight(url, "/"), http: &http.Client{Timeout: requestTimeout}}
}

type payload struct {
	Title  string            `json:"title"`
	Author string            `json:"author"`
	Theme  wire.Theme        `json:"theme"`
	Slides []wire.Slide      `json:"slides"`
	Images map[string]string `json:"images"`
}

func (c *Client) Render(ctx context.Context, document ports.RenderDocument) ([]byte, error) {
	body := payload{Title: document.Title, Author: document.Author, Theme: wire.ThemeFrom(document.Theme), Images: map[string]string{}}
	for _, slide := range document.Slides {
		body.Slides = append(body.Slides, wire.SlideFrom(slide))
	}
	for id, item := range document.Images {
		body.Images[strconv.FormatInt(id, 10)] = "data:" + item.MediaType + ";base64," + base64.StdEncoding.EncodeToString(item.Data)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode render request: %w", err)
	}
	endpoint := c.url + "/" + string(document.Format)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("build render request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponse))
	if err != nil {
		return nil, fmt.Errorf("read render response: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrUnavailable, response.StatusCode)
	}
	return data, nil
}

var _ ports.Renderer = (*Client)(nil)

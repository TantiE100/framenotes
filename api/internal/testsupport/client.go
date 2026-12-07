package testsupport

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

const contractPath = "../../../contract/http.yaml"

type Client struct {
	lax    bool
	t      *testing.T
	env    *Env
	http   *http.Client
	router func(*http.Request) (*openapi3filter.RequestValidationInput, error)
}

func (e *Env) NewClient(t *testing.T) *Client {
	t.Helper()
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	doc.Servers = openapi3.Servers{{URL: "/"}}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	return &Client{t: t, env: e, http: &http.Client{Jar: jar}, router: func(r *http.Request) (*openapi3filter.RequestValidationInput, error) {
		route, params, err := router.FindRoute(r)
		if err != nil {
			return nil, err
		}
		return &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route, Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc}}, nil
	}}
}

type Reply struct {
	Status int
	Body   []byte
	Header http.Header
}

func (r Reply) JSON(target any) {
	if err := json.Unmarshal(r.Body, target); err != nil {
		panic(err)
	}
}

func (r Reply) Field(path ...string) any {
	var value any
	if err := json.Unmarshal(r.Body, &value); err != nil {
		panic(err)
	}
	for _, key := range path {
		value = value.(map[string]any)[key]
	}
	return value
}

func (c *Client) send(req *http.Request, validate bool) Reply {
	c.t.Helper()
	req.URL, _ = url.Parse(c.env.Server.URL + req.URL.String())
	var input *openapi3filter.RequestValidationInput
	var body []byte
	if validate {
		copyReq := req.Clone(context.Background())
		copyReq.URL, _ = url.Parse(strings.TrimPrefix(req.URL.String(), c.env.Server.URL))
		copyReq.Host = "localhost"
		if req.Body != nil {
			body, _ = io.ReadAll(req.Body)
			req.Body = io.NopCloser(bytes.NewReader(body))
			copyReq.Body = io.NopCloser(bytes.NewReader(body))
		}
		var err error
		if input, err = c.router(copyReq); err != nil {
			c.t.Fatalf("%s %s is not in the contract: %v", req.Method, req.URL.Path, err)
		}
		if err := openapi3filter.ValidateRequest(context.Background(), input); err != nil && !c.lax {
			c.t.Fatalf("%s %s request breaks the contract: %v", req.Method, req.URL.Path, err)
		}
	}
	response, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	if validate {
		check := &openapi3filter.ResponseValidationInput{RequestValidationInput: input, Status: response.StatusCode, Header: response.Header, Options: &openapi3filter.Options{IncludeResponseStatus: true}}
		check.SetBodyBytes(data)
		if err := openapi3filter.ValidateResponse(context.Background(), check); err != nil {
			c.t.Fatalf("%s %s answered %d against the contract: %v\n%s", req.Method, req.URL.Path, response.StatusCode, err, data)
		}
	}
	return Reply{Status: response.StatusCode, Body: data, Header: response.Header}
}

func (c *Client) Invalid(method, path string, body any) Reply {
	c.lax = true
	defer func() { c.lax = false }()
	return c.Do(method, path, body)
}

func (c *Client) Do(method, path string, body any) Reply {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", c.env.Server.URL)
	return c.send(req, true)
}

func (c *Client) Upload(name string, data []byte) Reply {
	c.t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	part, _ := writer.CreateFormFile("file", name)
	part.Write(data)
	writer.Close()
	req, _ := http.NewRequest(http.MethodPost, "/uploads", &buffer)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Origin", c.env.Server.URL)
	return c.send(req, true)
}

func (c *Client) Raw(path string) Reply {
	c.t.Helper()
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	return c.send(req, false)
}

func (c *Client) T() *testing.T {
	return c.t
}

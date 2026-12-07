package rest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

const contractPrefix = "/api"

type specification int

const (
	specValid specification = iota
	specInvalid
	specUnlisted
	specAny
)

type contract struct {
	doc    *openapi3.T
	router routers.Router
}

type checkedRequest struct {
	listed     bool
	route      *routers.Route
	input      *openapi3filter.RequestValidationInput
	requestErr error
}

var spec *contract

func loadContract() (*contract, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, errors.New("locate the REST tests")
	}
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "contract", "http.yaml")
	doc, err := openapi3.NewLoader().LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("route %s: %w", path, err)
	}
	return &contract{doc: doc, router: router}, nil
}

func TestMain(m *testing.M) {
	loaded, err := loadContract()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	spec = loaded
	os.Exit(m.Run())
}

func (c *contract) check(request *http.Request, body []byte) checkedRequest {
	probe := request.Clone(request.Context())
	probe.URL = &url.URL{Path: contractPrefix + request.URL.Path, RawQuery: request.URL.RawQuery}
	probe.Body = io.NopCloser(bytes.NewReader(body))
	route, pathParams, err := c.router.FindRoute(probe)
	if errors.Is(err, routers.ErrPathNotFound) || errors.Is(err, routers.ErrMethodNotAllowed) {
		return checkedRequest{}
	}
	if err != nil {
		return checkedRequest{listed: true, requestErr: err}
	}
	input := &openapi3filter.RequestValidationInput{
		Request:    probe,
		PathParams: pathParams,
		Route:      route,
		Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
	}
	return checkedRequest{listed: true, route: route, input: input, requestErr: openapi3filter.ValidateRequest(context.Background(), input)}
}

func (c *contract) expect(t *testing.T, expectation specification, checked checkedRequest, method, path string) {
	t.Helper()
	switch {
	case expectation == specUnlisted && checked.listed:
		t.Fatalf("%s %s is in the contract, but the test expects it to be outside", method, path)
	case expectation != specUnlisted && !checked.listed:
		t.Fatalf("%s %s is not in the contract", method, path)
	case expectation == specValid && checked.requestErr != nil:
		t.Fatalf("%s %s breaks the contract: %v", method, path, checked.requestErr)
	case expectation == specInvalid && checked.requestErr == nil:
		t.Fatalf("%s %s is accepted by the contract, but the test expects the contract to reject it", method, path)
	}
}

func (c *contract) response(t *testing.T, checked checkedRequest, status int, header http.Header, body []byte, streaming bool) {
	t.Helper()
	if !checked.listed {
		var decoded any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Fatalf("an unlisted route must answer the Error body, got %q: %v", body, err)
		}
		c.validateSchema(t, "Error", decoded)
		return
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: checked.input,
		Status:                 status,
		Header:                 header,
		Body:                   io.NopCloser(bytes.NewReader(body)),
		Options:                &openapi3filter.Options{IncludeResponseStatus: true, ExcludeResponseBody: streaming},
	}
	operation := checked.route.Operation
	if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
		t.Fatalf("%s answered %d against the contract: %v\n%s", operation.OperationID, status, err, body)
	}
	for name, ref := range operation.Responses.Status(status).Value.Headers {
		if ref.Value.Required && header.Get(name) == "" {
			t.Fatalf("%s answered %d without the %s header the contract requires", operation.OperationID, status, name)
		}
	}
}

func (c *contract) validateSchema(t *testing.T, name string, value any) {
	t.Helper()
	schema, found := c.doc.Components.Schemas[name]
	if !found {
		t.Fatalf("the contract has no schema %s", name)
	}
	if err := schema.Value.VisitJSON(value); err != nil {
		t.Fatalf("value against schema %s: %v\n%v", name, err, value)
	}
}

func (c *contract) operationIDs() []string {
	var ids []string
	for _, item := range c.doc.Paths.Map() {
		for _, operation := range item.Operations() {
			ids = append(ids, operation.OperationID)
		}
	}
	slices.Sort(ids)
	return ids
}

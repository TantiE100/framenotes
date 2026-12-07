package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	fixturesDir  = "evals/fixtures"
	casesFile    = "evals/cases.json"
	reportFile   = "evals/report.json"
	runTimeout   = 8 * time.Minute
	pollInterval = 2 * time.Second
	evalPassword = "evals-password-1"
)

type selection struct {
	Slide   int    `json:"slide"`
	Element string `json:"element"`
}

type testCase struct {
	Name      string     `json:"name"`
	Kind      string     `json:"kind"`
	Deck      string     `json:"deck"`
	Prompt    string     `json:"prompt"`
	Uploads   []string   `json:"uploads"`
	Selection *selection `json:"selection"`
	Checks    []string   `json:"checks"`
}

type result struct {
	Name     string   `json:"name"`
	Passed   bool     `json:"passed"`
	Failures []string `json:"failures"`
	Seconds  int      `json:"seconds"`
}

type object = map[string]any

type client struct {
	base string
	http *http.Client
}

func (c *client) do(method, path string, body any) (int, object, error) {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	request, _ := http.NewRequest(method, c.base+path, reader)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", strings.TrimSuffix(c.base, "/api"))
	response, err := c.http.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	var parsed object
	_ = json.Unmarshal(data, &parsed)
	return response.StatusCode, parsed, nil
}

func (c *client) upload(name string) (float64, error) {
	data, err := os.ReadFile(fixturesDir + "/" + name)
	if err != nil {
		return 0, err
	}
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	part, _ := writer.CreateFormFile("file", name)
	part.Write(data)
	writer.Close()
	request, _ := http.NewRequest(http.MethodPost, c.base+"/uploads", &buffer)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Origin", strings.TrimSuffix(c.base, "/api"))
	response, err := c.http.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	var parsed object
	json.NewDecoder(response.Body).Decode(&parsed)
	if response.StatusCode != http.StatusCreated {
		return 0, fmt.Errorf("upload %s answered %d: %v", name, response.StatusCode, parsed)
	}
	return parsed["id"].(float64), nil
}

func (c *client) wait(presentation, run float64) (object, error) {
	deadline := time.Now().Add(runTimeout)
	for time.Now().Before(deadline) {
		_, body, err := c.do("GET", fmt.Sprintf("/presentations/%.0f/runs/%.0f", presentation, run), nil)
		if err != nil {
			return nil, err
		}
		if body["status"] != "running" {
			return body, nil
		}
		time.Sleep(pollInterval)
	}
	return nil, fmt.Errorf("the run did not finish in %s", runTimeout)
}

func (c *client) deck(id float64) (object, error) {
	_, body, err := c.do("GET", fmt.Sprintf("/presentations/%.0f", id), nil)
	return body, err
}

func slides(deck object) []object {
	var items []object
	for _, raw := range deck["slides"].([]any) {
		items = append(items, raw.(object))
	}
	return items
}

func elementsOf(slide object) []object {
	var items []object
	for _, raw := range slide["elements"].([]any) {
		items = append(items, raw.(object))
	}
	return items
}

func titleOf(slide object) string {
	for _, element := range elementsOf(slide) {
		if element["type"] == "title" {
			return element["text"].(string)
		}
	}
	return ""
}

func signature(slide object) string {
	raw, _ := json.Marshal(slide)
	return string(raw)
}

type state struct {
	decks  map[string]float64
	before []object
	after  []object
	run    object
	deck   object
	id     float64
}

func check(c *client, st *state, name string) string {
	kind, argument, _ := strings.Cut(name, ":")
	switch kind {
	case "completed":
		if st.run["status"] != "completed" {
			return fmt.Sprintf("status %v: %v", st.run["status"], st.run["failure"])
		}
	case "awaiting_confirmation":
		if st.run["status"] != "awaiting_confirmation" {
			return fmt.Sprintf("status %v", st.run["status"])
		}
	case "min_slides":
		minimum, _ := strconv.Atoi(argument)
		if len(st.after) < minimum {
			return fmt.Sprintf("%d slides", len(st.after))
		}
	case "has_data_element":
		for _, slide := range st.after {
			for _, element := range elementsOf(slide) {
				if element["type"] == "chart" || element["type"] == "stat" || (element["type"] == "table" && element["query"] != nil) {
					return ""
				}
			}
		}
		return "no chart, stat or table from data"
	case "figures_have_formula":
		for _, slide := range st.after {
			for key, raw := range slide["figures"].(object) {
				if raw.(object)["formula"] == nil {
					return "figure " + key + " has no formula"
				}
			}
		}
	case "has_citation":
		for _, slide := range st.after {
			if len(slide["citations"].([]any)) > 0 {
				return ""
			}
		}
		return "no citations"
	case "no_figures":
		for _, slide := range st.after {
			if len(slide["figures"].(object)) > 0 {
				return "the deck has figures without data"
			}
			for _, element := range elementsOf(slide) {
				if element["type"] == "chart" || element["type"] == "stat" {
					return "the deck has a " + element["type"].(string) + " without data"
				}
			}
		}
	case "only_slide_changed":
		position, _ := strconv.Atoi(argument)
		for index := range st.after {
			if index >= len(st.before) {
				return "a slide was added"
			}
			if index+1 != position && signature(st.before[index]) != signature(st.after[index]) {
				return fmt.Sprintf("slide %d changed", index+1)
			}
		}
		if signature(st.before[position-1]) == signature(st.after[position-1]) {
			return "the requested slide did not change"
		}
	case "title_equals":
		position, text, _ := strings.Cut(argument, ":")
		index, _ := strconv.Atoi(position)
		if titleOf(st.after[index-1]) != text {
			return fmt.Sprintf("title is %q", titleOf(st.after[index-1]))
		}
	case "slide_count_unchanged":
		if len(st.before) != len(st.after) {
			return "the slides changed before confirmation"
		}
	case "has_offer":
		if st.run["offer"] == nil {
			return "no preference offer"
		}
	case "undo_restores":
		code, _, _ := c.do("POST", fmt.Sprintf("/presentations/%.0f/undo", st.id), object{"revision": st.deck["revision"]})
		if code != http.StatusOK {
			return fmt.Sprintf("undo answered %d", code)
		}
		restored, _ := c.deck(st.id)
		for index, slide := range slides(restored) {
			if signature(slide) != signature(st.before[index]) {
				return fmt.Sprintf("slide %d is not restored", index+1)
			}
		}
	default:
		return "unknown check " + name
	}
	return ""
}

func run(c *client, st *state, item testCase) (result, error) {
	started := time.Now()
	outcome := result{Name: item.Name, Failures: []string{}}
	var presentation float64
	var runID float64
	if item.Kind == "generate" {
		refs := []object{}
		for _, name := range item.Uploads {
			id, err := c.upload(name)
			if err != nil {
				return outcome, err
			}
			refs = append(refs, object{"upload_id": id, "sheet": nil})
		}
		_, templates, _ := c.do("GET", "/templates", nil)
		first := templates["items"].([]any)[0].(object)["id"]
		code, body, err := c.do("POST", "/presentations", object{"prompt": item.Prompt, "template_id": first, "uploads": refs})
		if err != nil || code != http.StatusCreated {
			return outcome, fmt.Errorf("create answered %d: %v %v", code, body, err)
		}
		presentation, runID = body["id"].(float64), body["active_run"].(object)["id"].(float64)
		st.decks[item.Name] = presentation
		st.before = nil
	} else {
		presentation = st.decks[item.Deck]
		before, _ := c.deck(presentation)
		st.before = slides(before)
		message := object{"message": item.Prompt, "selection": nil, "uploads": []object{}}
		if item.Selection != nil {
			slide := st.before[item.Selection.Slide-1]
			var elementID any
			for _, element := range elementsOf(slide) {
				if element["type"] == item.Selection.Element {
					elementID = element["id"]
				}
			}
			message["selection"] = object{"slide_id": slide["id"], "element_id": elementID}
		}
		code, body, err := c.do("POST", fmt.Sprintf("/presentations/%.0f/runs", presentation), message)
		if err != nil || code != http.StatusAccepted {
			return outcome, fmt.Errorf("run answered %d: %v %v", code, body, err)
		}
		runID = body["id"].(float64)
	}
	finished, err := c.wait(presentation, runID)
	if err != nil {
		return outcome, err
	}
	st.run, st.id = finished, presentation
	deck, err := c.deck(presentation)
	if err != nil {
		return outcome, err
	}
	st.deck, st.after = deck, slides(deck)
	for _, name := range item.Checks {
		if failure := check(c, st, name); failure != "" {
			outcome.Failures = append(outcome.Failures, name+": "+failure)
		}
	}
	outcome.Passed = len(outcome.Failures) == 0
	outcome.Seconds = int(time.Since(started).Seconds())
	return outcome, nil
}

func main() {
	base := os.Getenv("EVALS_API_URL")
	if base == "" {
		fmt.Fprintln(os.Stderr, "EVALS_API_URL is required")
		os.Exit(1)
	}
	raw, err := os.ReadFile(casesFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var cases []testCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	jar, _ := cookiejar.New(nil)
	c := &client{base: strings.TrimRight(base, "/"), http: &http.Client{Jar: jar}}
	email := fmt.Sprintf("evals%d@framenotes.local", time.Now().Unix())
	if code, body, err := c.do("POST", "/auth/signup", object{"name": "Evals", "email": email, "password": evalPassword}); err != nil || code != http.StatusCreated {
		fmt.Fprintln(os.Stderr, "signup failed:", code, body, err)
		os.Exit(1)
	}
	st := &state{decks: map[string]float64{}}
	var results []result
	passed := 0
	for _, item := range cases {
		outcome, err := run(c, st, item)
		if err != nil {
			outcome.Failures = append(outcome.Failures, err.Error())
		}
		if outcome.Passed {
			passed++
		}
		results = append(results, outcome)
		fmt.Printf("%-26s %v %v\n", item.Name, outcome.Passed, outcome.Failures)
	}
	score := fmt.Sprintf("%d/%d", passed, len(cases))
	fmt.Println("score", score)
	report, _ := json.MarshalIndent(object{"date": time.Now().UTC().Format(time.RFC3339), "model": "claude-opus-5-5", "score": score, "cases": results}, "", "  ")
	if err := os.WriteFile(reportFile, report, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if passed != len(cases) {
		os.Exit(1)
	}
}

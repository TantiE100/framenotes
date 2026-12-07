package rest_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"
)

var pathParameter = regexp.MustCompile(`\{[^}]+\}`)

func TestEveryOperationOfTheContractIsRouted(t *testing.T) {
	h := newHarness(t)
	var operations int
	for route, item := range spec.doc.Paths.Map() {
		url := pathParameter.ReplaceAllString(route, "1")
		for method := range item.Operations() {
			operations++
			c := h.client(fmt.Sprintf("198.51.100.%d", operations))
			got := c.raw(method, url)
			if got.status == http.StatusBadRequest && got.code(t) == "method_not_allowed" || got.status == http.StatusNotFound && got.json(t)["error"] == "La ruta no existe." {
				t.Fatalf("%s %s is in the contract but not routed", method, route)
			}
		}
	}
	if operations < 50 {
		t.Fatalf("operations = %d", operations)
	}
}

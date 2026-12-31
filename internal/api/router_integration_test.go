//go:build integration_test

package api

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// baseURL is the live server that mise test:integration starts through dev:bg:api.
const baseURL = "http://localhost:9001"

func TestRoutes(t *testing.T) {
	for _, tt := range []struct {
		route       string
		contentType string
		text        string
	}{
		{"/status", "text/plain", "ok"},
		{"/", "text/html", "Hello from Project Admin"}, // Redirects to /home.
		{"/home", "text/html", "Hello from Project Admin"},
		{"/assets/style/main.css", "text/css", "min-h-screen"},
		{"/assets/vendor/htmx-v2.0.11.min.js", "text/javascript", "htmx"},
		{"/assets/images/project-init.png", "image/png", "PNG"},
	} {
		t.Run(tt.route, func(t *testing.T) {
			response, err := http.Get(baseURL + tt.route)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()

			if response.StatusCode != http.StatusOK {
				t.Fatalf("GET %s returned %d, want 200", tt.route, response.StatusCode)
			}
			if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, tt.contentType) {
				t.Errorf("GET %s content type is %q, want %s", tt.route, got, tt.contentType)
			}
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), tt.text) {
				t.Errorf("GET %s does not contain %q", tt.route, tt.text)
			}
		})
	}
}

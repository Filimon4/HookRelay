//go:build integration

package main

import (
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestComposeReceiversReady(t *testing.T) {
	client := http.Client{Timeout: 5 * time.Second}
	for _, tc := range []struct{ service, url string }{
		{"receiver-1", "http://localhost:8082/"},
		{"receiver-2", "http://localhost:8083/"},
	} {
		t.Run(tc.service, func(t *testing.T) {
			out, err := exec.Command("docker", "compose", "ps", "--format", "{{.Health}}", tc.service).CombinedOutput()
			if err != nil {
				t.Fatalf("docker compose ps: %v: %s", err, out)
			}
			if health := strings.TrimSpace(string(out)); health != "healthy" {
				t.Errorf("Compose health = %q, want healthy", health)
			}
			resp, err := client.Post(tc.url, "text/plain", strings.NewReader("hello"))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("POST %s returned %s, want 200", tc.url, resp.Status)
			}
		})
	}
}

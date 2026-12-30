//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCompose(t *testing.T) {
	t.Chdir("..")
	project := fmt.Sprintf("hookrelay-check-%d", time.Now().UnixNano())
	t.Logf("Compose project %s", project)
	compose := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("docker", append([]string{"compose", "-p", project}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("compose %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	t.Cleanup(func() { compose("down", "-v") })

	client := http.Client{Timeout: 5 * time.Second}
	hostStatus := func(method, url string) int {
		t.Helper()
		req, err := http.NewRequest(method, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	// BusyBox wget exits nonzero on 503. Keep the HTTP status for the assertion.
	workerStatus := func(request string) int {
		t.Helper()
		out := compose("exec", "-T", "delivery", "sh", "-c", "wget -T 5 -S -O /dev/null "+request+" 2>&1 || true")
		var status int
		for line := range strings.Lines(out) {
			if _, err := fmt.Sscanf(strings.TrimSpace(line), "HTTP/1.1 %d", &status); err == nil {
				return status
			}
		}
		t.Fatalf("worker request %s: %s", request, out)
		return 0
	}
	checkReady := func(stopped string) {
		t.Helper()
		want := [3]int{200, 200, 200}
		for i, db := range []string{"event-db", "delivery-db", "history-db"} {
			if stopped == db || stopped == "nats" {
				want[i] = 503
			}
		}
		deadline := time.Now().Add(30 * time.Second)
		for {
			got := [3]int{
				hostStatus("GET", "http://127.0.0.1:8080/readyz"),
				workerStatus("http://127.0.0.1:8080/readyz"),
				hostStatus("GET", "http://127.0.0.1:8081/readyz"),
			}
			if got == want {
				t.Logf("stopped=%q, /readyz [event delivery history] = %v", stopped, got)
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("stopped=%q, /readyz [event delivery history] = %v, want %v", stopped, got, want)
			}
			time.Sleep(time.Second)
		}
	}
	start := func() {
		t.Helper()
		compose("up", "--build", "--wait", "--wait-timeout", "120")
		checkReady("")
		for i, port := range []string{"8082", "8083"} {
			host := hostStatus("POST", "http://127.0.0.1:"+port+"/")
			worker := workerStatus(fmt.Sprintf("--post-data=probe http://receiver-%d:8080/", i+1))
			if host != 200 || worker != 200 {
				t.Fatalf("POST receiver-%d: host %d, worker %d, want both 200", i+1, host, worker)
			}
		}
	}

	start()
	services := []string{"event", "delivery", "history"}
	for _, service := range services {
		for _, owner := range services {
			want := "blocked"
			if service == owner {
				want = "connected"
			}
			out := compose("exec", "-T", service, "sh", "-c",
				"if nc -w 2 "+owner+"-db 5432 </dev/null 2>/dev/null; then echo connected; else echo blocked; fi")
			if strings.TrimSpace(out) != want {
				t.Fatalf("%s -> %s-db: got %q, want %s", service, owner, out, want)
			}
		}
	}
	for _, dependency := range []string{"event-db", "delivery-db", "history-db", "nats"} {
		compose("stop", dependency)
		checkReady(dependency)
		compose("start", dependency)
		checkReady("")
	}
	compose("down")
	start()
}

package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditQualityGate(t *testing.T) {
	oldThreshold, oldConfig := auditFailBelow, auditKubeconfig
	t.Cleanup(func() { auditFailBelow, auditKubeconfig = oldThreshold, oldConfig })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/pods"):
			fmt.Fprint(w, `{"apiVersion":"v1","kind":"PodList","items":[{"metadata":{"name":"app"},"spec":{"containers":[{"name":"app","image":"app:latest"}]}}]}`)
		case strings.HasSuffix(r.URL.Path, "/deployments"):
			fmt.Fprint(w, `{"apiVersion":"apps/v1","kind":"DeploymentList","items":[{"metadata":{"name":"app"},"spec":{"replicas":2}}]}`)
		case strings.HasSuffix(r.URL.Path, "/poddisruptionbudgets"):
			fmt.Fprint(w, `{"apiVersion":"policy/v1","kind":"PodDisruptionBudgetList","items":[]}`)
		case strings.HasSuffix(r.URL.Path, "/horizontalpodautoscalers"):
			fmt.Fprint(w, `{"apiVersion":"autoscaling/v2","kind":"HorizontalPodAutoscalerList","items":[]}`)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	auditKubeconfig = filepath.Join(t.TempDir(), "config")
	config := fmt.Sprintf("apiVersion: v1\nkind: Config\ncurrent-context: test\nclusters:\n- name: test\n  cluster:\n    server: %s\ncontexts:\n- name: test\n  context:\n    cluster: test\n", server.URL)
	if err := os.WriteFile(auditKubeconfig, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		threshold int
		wantError string
	}{
		{"equal threshold passes", 0, ""},
		{"below threshold fails", 1, "overall score 0% is below the required 1%"},
		{"negative threshold rejected", -1, "--fail-below must be between 0 and 100"},
		{"threshold over 100 rejected", 101, "--fail-below must be between 0 and 100"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auditFailBelow = tc.threshold
			err := runAudit(auditCmd, nil)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || err.Error() != tc.wantError {
				t.Fatalf("error = %v, want %q", err, tc.wantError)
			}
		})
	}
}

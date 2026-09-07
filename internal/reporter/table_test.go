package reporter

import (
	"testing"

	"github.com/robertpountney92/k8s-platform-scorecard/internal/checks"
)

func TestOverallScoreUsesCheckWeights(t *testing.T) {
	results := []checks.Result{
		{Score: 100},
		{Score: 80},
		{Score: 60},
		{Score: 40},
		{Score: 20},
		{Score: 0},
	}

	if got := overallScore(results); got != 51 {
		t.Fatalf("overallScore() = %d, want 51", got)
	}
}

func TestOverallScoreWithNoResults(t *testing.T) {
	if got := overallScore(nil); got != 0 {
		t.Fatalf("overallScore() = %d, want 0", got)
	}
}

package checks

import (
	"context"

	"k8s.io/client-go/kubernetes"
)

// Check is the interface every scorecard check must implement.
type Check interface {
	Name() string
	Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error)
}

// Result holds the output of a single check.
type Result struct {
	Name    string
	Score   int
	Details string
}

func score(passed, total int) int {
	if total == 0 {
		return 100
	}
	return (passed * 100) / total
}

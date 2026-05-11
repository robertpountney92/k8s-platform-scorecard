package checks

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type securityContextCheck struct{}

func NewSecurityContextCheck() Check { return &securityContextCheck{} }

func (s *securityContextCheck) Name() string { return "Security Context" }

func (s *securityContextCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	total := len(pods.Items)
	passed := 0
	for _, pod := range pods.Items {
		// Pod-level security context takes effect when set, but per-container overrides it.
		// We check if pod-level sets runAsNonRoot, or if ALL containers set it individually.
		podLevel := pod.Spec.SecurityContext != nil &&
			pod.Spec.SecurityContext.RunAsNonRoot != nil &&
			*pod.Spec.SecurityContext.RunAsNonRoot

		if podLevel {
			passed++
			continue
		}

		allContainersNonRoot := len(pod.Spec.Containers) > 0
		for _, c := range pod.Spec.Containers {
			if c.SecurityContext == nil ||
				c.SecurityContext.RunAsNonRoot == nil ||
				!*c.SecurityContext.RunAsNonRoot {
				allContainersNonRoot = false
				break
			}
		}
		if allContainersNonRoot {
			passed++
		}
	}

	return Result{
		Name:    s.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d pods run as non-root", passed, total),
	}, nil
}

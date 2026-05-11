package checks

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type resourceCheck struct{}

func NewResourceCheck() Check { return &resourceCheck{} }

func (r *resourceCheck) Name() string { return "Resource Requests/Limits" }

func (r *resourceCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	total, passed := 0, 0
	for _, pod := range pods.Items {
		for _, c := range pod.Spec.Containers {
			total++
			res := c.Resources
			if !res.Requests.Cpu().IsZero() &&
				!res.Requests.Memory().IsZero() &&
				!res.Limits.Cpu().IsZero() &&
				!res.Limits.Memory().IsZero() {
				passed++
			}
		}
	}

	return Result{
		Name:    r.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d containers have requests+limits", passed, total),
	}, nil
}

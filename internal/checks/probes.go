package checks

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type probeCheck struct{}

func NewProbeCheck() Check { return &probeCheck{} }

func (p *probeCheck) Name() string { return "Liveness/Readiness Probes" }

func (p *probeCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	total, passed := 0, 0
	for _, pod := range pods.Items {
		for _, c := range pod.Spec.Containers {
			total++
			if c.LivenessProbe != nil && c.ReadinessProbe != nil {
				passed++
			}
		}
	}

	return Result{
		Name:    p.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d containers have both probes", passed, total),
	}, nil
}

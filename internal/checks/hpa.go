package checks

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type hpaCheck struct{}

func NewHPACheck() Check { return &hpaCheck{} }

func (h *hpaCheck) Name() string { return "HPA Coverage" }

func (h *hpaCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	deployments, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	hpas, err := client.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	hpaTargets := make(map[string]struct{}, len(hpas.Items))
	for _, hpa := range hpas.Items {
		if hpa.Spec.ScaleTargetRef.Kind == "Deployment" {
			hpaTargets[hpa.Spec.ScaleTargetRef.Name] = struct{}{}
		}
	}

	total := len(deployments.Items)
	passed := 0
	for _, deploy := range deployments.Items {
		if _, ok := hpaTargets[deploy.Name]; ok {
			passed++
		}
	}

	return Result{
		Name:    h.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d Deployments have an HPA", passed, total),
	}, nil
}

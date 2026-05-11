package checks

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
)

type pdbCheck struct{}

func NewPDBCheck() Check { return &pdbCheck{} }

func (p *pdbCheck) Name() string { return "PodDisruptionBudgets" }

func (p *pdbCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	deployments, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	pdbs, err := client.PolicyV1().PodDisruptionBudgets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	total, passed := 0, 0
	for _, deploy := range deployments.Items {
		if deploy.Spec.Replicas == nil || *deploy.Spec.Replicas <= 1 {
			continue
		}
		total++

		podLabels := labels.Set(deploy.Spec.Template.Labels)
		for _, pdb := range pdbs.Items {
			sel, err := metav1.LabelSelectorAsSelector(pdb.Spec.Selector)
			if err != nil {
				continue
			}
			if sel.Matches(podLabels) {
				passed++
				break
			}
		}
	}

	return Result{
		Name:    p.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d qualifying Deployments have a PDB", passed, total),
	}, nil
}

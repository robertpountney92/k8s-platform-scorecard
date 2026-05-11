package checks

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type imageTagCheck struct{}

func NewImageTagCheck() Check { return &imageTagCheck{} }

func (i *imageTagCheck) Name() string { return "Image Tag Hygiene" }

func (i *imageTagCheck) Run(ctx context.Context, client kubernetes.Interface, namespace string) (Result, error) {
	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return Result{}, err
	}

	total, passed := 0, 0
	for _, pod := range pods.Items {
		for _, c := range pod.Spec.Containers {
			total++
			if isPinned(c.Image) {
				passed++
			}
		}
	}

	return Result{
		Name:    i.Name(),
		Score:   score(passed, total),
		Details: fmt.Sprintf("%d/%d containers use pinned tags", passed, total),
	}, nil
}

func isPinned(image string) bool {
	// Digest-pinned images (sha256:...) always count as pinned.
	if strings.Contains(image, "@sha256:") {
		return true
	}

	// Extract the tag portion after the last colon, accounting for port numbers in the registry.
	// Format: [registry/]name[:tag]
	// The tag is everything after the final colon when a slash follows the colon-before-port.
	lastColon := strings.LastIndex(image, ":")
	if lastColon == -1 {
		// No tag at all — treated as :latest
		return false
	}

	tag := image[lastColon+1:]
	return tag != "" && tag != "latest"
}

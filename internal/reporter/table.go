package reporter

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/robertpountney92/k8s-platform-scorecard/internal/checks"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGreen  = "\033[32m"
)

// weights must sum to 1.0; order matches the check registration order.
var weights = []float64{
	0.20, // Resource Requests/Limits
	0.15, // PodDisruptionBudgets
	0.15, // Security Context
	0.15, // Image Tag Hygiene
	0.20, // Liveness/Readiness Probes
	0.15, // HPA Coverage
}

func colorize(score int, text string) string {
	var color string
	switch {
	case score >= 80:
		color = colorGreen
	case score >= 50:
		color = colorYellow
	default:
		color = colorRed
	}
	return color + text + colorReset
}

func PrintTable(clusterName, namespace string, results []checks.Result) int {
	fmt.Printf("Cluster Audit: %s | Namespace: %s\n", clusterName, namespace)

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Check", "Score", "Details"})
	table.SetBorder(true)
	table.SetColumnAlignment([]int{
		tablewriter.ALIGN_LEFT,
		tablewriter.ALIGN_CENTER,
		tablewriter.ALIGN_LEFT,
	})
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)

	overall := overallScore(results)
	for _, r := range results {
		scoreStr := colorize(r.Score, fmt.Sprintf("%3d%%", r.Score))
		table.Append([]string{r.Name, scoreStr, r.Details})
	}

	overallStr := colorize(overall, fmt.Sprintf("%3d%%", overall))
	table.SetFooter([]string{"OVERALL SCORE", overallStr, ""})

	table.Render()
	return overall
}

func overallScore(results []checks.Result) int {
	var weightedSum float64
	for i, result := range results {
		if i < len(weights) {
			weightedSum += float64(result.Score) * weights[i]
		}
	}
	return int(weightedSum)
}

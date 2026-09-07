package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/robertpountney92/k8s-platform-scorecard/internal/checks"
	"github.com/robertpountney92/k8s-platform-scorecard/internal/reporter"
)

var (
	auditNamespace     string
	auditContext       string
	auditKubeconfig    string
	auditAllNamespaces bool
	auditFailBelow     int
)

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Audit workloads against platform engineering best practices",
	RunE:  runAudit,
}

func init() {
	auditCmd.Flags().StringVarP(&auditNamespace, "namespace", "n", "default", "Namespace to audit")
	auditCmd.Flags().StringVar(&auditContext, "context", "", "Kubernetes context to use")
	auditCmd.Flags().StringVar(&auditKubeconfig, "kubeconfig", "", "Path to kubeconfig file")
	auditCmd.Flags().BoolVarP(&auditAllNamespaces, "all-namespaces", "A", false, "Audit all namespaces")
	auditCmd.Flags().IntVar(&auditFailBelow, "fail-below", 0, "Exit with an error when the overall score is below this threshold (0-100)")
	rootCmd.AddCommand(auditCmd)
}

func runAudit(cmd *cobra.Command, args []string) error {
	if auditFailBelow < 0 || auditFailBelow > 100 {
		return fmt.Errorf("--fail-below must be between 0 and 100")
	}

	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	if auditKubeconfig != "" {
		loadingRules.ExplicitPath = auditKubeconfig
	}

	overrides := &clientcmd.ConfigOverrides{}
	if auditContext != "" {
		overrides.CurrentContext = auditContext
	}

	clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, overrides)
	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return fmt.Errorf("building kubeconfig: %w", err)
	}

	rawConfig, err := clientConfig.RawConfig()
	if err != nil {
		return fmt.Errorf("reading raw kubeconfig: %w", err)
	}

	clusterName := rawConfig.CurrentContext
	if auditContext != "" {
		clusterName = auditContext
	}

	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return fmt.Errorf("creating kubernetes client: %w", err)
	}

	namespace := auditNamespace
	if auditAllNamespaces {
		namespace = metav1.NamespaceAll
	}

	ctx := context.Background()

	allChecks := []checks.Check{
		checks.NewResourceCheck(),
		checks.NewPDBCheck(),
		checks.NewSecurityContextCheck(),
		checks.NewImageTagCheck(),
		checks.NewProbeCheck(),
		checks.NewHPACheck(),
	}

	results := make([]checks.Result, 0, len(allChecks))
	for _, c := range allChecks {
		result, err := c.Run(ctx, client, namespace)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: check %q failed: %v\n", c.Name(), err)
			result = checks.Result{Name: c.Name(), Score: 0, Details: "check failed: " + err.Error()}
		}
		results = append(results, result)
	}

	nsLabel := namespace
	if auditAllNamespaces {
		nsLabel = "all"
	}

	overallScore := reporter.PrintTable(clusterName, nsLabel, results)
	if overallScore < auditFailBelow {
		return fmt.Errorf("overall score %d%% is below the required %d%%", overallScore, auditFailBelow)
	}
	return nil
}

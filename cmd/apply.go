package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/suchpuppet/kubectl-mc/pkg/aggregator"
	"github.com/suchpuppet/kubectl-mc/pkg/client"
	"github.com/suchpuppet/kubectl-mc/pkg/discovery"
	"github.com/suchpuppet/kubectl-mc/pkg/executor"
	"github.com/suchpuppet/kubectl-mc/pkg/kubeconfig"
)

var (
	// applyCmd represents the apply command
	applyCmd = &cobra.Command{
		Use:   "apply -f FILENAME",
		Short: "Apply a configuration to resources across multiple clusters",
		Long: `Apply a configuration to resources across all discovered clusters.
This command parallels kubectl apply, executing the operation across multiple
clusters simultaneously.

Examples:
  # Apply a configuration file to all clusters
  kubectl mc apply -f deployment.yaml --all-clusters
  
  # Apply to specific clusters
  kubectl mc apply -f deployment.yaml --clusters=prod-*
  
  # Apply multiple files
  kubectl mc apply -f deployment.yaml -f service.yaml --all-clusters
  
  # Dry run to preview changes
  kubectl mc apply -f deployment.yaml --all-clusters --dry-run=client
  
  # Apply to specific namespace
  kubectl mc apply -f deployment.yaml -n production --all-clusters
  
  # Exclude certain clusters
  kubectl mc apply -f deployment.yaml --all-clusters --exclude=*-staging`,
		RunE: runApply,
	}

	// Apply-specific flags
	applyFiles []string
	dryRun     string
)

func init() {
	rootCmd.AddCommand(applyCmd)

	// Add cluster filtering flags (reuse from get/describe)
	applyCmd.Flags().StringSliceVar(&clustersFlag, "clusters", []string{}, "comma-separated list of cluster names or patterns")
	applyCmd.Flags().StringSliceVar(&excludeFlag, "exclude", []string{}, "comma-separated list of cluster names or patterns to exclude")
	applyCmd.Flags().BoolVar(&allClusters, "all-clusters", false, "target all clusters (explicit confirmation required for apply)")

	// Apply-specific flags
	applyCmd.Flags().StringSliceVarP(&applyFiles, "filename", "f", []string{}, "files to apply (required)")
	applyCmd.Flags().StringVar(&dryRun, "dry-run", "", "must be 'none', 'server', or 'client'. If client strategy, only print the object that would be sent, without sending it.")

	// Mark filename as required
	applyCmd.MarkFlagRequired("filename")
}

func runApply(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Validate that files are specified
	if len(applyFiles) == 0 {
		return fmt.Errorf("at least one file must be specified with -f/--filename")
	}

	// Default to all clusters if no cluster filtering specified
	if !allClusters && len(clustersFlag) == 0 {
		allClusters = true
	}

	// Get hub context
	hubContext, err := cmd.Flags().GetString("hub-context")
	if err != nil {
		return fmt.Errorf("failed to get hub-context flag: %w", err)
	}

	hubNamespace, err := cmd.Flags().GetString("hub-namespace")
	if err != nil {
		return fmt.Errorf("failed to get hub-namespace flag: %w", err)
	}

	// Create hub client
	hubClientFactory, err := client.NewFactory(hubContext, kubeConfigFlags)
	if err != nil {
		return fmt.Errorf("failed to create hub client factory: %w", err)
	}

	dynamicClient, err := hubClientFactory.DynamicClient()
	if err != nil {
		return fmt.Errorf("failed to create dynamic client for hub: %w", err)
	}

	// Create discovery client
	discoveryClient := discovery.NewClusterProfileDiscovery(dynamicClient, hubNamespace)

	// Discover clusters
	clusters, err := discoveryClient.ListClusters(ctx)
	if err != nil {
		return fmt.Errorf("failed to discover clusters: %w", err)
	}

	if len(clusters) == 0 {
		fmt.Fprintf(os.Stderr, "No clusters discovered from hub\n")
		return nil
	}

	fmt.Fprintf(os.Stderr, "Discovered %d cluster(s)\n", len(clusters))

	// Load kubeconfig mappings
	mappingManager, err := kubeconfig.NewManager("")
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig mappings: %w", err)
	}

	// Filter clusters based on flags
	filteredClusters := filterClusters(clusters, clustersFlag, excludeFlag)

	if len(filteredClusters) == 0 {
		return fmt.Errorf("no clusters match the specified filters")
	}

	// Show warning and confirm for non-dry-run applies
	if dryRun == "" {
		fmt.Fprintf(os.Stderr, "\n⚠️  WARNING: This will apply changes to %d cluster(s)\n", len(filteredClusters))
		fmt.Fprintf(os.Stderr, "Clusters: ")
		for i, c := range filteredClusters {
			if i > 0 {
				fmt.Fprintf(os.Stderr, ", ")
			}
			fmt.Fprintf(os.Stderr, "%s", c.Name)
		}
		fmt.Fprintf(os.Stderr, "\n\n")
	}

	// Get namespace flag
	namespace := ""
	if cmd.Flags().Changed("namespace") {
		namespace, _ = cmd.Flags().GetString("namespace")
	}

	// Create executor
	exec := executor.NewExecutor(mappingManager, kubeConfigFlags)

	// Execute apply across all clusters
	results, err := exec.Apply(ctx, filteredClusters, applyFiles, namespace, dryRun)
	if err != nil {
		return fmt.Errorf("failed to execute apply: %w", err)
	}

	// Aggregate and format results
	agg := aggregator.NewApplyAggregator(os.Stdout)
	if err := agg.AggregateApplyResults(results); err != nil {
		// Check if all clusters failed
		allFailed := true
		for _, result := range results.GetAllResults() {
			if result.Success {
				allFailed = false
				break
			}
		}

		if allFailed {
			return fmt.Errorf("all clusters failed")
		}

		// Some clusters succeeded, print warning but don't return error
		fmt.Fprintf(os.Stderr, "\nWarning: Some clusters failed\n")
	}

	return nil
}

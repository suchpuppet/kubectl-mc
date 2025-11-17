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
	// deleteCmd represents the delete command
	deleteCmd = &cobra.Command{
		Use:   "delete -f FILENAME",
		Short: "Delete resources across multiple clusters",
		Long: `Delete resources across all discovered clusters.
This command parallels kubectl delete, executing the operation across multiple
clusters simultaneously.

Examples:
  # Delete resources from all clusters
  kubectl mc delete -f deployment.yaml
  
  # Delete from specific clusters
  kubectl mc delete -f deployment.yaml --clusters=prod-*
  
  # Delete multiple files
  kubectl mc delete -f deployment.yaml -f service.yaml
  
  # Delete specific resource by name
  kubectl mc delete deployment nginx -n default
  kubectl mc delete pod nginx-* -n test
  
  # Exclude certain clusters
  kubectl mc delete -f deployment.yaml --exclude=*-staging`,
		RunE: runDelete,
	}

	// Delete-specific flags
	deleteFiles []string
)

func init() {
	rootCmd.AddCommand(deleteCmd)

	// Add cluster filtering flags (reuse from get/describe/apply)
	deleteCmd.Flags().StringSliceVar(&clustersFlag, "clusters", []string{}, "comma-separated list of cluster names or patterns")
	deleteCmd.Flags().StringSliceVar(&excludeFlag, "exclude", []string{}, "comma-separated list of cluster names or patterns to exclude")
	deleteCmd.Flags().BoolVar(&allClusters, "all-clusters", false, "target all clusters (defaults to true if no cluster filtering specified)")

	// Delete-specific flags
	deleteCmd.Flags().StringSliceVarP(&deleteFiles, "filename", "f", []string{}, "files containing resources to delete")
}

func runDelete(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Validate that either files or resource args are specified
	if len(deleteFiles) == 0 && len(args) == 0 {
		return fmt.Errorf("must specify either -f/--filename or resource type and name")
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

	// Show warning
	fmt.Fprintf(os.Stderr, "\n⚠️  WARNING: This will delete resources from %d cluster(s)\n", len(filteredClusters))
	fmt.Fprintf(os.Stderr, "Clusters: ")
	for i, c := range filteredClusters {
		if i > 0 {
			fmt.Fprintf(os.Stderr, ", ")
		}
		fmt.Fprintf(os.Stderr, "%s", c.Name)
	}
	fmt.Fprintf(os.Stderr, "\n\n")

	// Get namespace flag
	namespace := ""
	if cmd.Flags().Changed("namespace") {
		namespace, _ = cmd.Flags().GetString("namespace")
	}

	// Create executor
	exec := executor.NewExecutor(mappingManager, kubeConfigFlags)

	// Execute delete across all clusters
	var results *executor.AggregatedResults
	if len(deleteFiles) > 0 {
		// Delete by files
		results, err = exec.Delete(ctx, filteredClusters, deleteFiles, namespace, args)
	} else {
		// Delete by resource type/name
		results, err = exec.Delete(ctx, filteredClusters, nil, namespace, args)
	}
	if err != nil {
		return fmt.Errorf("failed to execute delete: %w", err)
	}

	// Aggregate and format results
	agg := aggregator.NewDeleteAggregator(os.Stdout)
	if err := agg.AggregateDeleteResults(results); err != nil {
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

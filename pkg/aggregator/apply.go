package aggregator

import (
	"fmt"
	"io"
	"sort"

	"github.com/suchpuppet/kubectl-mc/pkg/executor"
)

// ApplyAggregator handles the aggregation and output formatting for apply operations
type ApplyAggregator struct {
	writer io.Writer
}

// NewApplyAggregator creates a new ApplyAggregator
func NewApplyAggregator(writer io.Writer) *ApplyAggregator {
	return &ApplyAggregator{
		writer: writer,
	}
}

// AggregateApplyResults processes and displays the results from apply operations
func (a *ApplyAggregator) AggregateApplyResults(results *executor.AggregatedResults) error {
	if results == nil {
		return fmt.Errorf("no results to aggregate")
	}

	// Get all results
	allResults := results.GetAllResults()
	if len(allResults) == 0 {
		fmt.Fprintln(a.writer, "No results found")
		return nil
	}

	// Sort results by cluster name for consistent output
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].ClusterName < allResults[j].ClusterName
	})

	// Track success/failure counts
	successCount := 0
	failureCount := 0
	
	// Display results for each cluster
	for _, result := range allResults {
		fmt.Fprintf(a.writer, "\n")
		fmt.Fprintf(a.writer, "CLUSTER: %s\n", result.ClusterName)
		fmt.Fprintf(a.writer, "--------------------------------------------------------------------------------\n")

		if result.Success {
			successCount++
			// Show the output from kubectl apply
			fmt.Fprint(a.writer, result.Output)
		} else {
			failureCount++
			fmt.Fprintf(a.writer, "❌ ERROR: %v\n", result.Error)
		}

		fmt.Fprintf(a.writer, "\n")
	}

	// Print summary
	fmt.Fprintf(a.writer, "================================================================================\n")
	fmt.Fprintf(a.writer, "SUMMARY\n")
	fmt.Fprintf(a.writer, "--------------------------------------------------------------------------------\n")
	fmt.Fprintf(a.writer, "Total clusters: %d\n", len(allResults))
	fmt.Fprintf(a.writer, "Successful: %d ✅\n", successCount)
	fmt.Fprintf(a.writer, "Failed: %d ❌\n", failureCount)
	fmt.Fprintf(a.writer, "================================================================================\n")

	if failureCount > 0 {
		return fmt.Errorf("%d cluster(s) failed", failureCount)
	}

	return nil
}

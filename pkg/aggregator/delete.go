package aggregator

import (
	"fmt"
	"io"
	"sort"

	"github.com/suchpuppet/kubectl-mc/pkg/executor"
)

// DeleteAggregator handles the aggregation and output formatting for delete operations
type DeleteAggregator struct {
	writer io.Writer
}

// NewDeleteAggregator creates a new DeleteAggregator
func NewDeleteAggregator(writer io.Writer) *DeleteAggregator {
	return &DeleteAggregator{
		writer: writer,
	}
}

// AggregateDeleteResults processes and displays the results from delete operations
func (a *DeleteAggregator) AggregateDeleteResults(results *executor.AggregatedResults) error {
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
			// Show the output from kubectl delete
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

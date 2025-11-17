package aggregator

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/suchpuppet/kubectl-mc/pkg/executor"
)

func TestDeleteAggregator(t *testing.T) {
	tests := []struct {
		name           string
		results        *executor.AggregatedResults
		expectError    bool
		expectedOutput []string
	}{
		{
			name: "successful delete on all clusters",
			results: &executor.AggregatedResults{
				Results: []executor.ClusterResult{
					{
						ClusterName: "cluster1",
						Success:     true,
						Output:      "deployment.apps \"nginx\" deleted\n",
					},
					{
						ClusterName: "cluster2",
						Success:     true,
						Output:      "deployment.apps \"nginx\" deleted\n",
					},
				},
			},
			expectError: false,
			expectedOutput: []string{
				"CLUSTER: cluster1",
				"deployment.apps \"nginx\" deleted",
				"CLUSTER: cluster2",
				"Total clusters: 2",
				"Successful: 2 ✅",
				"Failed: 0 ❌",
			},
		},
		{
			name: "partial failure",
			results: &executor.AggregatedResults{
				Results: []executor.ClusterResult{
					{
						ClusterName: "cluster1",
						Success:     true,
						Output:      "deployment.apps \"nginx\" deleted\n",
					},
					{
						ClusterName: "cluster2",
						Success:     false,
						Error:       fmt.Errorf("resource not found"),
					},
				},
			},
			expectError: true,
			expectedOutput: []string{
				"CLUSTER: cluster1",
				"deployment.apps \"nginx\" deleted",
				"CLUSTER: cluster2",
				"❌ ERROR:",
				"Total clusters: 2",
				"Successful: 1 ✅",
				"Failed: 1 ❌",
			},
		},
		{
			name: "all failures",
			results: &executor.AggregatedResults{
				Results: []executor.ClusterResult{
					{
						ClusterName: "cluster1",
						Success:     false,
						Error:       fmt.Errorf("connection timeout"),
					},
					{
						ClusterName: "cluster2",
						Success:     false,
						Error:       fmt.Errorf("resource not found"),
					},
				},
			},
			expectError: true,
			expectedOutput: []string{
				"CLUSTER: cluster1",
				"❌ ERROR:",
				"CLUSTER: cluster2",
				"Total clusters: 2",
				"Successful: 0 ✅",
				"Failed: 2 ❌",
			},
		},
		{
			name: "sorted by cluster name",
			results: &executor.AggregatedResults{
				Results: []executor.ClusterResult{
					{
						ClusterName: "zebra-cluster",
						Success:     true,
						Output:      "pod \"test\" deleted\n",
					},
					{
						ClusterName: "alpha-cluster",
						Success:     true,
						Output:      "pod \"test\" deleted\n",
					},
				},
			},
			expectError: false,
			expectedOutput: []string{
				"CLUSTER: alpha-cluster",
				"CLUSTER: zebra-cluster",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			agg := NewDeleteAggregator(buf)

			err := agg.AggregateDeleteResults(tt.results)

			if tt.expectError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			output := buf.String()
			for _, expected := range tt.expectedOutput {
				if !strings.Contains(output, expected) {
					t.Errorf("output missing expected string: %q\nGot:\n%s", expected, output)
				}
			}
		})
	}
}

func TestDeleteAggregatorNilResults(t *testing.T) {
	buf := &bytes.Buffer{}
	agg := NewDeleteAggregator(buf)

	err := agg.AggregateDeleteResults(nil)
	if err == nil {
		t.Error("expected error for nil results")
	}
}

func TestDeleteAggregatorEmptyResults(t *testing.T) {
	buf := &bytes.Buffer{}
	agg := NewDeleteAggregator(buf)

	results := &executor.AggregatedResults{
		Results: []executor.ClusterResult{},
	}

	err := agg.AggregateDeleteResults(results)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No results found") {
		t.Errorf("expected 'No results found' in output, got: %s", output)
	}
}

func TestDeleteAggregatorMultipleFiles(t *testing.T) {
	buf := &bytes.Buffer{}
	agg := NewDeleteAggregator(buf)

	results := &executor.AggregatedResults{
		Results: []executor.ClusterResult{
			{
				ClusterName: "prod-cluster",
				Success:     true,
				Output:      "deployment.apps \"nginx\" deleted\nservice \"nginx\" deleted\n",
			},
		},
	}

	err := agg.AggregateDeleteResults(results)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "deployment.apps \"nginx\" deleted") {
		t.Error("missing deployment deletion in output")
	}
	if !strings.Contains(output, "service \"nginx\" deleted") {
		t.Error("missing service deletion in output")
	}
}

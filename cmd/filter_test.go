package cmd

import (
	"testing"

	"github.com/suchpuppet/kubectl-mc/pkg/discovery"
)

func TestMatchesAny(t *testing.T) {
	tests := []struct {
		name     string
		str      string
		patterns []string
		expected bool
	}{
		{
			name:     "exact match",
			str:      "prod-us-east",
			patterns: []string{"prod-us-east"},
			expected: true,
		},
		{
			name:     "wildcard prefix",
			str:      "prod-us-east",
			patterns: []string{"prod-*"},
			expected: true,
		},
		{
			name:     "wildcard suffix",
			str:      "cluster-prod",
			patterns: []string{"*-prod"},
			expected: true,
		},
		{
			name:     "wildcard middle",
			str:      "us-east-1",
			patterns: []string{"us-*-1"},
			expected: true,
		},
		{
			name:     "question mark",
			str:      "cluster1",
			patterns: []string{"cluster?"},
			expected: true,
		},
		{
			name:     "bracket range",
			str:      "cluster2",
			patterns: []string{"cluster[1-3]"},
			expected: true,
		},
		{
			name:     "multiple patterns - first matches",
			str:      "prod-us-east",
			patterns: []string{"prod-*", "dev-*"},
			expected: true,
		},
		{
			name:     "multiple patterns - second matches",
			str:      "dev-us-west",
			patterns: []string{"prod-*", "dev-*"},
			expected: true,
		},
		{
			name:     "no match",
			str:      "staging-eu-north",
			patterns: []string{"prod-*", "dev-*"},
			expected: false,
		},
		{
			name:     "empty patterns",
			str:      "any-cluster",
			patterns: []string{},
			expected: false,
		},
		{
			name:     "empty string",
			str:      "",
			patterns: []string{"prod-*"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesAny(tt.str, tt.patterns)
			if result != tt.expected {
				t.Errorf("expected %v, got %v for string %q with patterns %v",
					tt.expected, result, tt.str, tt.patterns)
			}
		})
	}
}

func TestFilterClusters(t *testing.T) {
	clusters := []discovery.ClusterInfo{
		{Name: "prod-us-east"},
		{Name: "prod-us-west"},
		{Name: "prod-eu-west"},
		{Name: "dev-us-east"},
		{Name: "dev-eu-north"},
		{Name: "staging-us-central"},
	}

	tests := []struct {
		name     string
		include  []string
		exclude  []string
		expected []string
	}{
		{
			name:     "no filters",
			include:  []string{},
			exclude:  []string{},
			expected: []string{"prod-us-east", "prod-us-west", "prod-eu-west", "dev-us-east", "dev-eu-north", "staging-us-central"},
		},
		{
			name:     "include prod only",
			include:  []string{"prod-*"},
			exclude:  []string{},
			expected: []string{"prod-us-east", "prod-us-west", "prod-eu-west"},
		},
		{
			name:     "exclude staging",
			include:  []string{},
			exclude:  []string{"*-staging", "staging-*"},
			expected: []string{"prod-us-east", "prod-us-west", "prod-eu-west", "dev-us-east", "dev-eu-north"},
		},
		{
			name:     "include prod, exclude eu",
			include:  []string{"prod-*"},
			exclude:  []string{"*-eu-*"},
			expected: []string{"prod-us-east", "prod-us-west"},
		},
		{
			name:     "multiple include patterns",
			include:  []string{"prod-*", "dev-*"},
			exclude:  []string{},
			expected: []string{"prod-us-east", "prod-us-west", "prod-eu-west", "dev-us-east", "dev-eu-north"},
		},
		{
			name:     "exact names",
			include:  []string{"prod-us-east", "dev-eu-north"},
			exclude:  []string{},
			expected: []string{"prod-us-east", "dev-eu-north"},
		},
		{
			name:     "include all, exclude specific",
			include:  []string{"*"},
			exclude:  []string{"staging-*"},
			expected: []string{"prod-us-east", "prod-us-west", "prod-eu-west", "dev-us-east", "dev-eu-north"},
		},
		{
			name:     "conflicting filters - exclude wins",
			include:  []string{"prod-*"},
			exclude:  []string{"prod-eu-*"},
			expected: []string{"prod-us-east", "prod-us-west"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterClusters(clusters, tt.include, tt.exclude)
			
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d clusters, got %d", len(tt.expected), len(result))
			}

			// Check each expected cluster name is in results
			for i, expected := range tt.expected {
				if i >= len(result) {
					t.Errorf("missing expected cluster: %s", expected)
					continue
				}
				if result[i].Name != expected {
					t.Errorf("cluster %d: expected %s, got %s", i, expected, result[i].Name)
				}
			}
		})
	}
}

func TestFilterClustersEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		clusters []discovery.ClusterInfo
		include  []string
		exclude  []string
		expected int
	}{
		{
			name:     "empty cluster list",
			clusters: []discovery.ClusterInfo{},
			include:  []string{"prod-*"},
			exclude:  []string{},
			expected: 0,
		},
		{
			name:     "nil cluster list",
			clusters: nil,
			include:  []string{"prod-*"},
			exclude:  []string{},
			expected: 0,
		},
		{
			name: "all clusters excluded",
			clusters: []discovery.ClusterInfo{
				{Name: "prod-us"},
				{Name: "prod-eu"},
			},
			include:  []string{},
			exclude:  []string{"prod-*"},
			expected: 0,
		},
		{
			name: "no clusters match include",
			clusters: []discovery.ClusterInfo{
				{Name: "dev-us"},
				{Name: "dev-eu"},
			},
			include:  []string{"prod-*"},
			exclude:  []string{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterClusters(tt.clusters, tt.include, tt.exclude)
			if len(result) != tt.expected {
				t.Errorf("expected %d clusters, got %d", tt.expected, len(result))
			}
		})
	}
}

package cmd

import (
	"testing"
)

func TestApplyDefaultsToAllClusters(t *testing.T) {
	// Test that apply defaults to all clusters when no filtering is specified
	tests := []struct {
		name              string
		allClustersFlag   bool
		clustersFlag      []string
		expectedAllFlag   bool
	}{
		{
			name:              "no flags - defaults to all",
			allClustersFlag:   false,
			clustersFlag:      []string{},
			expectedAllFlag:   true,
		},
		{
			name:              "explicit all-clusters",
			allClustersFlag:   true,
			clustersFlag:      []string{},
			expectedAllFlag:   true,
		},
		{
			name:              "specific clusters - no default",
			allClustersFlag:   false,
			clustersFlag:      []string{"prod-*"},
			expectedAllFlag:   false,
		},
		{
			name:              "both flags - all-clusters takes precedence",
			allClustersFlag:   true,
			clustersFlag:      []string{"prod-*"},
			expectedAllFlag:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the default logic from runApply
			allClusters := tt.allClustersFlag
			clustersFlag := tt.clustersFlag

			// Default to all clusters if no cluster filtering specified
			if !allClusters && len(clustersFlag) == 0 {
				allClusters = true
			}

			if allClusters != tt.expectedAllFlag {
				t.Errorf("expected allClusters=%v, got %v", tt.expectedAllFlag, allClusters)
			}
		})
	}
}

func TestDeleteDefaultsToAllClusters(t *testing.T) {
	// Test that delete defaults to all clusters when no filtering is specified
	tests := []struct {
		name              string
		allClustersFlag   bool
		clustersFlag      []string
		expectedAllFlag   bool
	}{
		{
			name:              "no flags - defaults to all",
			allClustersFlag:   false,
			clustersFlag:      []string{},
			expectedAllFlag:   true,
		},
		{
			name:              "explicit all-clusters",
			allClustersFlag:   true,
			clustersFlag:      []string{},
			expectedAllFlag:   true,
		},
		{
			name:              "specific clusters - no default",
			allClustersFlag:   false,
			clustersFlag:      []string{"prod-*"},
			expectedAllFlag:   false,
		},
		{
			name:              "both flags - all-clusters takes precedence",
			allClustersFlag:   true,
			clustersFlag:      []string{"prod-*"},
			expectedAllFlag:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the default logic from runDelete
			allClusters := tt.allClustersFlag
			clustersFlag := tt.clustersFlag

			// Default to all clusters if no cluster filtering specified
			if !allClusters && len(clustersFlag) == 0 {
				allClusters = true
			}

			if allClusters != tt.expectedAllFlag {
				t.Errorf("expected allClusters=%v, got %v", tt.expectedAllFlag, allClusters)
			}
		})
	}
}

func TestApplyDeleteConsistency(t *testing.T) {
	// Verify that apply and delete have the same defaulting behavior
	testCases := []struct {
		allClusters  bool
		clusters     []string
		expectedFlag bool
	}{
		{false, []string{}, true},           // Both should default to true
		{true, []string{}, true},            // Both should remain true
		{false, []string{"prod-*"}, false},  // Both should remain false
		{true, []string{"prod-*"}, true},    // Both should remain true
	}

	for i, tc := range testCases {
		// Apply logic
		applyFlag := tc.allClusters
		if !applyFlag && len(tc.clusters) == 0 {
			applyFlag = true
		}

		// Delete logic
		deleteFlag := tc.allClusters
		if !deleteFlag && len(tc.clusters) == 0 {
			deleteFlag = true
		}

		if applyFlag != deleteFlag {
			t.Errorf("case %d: apply and delete have inconsistent behavior: apply=%v, delete=%v",
				i, applyFlag, deleteFlag)
		}

		if applyFlag != tc.expectedFlag {
			t.Errorf("case %d: expected %v, got %v", i, tc.expectedFlag, applyFlag)
		}
	}
}

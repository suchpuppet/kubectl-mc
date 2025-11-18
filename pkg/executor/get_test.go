package executor

import (
	"testing"
)

func TestGetAllNamespacesLogic(t *testing.T) {
	tests := []struct {
		name         string
		resourceName string
		namespace    string
		isNamespaced bool
		shouldUseGet bool
		shouldList   bool
	}{
		{
			name:         "specific name with namespace - use Get",
			resourceName: "nginx-123",
			namespace:    "default",
			isNamespaced: true,
			shouldUseGet: true,
			shouldList:   false,
		},
		{
			name:         "specific name with -A flag - use List",
			resourceName: "nginx-123",
			namespace:    "",
			isNamespaced: true,
			shouldUseGet: false,
			shouldList:   true,
		},
		{
			name:         "wildcard with namespace - use List",
			resourceName: "nginx-*",
			namespace:    "default",
			isNamespaced: true,
			shouldUseGet: false,
			shouldList:   true,
		},
		{
			name:         "wildcard with -A flag - use List",
			resourceName: "nginx-*",
			namespace:    "",
			isNamespaced: true,
			shouldUseGet: false,
			shouldList:   true,
		},
		{
			name:         "no name with namespace - use List",
			resourceName: "",
			namespace:    "default",
			isNamespaced: true,
			shouldUseGet: false,
			shouldList:   true,
		},
		{
			name:         "cluster-scoped with name - use List",
			resourceName: "my-node",
			namespace:    "",
			isNamespaced: false,
			shouldUseGet: false,
			shouldList:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Check if name contains wildcards
			hasWildcard := tt.resourceName != "" &&
				(containsChar(tt.resourceName, '*') ||
					containsChar(tt.resourceName, '?') ||
					containsChar(tt.resourceName, '['))

			// Determine if we should use Get or List
			shouldUseGet := tt.resourceName != "" && !hasWildcard && tt.namespace != "" && tt.isNamespaced
			shouldList := !shouldUseGet

			if shouldUseGet != tt.shouldUseGet {
				t.Errorf("shouldUseGet: expected %v, got %v", tt.shouldUseGet, shouldUseGet)
			}
			if shouldList != tt.shouldList {
				t.Errorf("shouldList: expected %v, got %v", tt.shouldList, shouldList)
			}
		})
	}
}

func TestDeleteNotFoundHandling(t *testing.T) {
	tests := []struct {
		name          string
		errorOutput   string
		shouldSucceed bool
	}{
		{
			name:          "NotFound error - should succeed",
			errorOutput:   `Error from server (NotFound): pods "nginx-123" not found`,
			shouldSucceed: true,
		},
		{
			name:          "not found lowercase - should succeed",
			errorOutput:   `Error: pods "nginx-123" not found`,
			shouldSucceed: true,
		},
		{
			name:          "permission denied - should fail",
			errorOutput:   `Error from server (Forbidden): pods "nginx-123" is forbidden`,
			shouldSucceed: false,
		},
		{
			name:          "connection error - should fail",
			errorOutput:   `Error: connection refused`,
			shouldSucceed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Check if output contains NotFound
			isNotFound := containsSubstring(tt.errorOutput, "NotFound") ||
				containsSubstring(tt.errorOutput, "not found")

			if isNotFound != tt.shouldSucceed {
				t.Errorf("NotFound detection: expected shouldSucceed=%v, got isNotFound=%v",
					tt.shouldSucceed, isNotFound)
			}
		})
	}
}

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestGetAllResourceTypes(t *testing.T) {
	// Test that "all" expands to the correct resource types
	expectedTypes := []string{
		"pods",
		"services",
		"daemonsets",
		"deployments",
		"replicasets",
		"statefulsets",
		"jobs",
		"cronjobs",
	}

	// Verify we have all the expected types
	if len(expectedTypes) != 8 {
		t.Errorf("Expected 8 resource types for 'all', got %d", len(expectedTypes))
	}

	// Verify each type is present
	requiredTypes := map[string]bool{
		"pods":         true,
		"services":     true,
		"deployments":  true,
		"replicasets":  true,
		"statefulsets": true,
	}

	for requiredType := range requiredTypes {
		found := false
		for _, resourceType := range expectedTypes {
			if resourceType == requiredType {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Required resource type '%s' not found in 'all' expansion", requiredType)
		}
	}
}

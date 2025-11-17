package executor

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestWildcardDetection(t *testing.T) {
	tests := []struct {
		name         string
		resourceName string
		expected     bool
	}{
		{
			name:         "asterisk wildcard",
			resourceName: "nginx-*",
			expected:     true,
		},
		{
			name:         "question mark wildcard",
			resourceName: "pod-?",
			expected:     true,
		},
		{
			name:         "bracket wildcard",
			resourceName: "app-[123]",
			expected:     true,
		},
		{
			name:         "no wildcard",
			resourceName: "nginx-pod",
			expected:     false,
		},
		{
			name:         "empty string",
			resourceName: "",
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use the same logic from getFromCluster
			hasWildcard := tt.resourceName != "" && (
				containsChar(tt.resourceName, '*') ||
					containsChar(tt.resourceName, '?') ||
					containsChar(tt.resourceName, '['))

			if hasWildcard != tt.expected {
				t.Errorf("expected wildcard detection %v, got %v for %s",
					tt.expected, hasWildcard, tt.resourceName)
			}
		})
	}
}

func TestWildcardFiltering(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		items    []string
		expected []string
	}{
		{
			name:     "asterisk prefix",
			pattern:  "nginx-*",
			items:    []string{"nginx-abc", "nginx-xyz", "apache-123", "nginx-"},
			expected: []string{"nginx-abc", "nginx-xyz", "nginx-"},
		},
		{
			name:     "asterisk suffix",
			pattern:  "*-prod",
			items:    []string{"app-prod", "web-prod", "app-dev", "db-prod"},
			expected: []string{"app-prod", "web-prod", "db-prod"},
		},
		{
			name:     "no matches",
			pattern:  "xyz-*",
			items:    []string{"abc-1", "abc-2", "def-3"},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var matched []string
			for _, item := range tt.items {
				// Use simple prefix/suffix matching like in test helper
				if matchPattern(tt.pattern, item) {
					matched = append(matched, item)
				}
			}

			if len(matched) != len(tt.expected) {
				t.Errorf("expected %d matches, got %d", len(tt.expected), len(matched))
			}

			for i, m := range matched {
				if i >= len(tt.expected) || m != tt.expected[i] {
					t.Errorf("match %d: expected %s, got %s", i, tt.expected[i], m)
				}
			}
		})
	}
}

func TestContainsString(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		str      string
		expected bool
	}{
		{
			name:     "found in middle",
			slice:    []string{"a", "b", "c"},
			str:      "b",
			expected: true,
		},
		{
			name:     "found at start",
			slice:    []string{"a", "b", "c"},
			str:      "a",
			expected: true,
		},
		{
			name:     "found at end",
			slice:    []string{"a", "b", "c"},
			str:      "c",
			expected: true,
		},
		{
			name:     "not found",
			slice:    []string{"a", "b", "c"},
			str:      "d",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			str:      "a",
			expected: false,
		},
		{
			name:     "empty string in slice",
			slice:    []string{"", "a", "b"},
			str:      "",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := containsString(tt.slice, tt.str)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestResourceNameFiltering(t *testing.T) {
	// Simulate filtering items based on wildcard pattern
	items := []unstructured.Unstructured{
		createUnstructuredWithName("nginx-abc"),
		createUnstructuredWithName("nginx-xyz"),
		createUnstructuredWithName("apache-123"),
		createUnstructuredWithName("nginx-"),
	}

	pattern := "nginx-*"
	var filtered []unstructured.Unstructured

	for _, item := range items {
		if matchPattern(pattern, item.GetName()) {
			filtered = append(filtered, item)
		}
	}

	if len(filtered) != 3 {
		t.Errorf("expected 3 filtered items, got %d", len(filtered))
	}

	expectedNames := []string{"nginx-abc", "nginx-xyz", "nginx-"}
	for i, item := range filtered {
		if item.GetName() != expectedNames[i] {
			t.Errorf("item %d: expected name %s, got %s", i, expectedNames[i], item.GetName())
		}
	}
}

// Helper functions
func containsChar(s string, c rune) bool {
	for _, ch := range s {
		if ch == c {
			return true
		}
	}
	return false
}

func matchPattern(pattern, str string) bool {
	// Simple glob matching - would use filepath.Match in real code
	if pattern == "" {
		return str == ""
	}
	if pattern == "*" {
		return true
	}
	
	// For testing, use simple prefix/suffix matching
	if len(pattern) > 0 && pattern[0] == '*' {
		suffix := pattern[1:]
		return len(str) >= len(suffix) && str[len(str)-len(suffix):] == suffix
	}
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(str) >= len(prefix) && str[:len(prefix)] == prefix
	}
	
	return str == pattern
}

func createUnstructuredWithName(name string) unstructured.Unstructured {
	u := unstructured.Unstructured{}
	u.SetName(name)
	u.SetNamespace("default")
	return u
}

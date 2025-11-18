package aggregator

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		obj      unstructured.Unstructured
		expected string
	}{
		{
			name:     "object with no creation timestamp",
			obj:      createObjectWithoutTimestamp(),
			expected: noneValue,
		},
		{
			name:     "object 5 seconds old",
			obj:      createObjectWithTimestamp(now.Add(-5 * time.Second)),
			expected: "5s",
		},
		{
			name:     "object 45 seconds old",
			obj:      createObjectWithTimestamp(now.Add(-45 * time.Second)),
			expected: "45s",
		},
		{
			name:     "object 2 minutes old",
			obj:      createObjectWithTimestamp(now.Add(-2 * time.Minute)),
			expected: "2m",
		},
		{
			name:     "object 90 seconds old",
			obj:      createObjectWithTimestamp(now.Add(-90 * time.Second)),
			expected: "1m",
		},
		{
			name:     "object 2 hours old",
			obj:      createObjectWithTimestamp(now.Add(-2 * time.Hour)),
			expected: "2h",
		},
		{
			name:     "object 90 minutes old",
			obj:      createObjectWithTimestamp(now.Add(-90 * time.Minute)),
			expected: "1h",
		},
		{
			name:     "object 3 days old",
			obj:      createObjectWithTimestamp(now.Add(-3 * 24 * time.Hour)),
			expected: "3d",
		},
		{
			name:     "object 36 hours old",
			obj:      createObjectWithTimestamp(now.Add(-36 * time.Hour)),
			expected: "1d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateAge(tt.obj)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "0 seconds",
			duration: 0,
			expected: "0s",
		},
		{
			name:     "5 seconds",
			duration: 5 * time.Second,
			expected: "5s",
		},
		{
			name:     "59 seconds",
			duration: 59 * time.Second,
			expected: "59s",
		},
		{
			name:     "1 minute",
			duration: 60 * time.Second,
			expected: "1m",
		},
		{
			name:     "5 minutes",
			duration: 5 * time.Minute,
			expected: "5m",
		},
		{
			name:     "59 minutes",
			duration: 59 * time.Minute,
			expected: "59m",
		},
		{
			name:     "1 hour",
			duration: 60 * time.Minute,
			expected: "1h",
		},
		{
			name:     "12 hours",
			duration: 12 * time.Hour,
			expected: "12h",
		},
		{
			name:     "23 hours",
			duration: 23 * time.Hour,
			expected: "23h",
		},
		{
			name:     "1 day",
			duration: 24 * time.Hour,
			expected: "1d",
		},
		{
			name:     "7 days",
			duration: 7 * 24 * time.Hour,
			expected: "7d",
		},
		{
			name:     "365 days",
			duration: 365 * 24 * time.Hour,
			expected: "365d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestFormatDurationBoundaries(t *testing.T) {
	// Test boundary conditions
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "just under 1 minute",
			duration: 59*time.Second + 999*time.Millisecond,
			expected: "59s",
		},
		{
			name:     "exactly 1 minute",
			duration: 60 * time.Second,
			expected: "1m",
		},
		{
			name:     "just over 1 minute",
			duration: 60*time.Second + 1*time.Millisecond,
			expected: "1m",
		},
		{
			name:     "just under 1 hour",
			duration: 59*time.Minute + 59*time.Second,
			expected: "59m",
		},
		{
			name:     "exactly 1 hour",
			duration: 60 * time.Minute,
			expected: "1h",
		},
		{
			name:     "just under 1 day",
			duration: 23*time.Hour + 59*time.Minute,
			expected: "23h",
		},
		{
			name:     "exactly 1 day",
			duration: 24 * time.Hour,
			expected: "1d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

// Helper functions
func createObjectWithoutTimestamp() unstructured.Unstructured {
	obj := unstructured.Unstructured{}
	obj.SetName("test-object")
	obj.SetNamespace("default")
	return obj
}

func createObjectWithTimestamp(t time.Time) unstructured.Unstructured {
	obj := unstructured.Unstructured{}
	obj.SetName("test-object")
	obj.SetNamespace("default")
	obj.SetCreationTimestamp(metav1.Time{Time: t})
	return obj
}

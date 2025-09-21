package main

import (
	"os"
	"testing"
)

// Test temperature parsing and threshold logic
func TestCheckTempsBelowThreshold(t *testing.T) {
	// Set threshold env var
	os.Setenv("SERVER_TEMP_THRESHOLD", "70.0")

	// This output should be BELOW threshold
	output := "temp1:        +17.9°C  (high = +70.0°C)"

	// Capture logs with testing
	checkTemps(output)
	// Expect: no crash, no notification pushed
}

func TestCheckTempsAboveThreshold(t *testing.T) {
	// Set threshold env var
	os.Setenv("SERVER_TEMP_THRESHOLD", "15.0")

	// This output should be ABOVE threshold
	output := "temp1:        +17.9°C  (high = +70.0°C)"

	// Capture logs with testing
	// Since toast.Notification.Push() actually tries to fire a real notification,
	// in production we’d mock this out. For now, just make sure it runs.
	checkTemps(output)
}

// Edge case: invalid float in env var
func TestCheckTempsInvalidThreshold(t *testing.T) {
	os.Setenv("SERVER_TEMP_THRESHOLD", "not-a-float")

	output := "temp1:        +17.9°C  (high = +70.0°C)"
	checkTemps(output)
	// Expect: prints error but doesn’t panic
}

// Edge case: missing threshold env var
func TestCheckTempsNoThreshold(t *testing.T) {
	os.Unsetenv("SERVER_TEMP_THRESHOLD")

	output := "temp1:        +17.9°C  (high = +70.0°C)"
	checkTemps(output)
	// Expect: prints missing env var warning
}

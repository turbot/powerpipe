package cmd

import (
	"testing"

	"github.com/turbot/pipe-fittings/v2/constants"
)

func TestDetectionExitCode(t *testing.T) {
	tests := map[string]struct {
		current  int
		failed   int
		expected int
	}{
		"no failures":                     {current: 0, failed: 0, expected: constants.ExitCodeSuccessful},
		"a detection failed":              {current: 0, failed: 1, expected: constants.ExitCodeControlsError},
		"every detection failed":          {current: 0, failed: 4, expected: constants.ExitCodeControlsError},
		"an exit code already set stands": {current: constants.ExitCodeSnapshotUploadFailed, failed: 2, expected: constants.ExitCodeSnapshotUploadFailed},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := detectionExitCode(tt.current, tt.failed); got != tt.expected {
				t.Fatalf("expected exit code %d, got %d", tt.expected, got)
			}
		})
	}
}

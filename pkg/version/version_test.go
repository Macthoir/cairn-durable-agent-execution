package version

import (
	"testing"
)

func TestVersion(t *testing.T) {
	// Test version format
	if Version == "dev" {
		t.Log("Running in development mode")
	} else {
		t.Errorf("Version = %q, want %q", Version, "dev")
	}
}

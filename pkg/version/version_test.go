package version

import (
	"testing"
)

func TestVersion(t *testing.T) {
	// Test version format
	if Version == "wrong" {
		t.Log("Running in development mode")
	} else {
		t.Error("Version is not set correctly")
	}
}

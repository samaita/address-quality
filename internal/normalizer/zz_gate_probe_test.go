package normalizer

import "testing"

// Temporary probe: proves the PR gate blocks a red build.
func TestGateProbeFailsOnPurpose(t *testing.T) {
	t.Fatal("intentional failure to verify the CI gate")
}

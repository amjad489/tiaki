package checks

import (
	"testing"

	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/controls"
)

// TestAllChecksMapToKnownControls is the guardrail that keeps reports honest:
// a check must never reference a control ID that is absent from the versioned
// catalog, which would silently drop the mapping from the report.
func TestAllChecksMapToKnownControls(t *testing.T) {
	all := check.All()
	if len(all) == 0 {
		t.Fatal("no checks registered — did the checks package fail to init?")
	}
	for _, c := range all {
		if missing := controls.Validate(c.ControlIDs()...); len(missing) > 0 {
			t.Errorf("check %q references unknown control(s): %v", c.ID(), missing)
		}
		if len(c.ControlIDs()) == 0 {
			t.Errorf("check %q maps to no controls", c.ID())
		}
	}
}

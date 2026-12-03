package commands

import (
	"testing"

	"github.com/basecamp/cli/output"
)

func TestDateAttrApply(t *testing.T) {
	t.Run("sends a valid date", func(t *testing.T) {
		body := map[string]any{}

		if err := (dateAttr{value: "2026-12-20"}).apply(body, "target_date", "target"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if body["target_date"] != "2026-12-20" {
			t.Errorf("expected target_date 2026-12-20, got %v", body["target_date"])
		}
	})

	t.Run("sends null when cleared", func(t *testing.T) {
		body := map[string]any{}

		if err := (dateAttr{clear: true}).apply(body, "target_date", "target"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		value, present := body["target_date"]
		if !present || value != nil {
			t.Errorf("expected target_date to be null, got %v (present=%v)", value, present)
		}
	})

	t.Run("leaves the body alone when unset", func(t *testing.T) {
		body := map[string]any{}

		if err := (dateAttr{}).apply(body, "target_date", "target"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, present := body["target_date"]; present {
			t.Error("expected no target_date key")
		}
	})

	t.Run("rejects a malformed date", func(t *testing.T) {
		err := (dateAttr{value: "20/12/2026"}).apply(map[string]any{}, "target_date", "target")

		assertUsageError(t, err)
	})

	t.Run("rejects a date together with its clearing flag", func(t *testing.T) {
		err := (dateAttr{value: "2026-12-20", clear: true}).apply(map[string]any{}, "target_date", "target")

		assertUsageError(t, err)
	})
}

func assertUsageError(t *testing.T, err error) {
	t.Helper()
	e, ok := err.(*output.Error)
	if !ok || e.Code != output.CodeUsage {
		t.Fatalf("expected a usage error, got %v", err)
	}
}

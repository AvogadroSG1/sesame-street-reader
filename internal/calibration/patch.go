package calibration

import (
	"fmt"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// BuildUserPreferencesPatch builds a set-only User Preferences patch for the
// selected proposed leaves and overlays it onto a copy of existing values,
// preserving all untouched, omitted, unavailable, and deselected leaves.
func BuildUserPreferencesPatch(res Result, selected []string, existing map[string]any) (patch map[string]any, merged map[string]any, err error) {
	merged = make(map[string]any, len(existing)+len(selected))
	for key, val := range existing {
		merged[key] = val
	}

	patch = make(map[string]any, len(selected))
	seen := make(map[string]struct{}, len(selected))
	for _, key := range selected {
		metric, ok := preferences.Lookup(key)
		if !ok {
			return nil, nil, fmt.Errorf("unknown target %q", key)
		}
		if _, dup := seen[key]; dup {
			return nil, nil, fmt.Errorf("duplicate selected target %q", key)
		}
		seen[key] = struct{}{}

		outcome, ok := res.Leaf(key)
		if !ok || outcome.State != StateProposed {
			return nil, nil, fmt.Errorf("target %q is not proposed (state=%q)", key, outcome.State)
		}
		if err := validateStoredTarget(metric, outcome.Value); err != nil {
			return nil, nil, err
		}

		patch[key] = outcome.Value
		merged[key] = outcome.Value
	}

	if len(patch) > 0 {
		if _, err := preferences.NewEdit(patch, nil); err != nil {
			return nil, nil, err
		}
	}

	return patch, merged, nil
}

func validateStoredTarget(metric preferences.Metric, raw any) error {
	if metric.Integer {
		n, ok := raw.(int64)
		if !ok {
			return fmt.Errorf("%s: proposed integer target has unexpected type %T", metric.Key, raw)
		}
		if n < 0 {
			return fmt.Errorf("%s: integer target %d must be non-negative", metric.Key, n)
		}
		return validateSchemaInt64(metric, n)
	}

	v, ok := raw.(float64)
	if !ok {
		return fmt.Errorf("%s: proposed float target has unexpected type %T", metric.Key, raw)
	}
	return validateSchemaFloat(metric, v)
}

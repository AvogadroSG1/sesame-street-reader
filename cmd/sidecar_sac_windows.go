//go:build windows

package cmd

import "golang.org/x/sys/windows/registry"

// smartAppControlKey and smartAppControlValue locate the Smart App Control
// state: 0 is Off, 1 is On, and 2 is Evaluation.
const (
	smartAppControlKey   = `SYSTEM\CurrentControlSet\Control\CI\Policy`
	smartAppControlValue = "VerifiedAndReputablePolicyState"
)

// readSmartAppControlState reads the Smart App Control state from the registry.
func readSmartAppControlState() (uint64, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, smartAppControlKey, registry.QUERY_VALUE)
	if err != nil {
		return 0, err
	}
	defer func() { _ = key.Close() }()
	value, _, err := key.GetIntegerValue(smartAppControlValue)
	if err != nil {
		return 0, err
	}
	return value, nil
}

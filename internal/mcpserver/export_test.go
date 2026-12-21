package mcpserver

import (
	"fmt"
	"reflect"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// SetFaultHookForTest installs a hook that runs at the start of the
// measurement steps that follow the source checks, and returns the restore.
func SetFaultHookForTest(hook func(hostenv.Env)) (restore func()) {
	previous := faultHook
	faultHook = hook
	return func() { faultHook = previous }
}

// ResolveSelectorsForTest resolves selectors against a Document of count
// Sections titled "Heading <n>". The Section type is unexported, so it is built
// by reflection.
func ResolveSelectorsForTest(count int, selectors []Selector) ([]int, error) {
	var payload measure.Payload
	sections := reflect.MakeSlice(reflect.TypeOf(payload.Sections), count, count)
	for i := 0; i < count; i++ {
		sections.Index(i).FieldByName("Title").SetString(fmt.Sprintf("Heading %d", i))
	}
	reflect.ValueOf(&payload).Elem().FieldByName("Sections").Set(sections)
	return resolveSelectors(shape{}, payload, selectors)
}

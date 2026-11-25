package eq_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/eq"
)

const patchKey = "PATCH%EQ"
const systemKey = "SYSTEM%EQ"

func openFixture(t *testing.T, key string) (map[string][]string, *eq.Editor) {
	t.Helper()
	data := record(key)
	open := eq.OpenPatch
	if key == systemKey {
		open = eq.OpenSystem
	}
	editor, err := open(data)
	if err != nil {
		t.Fatal(err)
	}
	return data, editor
}

func requireValue(t *testing.T, editor *eq.Editor, ch eq.Channel, p eq.Parameter, want float64) {
	t.Helper()
	got, err := editor.Value(ch, p)
	if err != nil || got != want {
		t.Fatalf("channel %d parameter %d: got %g, %v; want %g", ch, p, got, err, want)
	}
}

func record(key string) map[string][]string {
	a := strings.Fields("00 00 14 14 14 0E 01 14 17 01 14 14 14 14 14 14 14 14 14 14 14 14 fa")
	b := slices.Clone(a)
	b[len(b)-1] = "fb"
	return map[string][]string{key: {"00", "fc"}, key + "_A": a, key + "_B": b, "unknown": {"ff"}}
}

func clone(record map[string][]string) map[string][]string {
	result := maps.Clone(record)
	for k, v := range result {
		result[k] = slices.Clone(v)
	}
	return result
}

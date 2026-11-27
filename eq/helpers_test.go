package eq_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/eq"
)

func decodeFixture(t *testing.T, key alb.BlockKey) (map[alb.BlockKey][]string, *eq.Block) {
	t.Helper()
	data := record(key)
	decode := eq.Decode
	if key == eq.SystemBlockKey {
		decode = eq.DecodeSystem
	}
	block, err := decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return data, &block
}

func requireValue(t *testing.T, block *eq.Block, ch eq.Channel, p eq.Parameter, want float64) {
	t.Helper()
	got, err := block.Value(ch, p)
	if err != nil || got != want {
		t.Fatalf("channel %d parameter %d: got %g, %v; want %g", ch, p, got, err, want)
	}
}

func record(key alb.BlockKey) map[alb.BlockKey][]string {
	a := strings.Fields("00 00 14 14 14 0E 01 14 17 01 14 14 14 14 14 14 14 14 14 14 14 14 fa")
	b := slices.Clone(a)
	b[len(b)-1] = "fb"
	return map[alb.BlockKey][]string{key: {"00", "fc"}, key + "_A": a, key + "_B": b, "unknown": {"ff"}}
}

func clone(record map[alb.BlockKey][]string) map[alb.BlockKey][]string {
	result := maps.Clone(record)
	for k, v := range result {
		result[k] = slices.Clone(v)
	}
	return result
}

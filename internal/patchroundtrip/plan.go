package patchroundtrip

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/system"
)

const (
	Smoke         = "smoke"
	Full          = "full"
	matrixVersion = 1
	smokeRows     = 3
)

func Domains() []string { return []string{"amp", "noise", "loop", "cabinet", "eq", "ambience"} }

// Plan describes the deterministic edits to apply through the desktop or core.
type Plan struct {
	Version        int       `json:"version"`
	Domain         string    `json:"domain"`
	Profile        string    `json:"profile"`
	Banks          []Bank    `json:"banks"`
	CabinetChoices []float64 `json:"cabinetChoices,omitempty"`
}

type Bank struct {
	File string `json:"file"`
	Rows []Row  `json:"rows"`
}

type Row struct {
	Memory int                `json:"memory"`
	Values map[string]float64 `json:"values"`
}

func controlsFor(domain string, source *backup.File) ([]control, error) {
	switch domain {
	case "amp":
		return amplifier(), nil
	case "noise":
		return noise(), nil
	case "loop":
		return effectsLoop(), nil
	case "cabinet":
		return cabinets(source), nil
	case "eq":
		return equalizer(), nil
	case "ambience":
		return reverb(), nil
	default:
		return nil, fmt.Errorf("unknown patch domain %q", domain)
	}
}

// NewPlan builds a domain matrix and reserves the selected memory in every bank.
func NewPlan(source *backup.File, domain, profile string) (Plan, error) {
	controls, err := controlsFor(domain, source)
	if err != nil {
		return Plan{}, err
	}
	if source.Device != "IR-200" || source.FormatRevision != "0000" || len(source.UserPatch) != system.MaxMemory {
		return Plan{}, fmt.Errorf("the matrix requires a complete revision 0000 IR-200 patch bank")
	}
	active, err := source.System.Value(system.SelectedMemory)
	if err != nil {
		return Plan{}, fmt.Errorf("read selected memory: %w", err)
	}
	var memories []int
	for memory := 1; memory <= len(source.UserPatch); memory++ {
		if memory != active {
			memories = append(memories, memory)
		}
	}
	var count int
	switch profile {
	case Full:
		for _, c := range controls {
			count = max(count, len(c.values))
		}
	case Smoke:
		count = smokeRows
	default:
		return Plan{}, fmt.Errorf("unknown test profile %q", profile)
	}
	plan := Plan{Version: matrixVersion, Domain: domain, Profile: profile}
	for _, c := range controls {
		if c.id == "a.selection" {
			plan.CabinetChoices = slices.Clone(c.values)
		}
	}
	for start := 0; start < count; start += len(memories) {
		bank := Bank{File: fmt.Sprintf("bank-%d.alb", len(plan.Banks)+1)}
		for i := start; i < min(start+len(memories), count); i++ {
			row := Row{Memory: memories[i-start], Values: make(map[string]float64)}
			for index, c := range controls {
				switch {
				case profile == Smoke:
					positions := [...]int{0, len(c.values) / 2, len(c.values) - 1}
					row.Values[c.id] = c.values[positions[(i+index)%len(positions)]]
				case start < len(c.values):
					row.Values[c.id] = c.values[(i+index)%len(c.values)]
				}
			}
			bank.Rows = append(bank.Rows, row)
		}
		plan.Banks = append(plan.Banks, bank)
	}
	return plan, nil
}

// expectedRecord builds the oracle directly from the ALB layout.
func expectedRecord(before bank.EncodedBlocks, controls []control, values map[string]float64) (bank.EncodedBlocks, error) {
	record := maps.Clone(before)
	for _, c := range controls {
		value, ok := values[c.id]
		if !ok {
			continue
		}
		original := record[c.block]
		if c.offset+c.width > len(original) {
			return nil, fmt.Errorf("%s is missing bytes for %s", c.block, c.id)
		}
		raw := c.raw(value)
		block := slices.Clone(original)
		if c.width == 1 {
			block[c.offset] = fmt.Sprintf("%02X", raw)
		} else {
			for i := c.width - 1; i >= 0; i-- {
				block[c.offset+i] = fmt.Sprintf("%02X", raw&nibbleMask)
				raw >>= nibbleBits
			}
		}
		record[c.block] = block
	}
	return record, nil
}

func mismatch(memory int, want, got bank.EncodedBlocks) error {
	for _, key := range slices.Sorted(maps.Keys(want)) {
		a, b := want[key], got[key]
		if len(a) != len(b) {
			return fmt.Errorf("memory %03d %s: expected %d bytes, got %d", memory, key, len(a), len(b))
		}
		for offset := range a {
			if a[offset] != b[offset] {
				return fmt.Errorf("memory %03d %s[%d]: expected %s, got %s", memory, key, offset, a[offset], b[offset])
			}
		}
	}
	return fmt.Errorf("memory %03d has unexpected block keys", memory)
}

func sections(file *backup.File) (map[string]any, error) {
	encoded, err := file.Encode()
	if err != nil {
		return nil, err
	}
	var parsed map[string]any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	err = decoder.Decode(&parsed)
	return parsed, err
}

// Compare checks all stored patch bytes and the other decoded ALB sections.
func Compare(want, got *backup.File) error {
	return compareSections(want, got, true)
}

func compareSections(want, got *backup.File, includePatches bool) error {
	if want.Device != got.Device || want.FormatRevision != got.FormatRevision {
		return fmt.Errorf("backup identity or format revision changed")
	}
	a, err := sections(want)
	if err != nil {
		return err
	}
	b, err := sections(got)
	if err != nil {
		return err
	}
	if includePatches {
		if len(want.UserPatch) != len(got.UserPatch) {
			return fmt.Errorf("patch count changed")
		}
		for i, record := range want.UserPatch {
			if !reflect.DeepEqual(record, got.UserPatch[i]) {
				return mismatch(i+1, record, got.UserPatch[i])
			}
		}
	}
	delete(a, "userPatch")
	delete(b, "userPatch")
	for _, key := range slices.Sorted(maps.Keys(a)) {
		value, exists := b[key]
		if !exists || !reflect.DeepEqual(a[key], value) {
			return fmt.Errorf("ALB section %q differs", key)
		}
	}
	if len(a) != len(b) {
		return fmt.Errorf("ALB section keys differ")
	}
	return nil
}

// Verify checks the intended edits and preserves data outside the matrix.
func Verify(source, candidate *backup.File, domain string, bank Bank) error {
	controls, err := controlsFor(domain, source)
	if err != nil {
		return err
	}
	if err := compareSections(source, candidate, false); err != nil {
		return err
	}
	if len(source.UserPatch) != len(candidate.UserPatch) {
		return fmt.Errorf("expected %d memories, got %d", len(source.UserPatch), len(candidate.UserPatch))
	}
	want := slices.Clone(source.UserPatch)
	for _, row := range bank.Rows {
		index := row.Memory - 1
		want[index], err = expectedRecord(want[index], controls, row.Values)
		if err != nil {
			return fmt.Errorf("memory %03d: %w", row.Memory, err)
		}
	}
	for i, record := range want {
		if !reflect.DeepEqual(record, candidate.UserPatch[i]) {
			return mismatch(i+1, record, candidate.UserPatch[i])
		}
	}
	return nil
}

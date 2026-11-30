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
	count, err := profileRowCount(profile, controls)
	if err != nil {
		return Plan{}, err
	}
	memories := editableMemories(len(source.UserPatch), active)
	return Plan{
		Version: matrixVersion, Domain: domain, Profile: profile,
		CabinetChoices: cabinetChoices(controls),
		Banks:          buildBanks(memories, controls, count, profile),
	}, nil
}

func editableMemories(total, active int) []int {
	var memories []int
	for memory := 1; memory <= total; memory++ {
		if memory != active {
			memories = append(memories, memory)
		}
	}
	return memories
}

func profileRowCount(profile string, controls []control) (int, error) {
	switch profile {
	case Full:
		return longestControlRange(controls), nil
	case Smoke:
		return smokeRows, nil
	default:
		return 0, fmt.Errorf("unknown test profile %q", profile)
	}
}

func longestControlRange(controls []control) int {
	var count int
	for _, c := range controls {
		count = max(count, len(c.values))
	}
	return count
}

func cabinetChoices(controls []control) []float64 {
	for _, c := range controls {
		if c.id == "a.selection" {
			return slices.Clone(c.values)
		}
	}
	return nil
}

func buildBanks(memories []int, controls []control, count int, profile string) []Bank {
	var banks []Bank
	for start := 0; start < count; start += len(memories) {
		end := min(start+len(memories), count)
		banks = append(banks, Bank{
			File: fmt.Sprintf("bank-%d.alb", len(banks)+1),
			Rows: buildBankRows(memories[:end-start], controls, start, profile),
		})
	}
	return banks
}

func buildBankRows(memories []int, controls []control, start int, profile string) []Row {
	rows := make([]Row, 0, len(memories))
	for offset, memory := range memories {
		rows = append(rows, Row{
			Memory: memory,
			Values: rowControlValues(controls, start, start+offset, profile),
		})
	}
	return rows
}

func rowControlValues(controls []control, start, row int, profile string) map[string]float64 {
	values := make(map[string]float64)
	for index, c := range controls {
		switch {
		case profile == Smoke:
			positions := [...]int{0, len(c.values) / 2, len(c.values) - 1}
			values[c.id] = c.values[positions[(row+index)%len(positions)]]
		case start < len(c.values):
			values[c.id] = c.values[(row+index)%len(c.values)]
		}
	}
	return values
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
		record[c.block] = encodeExpectedControl(original, c, value)
	}
	return record, nil
}

func encodeExpectedControl(original []string, c control, value float64) []string {
	raw := c.raw(value)
	block := slices.Clone(original)
	if c.width == 1 {
		block[c.offset] = fmt.Sprintf("%02X", raw)
		return block
	}
	for i := c.width - 1; i >= 0; i-- {
		block[c.offset+i] = fmt.Sprintf("%02X", raw&nibbleMask)
		raw >>= nibbleBits
	}
	return block
}

func mismatch(memory int, want, got bank.EncodedBlocks) error {
	for _, key := range slices.Sorted(maps.Keys(want)) {
		if detail := blockMismatch(want[key], got[key]); detail != "" {
			return fmt.Errorf("memory %03d %s%s", memory, key, detail)
		}
	}
	return fmt.Errorf("memory %03d has unexpected block keys", memory)
}

func blockMismatch(want, got []string) string {
	if len(want) != len(got) {
		return fmt.Sprintf(": expected %d bytes, got %d", len(want), len(got))
	}
	for offset, value := range want {
		if value != got[offset] {
			return fmt.Sprintf("[%d]: expected %s, got %s", offset, value, got[offset])
		}
	}
	return ""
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
		if err := comparePatchRecords(want.UserPatch, got.UserPatch); err != nil {
			return err
		}
	}
	return compareNonPatchSections(a, b)
}

func compareNonPatchSections(a, b map[string]any) error {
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
	want, err := expectedPatches(source.UserPatch, controls, bank.Rows)
	if err != nil {
		return err
	}
	return comparePatchRecords(want, candidate.UserPatch)
}

func expectedPatches(before []bank.EncodedBlocks, controls []control, rows []Row) ([]bank.EncodedBlocks, error) {
	want := slices.Clone(before)
	for _, row := range rows {
		index := row.Memory - 1
		record, err := expectedRecord(want[index], controls, row.Values)
		if err != nil {
			return nil, fmt.Errorf("memory %03d: %w", row.Memory, err)
		}
		want[index] = record
	}
	return want, nil
}

func comparePatchRecords(want, got []bank.EncodedBlocks) error {
	for i, record := range want {
		if !reflect.DeepEqual(record, got[i]) {
			return mismatch(i+1, record, got[i])
		}
	}
	return nil
}

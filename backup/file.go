package backup

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"slices"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

type File struct {
	System               system.Settings
	MIDI                 midi.ProgramMap
	CabinetFavorites     cabinet.Favorites
	ImpulseResponseIndex ImpulseResponse.IndexTable
	ImpulseResponseData  []ImpulseResponse.Slot
	UserPatch            []bank.EncodedBlocks
	Device               string
	FormatRevision       string
	extra                map[string]json.RawMessage
	omitted              map[string]bool
}

func (f *File) sections() map[string]any {
	return map[string]any{
		"system": &f.System, "midi": &f.MIDI, "cabInfo": &f.CabinetFavorites,
		"irInfo": &f.ImpulseResponseIndex, "irData": &f.ImpulseResponseData, "userPatch": &f.UserPatch,
		"device": &f.Device, "formatRev": &f.FormatRevision,
	}
}
func decodeJSON(data []byte, dst any) error {
	return jsonv2.Unmarshal(data, dst, json.DefaultOptionsV1(), json.ReportErrorsWithLegacySemantics(false))
}

func Decode(data []byte) (*File, error) {
	var f File
	if err := decodeJSON(data, &f.extra); err != nil {
		return nil, err
	}
	if f.extra == nil {
		return nil, fmt.Errorf("expected backup object")
	}
	for key, dst := range f.sections() {
		raw, ok := f.extra[key]
		if !ok {
			switch key {
			case "system", "userPatch", "formatRev", "device":
				return nil, fmt.Errorf("backup missing %s", key)
			}
			if f.omitted == nil {
				f.omitted = make(map[string]bool)
			}
			f.omitted[key] = true
			continue
		}
		if err := decodeJSON(raw, dst); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		delete(f.extra, key)
	}
	return &f, nil
}
func (f *File) Encode() ([]byte, error) {
	sections := maps.Clone(f.extra)
	if sections == nil {
		sections = make(map[string]json.RawMessage)
	}
	for key, src := range f.sections() {
		data, err := json.Marshal(src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if f.omitted[key] && string(data) == "null" {
			continue
		}
		sections[key] = data
	}
	return json.Marshal(sections)
}
func (f *File) Patch(memory int) (*bank.Patch, error) {
	if memory < 1 || memory > len(f.UserPatch) {
		return nil, fmt.Errorf("unknown memory %d", memory)
	}
	return bank.DecodePatch(f.UserPatch[memory-1])
}
func (f *File) SetPatch(memory int, patch *bank.Patch) error {
	if memory < 1 || memory > len(f.UserPatch) || patch == nil {
		return fmt.Errorf("invalid patch for memory %d", memory)
	}
	record, err := patch.Encode()
	if err != nil {
		return err
	}
	f.UserPatch[memory-1] = record
	return nil
}

func (f File) MarshalJSON() ([]byte, error) { return f.Encode() }
func (f *File) UnmarshalJSON(data []byte) error {
	decoded, err := Decode(data)
	if err == nil {
		*f = *decoded
	}
	return err
}

func (f *File) UnknownSections() []string { return slices.Sorted(maps.Keys(f.extra)) }

// Package backup reads and writes BOSS IR-200 backup files (.alb).
// Use [Decode] to load a backup, edit its settings or stored memories,
// and call [File.Encode] to get the updated file contents.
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

// File holds the system settings, lookup tables, user IRs, and patches in one
// backup. It retains unrecognized top-level sections for the next encode.
type File struct {
	// System contains global settings, including the selected memory.
	System system.Settings
	// MIDI maps program changes to stored memories.
	MIDI midi.ProgramMap
	// CabinetFavorites contains the flags for the cabinet selection list.
	CabinetFavorites cabinet.Favorites
	// ImpulseResponseIndex records the order of the user IRs.
	ImpulseResponseIndex ImpulseResponse.IndexTable
	// ImpulseResponseData is organized by physical slot, with slot 1 at index 0.
	// A nil slot represents an empty entry.
	ImpulseResponseData []ImpulseResponse.Slot
	// UserPatch stores the encoded memories, with memory 1 at index 0.
	UserPatch []bank.EncodedBlocks
	// Device identifies the model recorded in the file.
	Device string
	// FormatRevision is the revision recorded by the backup producer.
	FormatRevision string
	extra          map[string]json.RawMessage
	omitted        map[string]bool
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

// Decode parses data as an IR-200 backup. It requires the device, format
// revision, system settings, and stored patch sections. It keeps unrecognized
// sections for [File.Encode].
//
// Decode leaves the patch blocks encoded. Use [File.Patch] to decode an
// individual memory.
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

// Encode serializes the current backup to JSON. Unknown sections are written
// back, and optional sections that were absent are still omitted if nil. The
// output may have different whitespace and key order from the input.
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

// Patch decodes the stored patch at memory, where 1 is the first memory in the
// backup. An out-of-range memory or a malformed patch block returns an error.
// Changes to the returned patch take effect in the backup only after a call
// to [File.SetPatch].
func (f *File) Patch(memory int) (*bank.Patch, error) {
	if memory < 1 || memory > len(f.UserPatch) {
		return nil, fmt.Errorf("unknown memory %d", memory)
	}
	return bank.DecodePatch(f.UserPatch[memory-1])
}

// SetPatch replaces the stored patch at the one-based memory number. An
// out-of-range memory, a nil patch, or an encoding failure returns an error
// and leaves the backup unchanged.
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

// MarshalJSON serializes the backup in the same format as Encode.
func (f File) MarshalJSON() ([]byte, error) { return f.Encode() }

// UnmarshalJSON replaces the receiver with the decoded backup on success.
func (f *File) UnmarshalJSON(data []byte) error {
	decoded, err := Decode(data)
	if err == nil {
		*f = *decoded
	}
	return err
}

// UnknownSections returns the names of unrecognized top-level sections in sorted order.
func (f *File) UnknownSections() []string { return slices.Sorted(maps.Keys(f.extra)) }

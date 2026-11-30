// Package backup reads and edits BOSS IR-200 backup files (.alb).
//
// [File.Encode] returns the updated file as bytes. Use [File.ReplaceFile] to
// update an existing file on disk with a check for intervening changes.
//
// # Editing a stored patch
//
// Decode the backup, edit a patch, and put it back before encoding the file.
// For example, to rename a memory and return the updated .alb contents:
//
//	func renameMemory(data []byte, memory int, name string) ([]byte, error) {
//		f, err := backup.Decode(data)
//		if err != nil {
//			return nil, err
//		}
//		p, err := f.Patch(memory)
//		if err != nil {
//			return nil, err
//		}
//		if err := p.SetName(name); err != nil {
//			return nil, err
//		}
//		if err := f.SetPatch(memory, p); err != nil {
//			return nil, err
//		}
//		return f.Encode()
//	}
package backup

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

// A File is an editable backup. Its settings and tables can be edited in
// place. Use [File.Patch] and [File.SetPatch] to edit a stored patch.
type File struct {
	System               system.Settings
	MIDI                 midi.ProgramMap
	CabinetFavorites     cabinet.Favorites
	ImpulseResponseIndex ImpulseResponse.IndexTable

	// ImpulseResponseData is indexed by physical slot, with slot 1 at index 0.
	// A nil entry represents an empty slot.
	ImpulseResponseData []ImpulseResponse.Slot

	// UserPatch holds encoded records, with memory 1 at index 0.
	UserPatch      []bank.EncodedBlocks
	Device         string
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

// Decode reads an IR-200 backup from data. It requires the device, format
// revision, system settings, and stored patch sections. Individual patch
// settings are decoded when requested through [File.Patch].
func Decode(data []byte) (*File, error) {
	sections, err := readSections(data)
	if err != nil {
		return nil, err
	}
	var f File
	f.extra = make(map[string]json.RawMessage)
	for key, dst := range f.sections() {
		raw, ok := sections[key]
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
		delete(sections, key)
	}
	for key, raw := range sections {
		f.extra[key] = bytes.Clone(raw)
	}
	return &f, nil
}

func readSections(data []byte) (map[string][]byte, error) {
	dec := jsontext.NewDecoder(bytes.NewBuffer(data), json.DefaultOptionsV1())
	first, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	if first.Kind() != '{' {
		return nil, fmt.Errorf("expected backup object")
	}
	sections := make(map[string][]byte)
	for dec.PeekKind() != '}' {
		key, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		name := key.String()
		value, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}
		end := dec.InputOffset()
		sections[name] = data[end-int64(len(value)) : end]
	}
	if _, err := dec.ReadToken(); err != nil {
		return nil, err
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("unexpected data after backup object")
	}
	return sections, nil
}

// Encode returns the updated .alb contents as JSON. It preserves unrecognized
// top-level sections, though key order and whitespace may change. The caller
// chooses where to save the returned bytes.
func (f *File) Encode() ([]byte, error) {
	sections := f.sections()
	for key, raw := range f.extra {
		if _, known := sections[key]; !known {
			sections[key] = raw
		}
	}
	for key, empty := range map[string]bool{
		"midi": f.MIDI == nil, "cabInfo": f.CabinetFavorites == nil,
		"irInfo": f.ImpulseResponseIndex == nil, "irData": f.ImpulseResponseData == nil,
	} {
		if f.omitted[key] && empty {
			delete(sections, key)
		}
	}
	return json.Marshal(sections)
}

// Patch decodes the patch at memory, where 1 is the first memory in the backup.
// The returned patch is independent of the backup. Call [File.SetPatch] to
// apply edits to the backup before encoding it.
func (f *File) Patch(memory int) (*bank.Patch, error) {
	if memory < 1 || memory > len(f.UserPatch) {
		return nil, fmt.Errorf("unknown memory %d", memory)
	}
	return bank.DecodePatch(f.UserPatch[memory-1])
}

// SetPatch replaces the patch at the one-based memory number in the backup.
// An out-of-range memory, a nil patch, or an encoding error leaves the backup
// unchanged. Call [File.Encode] to get the updated .alb contents.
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

// MarshalJSON implements [json.Marshaler] using [File.Encode].
func (f File) MarshalJSON() ([]byte, error) { return f.Encode() }

// UnmarshalJSON replaces f only after [Decode] succeeds.
func (f *File) UnmarshalJSON(data []byte) error {
	decoded, err := Decode(data)
	if err == nil {
		*f = *decoded
	}
	return err
}

// UnknownSections returns the preserved, unrecognized top-level keys in sorted
// order.
func (f *File) UnknownSections() []string { return slices.Sorted(maps.Keys(f.extra)) }

// Package midi defines MIDI settings and handles the IR-200 program-change map.
// Programs and destinations use the displayed numbering, 1 through 128.
// A destination of [NoMemory] leaves the program unmapped.
package midi

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// ProgramMapKey identifies the program map block in a backup.
const ProgramMapKey = "MIDI%PCMAP"

// Program numbers and memory destinations use the device's displayed numbering.
const (
	FirstProgram = 1
	LastProgram  = 128
	NoMemory     = 0
	LastMemory   = 128
)

// ProgramMap contains the raw blocks in the MIDI program-change table.
type ProgramMap map[string][]string

// Clone returns an independent copy of the map and its stored blocks.
// If the receiver is nil, Clone returns nil.
func (m ProgramMap) Clone() ProgramMap {
	cloned := maps.Clone(m)
	for key, fields := range cloned {
		cloned[key] = slices.Clone(fields)
	}
	return cloned
}

// Destination reads the memory assigned to program 1 through 128. A return value
// of NoMemory means the program has no destination.
func (m ProgramMap) Destination(program int) (uint8, error) {
	if program < FirstProgram || program > LastProgram {
		return 0, fmt.Errorf("invalid program number %d", program)
	}
	v, err := hexbyte.ReadValue(m[ProgramMapKey], (program-FirstProgram)*hexbyte.PairWidth, hexbyte.PairWidth)
	if err != nil {
		return 0, err
	}
	if v > LastMemory {
		return 0, fmt.Errorf("invalid memory destination %d", v)
	}
	return uint8(v), nil
}

// SetDestination modifies the existing table entry for program 1 through 128.
// Set destination to NoMemory to clear the mapping, or to a memory from 1 to 128.
func (m ProgramMap) SetDestination(program, destination int) error {
	if program < FirstProgram || program > LastProgram || destination < NoMemory || destination > LastMemory {
		return fmt.Errorf("invalid mapping from program %d to memory %d", program, destination)
	}
	return hexbyte.WriteValue(m[ProgramMapKey], (program-FirstProgram)*hexbyte.PairWidth, hexbyte.PairWidth, byte(destination))
}

package midi

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const ProgramMapKey = "MIDI%PCMAP"
const (
	FirstProgram = 1
	LastProgram  = 128
	NoMemory     = 0
	LastMemory   = 128
)

type ProgramMap map[string][]string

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
func (m ProgramMap) SetDestination(program, destination int) error {
	if program < FirstProgram || program > LastProgram || destination < NoMemory || destination > LastMemory {
		return fmt.Errorf("invalid mapping from program %d to memory %d", program, destination)
	}
	return hexbyte.WriteValue(m[ProgramMapKey], (program-FirstProgram)*hexbyte.PairWidth, hexbyte.PairWidth, byte(destination))
}

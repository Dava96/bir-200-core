package bank

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Dava96/bir-200-core/assignment"
)

//go:embed factory-patches.json
var factoryPatchData []byte

var factoryPatches = sync.OnceValues(func() ([]EncodedBlocks, error) {
	var records []EncodedBlocks
	if err := json.Unmarshal(factoryPatchData, &records); err != nil {
		return nil, fmt.Errorf("decode factory patches: %w", err)
	}
	if len(records) == 0 || assignment.MemoryCount%len(records) != 0 {
		return nil, fmt.Errorf("invalid factory patch count %d", len(records))
	}
	return records, nil
})

// FactoryPatch returns an independently editable copy of the factory preset
// for a one-based IR-200 memory. The factory sequence repeats across the 128
// memories, as recorded in the FRESH.alb factory backup.
func FactoryPatch(memory int) (*Patch, error) {
	if memory < 1 || memory > assignment.MemoryCount {
		return nil, fmt.Errorf("unknown factory memory %d", memory)
	}
	records, err := factoryPatches()
	if err != nil {
		return nil, err
	}
	return DecodePatch(records[(memory-1)%len(records)])
}

package pedal

import (
	"encoding/json"
	"fmt"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/system"
)

type restoreBlock struct {
	name string
	addr address
	data []byte
}

type restoreImage struct {
	blocks []restoreBlock
	slots  []impulseResponseRecord
}

func prepareRestore(f *backup.File) (*restoreImage, error) {
	if f == nil || f.Device != backupDevice || f.FormatRevision != backupRevision {
		return nil, fmt.Errorf("expected an IR-200 revision 0000 backup")
	}
	if extra := f.UnknownSections(); len(extra) > 0 {
		return nil, fmt.Errorf("unmapped backup sections %v", extra)
	}
	if len(f.UserPatch) != lastMemory || len(f.ImpulseResponseData) != ImpulseResponse.SlotCount {
		return nil, fmt.Errorf("expected %d patches and %d IR slots", lastMemory, ImpulseResponse.SlotCount)
	}
	if _, err := f.System.Value(system.USBMode); err != nil {
		return nil, err
	}
	img := &restoreImage{}
	if err := img.preparePatches(f); err != nil {
		return nil, err
	}
	if err := img.prepareSettings(f); err != nil {
		return nil, err
	}
	if err := img.prepareIRSlots(f.ImpulseResponseData); err != nil {
		return nil, err
	}
	return img, nil
}

func (img *restoreImage) prepareIRSlots(slots []ImpulseResponse.Slot) error {
	for i, slot := range slots {
		record, err := decodeRestoreSlot(slot)
		if err != nil {
			return fmt.Errorf("IR slot %d: %w", i+1, err)
		}
		img.slots = append(img.slots, record)
	}
	return nil
}

func (img *restoreImage) preparePatches(f *backup.File) error {
	for i, patch := range f.UserPatch {
		if len(patch) != len(blocks) {
			return fmt.Errorf("memory %d: unexpected patch block set", i+firstMemory)
		}
		for j, b := range blocks {
			if err := img.addBlock(patchAddress(i+firstMemory, j), fmt.Sprintf("memory %d %s", i+firstMemory, b.key), patch[b.key], b.size); err != nil {
				return err
			}
		}
	}
	return nil
}

func (img *restoreImage) prepareSettings(f *backup.File) error {
	if len(f.System) != len(systemBlocks)+1 || len(f.MIDI) != 1 || len(f.CabinetFavorites) != 1 || len(f.ImpulseResponseIndex) != 1 {
		return fmt.Errorf("unexpected backup settings block set")
	}
	for i, b := range systemBlocks {
		if err := img.addBlock(systemBlockAddress(i), b.key, f.System[b.key], b.size); err != nil {
			return err
		}
	}
	for _, b := range backupTables(f) {
		if b.page == 0 {
			continue
		}
		if err := img.addBlock(address{b.page}, b.key, b.dst[b.key], b.size); err != nil {
			return err
		}
	}
	fields := f.System["SETUP%COM"]
	selected, err := hexbyte.ReadValue(fields, 0, hexbyte.PairWidth)
	if err != nil || selected >= lastMemory {
		return fmt.Errorf("invalid SETUP%%COM selection %v", fields)
	}
	return img.addBlock(address{}, "SETUP%COM", fields, selectionSize)
}

func (img *restoreImage) addBlock(addr address, name string, fields []string, size int) error {
	data, err := restoreBytes(name, fields, size)
	if err != nil {
		return err
	}
	img.blocks = append(img.blocks, restoreBlock{name, addr, data})
	return nil
}

func restoreBytes(key string, fields []string, size int) ([]byte, error) {
	if len(fields) != size {
		return nil, fmt.Errorf("%s: expected %d bytes, got %d", key, size, len(fields))
	}
	data := make([]byte, size)
	if err := hexbyte.Read(key, fields, data); err != nil {
		return nil, err
	}
	for _, b := range data {
		if b > midiMask {
			return nil, fmt.Errorf("%s: invalid MIDI byte %02X", key, b)
		}
	}
	return data, nil
}

func decodeRestoreSlot(slot ImpulseResponse.Slot) (impulseResponseRecord, error) {
	var r impulseResponseRecord
	if slot == nil {
		return r, nil
	}
	const slotBlockCount = 3
	if len(slot) != slotBlockCount {
		return r, fmt.Errorf("unexpected IR slot block set")
	}
	name, err := restoreIRField(slot, ImpulseResponse.NameKey, ImpulseResponse.NameSize)
	if err != nil {
		return r, err
	}
	filename, err := restoreIRField(slot, ImpulseResponse.FilenameKey, impulseResponseFilenameRecordSize)
	if err != nil {
		return r, err
	}
	file, err := slot.Filename()
	if err != nil {
		return r, err
	}
	if file == "" {
		return r, fmt.Errorf("populated IR has an empty filename")
	}
	coef, err := slot.WireCoefficients()
	if err != nil {
		return r, err
	}
	return impulseResponseRecord{name: name, file: filename, coef: coef}, nil
}

func restoreIRField(slot ImpulseResponse.Slot, key string, size int) ([]byte, error) {
	var fields []string
	if err := json.Unmarshal(slot[key], &fields); err != nil {
		return nil, err
	}
	return restoreBytes(key, fields, size)
}

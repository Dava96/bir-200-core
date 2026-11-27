package pedal

import (
	"context"
	"fmt"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

const (
	backupDevice   = "IR-200"
	backupRevision = "0000"
	systemPage     = 0x10
	favoritesPage  = 0x40
	programMapPage = 0x50
	irIndexPage    = 0x60
)

var systemBlocks = [...]struct {
	key  string
	size int
}{
	{"SYSTEM%MODULE", 3},
	{"SYSTEM%PHONES", 3},
	{"SYSTEM%EQ", 1},
	{"SYSTEM%EQ_A", 22},
	{"SYSTEM%EQ_B", 22},
	{"SYSTEM%OUT", 1},
	{"SYSTEM%OUT_A", 1},
	{"SYSTEM%OUT_B", 1},
	{"SYSTEM%MEMEXT", 2},
	{"SYSTEM%USB", 19},
	{"SYSTEM%MIDI", 18},
	{"SYSTEM%PREF", 7},
	{"SYSTEM%INPUT", 11},
	{"SYSTEM%CTRL_PREF", 5},
	{"SYSTEM%CTRL_FSW_DOWN", 6},
	{"SYSTEM%CTRL_FSW_UP", 6},
	{"SYSTEM%CTRL_CTL1", 6},
	{"SYSTEM%CTRL_CTL2", 6},
	{"SYSTEM%CTRL_EXP", 15},
}

// ReadBackup reads all stored memories, the system settings and selected
// memory, the MIDI map, cabinet favorites, IR order, and user IR slots.
// Keep the pedal's state stable throughout the read. Use [Session.ReadLive]
// for unsaved edits. If the read fails or is canceled, it returns no file.
func (s *Session) ReadBackup(ctx context.Context) (*backup.File, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &backup.File{
		Device: backupDevice, FormatRevision: backupRevision,
		System:               make(system.Settings),
		MIDI:                 make(midi.ProgramMap),
		CabinetFavorites:     make(cabinet.Favorites),
		ImpulseResponseIndex: make(ImpulseResponse.IndexTable),
		UserPatch:            make([]bank.EncodedBlocks, lastMemory),
		ImpulseResponseData:  make([]ImpulseResponse.Slot, ImpulseResponse.SlotCount),
	}
	if err := s.readSystemBlocks(ctx, f.System); err != nil {
		return nil, err
	}
	if err := s.readSetupAndBackupTables(ctx, f); err != nil {
		return nil, err
	}
	if err := s.readStoredPatches(ctx, f.UserPatch); err != nil {
		return nil, err
	}
	if err := s.readUserIRSlots(ctx, f.ImpulseResponseData); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Session) readStoredPatches(ctx context.Context, patches []bank.EncodedBlocks) error {
	for i := range patches {
		data, err := s.snapshot(ctx, i+firstMemory)
		if err != nil {
			return fmt.Errorf("memory %d: %w", i+firstMemory, err)
		}
		patches[i] = data.encodedBlocks()
	}
	return nil
}

func (s *Session) readUserIRSlots(ctx context.Context, slots []ImpulseResponse.Slot) error {
	for i := range slots {
		slot, err := s.readBackupSlot(ctx, i+1)
		if err != nil {
			return fmt.Errorf("IR slot %d: %w", i+1, err)
		}
		slots[i] = slot
	}
	return nil
}

func (s *Session) readSystemBlocks(ctx context.Context, settings system.Settings) error {
	for i, b := range systemBlocks {
		addr := systemBlockAddress(i)
		if err := s.readBackupBlock(ctx, addr, settings, b.key, b.size); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) readSetupAndBackupTables(ctx context.Context, f *backup.File) error {
	for _, b := range backupTables(f) {
		if err := s.readBackupBlock(ctx, address{b.page}, b.dst, b.key, b.size); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) readBackupBlock(ctx context.Context, addr address, dst map[string][]string, key string, size int) error {
	fields := make([]string, size)
	if err := s.readBlockHexFields(ctx, addr.linearOffset(), fields); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	dst[key] = fields
	return nil
}

func (addr address) linearOffset() int {
	base := 0
	for _, digit := range addr {
		base = base<<midiDigitBits | int(digit)
	}
	return base
}

func (s *Session) readBlockHexFields(ctx context.Context, base int, fields []string) error {
	for pos := 0; pos < len(fields); pos += impulseResponseReadChunk {
		offset := midiAddress(base + pos)
		data, err := s.read(ctx, offset, min(impulseResponseReadChunk, len(fields)-pos))
		if err != nil {
			return err
		}
		hexbyte.Write(fields[pos:], data)
	}
	return nil
}

func (s *Session) readBackupSlot(ctx context.Context, slot int) (ImpulseResponse.Slot, error) {
	r := impulseResponseRecord{file: make([]byte, impulseResponseFilenameRecordSize)}
	if err := s.readImpulseResponseSection(ctx, slot, impulseResponseSection{impulseResponseFileOffset, r.file}); err != nil {
		return nil, err
	}
	end, err := r.usedFilenameBytes()
	if err != nil || end == filenameLengthWidth {
		return nil, err
	}
	if err := s.readSlotNameAndCoefficients(ctx, slot, &r); err != nil {
		return nil, err
	}
	return ImpulseResponse.NewSlotFromDevice(r.name, r.file, r.coef)
}

func (s *Session) readSlotNameAndCoefficients(ctx context.Context, slot int, r *impulseResponseRecord) error {
	r.name = make([]byte, ImpulseResponse.NameSize)
	r.coef = make([]byte, ImpulseResponse.WireCoefficientSize)
	for _, section := range []impulseResponseSection{{0, r.name}, {impulseResponseCoefficientOffset, r.coef}} {
		if err := s.readImpulseResponseSection(ctx, slot, section); err != nil {
			return err
		}
	}
	return nil
}

type backupTable struct {
	page byte
	dst  map[string][]string
	key  string
	size int
}

func backupTables(f *backup.File) []backupTable {
	return []backupTable{
		{0, f.System, "SETUP%COM", selectionSize},
		{favoritesPage, f.CabinetFavorites, cabinet.FavoritesKey, cabinet.FavoriteCount},
		{programMapPage, f.MIDI, midi.ProgramMapKey, midi.LastProgram * hexbyte.PairWidth},
		{irIndexPage, f.ImpulseResponseIndex, ImpulseResponse.IndexKey, ImpulseResponse.SlotCount},
	}
}

func systemBlockAddress(i int) address {
	return address{systemPage, byte(i / pagesPerBank), byte(i % pagesPerBank * pageStep), 0}
}

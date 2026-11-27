package ir

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// SlotCount is the number of physical user IR slots.
const SlotCount = 128

// IndexKey identifies the user IR order block.
const IndexKey = "IRINFO%COM"

// IndexTable holds the encoded order of the user IR slots.
type IndexTable map[string][]string

// Order holds one zero-based physical slot index per table entry.
type Order [SlotCount]uint8

// Order returns the stored sequence of zero-based slot indexes. It returns an
// error if an index is outside the range 0 through SlotCount-1. The returned
// sequence can contain repeated indexes.
func (t IndexTable) Order() (Order, error) {
	var order Order
	if err := hexbyte.Read(IndexKey, t[IndexKey], order[:]); err != nil {
		return Order{}, err
	}
	for _, v := range order {
		if v >= SlotCount {
			return Order{}, fmt.Errorf("invalid impulse response index %d", v)
		}
	}
	return order, nil
}

// SetOrder replaces the stored sequence of slot indexes. Each index from 0
// through SlotCount-1 must appear exactly once. Reordering leaves the
// physical slot contents in place.
func (t IndexTable) SetOrder(order Order) error {
	if len(t[IndexKey]) < SlotCount {
		return fmt.Errorf("incomplete impulse response index table")
	}
	var seen [SlotCount]bool
	for _, v := range order {
		if v >= SlotCount || seen[v] {
			return fmt.Errorf("invalid permutation at impulse response index %d", v)
		}
		seen[v] = true
	}
	hexbyte.Write(t[IndexKey], order[:])
	return nil
}

package ImpulseResponse

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const SlotCount = 128
const IndexKey = "IRINFO%COM"

type IndexTable map[string][]string
type Order [SlotCount]uint8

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

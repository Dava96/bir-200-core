package cabinet

import "fmt"

// Selection is a zero-based position in the device's cabinet list.
type Selection uint16

// Positions and ranges for bypass, factory cabinets, and user IRs.
const (
	Thru                     Selection = 0
	FirstFactory             Selection = 1
	FirstCelestion           Selection = FirstFactory + Selection(len(bossCabinets)*len(micVariants))
	LastFactory              Selection = FirstCelestion + Selection(len(celestionImpulseResponses)) - 1
	FirstUserImpulseResponse Selection = 209
	UserImpulseResponseCount           = 128
	LastUserImpulseResponse  Selection = FirstUserImpulseResponse + UserImpulseResponseCount - 1
)

var bossCabinets = [...]string{
	"112 NATURAL", "212 TWIN", "212 DIAMOND", "212 JC-120",
	"410 TWEED", "412 BGR UB", "412 CLASS ST", "412 BRIT STK",
	"B118 BAS REF", "B215 WIDE", "B410 TWEETER", "B810 A 81",
}
var micVariants = [...]string{"DYN57-S", "DYN57-L", "DYN421-S", "DYN421-L", "CND451-S", "CND451-L", "RBN121-S", "RBN121-L", "D57+R121-S", "D57+R121-L", "CND87-S", "CND87-L"}
var celestionImpulseResponses = [...]string{
	"112 CEL-CREM R121 DARK", "112 CEL-RUBY MULTI", "212 CEL-BLUE D421 BALANC", "212 CEL-G12 R121 BALANC", "412 CEL-V30 D57 FAT", "412 CEL-G12T R121 BALANC", "412 CEL-CRB D57 BRIGHT", "412 CEL-GRB R121 BRIGHT", "412 CEL-G12 D421+R121", "412 CEL-V30 MULTI+ROOM L", "412 CEL-V30 MULTI+ROOM R",
}

// UserImpulseResponse converts a one-based user IR slot to its cabinet list
// position.
func UserImpulseResponse(slot int) (Selection, error) {
	if slot < 1 || slot > UserImpulseResponseCount {
		return 0, fmt.Errorf("user IR slot %d outside 1..%d", slot, UserImpulseResponseCount)
	}
	return FirstUserImpulseResponse + Selection(slot-1), nil
}

// UserIRSlot returns the one-based user IR slot selected by s, or zero for
// other selections.
func (s Selection) UserIRSlot() int {
	if s < FirstUserImpulseResponse || s > LastUserImpulseResponse {
		return 0
	}
	return int(s-FirstUserImpulseResponse) + 1
}

func (s Selection) supported() bool {
	return s <= LastUserImpulseResponse
}

// String gives the cabinet's display name or a label for a reserved or unknown
// position.
func (s Selection) String() string {
	switch {
	case s == Thru:
		return "THRU"
	case s < FirstCelestion:
		index := int(s - FirstFactory)
		return bossCabinets[index/len(micVariants)] + " " + micVariants[index%len(micVariants)]
	case s <= LastFactory:
		return celestionImpulseResponses[s-FirstCelestion]
	case s < FirstUserImpulseResponse:
		return fmt.Sprintf("Reserved cabinet %d", uint16(s))
	case s <= LastUserImpulseResponse:
		return fmt.Sprintf("USER IR %d", s-FirstUserImpulseResponse+1)
	default:
		return fmt.Sprintf("Unknown cabinet %d", uint16(s))
	}
}

package onboardfootswitch

import "github.com/Dava96/bir-200-core/assignment"

const (
	DownKey = "PATCH%CTRL_FSW_DOWN"
	UpKey   = "PATCH%CTRL_FSW_UP"
)

type Block struct{ assignment.Assignment }

package link

import "fmt"

// Link Represents a network interface found on the machine
type Link struct {
	Name  string `nlattr_type:"3"`
	MTU   uint32 `nlattr_type:"4"`
	QDisc string `nlattr_type:"6"`
	State uint8  `nlattr_type:"16"`
	Mode  uint8  `nlattr_type:"17"`
	Index int
}

// OperatingState Returns a string representing the operating state of the link
func (link *Link) OperatingState() string {
	switch link.State {
	case 0:
		return "UNKNOWN"
	case 1:
		return "NOT_PRESENT"
	case 2:
		return "DOWN"
	case 3:
		return "LOWERLAYER_DOWN"
	case 4:
		return "TESTING"
	case 5:
		return "DORMANT"
	case 6:
		return "UP"
	}

	return "UNKNOWN"
}

func (link *Link) String() string {
	return fmt.Sprintf("%s (mtu: %d) (index: %d) (state: %s)",
		link.Name, link.MTU, link.Index, link.OperatingState())
}

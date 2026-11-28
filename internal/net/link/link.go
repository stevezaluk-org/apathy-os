package link

import "fmt"

// Link Represents a network interface found on the machine
type Link struct {
	Name  string `nlattr_type:"3"`
	MTU   uint32 `nlattr_type:"4"`
	Index int
}

func (link *Link) String() string {
	return fmt.Sprintf("%s (mtu: %d) (index: %d)",
		link.Name, link.MTU, link.Index)
}

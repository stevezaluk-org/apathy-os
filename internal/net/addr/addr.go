package addr

import "fmt"

type Addr struct {
	Name      string `nlattr_type:"3"`
	Address   []byte `nlattr_type:"2"`
	Broadcast []byte `nlattr_type:"4"`
}

func (addr *Addr) String() string {
	return fmt.Sprintf("%s (brd: %v) (addr: %v)", addr.Name, addr.Broadcast, addr.Address)
}

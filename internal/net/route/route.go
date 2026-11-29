package route

import (
	"fmt"

	"golang.org/x/sys/unix"
)

type Route struct {
	Src      []byte `nlattr_type:"7"`
	Dest     []byte `nlattr_type:"1"`
	Gateway  []byte `nlattr_type:"5"`
	Priority uint32 `nlattr_type:"6"`
	Table    uint32 `nlattr_type:"15"`

	OutputInterface uint32 `nlattr_type:"4"`
}

func (route Route) Offset() int {
	return unix.SizeofRtMsg
}

func (route *Route) String() string {
	return fmt.Sprintf("%v -> %v (gw: %v) (ifidx: %d) (table: %d)",
		route.Src, route.Dest, route.Gateway, route.OutputInterface, route.Table)
}

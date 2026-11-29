package link

// Request Represents a link related netlink request and is effectively
// a copy of unix.IfInfomsg. This needed to be redefined here since the
// `encoding/binary` package refuses to marshal/unmarshal anything with
// anonymous fields like: `_ uint8`. These are commonly used for padding
// so we need to define a named field for this
type Request struct {
	Family uint8
	Pad    uint8
	Type   uint16
	Index  int32
	Flags  uint32
	Change uint32
}

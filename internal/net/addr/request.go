package addr

// Request Represents an netlink address request
type Request struct {
	Family    uint8
	PrefixLen uint8
	Flags     uint8
	Scope     uint8
	Index     uint32
}

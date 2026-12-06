package net

// NetworkInterface Represents a high level network interface that is marshaled from a manifest config file
type NetworkInterface struct {
	Index   int    `json:"index" yaml:"index"`
	Address string `json:"ip_address" yaml:"ip_address"`
	Gateway string `json:"gateway" yaml:"gateway"`

	Priority int `json:"priority" yaml:"priority"`
}

func (networkInterface *NetworkInterface) PriorityGate() int {
	return networkInterface.Priority
}

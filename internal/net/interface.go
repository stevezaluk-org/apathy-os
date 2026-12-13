package net

// NetworkInterface Represents a high level network interface that is marshaled from a manifest config file
type NetworkInterface struct {
	Name      string `json:"name" yaml:"name"`
	Address   string `json:"ip_address" yaml:"ip_address"`
	Broadcast string `json:"broadcast" yaml:"broadcast"`
	Gateway   string `json:"gateway" yaml:"gateway"`

	Priority int `json:"priority" yaml:"priority"`
}

// PriorityGate Returns the priority gate for a given task
func (networkInterface *NetworkInterface) PriorityGate() int {
	return networkInterface.Priority
}

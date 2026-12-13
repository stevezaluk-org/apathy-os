package dns

import (
	"fmt"
	"os"
	"strings"
)

// WriteResolvConf Writes the file /etc/resolv.conf with the nameservers provided. If no nameservers are provided, it returns without writing the file
func WriteResolvConf(nameservers []string) error {
	if len(nameservers) == 0 {
		return nil
	}

	ns := fmt.Sprintf("nameserver %s\n", strings.Join(nameservers, " "))
	if err := os.WriteFile("/etc/resolv.conf", []byte(ns), 0600); err != nil {
		return fmt.Errorf("dns: failed to write /etc/resolv.conf: %v", err)
	}

	return nil
}

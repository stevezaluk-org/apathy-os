// MIT License
//
// Copyright (c) 2026 Steven A. Zaluk
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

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

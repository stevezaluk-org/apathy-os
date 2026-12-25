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

package service

import (
	"encoding/json"
	"fmt"
	"os"
)

// Service Represents a service that should be started
type Service struct {
	// Name The name of the service
	Name string `json:"name"`

	// Exec The binary to exec as a part of starting the service
	Exec string `json:"exec"`

	// Arguments A list of arguments to append to Service.Exec when starting the service
	Args []string `json:"args"`

	// Env Environment variables that the service should start with
	Env []string `json:"env"`

	// Priority A number dictating when the service should start, relative to other services
	Priority int `json:"priority"`

	// AllocateTty If set to true, provide the service a TTY and map it to stdin
	AllocateTty bool `json:"allocate_tty"`

	// MaxRestartCount The maximum number of times that this service will be autoamtically restarted on crash
	MaxRestartCount int `json:"max_restart_count"`
}

// String Returns the service represented as a string
func (service *Service) String() string {
	return fmt.Sprintf("%s (%d) -> ./%s %s",
		service.Name, service.Priority, service.Exec, service.Args)
}

// PriorityGate Returns the priority of the service. Lower number means the service starts sooner, higher means later,
// and services with the same number are started concurrently
func (service *Service) PriorityGate() int {
	return service.Priority
}

// FromFile Reads a JSON file at its respective path and unmarshals it to a service
func FromFile(path string) (*Service, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read service file: %v", err)
	}

	ret := new(Service)
	if err := json.Unmarshal(contents, ret); err != nil {
		return nil, fmt.Errorf("unmarshal error when reading service file: %v", err)
	}

	return ret, nil
}

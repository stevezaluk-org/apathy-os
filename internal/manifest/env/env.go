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

package env

import (
	"fmt"
	"os"

	"github.com/stevezaluk-org/apathy-os/internal/machinery/pool"
)

type EnvironmentVariable struct {
	// Key The name of the environment variable
	Key string `yaml:"key" json:"key"`

	// Value Values of the environment variable
	Value string `yaml:"value" json:"value"`
}

// PriorityGate Always returns 0 on an environment variable since there is no reason that one set of env vars should be
// created before or after another set
func (envVar *EnvironmentVariable) PriorityGate() int {
	return 0
}

// Set Sets an environment variable and returns a wrapped error from it
func Set(env *EnvironmentVariable) error {
	if err := os.Setenv(env.Key, env.Value); err != nil {
		return fmt.Errorf("failed to set environment variable: %v", err)
	}

	return nil
}

// SetAll Sets all environment variables defined. Priority is ignored here.
func SetAll(env []*EnvironmentVariable) error {
	pool := pool.NewPriorityPool[*EnvironmentVariable]()
	pool.AddMultiple(env)

	if err := pool.Go(Set); err != nil {
		return err
	}

	return nil
}

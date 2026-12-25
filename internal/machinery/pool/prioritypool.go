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

package pool

import (
	"fmt"
	"maps"
	"slices"

	"golang.org/x/sync/errgroup"
)

// PriorityPool A priority pool represents a group of tasks that need a function executed against
// each of them in "priority order". A tasks priority is represented with an unsigned integer
// where lower integers start sooner, higher integers started later, and tasks with the same
// integer start concurrently.
//
// Tasks within a specific priority group do not have guranteed ordering. This means that a task part
// of a priority group can be executed out of order, dependent on how they are inserted
type PriorityPool[T Task] struct {
	tasks map[int][]T
}

// Add Inserts a new task that should be executed, at a given priority
func (pool *PriorityPool[T]) Add(task T) {
	priority := task.PriorityGate()

	// No tasks exist with this priority yet, initialize its slice
	_, ok := pool.tasks[priority]
	if !ok {
		pool.tasks[priority] = make([]T, 0)
	}

	// Insert the task
	pool.tasks[priority] = append(pool.tasks[priority], task)
}

// AddMultiple Like pool.Add but allows you to add an entire slice worth of tasks up front
func (pool *PriorityPool[T]) AddMultiple(tasks []T) {
	if len(tasks) == 0 {
		return
	}

	for _, task := range tasks {
		pool.Add(task)
	}
}

// execute Underlying method for actually processing tasks in priority order. The methods pool.Go and pool.GoReverse wrap this method. This method
// makes no assumptions about priority order and it is the responsibility of the caller to ensure that the priority slice is sorted properly.
func (pool *PriorityPool[T]) execute(f func(T) error, priorities []int) error {
	for _, priority := range priorities {
		tasks := pool.tasks[priority]

		eg := new(errgroup.Group)
		for _, task := range tasks {
			eg.Go(func() error {
				return f(task)
			})
		}

		if err := eg.Wait(); err != nil {
			return fmt.Errorf("pool: Got error while executing task: %v", err)
		}
	}

	return nil
}

// Go Execute the function `f` against each task defined in the task pool. This method fails-fast, and will return on the first error that is
// received in a given priority group. For example, say you have 1, 2, and 3 priorities with 2 tasks each defined. If an error occurs on the second
// task of the priority group 2, the error is collected and this method returns immediately without executing tasks in the priority group of 3
func (pool *PriorityPool[T]) Go(f func(T) error) error {
	return pool.execute(f, slices.Sorted(maps.Keys(pool.tasks)))
}

// GoReverse Operates identically to pool.Go except it processes tasks in reverse priority order. Tasks with higher priority numbers are executed
// before tasks with lower priority numbers
func (pool *PriorityPool[T]) GoReverse(f func(T) error) error {
	priorities := slices.Sorted(maps.Keys(pool.tasks))
	slices.Reverse(priorities)

	return pool.execute(f, priorities)
}

// NewPriorityPool Initializes a new priority pool and returns a pointer to it
func NewPriorityPool[T Task]() *PriorityPool[T] {
	return &PriorityPool[T]{
		tasks: make(map[int][]T, 0),
	}
}

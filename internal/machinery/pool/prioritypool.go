package pool

// PriorityPool A priority pool represents a group of tasks that need a function executed against
// each of them in "priority order". A tasks priority is represented with an unsigned integer
// where lower integers start sooner, higher integers started later, and tasks with the same
// integer start concurrently.
type PriorityPool[T any] struct {
	tasks map[int][]T
}

// NewPriorityPool Initializes a new priority pool and returns a pointer to it
func NewPriorityPool[T any]() *PriorityPool[T] {
	return &PriorityPool[T]{
		tasks: make(map[int][]T, 0),
	}
}

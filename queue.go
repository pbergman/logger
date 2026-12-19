package logger

import (
	"slices"
	"sync"
)

func newObjectQueue[T any](size int) *objectQueue[T] {
	if size < 1 {
		size = 1
	}

	return &objectQueue[T]{
		items: make([]T, 0, size),
		size:  size,
	}
}

type objectQueue[T any] struct {
	mutex sync.Mutex
	items []T
	size  int
}

func (q *objectQueue[T]) Push(item T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if len(q.items) == q.size {
		q.items = slices.Delete(q.items, 0, 1)
	}

	q.items = append(q.items, item)
}

func (q *objectQueue[T]) Drain() []T {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if len(q.items) == 0 {
		return nil
	}

	var items = q.items
	q.items = make([]T, 0, q.size)

	return items
}

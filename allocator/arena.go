package allocator

import "errors"

type Arena struct {
	offset int
	limit  int
}

// NewArena  creates an arena of `size` bytes
func NewArena(size int) *Arena {
	if size <= 0 || size > len(heap) {
		size = len(heap) / 4 //default 1/4th of the heap
	}
	return &Arena{
		offset: 0,
		limit:  size,
	}
}

// Alloc allocator `size` bytes from the arean.
func (a *Arena) Alloc(size int) (int, error) {
	if size <= 0 {
		return -1, errors.New("invalid size")
	}
	if a.offset+size > a.limit {
		return -1, errors.New("arean out of memory")
	}

	ptr := a.offset
	a.offset += size
	return ptr, nil
}

// Reset resets the arena to reuse memory
func (a *Arena) Reset() {
	a.offset = 0
}

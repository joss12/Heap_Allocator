package allocator

import "errors"

// Calloc allocates memory for n elements of size 'size' and zeroes them.

func Calloc(n, size int) (int, error) {
	total := n * size
	if total <= 0 {
		return -1, errors.New("invalid size")
	}

	ptr, err := Malloc(total)
	if err != nil {
		return -1, err
	}

	start := ptr
	end := ptr + total
	if end > len(heap) {
		return -1, errors.New("heap overflow")
	}

	for i := start; i < end; i++ {
		heap[i] = 0
	}

	return ptr, nil
}

package allocator

import "errors"

// Realloc resizes the memory block at ptr to newSize bytes.
// It  returns the newpointer, which may differ from the old one.
func Realloc(ptr, newSize int) (int, error) {
	if newSize <= 0 {
		return -1, errors.New("invalid size")
	}

	//Locate the block  pointer
	curr := head
	for curr != nil {
		if curr.offset+headerSize() == ptr {
			//Case1  : block is already bi enough
			if curr.size >= newSize {
				curr.size = newSize // shrink in-place
				writeHeaderToHeap(curr)
				return ptr, nil
			}

			//Case 2: need a new block
			newPtr, err := Malloc(newSize)
			if err != nil {
				return -1, err
			}

			//Copy data from old block to new
			oldStart := ptr
			oldEnd := curr.offset + headerSize() + curr.size
			newEnd := newPtr + newSize

			if oldEnd > len(heap) {
				oldEnd = len(heap)
			}
			if newEnd > len(heap) {
				newEnd = len(heap)
			}

			copy(heap[newPtr:newEnd], heap[oldStart:oldEnd])

			_ = Free(ptr)
			return newPtr, nil
		}
		curr = curr.next
	}
	return -1, errors.New("pointer not found for realloc")
}

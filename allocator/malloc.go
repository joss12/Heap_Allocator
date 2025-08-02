package allocator

import (
	"errors"
	"fmt"
)

// Malloc allocates a block of memory of the given size.
// It returns the offset to the allocated block's usable memory.
func Malloc(size int) (int, error) {
	return safe(func() (int, error) {
		if size <= 0 {
			return -1, errors.New("invalid size")
		}
		curr := head
		for curr != nil {
			fmt.Printf("[malloc] checking block at offset %d: size=%d, free=%v\n",
				curr.offset, curr.size, curr.free)

			if curr.free && curr.size >= size {
				splitBlock(curr, size)

				// After splitting, check again if this block is still usable
				if curr.free && curr.size >= size {
					curr.free = false
					writeHeaderToHeap(curr)

					ptr := curr.offset + headerSize()
					trackedMalloc(ptr)
					return ptr, nil
				}

				// If the current block is no longer suitable, restart search
				return Malloc(size)
			}
			curr = curr.next
		}
		return -1, errors.New("no suitable block found")

	})

}

// splitBlock breaks a free block into two if there's enough remaining space.
// It will not split if the remaining size is too small to form another valid block.
func splitBlock(block *BlockHeader, size int) {
	remaining := block.size - size - headerSize()

	// Only split if remaining space is usable
	if remaining < 1 {
		return
	}

	newOffset := block.offset + headerSize() + size

	newBlock := &BlockHeader{
		size:   remaining,
		free:   true,
		offset: newOffset,
		next:   block.next,
	}
	writeHeaderToHeap(newBlock)

	block.size = size
	block.next = newBlock
}

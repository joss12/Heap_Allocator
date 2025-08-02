package allocator

import (
	"errors"
	"fmt"
)

func Free(ptr int) error {
	var result error
	safeVoid(func() {
		if ptr < headerSize() || ptr >= len(heap) {
			result = errors.New("invalid pointer")
			return
		}
		curr := head
		for curr != nil {
			if curr.offset+headerSize() == ptr {
				fmt.Printf("[free] matched block at offset %d\n", curr.offset)
				curr.free = true
				writeHeaderToHeap(curr)
				mergeFreeBlocks()
				trackFree(ptr)
				result = nil
				return
			}
			curr = curr.next
		}
		result = errors.New("pointer not found")
	})
	return result
}

func mergeFreeBlocks() {
	curr := head
	for curr != nil && curr.next != nil {
		if curr.free && curr.next.free {
			curr.size += headerSize() + curr.next.size
			curr.next = curr.next.next
		} else {
			curr = curr.next
		}
	}
}

package allocator

import "fmt"

var trackedAllocations = make(map[int]bool)

// trackMalloc register a malloc'd block
func trackedMalloc(ptr int) {
	trackedAllocations[ptr] = true
}

// trackFree unregisters a freed block
func trackFree(ptr int) {
	delete(trackedAllocations, ptr)
}

// PrintLeaks shows any  blocks that were  allocated but never freed
func PrintLeaks() {
	fmt.Println("\n[Leak Report]")
	if len(trackedAllocations) == 0 {
		fmt.Println("No memory leaks.")
		return
	}

	for ptr := range trackedAllocations {
		block := findBlockByPtr(ptr)
		if block != nil {
			fmt.Printf("Leaked block at offset %d - size: %d bytes\n", block.offset, block.size)
		}
	}

}

func findBlockByPtr(ptr int) *BlockHeader {
	curr := head
	for curr != nil {
		if curr.offset+headerSize() == ptr {
			return curr
		}
		curr = curr.next
	}
	return nil
}

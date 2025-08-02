package allocator

import "fmt"

func PrintHeapState() {
	fmt.Println("\n[Heap State]")
	fmt.Println("Offset\t\tSize\t\tStatus")

	curr := head
	for curr != nil {
		status := "USED"
		if curr.free {
			status = "FREE"
		}
		fmt.Printf("%d\t\t%d\t\t%s\n", curr.offset, curr.size, status)
		curr = curr.next
	}
	fmt.Println("")
}

func DebugByte(offset int) byte {
	if offset < 0 || offset >= len(heap) {
		return 0
	}
	return heap[offset]
}

func HeapWrite(offset int, val byte) {
	if offset >= 0 && offset < len(heap) {
		heap[offset] = val
	}
}

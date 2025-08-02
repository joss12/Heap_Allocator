package allocator

//import "errors"

const (
	HEAP_SIZE = 1024 * 1024 // 1 MB
)

var (
	heap []byte
	head *BlockHeader
)

func InitHeap() {
	heap = make([]byte, HEAP_SIZE)
	head = &BlockHeader{
		size:   HEAP_SIZE - headerSize(),
		free:   true,
		offset: 0,
		next:   nil,
	}
	writeHeaderToHeap(head)
}

func headerSize() int {
	return 16 // simulated header size
}

func writeHeaderToHeap(b *BlockHeader) {
	heap[b.offset] = byte(boolToInt(b.free))
	heap[b.offset+1] = 0
	for i := 0; i < 8; i++ {
		heap[b.offset+2+i] = byte(b.size >> (i * 8))
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func ResetHeap() {
	heap = nil
	head = nil
}

package allocator_test

import (
	"guithub.com/heap_allocator/allocator"
	"testing"
)

func BenchmarkMalloc(b *testing.B) {
	allocator.InitHeap()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = allocator.Malloc(64)
	}
}

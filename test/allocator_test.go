package test

import (
	"testing"

	"guithub.com/heap_allocator/allocator"
)

func TestAllocator(t *testing.T) {
	allocator.InitHeap()

	ptr1, err := allocator.Malloc(100)
	if err != nil {
		t.Fatalf("Malloc failed: %v", err)
	}

	ptr2, err := allocator.Malloc(200)
	if err != nil {
		t.Fatalf("Second malloc failed: %v", err)
	}

	// 🔍 Log manually to confirm offset
	t.Logf("ptr1 = %d, ptr2 = %d", ptr1, ptr2)

	err = allocator.Free(ptr1)
	if err != nil {
		t.Fatalf("Free failed: %v", err)
	}

	ptr3, err := allocator.Malloc(50)
	if err != nil {
		t.Fatalf("Malloc after free failed: %v", err)
	}

	// 🔍 We now check that ptr3 == ptr1
	if ptr3 != ptr1 {
		t.Fatalf("Memory not reused after free: ptr3=%d, ptr1=%d", ptr3, ptr1)
	}
}

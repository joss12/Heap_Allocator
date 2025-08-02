// main.go
package main

import (
	"fmt"

	"guithub.com/heap_allocator/allocator"
)

func main() {
	allocator.InitHeap()

	ptr1, _ := allocator.Malloc(10)
	_, _ = allocator.Malloc(200)

	allocator.PrintHeapState() // first view

	_ = allocator.Free(ptr1)

	fmt.Println("After free:")
	allocator.PrintHeapState() //  see freed block

	_, _ = allocator.Malloc(50)

	fmt.Println("After malloc(50):")
	allocator.PrintHeapState() // reused block

	fmt.Println("Testing calloc(5, 4)")
	ptr, _ := allocator.Calloc(5, 4)

	fmt.Printf("calloc allocated at offset: %d\n", ptr)
	fmt.Print("calloc memory content: ")
	for i := 0; i < 20; i++ {
		fmt.Printf("%d", allocator.DebugByte(ptr+i))
	}
	fmt.Println()

	fmt.Println("Testing realloc")
	ptr, _ = allocator.Malloc(20)

	for i := 0; i < 20; i++ {
		allocator.HeapWrite(ptr+i, byte(i+1))
	}

	fmt.Println("Before realloc (20 ->  40)")
	for i := 0; i < 20; i++ {
		fmt.Printf("%d", allocator.DebugByte(ptr+i))
	}
	fmt.Println()

	ptr2, _ := allocator.Realloc(ptr, 40)
	fmt.Println("Afer realloc to 40 bytes:")
	for i := 0; i < 20; i++ {
		fmt.Printf("%d", allocator.DebugByte(ptr2+i))
	}
	fmt.Println()

	fmt.Println("=== Arena Allocator ===")
	arena := allocator.NewArena(128)

	aptr1, err := arena.Alloc(32)
	if err != nil {
		fmt.Println("Arena alloc  failed:", err)
	} else {
		fmt.Printf("arena allocated 32 at offset %d\n", aptr1)
	}

	aptr2, _ := arena.Alloc(64)
	fmt.Printf("arena allocated 64 at offset %d\n", aptr2)

	arena.Reset()
	aptr3, _ := arena.Alloc(100)
	fmt.Printf("arena  after reset, allocated 100 at offset %d\n", aptr3)
	allocator.PrintLeaks()

	_ = allocator.Free(ptr2)
	_ = allocator.Free(aptr3)
	_ = allocator.Free(ptr)
	_ = allocator.Free(ptr2)

}

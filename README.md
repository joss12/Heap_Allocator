
# 🧠 Custom Heap Allocator in Go

A fully functional, zero-dependency heap memory allocator implemented from scratch in pure Go.

> Features `malloc`, `free`, `calloc`, `realloc`, arena allocator, leak tracking, thread-safety, and visual heap inspection — all built with low-level memory simulation using `[]byte`.

---

## 🚀 Features

- ✅ `malloc(size)` — Allocate memory blocks
- ✅ `free(ptr)` — Free allocated memory
- ✅ `calloc(n, size)` — Allocate zeroed memory
- ✅ `realloc(ptr, newSize)` — Resize memory safely
- ✅ Arena allocator — ultra-fast linear allocation with `Reset()`
- ✅ `PrintHeapState()` — View current heap layout
- ✅ Leak Tracker — Find unreleased memory
- ✅ Thread-safe — All operations use `sync.Mutex`
- ✅ No external packages — 100% pure Go

---

## 🧬 Architecture
heap_allocator/
├── allocator/
│ ├── malloc.go # malloc and block splitting
│ ├── free.go # free and block merging
│ ├── calloc.go # zero-initialized allocation
│ ├── realloc.go # memory resizing with copy
│ ├── arena.go # fast linear arena allocator
│ ├── debug.go # visual dump + heap access
│ ├── leaks.go # leak tracking
│ ├── lock.go # mutex protection
│ ├── heap.go # heap and block list setup
│ ├── block.go # block metadata struct
├── main.go # usage demo
├── go.mod
└── README.md


## 🧪 Usage Example

```go
allocator.InitHeap()

ptr, _ := allocator.Malloc(64)
allocator.HeapWrite(ptr, 42)

allocator.Free(ptr)
allocator.PrintHeapState()

ptr2, _ := allocator.Calloc(4, 8)
ptr3, _ := allocator.Realloc(ptr2, 64)

arena := allocator.NewArena(128)
a1, _ := arena.Alloc(32)
arena.Reset()

allocator.PrintLeaks()


[Leak Report]
⚠️ Leaked block at offset 242 — size: 64 bytes
⚠️ Leaked block at offset 324 — size: 32 bytes



go func() {
    ptr, _ := allocator.Malloc(128)
    // ...
    allocator.Free(ptr)
}()


func BenchmarkMalloc(b *testing.B) {
    allocator.InitHeap()
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        allocator.Malloc(64)
    }
}


go test -bench=. ./allocator


BenchmarkMalloc-8   	50000000	        28 ns/op



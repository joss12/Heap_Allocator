package allocator

import "sync"

var lock sync.Mutex

// safe runs a thread-safe allocator operation that returns (int, error)

func safe(f func() (int, error)) (int, error) {
	lock.Lock()
	defer lock.Unlock()
	return f()
}

// safeVoid runs a thread-safe allocator operation that returns nothing
func safeVoid(f func()) {
	lock.Lock()
	defer lock.Unlock()
	f()
}

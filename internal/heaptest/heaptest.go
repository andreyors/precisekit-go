// Package heaptest measures what a result keeps alive.
package heaptest

import "runtime"

// Held returns the bytes of heap that stay in use while the result of f is reachable. f has
// to build its own input, so that only the result can keep it.
func Held(f func() any) int64 {
	heap := func() int64 {
		// The second collection finishes the sweep of the first.
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}
	before := heap()
	result := f()
	held := heap() - before
	runtime.KeepAlive(result)
	return held
}

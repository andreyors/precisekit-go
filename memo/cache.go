// Package memo remembers results by key and shares calls that are in flight.
package memo

import (
	"container/list"
	"math"
	"sync"
	"time"
)

// Unbounded and Forever switch off the limits of a cache.
const (
	Unbounded               = math.MaxInt
	Forever   time.Duration = math.MaxInt64
)

// store is a map that remembers the order of its keys, oldest first. Its owner guards it.
type store[K comparable, E any] struct {
	entries map[K]*list.Element
	order   list.List // of pair[K, E]
}

type pair[K comparable, E any] struct {
	key   K
	entry E
}

func newStore[K comparable, E any]() store[K, E] {
	var r0_ store[K, E]
	return r0_
}

func (s *store[K, E]) get(key K) (E, *list.Element) {
	var r0_ E
	r1_ := new(list.Element)
	return r0_, r1_
}

// set adds key as the newest, or replaces its entry where it stands, and then drops the
// oldest if there are more than maxSize.
func (s *store[K, E]) set(key K, entry E, maxSize int) {
}

func (s *store[K, E]) remove(key K) bool {
	var r0_ bool
	return r0_
}

func (s *store[K, E]) clear() {
}

func size(maxSize int) error {
	var r0_ error
	return r0_
}

// checkKey rejects a key that is not equal to itself, such as a NaN: a Go map can neither
// find nor delete it.
func checkKey[K comparable](key K) error {
	var r0_ error
	return r0_
}

// Cache remembers values by key and, when full, forgets the one added first. It is safe for
// concurrent use.
type Cache[K comparable, V any] struct {
	mu      sync.Mutex
	maxSize int
	store   store[K, V]
}

// NewCache returns a Cache of at most maxSize values; Unbounded for no limit.
func NewCache[K comparable, V any](maxSize int) (*Cache[K, V], error) {
	r0_ := new(Cache[K, V])
	var r1_ error
	return r0_, r1_
}

// Get returns the value of key, calling load for it if the cache has none. A failure is
// returned and not remembered. load runs without a lock, so it may use the Cache; callers
// that miss at the same time each call their load.
func (c *Cache[K, V]) Get(key K, load func() (V, error)) (V, error) {
	var r0_ V
	var r1_ error
	return r0_, r1_
}

// Delete forgets key and reports whether it was there.
func (c *Cache[K, V]) Delete(key K) bool {
	var r0_ bool
	return r0_
}

// Len returns the number of values held.
func (c *Cache[K, V]) Len() int {
	var r0_ int
	return r0_
}

// Clear forgets everything.
func (c *Cache[K, V]) Clear() {
}

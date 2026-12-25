// Package lib has the shapes of open policy agent's util package.
package lib

// T is a concise way to refer to any.
type T any

type Equals func(T, T) bool

type Hash func(T) int

type entry[K any, V any] struct {
	k    K
	v    V
	next *entry[K, V]
}

type Typed[K any, V any] struct {
	eq    func(K, K) bool
	hash  func(K) int
	table map[int]*entry[K, V]
	size  int
}

type HashMap = Typed[T, T]

func NewTyped[K any, V any](eq func(K, K) bool, hash func(K) int) *Typed[K, V] {
	return &Typed[K, V]{eq: eq, hash: hash, table: map[int]*entry[K, V]{}}
}

func NewHashMap(eq func(T, T) bool, hash func(T) int) *HashMap { return &HashMap{eq: eq, hash: hash, table: map[int]*entry[T, T]{}} }

func (h *Typed[K, V]) Put(k K, v V) {
	n := h.hash(k)
	for e := h.table[n]; e != nil; e = e.next {
		if h.eq(e.k, k) {
			e.v = v
			return
		}
	}
	h.table[n] = &entry[K, V]{k, v, h.table[n]}
	h.size++
}

func (h *Typed[K, V]) Get(k K) (V, bool) {
	for e := h.table[h.hash(k)]; e != nil; e = e.next {
		if h.eq(e.k, k) {
			return e.v, true
		}
	}
	var zero V
	return zero, false
}

type Traversal interface {
	Edges(u T) []T
	Visited(u T) bool
}

type Iter func(u T) bool

func DFS(t Traversal, f Iter, u T) bool {
	if t.Visited(u) {
		return false
	}
	if f(u) {
		return true
	}
	for _, v := range t.Edges(u) {
		if DFS(t, f, v) {
			return true
		}
	}
	return false
}

func DFSPath(t Traversal, eq Equals, a, z T) []T {
	p := dfs(t, eq, a, z, []T{})
	for i := len(p)/2 - 1; i >= 0; i-- {
		o := len(p) - i - 1
		p[i], p[o] = p[o], p[i]
	}
	return p
}

func dfs(t Traversal, eq Equals, u, z T, path []T) []T {
	if t.Visited(u) {
		return path
	}
	for _, v := range t.Edges(u) {
		if eq(v, z) {
			path = append(path, z)
			path = append(path, u)
			return path
		}
		if p := dfs(t, eq, v, z, path); len(p) > 0 {
			path = append(p, u)
			return path
		}
	}
	return path
}

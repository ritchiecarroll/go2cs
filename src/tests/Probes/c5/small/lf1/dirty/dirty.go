package dirty

import "maps"

type Cloneable[V any] interface{ Clone() V }

type CloneableMap[K comparable, V any] map[K]V

func (m CloneableMap[K, V]) Clone() CloneableMap[K, V] { return maps.Clone(m) }

type Map[K comparable, V Cloneable[V]] struct{ m map[K]V }

func (m *Map[K, V]) Set(k K, v V) {
	if m.m == nil {
		m.m = map[K]V{}
	}
	m.m[k] = v
}

func (m *Map[K, V]) Get(k K) V { return m.m[k].Clone() }

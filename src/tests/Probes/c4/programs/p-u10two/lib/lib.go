package lib

type Keyed interface{ Key() string }
type Entry[K comparable, V any] struct { K K; V V }

func (e Entry[K, V]) Key() K { return e.K }

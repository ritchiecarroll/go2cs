package lib

type Stage[T any] func(T) T

func (s Stage[T]) Apply(v T) T     { return s(v) }
func (s Stage[T]) Pair(v T) (T, T) { return v, s(v) }
func (s *Stage[T]) Clear()         { *s = nil }

type Applier[T any] interface{ Apply(T) T }

type Kept[K comparable, V any] struct{ M map[K]V }

func (k Kept[K, V]) Load(key K) V     { return k.M[key] }
func (k *Kept[K, V]) Save(key K, v V) { k.M[key] = v }

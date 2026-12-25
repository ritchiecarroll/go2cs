package lib

type Agg interface{ Mark() string }

type Hist[N int64 | float64] struct{ Count N }

func (h Hist[N]) Mark() string { return "hist" }

type Any1[T any] struct{ V T }

func (a Any1[T]) Mark() string { return "any1" }

type KV[K comparable, V any] struct {
	Key K
	Val V
}

func (KV[K, V]) Mark() string { return "kv" }

func Kind(a Agg) string {
	switch a.(type) {
	case Hist[int64]:
		return "hist64"
	case Any1[string]:
		return "any1-string"
	case Any1[[]string]:
		return "any1-strings"
	case KV[string, int]:
		return "kv-string-int"
	}
	return "other"
}

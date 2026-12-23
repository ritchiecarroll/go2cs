package lib

// Key's type set names one array length.
type Key interface{ ~[4]byte }

// Box holds a key the caller can reach and one it cannot.
type Box[K Key] struct {
	Open   K
	hidden K
}

func (b *Box[K]) Bump() (K, K) {
	b.Open[0]++
	b.hidden[1]++
	return b.Open, b.hidden
}

// Zero is exported, so its C# arity is fixed.
func Zero[K Key]() (k K) { return }

// Last finds the last key of a list.
func Last[K Key](list []K) (last K, ok bool) {
	for _, k := range list {
		last, ok = k, true
	}
	return
}

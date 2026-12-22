// Package other spells the anonymous interfaces lib spells, and neither imports the other.
package other

func Heft(x any) (int, bool) {
	v, ok := x.(struct{ V interface{ Heft() int } })
	if !ok || v.V == nil {
		return 0, ok
	}
	return v.V.Heft(), ok
}

func Drop(x any) bool {
	_, ok := x.(struct{ V interface{ drop() } })
	return ok
}

func Signatures(x any) (same, parameter, result, direction bool) {
	_, same = x.(struct {
		V interface {
			Digest([2]byte) [4]byte
			Notify(chan<- int)
		}
	})
	_, parameter = x.(struct {
		V interface {
			Digest([3]byte) [4]byte
			Notify(chan<- int)
		}
	})
	_, result = x.(struct {
		V interface {
			Digest([2]byte) [5]byte
			Notify(chan<- int)
		}
	})
	_, direction = x.(struct {
		V interface {
			Digest([2]byte) [4]byte
			Notify(chan int)
		}
	})
	return
}

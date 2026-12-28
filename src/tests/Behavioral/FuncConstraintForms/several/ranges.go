package several

import "fmt"

func overChan[F ~func() int](ch chan func() int) int {
	var f F
	n := 0
	for f = range ch {
		n += f()
	}
	return n
}

func overRecv[F ~func() int](ch <-chan F) (n int) {
	var f func() int
	for f = range ch {
		n += f()
	}
	for g := range ch {
		n += g()
	}
	return
}

type hold[F ~func() int] struct{ f F }

func overField[F ~func() int](ch chan func() int) int {
	var h hold[F]
	hs := make([]F, 1)
	for h.f = range ch {
		break
	}
	for hs[0] = range ch {
		break
	}
	return h.f() + hs[0]()
}

func overIter[F ~func() int](seq func(func(func() int) bool), seq2 func(func(int, func() int) bool), fs [2]func() int, m map[string]func() int) (n int) {
	var f F
	for f = range seq {
		n += f()
	}
	for _, f = range seq2 {
		n += f()
	}
	for _, f = range fs {
		n += f()
	}
	for _, f = range m {
		n += f()
	}
	var i int
	for i, f = range fs {
		n += i * f()
	}
	return
}

// channels ranges over channels and iterators.
func channels() {
	ch := make(chan func() int, 4)
	ch <- func() int { return 1 }
	ch <- func() int { return 2 }
	ch <- func() int { return 3 }
	ch <- func() int { return 4 }
	fmt.Println(overField[Fn](ch))
	close(ch)
	fmt.Println(overChan[Fn](ch))
	c2 := make(chan Fn, 2)
	c2 <- func() int { return 5 }
	close(c2)
	fmt.Println(overRecv(c2))
	one := one(1)
	fmt.Println(overIter[Fn](func(y func(func() int) bool) { _ = y(one) && y(one) }, func(y func(int, func() int) bool) { y(1, one) }, [2]func() int{one, one}, map[string]func() int{"a": one}))
}

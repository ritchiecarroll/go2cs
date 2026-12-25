package main

import (
	"fmt"
	"iter"
	"sync"
)

type inner struct{ v int }

type base struct{ inner }

type outer struct{ base }

var kept *inner

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Each(seq iter.Seq[int]) {
	for v := range seq {
		i.v += v
	}
}

func (i *inner) EachSet(seq iter.Seq[int]) {
	for v := range seq {
		i.Set(i.v + v)
	}
}

func (i *inner) EachKeep(seq iter.Seq[int]) {
	kept = i
	for v := range seq {
		i.v += v
	}
}

func (i *inner) ParenSet(v int) { (i.Set)(v) }

func (o *outer) viaEach(seq iter.Seq[int]) { (*o).base.inner.Each(seq) }

type ginner[T any] struct{ v int }

func (g *ginner[T]) Each(seq iter.Seq[int]) {
	for v := range seq {
		g.v += v
	}
}

type lk struct{ mu sync.Mutex }

type lw struct{ lk }

type gbase struct{ g ginner[int] }

type gouter struct{ b gbase }

func seq3(yield func(int) bool) {
	for _, v := range []int{1, 2, 3} {
		if !yield(v) {
			return
		}
	}
}

func main() {
	op := &outer{}
	(*op).base.inner.Each(seq3)
	fmt.Println("deref each:", op.v)

	op = &outer{}
	op.base.inner.Each(seq3)
	fmt.Println("implicit each:", op.v)

	op = &outer{}
	(*op).base.inner.EachSet(seq3)
	fmt.Println("deref eachset:", op.v)

	op = &outer{}
	(*op).base.inner.EachKeep(seq3)
	fmt.Println("deref eachkeep:", op.v, kept == &op.base.inner)

	op = &outer{}
	op.viaEach(seq3)
	fmt.Println("inside method each:", op.v)

	gp := &gouter{}
	(*gp).b.g.Each(seq3)
	fmt.Println("generic each:", gp.b.g.v)

	lp := &lw{}
	for v := range seq3 {
		if v == 3 {
			(*lp).lk.mu.Lock()
		}
	}
	fmt.Println("box statement in range-func body held:", !lp.mu.TryLock())

	op = &outer{}
	(*op).base.inner.ParenSet(5)
	fmt.Println("deref parenset:", op.v)

	op = &outer{}
	op.base.inner.ParenSet(5)
	fmt.Println("implicit parenset:", op.v)
}

// Review probe: a closure that reads a named result which a later return sets.
package main

import (
	"errors"
	"fmt"
	"iter"
)

type Tok struct{ K, V int }

func (t Tok) show(s string) { fmt.Println(s, t) }

type box[T any] struct{ items []T }

func (b *box[T]) first() (v T, ok bool) {
	defer func() { fmt.Println("  generic method sees", v, ok) }()
	if len(b.items) == 0 {
		return v, false
	}
	return b.items[0], true
}

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func pairs() iter.Seq2[string, Tok] {
	return func(yield func(string, Tok) bool) {
		_ = yield("a", Tok{1, 1}) && yield("b", Tok{2, 2})
	}
}

// 1: a literal with its own named results inside a function with named results
func nestedOwn() (t Tok, err error) {
	defer func() { fmt.Println("  outer sees", t, err) }()
	inner := func() (t Tok, err error) {
		defer func() { fmt.Println("  inner sees", t, err) }()
		return Tok{1, 2}, errors.New("inner")
	}
	u, e := inner()
	return Tok{u.K + 10, u.V + 10}, fmt.Errorf("outer of %w", e)
}

// 2: range over a func whose body returns
func rangeFunc(stop int) (t Tok, xs []int) {
	defer func() { fmt.Println("  range func sees", t, xs) }()
	for i := range seq(5) {
		if i == stop {
			return Tok{i, i}, []int{i}
		}
	}
	for name, tok := range pairs() {
		if name == "b" {
			return tok, nil
		}
	}
	return
}

// 3: an assignment in an inner block, then a bare return
func bare(n int) (t Tok, err error) {
	if n < 0 {
		t = Tok{-1, -1}
	}
	defer func() { fmt.Println("  bare sees", t, err) }()
	if n > 0 {
		{
			t.K = n
			t, err = Tok{t.K, 7}, errors.New("big")
		}
		return
	}
	if u, err := (Tok{3, 3}), errors.New("shadow"); n == 0 {
		return u, err
	}
	return
}

// 4: two results where one is itself
func itself(n int) (t Tok, u Tok, s string) {
	defer func() { fmt.Println("  itself sees", t, u, s) }()
	t, u, s = Tok{1, 1}, Tok{2, 2}, "set"
	switch n {
	case 0:
		return t, t, s
	case 1:
		return u, u, (s)
	case 2:
		return (t), (u), s + "!"
	}
	return u, t, "swap"
}

// 5: a goto and a loop put the return before the defer statement in the text
func jump() (t Tok, name string) {
	i := 0
again:
	if i == 1 {
		return Tok{9, 9}, "jumped"
	}
	defer func() { fmt.Println("  goto sees", t, name) }()
	i++
	goto again
}

func loopBefore() (xs []int, m map[string]int) {
	for i := 0; ; i++ {
		if i == 2 {
			return []int{i}, map[string]int{"i": i}
		}
		defer func() { fmt.Println("  loop sees", xs, m, i) }()
	}
}

// 6: every kind of result
func kinds() (n int, s string, p *Tok, f func() int, e error, a any, c complex128, arr [2]Tok, ch chan Tok, b []byte) {
	defer func() {
		fmt.Println("  kinds sees", n, s, p != nil && p.K == 5, f != nil && f() == 6, e, a, c, arr, cap(ch), string(b))
	}()
	return 1, "two", &Tok{5, 5}, func() int { return 6 }, errors.New("seven"), Tok{8, 8}, 9i, [2]Tok{{1, 0}, {1, 1}}, make(chan Tok, 12), []byte("13")
}

// 7: a closure kept in a variable and called by defer; one handed to a function; a method value
func kept() (t Tok) {
	show := func() { fmt.Println("  kept sees", t) }
	defer show()
	defer run(func() { fmt.Println("  handed sees", t) })
	defer t.show("  method value sees")
	t = Tok{1, 1}
	defer t.show("  method value sees")
	return Tok{2, 2}
}

func run(f func()) { f() }

// 8: generics, a method with a pointer receiver, recursion
func pick[T comparable, S ~[]T](items S, want T) (found T, at int, rest S) {
	defer func() { fmt.Println("  pick sees", found, at, rest) }()
	for i, item := range items {
		if item == want {
			return item, i, items[i+1:]
		}
	}
	return found, -1, nil
}

func depth(n int) (t Tok) {
	defer func() { fmt.Print(" ", t) }()
	if n == 0 {
		return Tok{0, 0}
	}
	inner := depth(n - 1)
	return Tok{n, inner.K}
}

// 9: select, switch and a type switch that shadows
func chosen(value any) (t Tok, err error) {
	defer func() { fmt.Println("  chosen sees", t, err) }()
	ch := make(chan Tok, 1)
	ch <- Tok{4, 4}
	switch t := value.(type) {
	case Tok:
		return t, nil
	case error:
		return Tok{}, t
	}
	select {
	case got := <-ch:
		return got, errors.New("selected")
	default:
	}
	return
}

// 10: the deferred literal writes one result and only reads the other
func mixed() (t Tok, err error) {
	defer func() {
		if err != nil {
			t.V = -1
		}
	}()
	defer func() { fmt.Println("  mixed sees", t, err) }()
	return Tok{3, 3}, errors.New("mixed")
}

// 11: a result read by a goroutine that the function waits for in a deferred call
func waited() (t Tok) {
	done := make(chan bool)
	release := make(chan bool)
	go func() {
		<-release
		fmt.Println("  goroutine sees", t)
		done <- true
	}()
	defer func() { release <- true; <-done }()
	return Tok{6, 6}
}

func main() {
	fmt.Println(nestedOwn())
	fmt.Println(rangeFunc(2))
	fmt.Println(rangeFunc(9))
	for n := range 3 {
		fmt.Println(bare(n - 1))
	}
	for n := range 4 {
		fmt.Println(itself(n))
	}
	fmt.Println(jump())
	fmt.Println(loopBefore())
	n, s, _, _, e, a, c, arr, _, b := kinds()
	fmt.Println(n, s, e, a, c, arr, string(b))
	fmt.Println(kept())
	fmt.Println(pick([]string{"a", "b", "c"}, "b"))
	fmt.Println(pick([]Tok{{1, 1}}, Tok{2, 2}))
	fmt.Println(depth(3))
	fmt.Println(chosen(Tok{1, 2}))
	fmt.Println(chosen(errors.New("given")))
	fmt.Println(chosen(5))
	fmt.Println(mixed())
	fmt.Println(waited())
	b1 := &box[Tok]{items: []Tok{{7, 7}}}
	fmt.Println(b1.first())
	fmt.Println((&box[string]{}).first())
}

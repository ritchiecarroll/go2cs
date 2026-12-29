package main

import "fmt"

type spot struct {
	N, M int
	A    [2]int
}

func (s *spot) add(d int) { s.N += d }

var tally int
var place spot
var word = "package"

// addressBeforeLocal takes the address of package variables and then declares locals of their names, one of them boxed too.
func addressBeforeLocal() {
	p, q, r, w := &tally, &place.M, &place.A[1], &word
	*p, *q, *r = 4, 5, 6
	place.add(1)
	fmt.Println(tally, place, *w)
	tally := 1
	t := &tally
	*t++
	place := spot{N: 9}
	place.add(1)
	word := []string{*w, "local"}
	fmt.Println(tally, *p, place, *q, *r, word)
}

// addressAndRange assigns the package variables in range clauses without a `:=`; the function has no local of the name.
func addressAndRange() {
	p, q := &tally, &place
	for tally = range 3 {
	}
	for tally, place.A[0] = range []int{7, 8, 9} {
	}
	for _, place.N = range [2]int{20, 30} {
	}
	for word = range map[string]int{"key": 1} {
	}
	place.add(1)
	fmt.Println(*p, *q, *(&word))
}

// addressInClosure takes the address inside a function literal, beside a range and a local of an enclosing block.
func addressInClosure() {
	f := func() *int { return &tally }
	for tally = range 6 {
	}
	{
		tally := 100
		tally++
	}
	*f()++
	fmt.Println(tally)
}

// methodBeforeLocal binds and defers pointer methods of a package variable, and then declares a local of its name.
func methodBeforeLocal() {
	f := place.add
	defer func() { fmt.Println(*f0(), word) }()
	defer place.add(1000)
	f(100)
	place := "local"
	fmt.Println(place, *f0())
}

func f0() *spot { return &place }

func addresses() {
	addressBeforeLocal()
	addressAndRange()
	addressInClosure()
	methodBeforeLocal()
}

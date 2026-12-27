package lib

import "sort"

type Named interface{ Name() string }

func text[E Named](xs []E) (r string) {
	for _, x := range xs {
		r += x.Name() + " "
	}
	return
}

// Read calls back between two reads.
func Read[E Named](xs []E, f func()) string { a := xs[0].Name(); f(); return a + " " + xs[0].Name() }

// Loop calls back in the loop.
func Loop[E Named](xs []E, f func(int)) (r string) {
	for i := range xs {
		f(i)
		r += xs[i].Name() + " "
	}
	return
}
func Sort[E Named](xs []E)              { sort.Slice(xs, func(i, j int) bool { return xs[i].Name() < xs[j].Name() }) }
func Set[E Named](xs []E, x E) string   { xs[1] = x; return text(xs) }
func Keep[E Named](xs []E) func() string { return func() string { return text(xs) } }
func Go[E Named](xs []E, c chan bool) chan string {
	r := make(chan string)
	go func() { <-c; r <- text(xs) }()
	return r
}

type Visitor interface{ Visit(i int) }

func Walk[E Named](xs []E, v Visitor) (r string) {
	for i := range xs {
		v.Visit(i)
		r += xs[i].Name() + " "
	}
	return
}
func Spread[E Named](f func(), xs ...E) string { f(); return text(xs) }

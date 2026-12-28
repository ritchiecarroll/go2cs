// Package counted: a value and a pointer method below one hidden pointer.
package counted

import (
	"fmt"

	"BoundPastHiddenEmbed/counted/lib"
)

type h struct{ *lib.In }
type x struct{ *lib.Row }

func deferred(p h) {
	defer p.Inc()
	defer p.Next()
	old := p.Read
	p.Swap(100)
	fmt.Println(old(), p.Read())
}

func row(p x) {
	defer p.Bump()
	p.Swap(50)
	fmt.Println(p.Get())
}

// Run runs it.
func Run() {
	p := h{lib.NewIn(1)}
	read, add := p.Read, p.Add
	p.Inc()
	fmt.Println(read(), add(10), p.Read())
	inc, next := p.Inc, p.Next
	c := p.Read
	p.Swap(7)
	inc()
	fmt.Println(next(), c(), p.Read())
	deferred(p)
	fmt.Println(p.Read())
	r := x{lib.NewRow(3)}
	bump, get := r.Bump, r.Get
	bump()
	r.Swap(9)
	bump()
	fmt.Println(get(), r.Get())
	row(r)
	fmt.Println(r.Get())
	done := make(chan bool)
	go func() { defer close(done); defer p.Inc() }()
	<-done
	fmt.Println(p.Read())
	var z h = h{&lib.In{}}
	defer func() { fmt.Println("nil", recover() != nil) }()
	g := z.Read
	fmt.Println(g())
}

// Premise row for GEN-DEFINED-OVER-EMBED: a defined type D over a struct S that
// embeds T by value and *U by pointer. Promoted methods and fields of T and U
// are reached through D on a value receiver, a pointer receiver and an
// addressable local.
package main

import "fmt"

type T struct{ n int }

func (t *T) set(v int) { t.n = v }
func (t T) get() int   { return t.n }

type U struct{ hits int }

func (u *U) bump() { u.hits++ }

type S struct {
	T
	*U
	own int
}

type D S

// value receiver: reads only (a copy)
func (d D) show() string {
	return fmt.Sprint("show ", d.n, d.get(), d.hits, d.own)
}

// pointer receiver: writes through D
func (d *D) poke() {
	d.set(7)
	d.n++
	d.bump()
	d.hits += 10
	d.own = 2
}

func main() {
	d := D{U: &U{}}
	d.set(3)              // promoted pointer method of T, on an addressable local
	fmt.Println(d.get())  // promoted value method of T
	fmt.Println(d.n)      // promoted field of T
	d.bump()              // promoted pointer method of *U
	fmt.Println(d.hits)   // promoted field through the pointer embed
	d.hits = 5            // write through the pointer embed
	d.n = 9               // write to the value embed
	fmt.Println(d.show()) // value receiver
	d.poke()              // pointer receiver
	fmt.Println(d.show())
	p := &d
	p.set(11)
	p.bump()
	fmt.Println(p.n, p.hits, p.get())
}

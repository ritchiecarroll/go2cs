package main

import (
	"fmt"

	"InterfaceTupleElement/lib"
)

// sealer wraps another package's interface in a local one with the same method set, as quic-go's packet packer does.
type sealer interface {
	lib.LongSealer
}

func get() (sealer, error) { return lib.Initial() }

func use(s sealer, err error) string { return fmt.Sprint(s.Overhead(), err) }

func main() {
	var s sealer
	var err error
	s, err = lib.Initial()
	fmt.Println("assign", s.Overhead(), err)

	var d sealer
	d, err2 := lib.Initial()
	fmt.Println("define", d.Overhead(), err2)

	r, err := get()
	fmt.Println("return", r.Overhead(), err)

	fmt.Println("argument", use(lib.Initial()))

	var c sealer
	load := func() error {
		var e error
		c, e = lib.Initial()
		return e
	}
	fmt.Println("captured", load(), c.Overhead())

	var a, b sealer = lib.Two()
	fmt.Println("var", a.Overhead(), b.Overhead())

	s, err = lib.None()
	fmt.Println("nil", s == nil, err)

	// CONTROLS: an identical pair, and a ShortSealer into the LongSealer it embeds.
	var one lib.ShortSealer
	one, err = lib.Short()
	fmt.Println("identical", one.Overhead(), one.KeyPhase(), err)

	var long lib.LongSealer
	long, err = lib.Short()
	fmt.Println("embedded", long.Overhead(), err)
}

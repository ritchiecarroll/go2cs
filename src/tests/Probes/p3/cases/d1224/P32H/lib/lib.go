package lib

import "fmt"

type G1 interface {
	Name() string
	lock() string
}

type G2 interface {
	Name() string
	sealed(n int) string
}

type G3 interface {
	Name() string
	sealed(n int) string
	lock() string
}

type Door struct{ N string }

func (d Door) Name() string        { return d.N }
func (d Door) sealed(n int) string { return fmt.Sprint(d.N, ".sealed.", n) }
func (d Door) lock() string        { return d.N + ".lock" }

type Holds struct{ G1 }

func Use1(g G1) string { return g.Name() + " " + g.lock() }
func Use2(g G2) string { return g.Name() + " " + g.sealed(1) }
func Use3(g G3) string { return g.Name() + " " + g.sealed(1) + " " + g.lock() }

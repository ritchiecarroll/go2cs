package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Another package's pointer-receiver methods through two and three levels of value embeds, with a pointer on the
// way or none, and the same through generic structs.

type cache struct {
	sync.RWMutex
	m int
}

type layered struct {
	n int
	cache
}

type viaLayer struct{ *layered }

type words struct{ strings.Builder }

type page struct{ words }

type three struct{ layered }
type own struct{ layered }

func (o *own) Lock() { fmt.Println("own lock") }

type plain struct{ sync.Mutex }
type ownBelow struct{ own }

// One name at two depths: two's Lock is plain's, at depth 2, and not layered's, at depth 3; foreignWins has the
// Mutex's at depth 2 and own's at depth 4; ownWins has own's at depth 1.
type two struct {
	layered
	plain
}

type up struct{ ownBelow }

type foreignWins struct {
	up
	plain
}

type foreignAbove struct{ foreignWins }

type ownWins struct {
	three
	own
}

type tie struct {
	cache
	plain
}
type tieBelow struct{ tie }
type field struct {
	layered
	Lock int
}
type mixed struct {
	words
	*layered
}

type gcache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}
type glayer[V any, K comparable] struct {
	n int
	gcache[K, V]
}
type gthree[T any] struct{ glayer[T, string] }
type gptr[T any] struct{ *gcache[string, T] }
type gptrLayer[T any] struct{ *glayer[T, string] }
type gclosed struct{ glayer[int, string] }
type gown[T any] struct{ glayer[T, string] }

func (g *gown[E]) TryLock() bool { return false }

type gtwo[T any] struct {
	glayer[T, string]
	plain
}

type gtime[T any] struct {
	time.Duration
	v T
}
type gtime2[T any] struct{ gtime[T] }

func levels() {
	report("cache", cache{})
	report("layered", layered{})
	report("three", three{})
	report("viaLayer", viaLayer{})
	report("own", own{})
	report("ownBelow", ownBelow{})
	report("two", two{})
	report("fwins", foreignWins{})
	report("fabove", foreignAbove{})
	report("owins", ownWins{})
	report("tie", tie{})
	report("tieBelow", tieBelow{})
	report("field", field{})
	report("page", page{})
	report("mixed", mixed{})
	report("gcache", gcache[string, int]{})
	report("glayer", glayer[int, string]{})
	report("gthree", gthree[bool]{})
	report("gptr", gptr[bool]{})
	report("gptrLayer", gptrLayer[bool]{})
	report("gclosed", gclosed{})
	report("gown", gown[int]{})
	report("gtwo", gtwo[int]{})
	report("gtime", gtime[int]{})
	report("gtime2", gtime2[int]{})
	for i, l := range []sync.Locker{&three{}, viaLayer{&layered{}}, &viaLayer{&layered{}}, &own{}, &ownBelow{}, &mixed{layered: &layered{}},
		&gthree[int]{}, &gptr[int]{&gcache[string, int]{}}, gptrLayer[int]{&glayer[int, string]{}}, &gclosed{}, &gown[string]{}} {
		l.Lock()
		fmt.Print(i, " ")
	}
	fmt.Println()

	t, g, f, a := &two{}, &gtwo[int]{}, &foreignWins{}, &foreignAbove{}
	for _, l := range []sync.Locker{t, g, f, a} {
		l.Lock()
	}
	any(&ownWins{}).(interface{ Lock() }).Lock()
	fmt.Println(t.plain.TryLock(), t.layered.TryLock(), g.plain.TryLock(), g.glayer.TryLock())
	fmt.Println(f.plain.TryLock(), f.up.TryLock(), a.plain.TryLock(), a.up.TryLock())
}

package main

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
)

type three struct{ layered }
type own struct{ layered }

func (o *own) Lock() { fmt.Println("own lock") }

type plain struct{ sync.Mutex }
type ownBelow struct{ own }

// two reaches Lock at depth 3 through layered and at depth 2 through plain, which wins.
type two struct {
	layered
	plain
}

// foreignWins has the Mutex's Lock at depth 2 and own's at depth 3; ownWins has own's at depth 1.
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
type both struct {
	bytes.Buffer
	words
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

func methods(t reflect.Type) string {
	var names []string
	for i := 0; i < t.NumMethod(); i++ {
		names = append(names, t.Method(i).Name)
	}
	sort.Strings(names)
	return fmt.Sprintf("%d [%s]", t.NumMethod(), strings.Join(names, " "))
}

func report(label string, v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("%-10s value %s\n", label, methods(t))
	fmt.Printf("%-10s ptr   %s\n", label, methods(reflect.PointerTo(t)))
}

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
	report("both", both{})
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
	var t sync.Locker = &two{}
	t.Lock()
	var g sync.Locker = &gtwo[int]{}
	g.Lock()
	fw := &foreignWins{}
	var f sync.Locker = fw
	f.Lock()
	any(&ownWins{}).(interface{ Lock() }).Lock()
	any(&foreignAbove{}).(sync.Locker).Lock()
	fmt.Println(held(&t.(*two).plain), held(&t.(*two).layered), held(&g.(*gtwo[int]).plain), held(&g.(*gtwo[int]).glayer), held(&fw.plain), held(&fw.up))
}

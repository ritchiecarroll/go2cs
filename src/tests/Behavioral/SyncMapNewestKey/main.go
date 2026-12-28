// A store into a sync.Map over a key that is there puts the new key in too: 0 and -0 are equal and print differently.
package main

import (
	"fmt"
	"math"
	"sync"
)

type point struct{ X, Y float64 }

func show(name string, m *sync.Map) {
	fmt.Print(name, ":")
	m.Range(func(k, v any) bool { fmt.Print(" ", k, "=", v); return true })
	fmt.Println()
}

func main() {
	nz := math.Copysign(0, -1)
	var m sync.Map
	m.Store(0.0, 1)
	m.Store(nz, 2)
	show("store", &m)
	fmt.Println(m.Swap(0.0, 3))
	show("swap", &m)
	fmt.Println(m.CompareAndSwap(nz, 3, 4), m.CompareAndSwap(0.0, 3, 5))
	show("compare and swap", &m)
	fmt.Println(m.LoadOrStore(0.0, 6))
	show("load or store", &m)
	fmt.Println(m.Load(0.0))
	m.Delete(0.0)
	show("delete", &m)

	var p sync.Map
	p.Store(point{0, 1}, "a")
	p.Store(point{nz, 1}, "b")
	show("struct", &p)
	p.Clear()
	p.Store([2]float32{}, "c")
	p.Store([2]float32{1: float32(nz)}, "d")
	show("array", &p)
	p.Clear()
	p.Store(complex(nz, 0), 1)
	p.Store(complex(0, nz), 2)
	show("complex", &p)
	p.Clear()
	p.Store(0, "int")
	p.Store(0, "again")
	show("others", &p)

	// An array as a key is the map's own copy.
	var a sync.Map
	k := [2]float64{nz, 2}
	a.Store([2]float64{0, 2}, 1)
	a.Store(k, 2)
	k[1] = 9
	show("copy", &a)

	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 1000 {
				if g%2 == 0 {
					m.Store(0.0, i)
				} else {
					m.Store(nz, i)
				}
			}
		}()
	}
	wg.Wait()
	m.Store(nz, "last")
	show("goroutines", &m)
}

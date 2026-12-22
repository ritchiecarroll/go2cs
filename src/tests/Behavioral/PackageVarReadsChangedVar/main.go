package main

import "fmt"

// Each initializer runs in Go's order, so one that only copies a variable holds what the initializers before it left there.

var _ = register("first")
var name = "none"
var copied = name
var count = 10
var total = count
var doubled = 2 * count
var later = total + 1

// The literal's body changes a variable declared after it.
var _ = func() int { ready = false; return 0 }()
var ready = true
var seen = ready

// Through an address, a method and a field.
var _ = bump(&level)
var level = 1
var level2 = level
var _ = clock.tick()
var clock = ticker{at: 5}
var at = clock
var _ = func() bool { limits.low = 3; sizes[1] = 9; return true }()
var limits = bounds{low: 1, high: 2}
var sizes = [3]int{1, 2, 3}
var wide = limits
var held = pair{limits, sizes}

// A slice of a copied array, a conversion and a composite literal.
var asFloat = float64(count) / 4
var list = []int{count, level, 7}
var pointer = &count

// Nothing changes these.
var fixed = 3
var fromFixed = fixed + 1

type ticker struct{ at int }
type bounds struct{ low, high int }
type pair struct {
	b bounds
	s [3]int
}

func (t *ticker) tick() bool { t.at++; return true }

func bump(p *int) int { *p += 100; return *p }

func register(s string) int { name = s; count++; return count }

func main() {
	fmt.Println(name, copied, count, total, doubled, later)
	fmt.Println(ready, seen)
	fmt.Println(level, level2, clock, at)
	fmt.Println(limits, sizes, wide, held)
	fmt.Println(asFloat, list, *pointer, fromFixed)
	fmt.Println(otherCount, otherName)
	count = 50
	fmt.Println(total, *pointer)
}

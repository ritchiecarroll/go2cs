// A case expression and a package-level initializer read a variable after the calls beside it, as every other statement
// does: gc runs the calls first. A package-level array, slice or struct literal is stored one element at a time, so its
// elements run in order. A case with several comparisons evaluates the operand of each one it tests.
package main

import "fmt"

type box struct{ n int }

type pair struct{ a, b int }

var (
	g    = 1
	step int
	h    = &box{n: 1}
	nums = []int{1, 2, 3}
	ch   = make(chan int, 4)
)

func bump() int                    { g++; return 10 }
func next() int                    { step++; return step }
func swap() int                    { h = &box{n: 9}; return 3 }
func two() (int, int)              { g++; return g, 1 }
func pick(a, b int) int            { return a*100 + b }
func sum(a, b int) int             { return a + b }
func both(a, b int) (int, int)     { return a, b }
func send() int                    { ch <- 4; g++; return <-ch }
func label(name string, n int) int { fmt.Println("  runs", name, n); return n }

// Package-level initializers.
var inCall = pick(g, bump())
var inSum = g + bump()
var throughPointer = pick(h.n, swap())
var element = nums[step] + next()
var keyed = map[int]int{g: bump()}
var converted int64 = int64(pick(g, bump()))
var boxed any = pick(g, bump())
var printed = fmt.Sprint(g, bump(), g)
var received = pick(g, send())
var guarded = g > 0 && pick(g, bump()) > 5
var spread = pick(two()) + g
var literal = func() int { return pick(g, bump()) }()
var first, second = pick(g, bump()), g
var left, right = both(g, bump())
var _ = pick(g, bump())

// One element at a time.
var list = []int{g, bump(), g}
var single = pair{g, bump()}
var pointed = &pair{a: g, b: bump()}
var nested = []pair{{g, bump()}, {a: g, b: pick(g, bump())}, {next(), g}}
var pointers = []*pair{{g, bump()}, {pick(g, bump()), g}}
var anys = []any{g, bump(), pick(g, bump()), any(pair{g, bump()}), nums[0]}
var withSpread = [3]int{pick(g, bump()), g, sum(two())}
var behindAny = any([]int{g, pick(g, bump()), g})
var maps = []map[int]int{{g: bump(), g + 1: g}, {pick(g, bump()): g}}

// Initialized after the variable that it reads.
var later = pick(dep, bump())
var dep = bump()

func cases() {
	switch 100*g + 110 {
	case pick(g, bump()):
		fmt.Println("read after the call", g)
	case 7, pick(g-1, bump()):
		fmt.Println("no", g)
	case pick(g-1, 10):
		fmt.Println("read before the call", g)
	default:
		fmt.Println("none", g)
	}

	switch {
	case g == bump()+g-10:
		fmt.Println("equal", g)
	}

	switch {
	case g+bump() > 5 && g == 0:
		fmt.Println("no", g)
	case nums[step%3] == next()*0+nums[step%3]:
		fmt.Println("the element", step)
	}

	switch value := any(g).(type) {
	case int:
		switch value {
		case g - bump() + 9:
			fmt.Println("one more", g)
		default:
			fmt.Println("no", g)
		}
	}

	switch g {
	case pick(g, bump()) / 100:
		fmt.Println("no", g)
	case g + bump() - 10:
		fmt.Println("no", g)
	default:
		fmt.Println("neither", g)
		fallthrough
	case bump():
		fmt.Println("after it", g)
	}
}

func conditions() {
	ok := g > 0 && pick(g, bump()) > g*100
	fmt.Println(ok, g)

	if ok && pick(g, bump()) == g*100+10 {
		fmt.Println("and", g)
	}

	if !ok || pick(g, bump()) == g*100+10 {
		fmt.Println("or", g)
	}

	for i := 0; i < 5 && g+bump() < 1000; i++ {
		g += 100
	}

	fmt.Println(g, ok && (g+bump() > 0 || g+bump() > 0), g)
}

// Each comparison of a case calls again, and stops at the first that holds.
func comparisons() {
	step = 0

	switch {
	case next() > 3, next() < 0, next() == 3:
		fmt.Println("the third call", step)
	}

	switch {
	case next() == 9, next() == 5, next() == 6:
		fmt.Println("the fifth call", step)
	}

	switch {
	case label("a", 1) == 2, label("a", 1) == 3:
	case label("b", 1) > 0, label("b", 1) > 1:
		fmt.Println("b")
	}

	ch <- 1
	ch <- 2

	switch {
	case <-ch == 5, <-ch == 2:
		fmt.Println("received", len(ch))
	}

	switch n := len(nums); {
	case n > 5, n < 0, n == 3:
		fmt.Println("no call", n)
	}
}

func main() {
	fmt.Println(inCall, inSum, throughPointer, element, keyed)
	fmt.Println(converted, boxed, printed, received, guarded, spread, literal)
	fmt.Println(first, second, left, right)
	fmt.Println(list, single, *pointed)
	fmt.Println(nested)
	fmt.Println(*pointers[0], *pointers[1])
	fmt.Println(anys, withSpread, behindAny)
	fmt.Println(maps)
	fmt.Println(later, dep, g, step)
	cases()
	conditions()
	comparisons()
	operations()
	firstOperands()
}

// The first operand of an && or || (first.go). Its package variables are here, so that all of the package's are in one file
// and stay fields with an initializer.
var count = 1
var counts = []int{1, 2, 3}

var firstVar = count == raise() && count > 0
var firstOr = count+raise() > 5 || count == 3
var firstInCall = b2i(count == raise() && say("c")) + count

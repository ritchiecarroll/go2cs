// ONE textual select whose guard out-target expression RECURSES: at depth n there are n
// LIVE pending receive commits on this thread — live frame depth equals DYNAMIC recursion
// depth, not textual select nesting. This is the counter-example that falsified the
// depth-64 pending-frame cap-and-drop: under a cap, the pushes beyond it silently dropped
// the OLDEST — live — frames, and on unwind those selects' guards found an empty stack,
// probed a drained channel, and fired ZERO cases (sum 2080 = 1+..+64 instead of 5050,
// silently, in Debug and Release alike). Live frames are inherently bounded by the call
// stack; the pending stack must never cap. Single-goroutine deterministic.
package main

import "fmt"

var sink [101]int

// f commits a receive on its OWN ready channel, then the guard's out-target index
// expression recurses through rec BEFORE the commit is consumed.
func f(n int) {
	if n == 0 {
		return
	}
	ch := make(chan int, 1)
	ch <- n
	select {
	case sink[rec(n)] = <-ch:
	}
}

// rec recurses to the next level (stacking another live pending commit), then returns n
// as the index — so each level stores its own committed value in its own slot.
func rec(n int) int {
	f(n - 1)
	return n
}

func main() {
	f(100)

	sum := 0
	for _, v := range sink {
		sum += v
	}

	fmt.Println("sum:", sum)

	stop, idle := make(chan struct{}), make(chan struct{})
	close(stop)
	fmt.Println(nestedMsg(stop, idle)) // inner default

	ready := make(chan struct{})
	close(ready)
	fmt.Println(nestedMsg(idle, ready)) // ready
}

// nestedMsg is go-sqlite3's SQLiteStmt.exec shape: a blocking select whose every case returns, one of them through a
// nested select with a default whose every clause returns. Go's spec makes the nested select a terminating statement,
// so the outer one is too; the emission's trailing `return default;` must see past it (CS0161 at go-sqlite3 v1.14.53's
// sqlite3.go:2746). Each call has exactly one ready case, so the output is deterministic and compared against go run.
func nestedMsg(quit, ready chan struct{}) string {
	select {
	case <-ready:
		return "ready"
	case <-quit:
		select {
		case <-ready:
			return "inner ready"
		default:
			return "inner default"
		}
	}
}

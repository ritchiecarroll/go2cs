// Review probe: assignments to variables of dot-imported packages, in the forms the row leaves out.
package main

import (
	"fmt"
	. "os"
	os2 "os"

	. "go2cs/P3D3/lib"
	. "go2cs/P3D3/more"
)

type keeper struct{ n int }

func (k *keeper) store(v int) { Count = v + k.n; k.n = Count }

func generic[T any](v T, into *T) { Object = v; *into = v; Count++ }

var atStart = func() int { Count = 100; Event = "start"; return Count }()

func init() { Lock = "init"; Level = 10 }

func results() (n int, s string) {
	defer func() { Count, Event = n, s }()
	return 7, "seven"
}

func main() {
	fmt.Println("01", atStart, Show())
	// keyword-like names, a pointer, a nested element, a generic map, a func, a channel
	Event, Lock, Object = "e", "l", Pt{1, 2}
	Params = []int{1, 2, 3}
	Params[1], Params[2] = Params[2], Params[1]
	Base = &Pt{3, 4}
	Base.X, Where.Y = Where.Y+5, Base.X
	Grid[1][0] = 9
	Grid[0], Grid[1] = Grid[1], Grid[0]
	Seen["a"] = true
	Seen = Set[string]{"b": true, "c": true}
	Fn = func(n int) int { return n + Count }
	Ch <- 5
	Total, Flag = 2.5, !Flag
	Total *= 2
	fmt.Println("02", Show())

	// the address of one, and a store through it
	p := &Count
	*p = 41
	(*p)++
	pp := &Where
	pp.X = 6
	q := &Params
	*q = append(*q, 4)
	fmt.Println("03", Show())

	// in a method, a generic function, a goroutine, a deferred literal with named results
	k := &keeper{n: 1}
	k.store(2)
	var into string
	generic("g", &into)
	done := make(chan bool)
	go func() { Count += 1000; Event = "go"; done <- true }()
	<-done
	fmt.Println("04", Show(), into, k.n)
	fmt.Println(results())
	fmt.Println("05", Show())

	// two-value forms and a type switch with an assignment
	var ok bool
	Count, ok = <-Ch
	Flag, ok = Object.(bool)
	_, Flag = Seen["b"]
	switch Object = any(Count); v := Object.(type) {
	case int:
		Count = v * 2
	}
	Grid[0][Count%2], Count = Count, Grid[0][0]
	fmt.Println("06", Show(), ok)

	// a local of the same name hides the variable, then the variable again
	{
		Count := "local"
		Count += "!"
		Event, Lock := 1, 2
		Event, Lock = Lock, Event
		fmt.Println("07", Count, Event, Lock)
	}
	for Count, Event := 0, "x"; Count < 1; Count++ {
		Event += "y"
		fmt.Println("08", Count, Event)
	}
	var fresh string
	Count, fresh = 55, "fresh"
	fmt.Println("09", Show(), fresh)

	// the second package, and the standard library's own variables
	Level, Depth = Depth, Level
	Names = append(Names, "n")
	Level++
	fmt.Println(State())
	saved := Args
	Args = []string{"prog", "arg"}
	Args[1] += "!"
	fmt.Println("10", os2.Args, len(Args))
	Args = saved
	out := Stdout
	Stdout = Stderr
	same := os2.Stdout == os2.Stderr
	Stdout = out
	fmt.Println("11", same, os2.Stdout == out)
	Bump()
	fmt.Println("12", Show())
}

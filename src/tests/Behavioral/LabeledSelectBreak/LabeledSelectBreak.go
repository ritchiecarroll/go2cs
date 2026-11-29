package main

import "fmt"

// `break L` where L labels a select leaves the select, exactly as a bare break in a case does.

func standalone(c chan int) {
	c <- 1
L:
	select {
	case v := <-c:
		fmt.Println("standalone: got", v)
		if v == 1 {
			break L
		}
		fmt.Println("standalone: not reached")
	}
	fmt.Println("standalone: after select")
}

func inLoop(c chan int) {
	for i := 0; i < 3; i++ {
		c <- i
	L:
		select {
		case v := <-c:
			if v == 1 {
				break L
			}
			fmt.Println("inLoop: got", v)
		}
		fmt.Println("inLoop: after select", i)
	}
}

func nestedSwitch(c chan int) {
	for i := 0; i < 3; i++ {
		c <- i
	L:
		select {
		case v := <-c:
			switch v {
			case 1:
				break L
			default:
				fmt.Println("nestedSwitch: got", v)
			}
			fmt.Println("nestedSwitch: after switch", v)
		}
		fmt.Println("nestedSwitch: after select", i)
	}
}

func withDefault() {
	c := make(chan int)
L:
	select {
	case v := <-c:
		fmt.Println("withDefault: got", v)
	default:
		fmt.Println("withDefault: default")
		break L
	}
	fmt.Println("withDefault: after select")
}

// A clause that leaves through `break L` falls out of the select, so the function needs its own
// return after it; every other clause returns.
func pick(c chan int) int {
L:
	select {
	case v := <-c:
		if v < 0 {
			break L
		}
		return v
	}
	return -1
}

// `break L` from inside a for loop within a clause crosses the loop and leaves the select, so this
// clause does not terminate either.
func firstNegative(c chan []int) int {
L:
	select {
	case xs := <-c:
		for i := 0; i < len(xs); i++ {
			if xs[i] < 0 {
				fmt.Println("firstNegative: found", xs[i], "at", i)
				break L
			}
		}
		return len(xs)
	}
	return -1
}

// count yields 0 to n-1: a range-over-func iterator, so the loops below run their bodies as yield callbacks.
func count(n int) func(yield func(int) bool) {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// A labeled select inside a range-over-func body: `break L` leaves the select and the loop goes on.
func selectInRangeBody(c chan int) {
	for i := range count(3) {
		c <- i
	L:
		select {
		case v := <-c:
			if v == 1 {
				break L
			}
			fmt.Println("selectInRangeBody: got", v)
		}
		fmt.Println("selectInRangeBody: after select", i)
	}
}

// A range-over-func loop inside a labeled select's clause: `break L` from its body leaves the loop
// and the select together, so the iterator stops and the clause's code after the loop is skipped.
func rangeBodyBreaksSelect(c chan int) int {
L:
	select {
	case n := <-c:
		for i := range count(n) {
			if i == 2 {
				fmt.Println("rangeBodyBreaksSelect: break L at", i)
				break L
			}
			fmt.Println("rangeBodyBreaksSelect: body", i)
		}
		return n
	}
	return -1
}

func main() {
	c := make(chan int, 1)
	standalone(c)
	inLoop(c)
	nestedSwitch(c)
	withDefault()
	c <- 5
	fmt.Println("pick(5) =", pick(c))
	c <- -5
	fmt.Println("pick(-5) =", pick(c))
	cs := make(chan []int, 1)
	cs <- []int{1, 2, 3}
	fmt.Println("firstNegative([1 2 3]) =", firstNegative(cs))
	cs <- []int{1, -2, 3}
	fmt.Println("firstNegative([1 -2 3]) =", firstNegative(cs))
	selectInRangeBody(c)
	c <- 2
	fmt.Println("rangeBodyBreaksSelect(2) =", rangeBodyBreaksSelect(c))
	c <- 5
	fmt.Println("rangeBodyBreaksSelect(5) =", rangeBodyBreaksSelect(c))
}

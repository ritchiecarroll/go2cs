package main

import "fmt"

// classify exercises a switch with BOTH a fallthrough and a trailing default. The bug: the converter
// emitted the default as a bare `else` of the fallthrough-target case's `if`, so a matched
// NON-fallthrough case (n==1) ran its body AND the default. Go runs the default only when no case
// matches. (This is the exact shape of fmt's printValue: `case Int: …; case Ptr: fallthrough; case
// Chan,Func: fmtPointer; default: unknownType` — an int element wrongly hit unknownType.)
func classify(n int) string {
	var out string
	switch n {
	case 1:
		out = "one"
	case 2:
		out = "two"
		fallthrough
	case 3:
		out += "-three"
	default:
		out += "-other"
	}
	return out
}

// Conditions do not exclude one another as constants do: Go takes the first that holds and tests none after it. A case below
// a fallthrough's target ran beside the one that had matched (`small large 0`), in every form here.
func first(x int) {
	switch {
	case x < 2:
		fmt.Print("small ")
	case x < 4:
		fmt.Print("falls ")
		fallthrough
	case x < 6:
		fmt.Print("middle ")
	case x < 8:
		fmt.Print("large ")
	}
	fmt.Println(x)
}

func firstOrDefault(x int) string {
	switch {
	case x < 2:
		return "small"
	case x < 4:
		fmt.Print("falls ")
		fallthrough
	case x < 6, x == 9:
		fmt.Print("middle ")
	case x < 8:
		return "large"
	default:
		return "none"
	}
	return "after"
}

func ask(name string, answer bool) bool {
	fmt.Print(name, "? ")
	return answer
}

// The labels are asked once, in order, and none after the one that holds, also with the default in the middle.
func asked(x int) {
	switch {
	case ask("zero", x == 0):
		fmt.Print("zero ")
	default:
		fmt.Print("default ")
		fallthrough
	case ask("big", x > 5):
		fmt.Print("big ")
	case ask("odd", x%2 == 1):
		fmt.Print("odd ")
	}
	fmt.Println(x)
}

func number(x int) int {
	fmt.Print("n", x, " ")
	return x
}

func labels(x int) {
	switch y := x; y {
	case number(0), number(1):
		fmt.Print("low ")
	case number(2):
		fmt.Print("two ")
		fallthrough
	default:
		fmt.Print("default ")
	case number(3):
		fmt.Print("three ")
		fallthrough
	case number(4):
		fmt.Print("four ")
	}
	fmt.Println(x)
}

func values(x any) {
	switch {
	case x == nil:
		fmt.Print("nil ")
	case x == 1:
		fmt.Print("one ")
		fallthrough
	case x == 2:
		fmt.Print("two ")
	case x != 3:
		fmt.Print("not three ")
	}
	fmt.Println(x)
}

// A clause that holds a fallthrough and leaves by a break first has matched all the same.
func leaves(x int) {
	switch {
	case x > 5:
		fmt.Print("above five ")
		if x == 7 {
			break
		}
		fallthrough
	case x > 4:
		fmt.Print("above four ")
	}

	switch {
	case x%2 == 1:
		fmt.Print("odd ")
		if x%3 == 0 {
			break
		}
		fallthrough
	case x < 8:
		fmt.Print("below eight ")
	case x < 8, ask("below ten", x < 10):
		fmt.Print("below ten ")
	}
	fmt.Println(x)
}

func main() {
	for x := range 10 {
		leaves(x)
		first(x)
		fmt.Println(firstOrDefault(x), x)
		asked(x)
		labels(x)
	}
	for _, x := range []any{nil, 1, 2, 3, "s"} {
		values(x)
	}
	fmt.Println(classify(1)) // one        (NOT "one-other")
	fmt.Println(classify(2)) // two-three  (fallthrough)
	fmt.Println(classify(3)) // -three
	fmt.Println(classify(9)) // -other     (default)
}

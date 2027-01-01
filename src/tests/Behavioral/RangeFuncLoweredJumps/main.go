// Guards the jumps that leave the body of a lowered range-over-func loop: a `goto`, and a `break` or `continue` with
// a label. The body is the yield function of the call the loop converts to, and a jump cannot leave a function, so
// each is lowered as Go's compiler lowers it: a code is stored, the yield function answers false, and the code is
// read after the call. A break or continue of an enclosing range-over-func loop ends in that loop's own yield
// function; a jump to any other label is made by the function, or the enclosing body, the label stands in.
// RangeFuncLoweredShapes holds the bodies with no such jump, and RangeFuncOracle Go's own tests of the statement.
//
// Three functions mix the two forms of the loop: a loop that stays on a coroutine (its body defers, or it ranges
// over a function literal) holds a lowered loop that jumps to its label, or sits inside a lowered loop and is left
// early by a jump that ends there. The coroutine's iterator must stop and run its defers each time.
package main

import (
	"fmt"
	"iter"
)

func count(n int) iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	seq := func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
	return seq
}

// breakOuter breaks out of the outer range-over-func loop from the inner one.
func breakOuter(n int) []int {
	var seen []int
Outer:
	for i := range count(n) {
		for j := range count(n) {
			if i+j == 3 {
				break Outer
			}
			seen = append(seen, i*10+j)
		}
		seen = append(seen, -i)
	}
	return seen
}

// continueOuter continues the outer range-over-func loop from the inner one.
func continueOuter(n int) []int {
	var seen []int
Outer:
	for i := range count(n) {
		for j := range count(n) {
			if j > i {
				continue Outer
			}
			seen = append(seen, i*10+j)
		}
		seen = append(seen, -i)
	}
	return seen
}

// threeDeep leaves three loops at once, continues the middle one from the innermost, and breaks the innermost by its
// own label from an ordinary loop inside it.
func threeDeep(n int) []int {
	var seen []int
A:
	for a := range count(n) {
	B:
		for b := range count(n) {
		C:
			for c := range count(n) {
				switch {
				case a == 2 && b == 1:
					break A
				case c == 1 && b == 0:
					continue B
				case a == 1 && c == 2:
					continue A
				}
				for k := 0; k < 3; k++ {
					if k == 1 && c == 2 {
						break C
					}
					if k == 2 && c == 0 {
						continue C
					}
				}
				seen = append(seen, a*100+b*10+c)
			}
			seen = append(seen, -(a*10 + b))
		}
		seen = append(seen, -1000-a)
	}
	return seen
}

// gotoOut jumps forward out of two loops to a label of the function.
func gotoOut(n int) (found string) {
	for i := range count(n) {
		for j := range count(n) {
			if i*j == 6 {
				found = fmt.Sprint(i, "x", j)
				goto Done
			}
		}
	}
	found = "none"
Done:
	return found + "!"
}

// gotoBack jumps backward to a label ahead of the loop, as the example in Go's own lowering does.
func gotoBack(n int) []int {
	var seen []int
	rounds := 0
Top:
	seen = append(seen, -1)
	for i := range count(n) {
		for j := range count(n) {
			seen = append(seen, i*10+j)
			if rounds < 2 && j == 1 {
				rounds++
				goto Top
			}
		}
	}
	return seen
}

// restart jumps to the loop's own label from its body, which runs the loop statement again.
func restart(n int) []int {
	var seen []int
	rounds := 0
Again:
	for i := range count(n) {
		seen = append(seen, i)
		if i == 1 && rounds < 2 {
			rounds++
			goto Again
		}
	}
	return seen
}

// plainLoops breaks and continues ordinary loops, and breaks a switch, from inside a range-over-func body.
func plainLoops(n int) []int {
	var seen []int
Rows:
	for row := 0; row < n; row++ {
	Cols:
		for col := range n {
			for v := range count(n) {
				if v == 2 {
					continue Cols
				}
				if row == 1 && col == 1 {
					continue Rows
				}
				if row == 3 {
					break Rows
				}
				seen = append(seen, row*100+col*10+v)
			}
		}
	}
Pick:
	switch n {
	case 4:
		for v := range count(n) {
			if v == 2 {
				break Pick
			}
			seen = append(seen, -v)
		}
		seen = append(seen, -100)
	}
	return seen
}

// inBody jumps to a label that stands in an enclosing range-over-func body: the jump ends in that body.
func inBody(n int) []int {
	var seen []int
	for i := range count(n) {
	Steps:
		for step := 0; step < n; step++ {
			for j := range count(n) {
				if j == step {
					continue Steps
				}
				if i == 2 {
					break Steps
				}
				if i == 1 && j == 2 {
					goto Next
				}
				seen = append(seen, i*100+step*10+j)
			}
		}
		seen = append(seen, -i)
	Next:
	}
	return seen
}

// local jumps to labels inside the body, which need no lowering.
func local(n int) []int {
	var seen []int
	for i := range count(n) {
	Inner:
		for k := 0; k < n; k++ {
			for m := 0; m < n; m++ {
				if m == 1 {
					continue Inner
				}
				if k == 2 {
					break Inner
				}
				seen = append(seen, i*100+k*10+m)
			}
		}
		if i == 1 {
			goto Skip
		}
		seen = append(seen, -i)
	Skip:
	}
	return seen
}

// mixed returns from one nested body and jumps from another, so both kinds of code cross the outer loop.
func mixed(n int, stop int) (int, string) {
	total := 0
Outer:
	for i := range count(n) {
		for j := range count(n) {
			if i+j == stop {
				return total, "returned"
			}
			if j == 2 {
				continue Outer
			}
			if i == 3 {
				goto Out
			}
			if i == 3 {
				goto Out
			}
			total += i + j
		}
	}
	return total, "ended"
Out:
	return total, "jumped"
}

// keptOuter jumps to the label of a loop that stays on a coroutine, because its body defers, from a lowered loop
// inside it. The jump is finished in the coroutine loop's body, by the converter's ordinary labeled jump.
func keptOuter(n int) (seen []int) {
Outer:
	for i := range count(n) {
		defer func() { seen = append(seen, -100-i) }()
		for j := range count(n) {
			if j > i {
				continue Outer
			}
			if i == 2 {
				break Outer
			}
			seen = append(seen, i*10+j)
		}
		seen = append(seen, -i)
	}
	seen = append(seen, 1000)
	return seen
}

// keptInner leaves a loop that stays on a coroutine, because it ranges over a function literal, by jumps that end
// in the lowered loop around it or in the function. The iterator's defer shows that it stopped each time.
func keptInner(n int, mode int) (seen []int) {
Outer:
	for i := range count(n) {
		for j := range func(yield func(int) bool) {
			defer func() { seen = append(seen, -50-i) }()
			for j := 0; j < n; j++ {
				if !yield(j) {
					return
				}
			}
		} {
			if j == 1 && mode == 0 {
				continue Outer
			}
			if j == 1 && i == 1 && mode == 1 {
				break Outer
			}
			if j == 1 && i == 1 && mode == 2 {
				goto Done
			}
			seen = append(seen, i*10+j)
		}
		seen = append(seen, -i)
	}
	seen = append(seen, 1000)
Done:
	return seen
}

// threeMixed nests a lowered loop in a coroutine loop in a lowered loop. The innermost body continues and breaks
// each of the two loops around it.
func threeMixed(n int) (seen []int) {
A:
	for a := range count(n) {
	B:
		for b := range func(yield func(int) bool) {
			defer func() { seen = append(seen, -500-a) }()
			for b := 0; b < n; b++ {
				if !yield(b) {
					return
				}
			}
		} {
			for c := range count(n) {
				at := a*100 + b*10 + c
				if at == 1 {
					continue B
				}
				if at == 12 {
					break B
				}
				if at == 101 {
					continue A
				}
				if at == 210 {
					break A
				}
				seen = append(seen, at)
			}
			seen = append(seen, -(a*10 + b))
		}
		seen = append(seen, -1000-a)
	}
	return seen
}

// both names one loop's label by a continue and by a goto. The label stays for the goto, and the continue takes the
// loop's own code.
func both(n int) (seen []int) {
	rounds := 0
Again:
	for i := range count(n) {
		for j := range count(n) {
			if j == 1 {
				continue Again
			}
			if i == 2 && rounds < 1 {
				rounds++
				goto Again
			}
			seen = append(seen, i*10+j)
		}
	}
	return seen
}

// innerAgain jumps to the label of a nested range-over-func loop from a loop inside it. The label is declared in the
// outer body, so the jump ends there and runs the labeled loop statement again.
func innerAgain(n int) (seen []int) {
	rounds := 0
	for i := range count(n) {
	Inner:
		for j := range count(n) {
			for k := range count(2) {
				seen = append(seen, i*100+j*10+k)
				if j == 1 && k == 1 && rounds < 2 {
					rounds++
					goto Inner
				}
			}
		}
		seen = append(seen, -i)
	}
	return seen
}

func main() {
	fmt.Println(breakOuter(4))
	fmt.Println(continueOuter(3))
	fmt.Println(threeDeep(3))
	fmt.Println(gotoOut(5), gotoOut(2))
	fmt.Println(gotoBack(2))
	fmt.Println(restart(3))
	fmt.Println(plainLoops(4))
	fmt.Println(plainLoops(3))
	fmt.Println(inBody(3))
	fmt.Println(local(3))
	fmt.Println(mixed(5, 99))
	fmt.Println(mixed(5, 3))
	fmt.Println(mixed(2, 99))
	fmt.Println(keptOuter(3))
	fmt.Println(keptInner(3, 0))
	fmt.Println(keptInner(3, 1))
	fmt.Println(keptInner(3, 2))
	fmt.Println(threeMixed(3))
	fmt.Println(both(3))
	fmt.Println(innerAgain(2))
}

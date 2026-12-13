// ParenSelectRecvIfaceCommaOk guards two comma-ok shapes:
//
//   - a select case whose receive sits in parentheses (`case r, ok := (<-ch):`), which Go's grammar
//     admits as a "(possibly parenthesized) receive operation";
//   - a comma-ok right side assigned into an interface left side whose value type differs
//     (`st, okS = mS["a"]` with `var st fmt.Stringer` and a `map[string]str`), with and without
//     parentheses, for a map index, a receive and a type assertion.
package main

import "fmt"

type str string

func (s str) String() string { return string(s) }

func g() (int, string) { return 1, "g" }

func selectArms() {
	ch := make(chan int, 1)
	ch <- 7
	select {
	case r, ok := (<-ch):
		fmt.Println("S1", r, ok)
	}

	var r int
	var okA bool
	ch <- 8
	select {
	case r, okA = (<-ch):
		fmt.Println("S2", r, okA)
	}

	ch <- 9
	select {
	case v := (<-ch):
		fmt.Println("S3", v)
	}

	ch <- 10
	select {
	case (<-ch):
		fmt.Println("S4")
	}

	close(ch)
	select {
	case r, ok := (<-ch):
		fmt.Println("S5", r, ok)
	}

	// Control: the same receive without parentheses.
	ch2 := make(chan int, 1)
	ch2 <- 11
	select {
	case r, ok := <-ch2:
		fmt.Println("S6", r, ok)
	}
}

func ifaceArms() {
	mS := map[string]str{"a": "x"}
	var st fmt.Stringer
	var okS bool
	st, okS = mS["a"]
	fmt.Println("I1", st, okS)
	st, okS = (mS["zz"])
	fmt.Println("I2", st == nil, okS)
	fmt.Println(g())

	cS := make(chan str, 1)
	cS <- "c"
	st, okS = <-cS
	fmt.Println("I3", st, okS)
	close(cS)
	st, okS = (<-cS)
	fmt.Println("I4", st, okS)

	var x any = str("t")
	st, okS = x.(str)
	fmt.Println("I5", st, okS)
	st, okS = (x.(str))
	fmt.Println("I6", st, okS)

	st, okN := mS["a"]
	fmt.Println("I7", st, okN)

	// Control: the value type is the interface itself, so no conversion is needed.
	mI := map[string]fmt.Stringer{"b": str("y")}
	st, okS = mI["b"]
	fmt.Println("I8", st, okS)
}

func main() {
	selectArms()
	ifaceArms()
	switchArms()
}

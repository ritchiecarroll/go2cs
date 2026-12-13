package main

import "fmt"

type str string

func (s str) String() string { return string(s) }

func mkStr() (*str, bool) { s := str("m"); return &s, true }

func g() (int, string) { return 1, "g" }

// F1: a function-level spread, then a section whose label temps are ᴛ1, ᴛ2.
func f1(x any) {
	fmt.Println(g())
	switch x.(type) {
	case error, fmt.Stringer, fmt.Formatter:
		fmt.Println("F1")
	}
}

// F2: a return converting a tuple inside a section whose label temps are ᴛ0, ᴛ1.
func f2(x any) (fmt.Stringer, bool) {
	switch x.(type) {
	case fmt.Stringer, error:
		return mkStr()
	}
	return nil, false
}

// F3: a spread, then a nested return conversion.
func f3(b bool) (fmt.Stringer, bool) {
	fmt.Println(g())
	if b {
		return mkStr()
	}
	return nil, false
}

// F4: a spread inside a nested section whose enclosing label temps reach the counter.
func f4(x, y any) {
	switch x.(type) {
	case int, string, bool, float64, uint, int8, int16, int32, int64:
		switch y.(type) {
		case fmt.Stringer, error, fmt.Formatter:
			fmt.Println(g())
		}
	}
}

// F5: nested expression switches whose tag temps are numbered by depth, beside a spread.
func f5(a, b any) {
	fmt.Println(g())
	switch a {
	case str("p"), 1:
		switch b {
		case str("q"), 2:
			fmt.Println(g())
			fmt.Println("F5")
		}
	}
}

// F6: defer and go thunk parameters beside statement temps of the same spelling.
func f6() {
	fmt.Println(g())
	ch := make(chan int, 1)
	defer close(ch)
	x := 5
	defer fmt.Println("F6", x)
}

func main() {
	f1(str("s"))
	fmt.Println(f2(str("s")))
	fmt.Println(f3(true))
	f4(1, str("t"))
	f5(str("p"), str("q"))
	f6()
	second()
	third()
}

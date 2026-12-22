package main

import "fmt"

type pair struct{ a, b int }

func note(s string, v int) int { fmt.Print(s, " "); return v }

// A case label may call a func literal, which captures variables of the function around it.
func main() {
	x := []byte{'a'}
	switch string(x) {
	case func() string { x[0] = 'b'; return "b" }():
		fmt.Println("b")
	default:
		fmt.Println("default", string(x))
	}

	n, m := 3, map[string]int{"k": 3}
	switch n {
	case func() int { m["k"]++; return m["k"] }(), 9:
		fmt.Println("four")
	case func() int { m["k"]--; return m["k"] }():
		fmt.Println("three", m)
	}

	switch {
	case func() bool { x[0]++; return false }(), func() bool { x[0]++; return x[0] == 'd' }():
		fmt.Println(string(x))
	}

	switch {
	case x[0] == 'q':
		fmt.Println("no")
	case func() bool { x[0]++; return true }():
		fmt.Println(string(x))
		fallthrough
	case func() bool { x[0] = '!'; return true }():
		fmt.Println(string(x))
	}

	// The tag is evaluated once, before any label, and labels in order until one matches.
	switch note("tag", n) {
	case note("one", 1), func() int { return note("two", m["k"]+1) }():
		fmt.Println("no")
	case func() int { return note("three", m["k"]) }(), note("never", 3):
		fmt.Println("matched")
	}

	for i := range 3 {
		p := pair{i, i * i}
		switch p.b {
		case func() int { q := &p; return q.a * 2 }():
			fmt.Println("double", i)
		case func() int { return func() int { return p.a }() }():
			fmt.Println("same", i)
		}
	}

	var e any = pair{1, 2}
	switch e {
	case func() any { return pair{len(x), 2} }():
		fmt.Println("pair")
	}

outer:
	for {
		switch s := x; {
		case func() bool { s[0] = '#'; return len(s) == 1 }():
			break outer
		}
	}
	fmt.Println(string(x))
}

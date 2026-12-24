package main

import "fmt"

// Joined string literals, "a" + "b", are one constant in Go and take the type of the place they go to: a defined string type
// in a tuple, a return of several results, and a variadic parameter's second value and those after it.

type joinedName string

type joinedPair struct {
	name joinedName
	n    int
}

const joinedPrefix = "pre-"

func joinedTwo() (int, joinedName) { return 1, "a" + "b" }

func joinedErr() (name joinedName, err error) { return "a" + "b", nil }

func joinedOne() joinedName { return "a" + "b" }

func joinedTail(label string, names ...joinedName) { fmt.Println(label, len(names), names) }

func (p joinedPair) add(names ...joinedName) { fmt.Println("add", p.name, len(names), names) }

func joinedPlain(a, b joinedName) { fmt.Println("plain", a, b) }

func joinedArm() {
	fmt.Println(joinedTwo())
	fmt.Println(joinedErr())
	fmt.Println(joinedOne())

	var a, b joinedName = "a" + "b", "c"
	fmt.Println(a, b)
	a, b = "x"+"y", "z"
	n, c := 1, joinedName("a"+"b")
	n, c = 2, "q"+"r"
	p := joinedPair{"m" + "n", 3}
	p.name, p.n = "s"+"t", 5
	m := map[joinedName]joinedName{"k" + "1": "v" + "1"}
	m["k"+"2"], n = "v"+"2", 4
	fmt.Println(a, b, n, c, p, m["k"+"1"], m["k2"], len(m), a == "x"+"y")

	joinedTail("p", "a"+"b", "c"+"d")
	joinedTail("p"+"q", "", "c", "", joinedPrefix+"x", ("(" + joinedPrefix + ")"))
	p.add("a"+"b", "c", "d"+"e", "")
	joinedPlain("a"+"b", "c"+`raw`)
	joinedPlain("c", ("d" + "e"))
	func(first joinedName, rest ...joinedName) { fmt.Println("lit", first, rest) }("a"+"b", "c"+"d", "e"+"f")

	names := []joinedName{"a" + "b", "c"}
	names = append(names, "d"+"e", "f", "")
	fmt.Println(len(names), names)
	fmt.Printf("%T %T\n", a, names[2])
}

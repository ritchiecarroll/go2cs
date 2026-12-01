package main

import "fmt"

// A constraint with a type term AND a method: the converter lifts it to a generic interface, and the
// type that satisfies it is recorded for go2cs-gen to implement.
type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type Stringer interface {
	~string
	String() string
}

func show[T Stringer](t T) string { return t.String() + "/" + string(t) }

// The ~string term's own surface beside the method: operators, len, an index, a sub-slice and the
// byte conversion, which a methodless ~string set reads through IByteSeq.
func join[T Stringer](a, b T) T { return a + b }

func less[T Stringer](a, b T) bool { return a < b }

func first[T Stringer](t T) (int, byte, T) { return len(t), t[0], t[1:] }

func bytesOf[T Stringer](t T) []byte { return []byte(t) }

// The integer twin: a ~int term beside a method.
type Level int

func (l Level) String() string { return fmt.Sprintf("level-%d", int(l)) }

type Leveler interface {
	~int
	String() string
}

func describe[T Leveler](t T) string { return t.String() + fmt.Sprint(int(t)+1) }

func next[T Leveler](t T) T { return t + 1 }

func main() {
	fmt.Println(show(Mode("on")))
	fmt.Println(join(Mode("a"), Mode("b")), less(Mode("a"), Mode("b")), less(Mode("b"), Mode("a")))
	n, b, rest := first(Mode("xyz"))
	fmt.Println(n, b, rest, bytesOf(Mode("hi")))
	fmt.Println(describe(Level(2)), next(Level(4)), next(Level(4)).String())
}

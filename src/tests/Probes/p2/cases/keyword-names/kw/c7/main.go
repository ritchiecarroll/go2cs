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

// The inline spelling: the lifted constraint takes the implementer too (`inline_T<Mode>`).
func inline[T interface {
	~string
	String() string
}](t T) string {
	return t.String() + "|" + string(t)
}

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

// A slice, a map and a string-or-bytes term beside a method keep their surface: range, len, the
// index, a map read.
type Ints []int

func (s Ints) Len() int { return len(s) }

type Lener interface {
	~[]int
	Len() int
}

func sum[T Lener](t T) (int, int) {
	n := 0
	for _, x := range t {
		n += x
	}
	return n, t.Len() + len(t) + t[0]
}

type Table map[string]int

func (t Table) lock() string { return "table" }

type Namer interface {
	~map[string]int
	lock() string
}

func get[T Namer](t T, k string) string { return fmt.Sprint(t.lock(), t[k], len(t)) }

type Text string

func (t Text) event() string { return "text" }

type Texty interface {
	~string | ~[]byte
	event() string
}

func size[T Texty](t T) string { return fmt.Sprint(t.event(), len(t), t[0]) }

// A constraint generic itself, whose method names the type parameter, beside an array term: inline and named.
type Pair [2]int

func (p Pair) checked(o Pair) bool { return p == o }

func oneSelf[T interface {
	~[2]int
	checked(T) bool
}](a, b T) bool {
	return a.checked(b) && a[0] == b[0]
}

type equaler[T any] interface {
	~[2]int
	checked(T) bool
}

func namedSelf[T equaler[T]](a, b T) bool { return a.checked(b) }

// A constraint generic itself whose body uses its term's operators: named, inline and over a string term.
type Rank int

func (r Rank) Less(o Rank) bool { return r < o }

type lesser[T any] interface {
	~int
	Less(T) bool
}

func top[T lesser[T]](a, b T) T {
	if a.Less(b) || a < b {
		return b + 1
	}
	return a * 2
}

func topInline[T interface {
	~int
	Less(T) bool
}](a, b T) T {
	if a < b {
		return b - a
	}
	return a % 3
}

type Word string

func (w Word) params(o Word) Word { return w + "-" + o }

type joiner[T any] interface {
	~string
	params(T) T
}

func joinTwo[T joiner[T]](a, b T) (T, int, bool) { return a.params(b) + a, len(a + b), a < b }

func main() {
	fmt.Println(show(Mode("on")), inline(Mode("in")))
	fmt.Println(join(Mode("a"), Mode("b")), less(Mode("a"), Mode("b")), less(Mode("b"), Mode("a")))
	n, b, rest := first(Mode("xyz"))
	fmt.Println(n, b, rest, bytesOf(Mode("hi")))
	fmt.Println(describe(Level(2)), next(Level(4)), next(Level(4)).String())
	fmt.Println(sum(Ints{1, 2, 3}))
	fmt.Println(get(Table{"a": 4}, "a"), size(Text("xyz")))
	fmt.Println(oneSelf(Pair{1, 2}, Pair{1, 2}), namedSelf(Pair{1, 2}, Pair{3, 4}))
	fmt.Println(top(Rank(2), Rank(4)), top(Rank(5), Rank(3)), topInline(Rank(1), Rank(7)), topInline(Rank(8), Rank(2)))
	fmt.Println(joinTwo(Word("a"), Word("b")))
}

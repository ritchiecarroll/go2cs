package main

import "fmt"

type Pair [2]int

func (p Pair) Name() string { return fmt.Sprint("pair", p[0], p[1]) }
func (p Pair) Extra() int   { return p[1] }

type namer interface{ Name() string }

type namer2 interface {
	Name() string
	Extra() int
}

// A methods-only constraint converted to a smaller interface that it does not embed.
func sub[T namer2](v T) string {
	var n namer = v
	return n.Name()
}

// The same through an explicit conversion.
func subConv[T namer2](v T) string { return namer(v).Name() }

type one interface {
	~[2]int
	Name() string
}

// One term beside the method, through an explicit conversion and to fmt.Stringer's shape.
func oneConv[T one](v T) string { return namer(v).Name() }

type num interface {
	~int
	String() string
}

type N int

func (n N) String() string { return fmt.Sprint("n", int(n)) }

func str[T num](v T) string {
	var s fmt.Stringer = v
	return s.String()
}

func main() {
	fmt.Println(sub(Pair{1, 2}), subConv(Pair{3, 4}), oneConv(Pair{5, 6}), str(N(7)))
}

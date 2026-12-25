package main

import (
	"fmt"
	"net/netip"
	"time"
)

type Keyed interface {
	comparable
	String() string
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Strings passes its constrained T on to Map.
func Strings[T fmt.Stringer](xs ...T) []string {
	return Map(xs, func(v T) string { return v.String() })
}

// Join keeps T to itself.
func Join[T fmt.Stringer](xs ...T) (s string) {
	for _, x := range xs {
		s += x.String() + "+"
	}
	return
}

func Count[K Keyed](xs ...K) int {
	m := map[K]int{}
	for _, x := range xs {
		m[x]++
	}
	return len(m)
}

func main() {
	ip := netip.MustParseAddr("10.0.0.1")
	fmt.Println(Join(time.Second, time.Minute), Join(ip))
	fmt.Println(Strings(time.Second, time.Minute), Strings(ip))
	fmt.Println(Count(time.Second, time.Minute, time.Second), Count(ip, ip))
}

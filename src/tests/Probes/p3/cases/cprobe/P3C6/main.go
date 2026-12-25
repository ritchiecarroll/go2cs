// Review probe 6: the program imports only the package in the middle; its types embed that
// package's types, which embed the library's.
package main

import (
	"fmt"

	"go2cs/P3C6/mid"
)

type W struct {
	mid.D
	n int
}

type WP struct{ *mid.D }

type WQ struct{ mid.P }

type Twice struct{ W }

func main() {
	fmt.Println("01", mid.Check(W{mid.New(3), 0}), "|", mid.Check(&W{mid.New(4), 0}))
	d := mid.New(5)
	fmt.Println("02", mid.Check(WP{&d}), "|", mid.Check(&WP{&d}), "|", fmt.Sprintf("%T", WQ{}))
	fmt.Println("03", mid.Check(Twice{W{mid.New(6), 1}}), "|", mid.Check(mid.New(7)), "|", mid.Check(7))
	fmt.Println("04", W{mid.New(8), 0}.Name(), Twice{}.Name(), W{}.n)
}

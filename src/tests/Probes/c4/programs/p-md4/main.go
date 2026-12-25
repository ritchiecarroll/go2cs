package main

import "fmt"

type iface interface{ M() int }
type V int

func (V) M() int { return 7 }
func R[V iface](s []V) (v iface) {
	for _, v = range s {
	}
	return
}

func main() {
	fmt.Println(R([]V{1, 2}).M())
}

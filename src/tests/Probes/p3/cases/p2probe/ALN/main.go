// P3 probe N: a parenthesized selector called directly, no promotion.
package main

import "fmt"

type own struct{ n int }

func (o own) Read() int { return o.n }

func main() {
	o := own{4}
	p := &o
	fmt.Println((o.Read)(), (p.Read)())
}

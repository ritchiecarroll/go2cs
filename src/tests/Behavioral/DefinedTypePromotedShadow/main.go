package main

import "fmt"

func main() {
	d := Data{tally: &tally{}}
	d.set(3) // bits.set: the embed only
	d.set(70)
	d.Set(5) // data.set: the embed and marks
	d.bump()
	d.bump()
	fmt.Println(d.count(), d.marks.count(), d.first(), d.hits)

	p := &d
	p.set(64)
	p.bump()
	fmt.Println(p.count(), p.marks.count(), (*data)(p).count(), p.hits)

	set := (*Data).set
	set(&d, 1)
	fmt.Println(d.count(), d.bits)
}

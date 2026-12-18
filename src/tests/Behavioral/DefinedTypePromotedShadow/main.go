package main

import "fmt"

// counter is satisfied by *Data through the methods data promotes, never through data's own.
type counter interface {
	set(i uint)
	count() int
	bump()
}

func main() {
	t := &tally{}
	d := Data{tally: t}
	var c counter = &d
	c.set(3) // bits.set: the embed only
	c.set(70)
	d.Set(5) // data.set: the embed and marks
	c.bump()
	c.bump()
	fmt.Println(c.count(), d.marks.count(), Data.first(d), t.hits)

	set, count, bump := (*Data).set, (*Data).count, (*Data).bump
	set(&d, 64)
	bump(&d)
	fmt.Println(count(&d), d.marks.count(), (*data)(&d).count(), t.hits)

	set(&d, 1)
	fmt.Println(count(&d), d.bits)

	elemShape()
}

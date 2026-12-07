package main

// bits is a defined array type with methods, embedded by value in data (runtime's pallocBits in pallocData).
type bits [2]uint64

func (b *bits) set(i uint) { b[i/64] |= 1 << (i % 64) }

func (b *bits) count() int {
	n := 0
	for _, w := range b {
		for ; w != 0; w &= w - 1 {
			n++
		}
	}
	return n
}

func (b bits) first() uint64 { return b[0] }

// tally is reached through a pointer embed.
type tally struct{ hits int }

func (t *tally) bump() { t.hits++ }

// data declares its own set, which shadows bits.set on data but not on a type defined over data.
type data struct {
	bits
	*tally
	marks bits
}

func (d *data) set(i uint) {
	d.bits.set(i)
	d.marks.set(i)
}

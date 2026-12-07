package main

// words is an array type with methods (runtime's pageBits).
type words [2]uint64

func (w *words) ones() int {
	n := 0
	for _, x := range w {
		for ; x != 0; x &= x - 1 {
			n++
		}
	}
	return n
}

// bits is a defined array type with methods, embedded by value in data (runtime's pallocBits in pallocData).
type bits words

func (b *bits) set(i uint) { b[i/64] |= 1 << (i % 64) }

// count converts its receiver pointer, so it is emitted with the box as its receiver (runtime's pallocBits methods,
// which convert to *pageBits, take ж<pallocBits> the same way).
func (b *bits) count() int { return (*words)(b).ones() }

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

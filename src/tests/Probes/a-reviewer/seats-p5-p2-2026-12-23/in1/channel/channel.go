// Package channel has the name of a word that the generated code uses.
package channel

type T struct{ N int }

type List []T

func New(n int) T { return T{N: n} }

func (t T) Twice() int { return 2 * t.N }

func Sum(ts ...T) (n int) {
	for _, t := range ts {
		n += t.N
	}
	return
}

var Default = T{N: 7}

const Name = "channel"

// Package words returns its unexported aliases from exported functions, as golang/protobuf's
// `func MessageName(m Message) messageName` does over `type messageName = string`.
package words

type word = string

type list = []word

type Point struct{ X, Y int }

type point = Point

func Name(n int) word {
	if n == 0 {
		return "zero"
	}
	return "many"
}

func Names() list { return list{"a", "b"} }

func At(x, y int) *point { return &point{X: x, Y: y} }

func Origin() point { return point{} }

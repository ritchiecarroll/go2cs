// Package sig sits under a path element that starts with a digit.
package sig

import "fmt"

type Key struct {
	ID    string
	Bytes [2]byte
}

func (k Key) String() string { return fmt.Sprintf("key %s %v", k.ID, k.Bytes) }

func (k *Key) Rotate() { k.Bytes[0], k.Bytes[1] = k.Bytes[1], k.Bytes[0] }

type Signer interface {
	Sign(msg string) string
}

type Number interface{ ~int | ~float64 }

func Sum[T Number](vs ...T) (sum T) {
	for _, v := range vs {
		sum += v
	}
	return sum
}

type Named interface{ Name() string }

func Names[T Named](vs []T) (out []string) {
	for _, v := range vs {
		out = append(out, v.Name())
	}
	return out
}

var Point = struct{ X, Y int }{1, 2}

func Make(a int) struct{ A int } { return struct{ A int }{a} }

func Use(s Signer, msg string) string { return "[" + s.Sign(msg) + "]" }

type Grid [2][2]int

var Table = map[string][]Key{"a": {{ID: "a1"}}}

const Version = "sig/1"

var ErrBad = fmt.Errorf("sig: bad")

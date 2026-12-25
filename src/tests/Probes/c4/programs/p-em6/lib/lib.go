package lib

import "fmt"

type Sealed interface {
	Decode() string
	seal() string
	Take(a string, b ...int) (int, error)
}
type Small interface{ seal() string }
type Two interface {
	Small
	Decode() string
	open(n int) (string, bool)
}

type V struct{ Name string }

func (v V) Decode() string                       { return "decode " + v.Name }
func (v V) seal() string                         { return "seal " + v.Name }
func (v V) open(n int) (string, bool)            { return v.Name, n > 1 }
func (v V) Take(a string, b ...int) (int, error) { return len(a) + len(b) + len(v.Name), nil }

type Counter struct{ Count int }

func (c *Counter) Decode() string { c.Count++; return fmt.Sprint("count ", c.Count) }
func (c *Counter) seal() string   { c.Count += 10; return fmt.Sprint("sealed at ", c.Count) }
func (c *Counter) Take(a string, b ...int) (int, error) {
	c.Count += len(b)
	return c.Count, fmt.Errorf(a)
}

type SealOnly struct{ S string }

func (s SealOnly) seal() string { return "only " + s.S }

type Text struct{ Txt string }

func (t Text) Decode() string                       { return "text " + t.Txt }
func (t Text) Take(a string, b ...int) (int, error) { return -len(b), nil }

type inner struct{ V }
type Holder struct{ inner }

func NewHolder(name string) Holder { return Holder{inner{V{name}}} }

type Gen[T any] struct {
	V
	Item T
}
type PGen[T any] struct {
	Item T
	*Counter
}

func Ask(value any) string {
	r := ""
	if s, ok := value.(Sealed); ok {
		n, err := s.Take("ab", 1, 2, 3)
		r += s.Decode() + ", " + s.seal() + fmt.Sprint(" ", n, err)
	} else {
		r += "no"
	}
	if s, ok := value.(Two); ok {
		x, y := s.open(2)
		r += fmt.Sprint("; two ", x, y, s.Decode())
	}
	switch s := value.(type) {
	case nil:
	case Small:
		r += "; small " + s.seal()
	}
	return r
}

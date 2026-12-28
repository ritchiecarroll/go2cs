package lib

type Speaker interface{ Speak() string }
type hidden interface {
	Speak() string
	With(n int, s ...string) string
}
type Say struct {
	S string
	A [2]int
}

func (s Say) Speak() string                  { return s.S }
func (s Say) With(n int, x ...string) string { return s.S + string(rune('0'+n+len(x))) }

type Pub struct{ Speaker }
type Hid struct{ hidden }
type mid struct{ hidden }
type Deep struct{ Hid }
type Two struct{ mid }
type PTwo struct{ *mid }
type inner struct{ Speaker }
type Wrapper struct{ inner }
type Gen[T any] struct {
	hidden
	V T
}

func NewHid(s string) Hid         { return Hid{Say{S: s}} }
func (h *Hid) Set(s string)       { h.hidden = Say{S: s} }
func NewTwo(s string) Two         { return Two{mid{Say{S: s}}} }
func (t *Two) Set(s string)       { t.hidden = Say{S: s} }
func NewPTwo(s string) PTwo       { return PTwo{&mid{Say{S: s}}} }
func Half() PTwo                  { return PTwo{&mid{}} }
func (t PTwo) Set(s string)       { t.hidden = Say{S: s} }
func NewWrapper(s string) Wrapper { return Wrapper{inner{Say{S: s}}} }
func NewGen(s string) Gen[int]    { return Gen[int]{hidden: Say{S: s}} }
func (g *Gen[T]) Set(s string)    { g.hidden = Say{S: s} }

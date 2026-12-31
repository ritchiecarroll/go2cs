package lib

// Unexported types named by words the converter renames as a type's name, which other packages reach through an
// exported alias or a result.

type not[T any] struct{ V T }

func (n not[T]) Get() T { return n.V }

type closed[T any] struct{ V T }

func (c *closed[T]) Set(v T) { c.V = v }

type from struct{ N int }

func (f from) Next() int { return f.N + 1 }

type rune struct{ N int }

func (r rune) Do() int { return r.N }

type nint[T any] struct{ V T }

type (
	Not[T any]    = not[T]
	Closed[T any] = closed[T]
	From          = from
	Rune          = rune
	Nint[T any]   = nint[T]
	NotInt        = not[int]
)

func Froms() []from              { return []from{{1}, {2}} }
func Runes() map[string]rune     { return map[string]rune{"a": {3}} }
func Pair() (not[string], *from) { return not[string]{"n"}, &from{5} }

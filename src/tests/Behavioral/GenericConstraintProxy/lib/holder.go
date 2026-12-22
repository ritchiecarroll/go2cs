package lib

// Holder calls the unexported method of its type argument from its own methods.
type Holder[T Marked] struct{ V T }

func NewHolder[T Marked](v T) *Holder[T] { return &Holder[T]{V: v} }

func (h Holder[T]) Bump() int          { h.V.mark("h"); return h.V.Open() }
func (h *Holder[T]) Twice() int        { return h.Bump() + h.Bump() }
func (h Holder[T]) Mark() func(string) { return h.V.mark }

// Tally is held only here, and Base only by the importing package.
type Tally struct{ Base }

func Own() int { return NewHolder(&Tally{Base{Sum: 3}}).Twice() }

// Deck's constraint is generic.
type Deck[E any, S Sealed[E]] struct{ S S }

func (d Deck[E, S]) Seal(v E) (E, E) { return d.S.seal(v), d.S.Open() }

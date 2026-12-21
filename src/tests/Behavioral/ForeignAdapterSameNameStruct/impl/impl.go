package impl

// SinkImpl satisfies api.Sink, a package this one does not import, so neither package converts a
// *SinkImpl to an api.Sink: the importing package that does records the pair and writes the adapter.
type SinkImpl struct{ Base int }

var kept *SinkImpl

// A pointer-receiver method that does not let its receiver escape.
func (e *SinkImpl) Create(n int) int { return e.Base + n }

// Another one, so the adapter forwards more than one member through the same receiver form.
func (e *SinkImpl) Update(n int) int { e.Base += n; return e.Base }

// A pointer-receiver method whose receiver escapes, which converts to a direct-box extension.
func (e *SinkImpl) Self() any { kept = e; return e }

// Box is a GENERIC struct whose name and arity main's own Box shares.
type Box[T any] struct{ V T }

func (b *Box[T]) Create(n int) int { return n + 100 }

func (b *Box[T]) Update(n int) int { return n + 200 }

func (b *Box[T]) Self() any { return b }

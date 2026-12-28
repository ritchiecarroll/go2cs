package lib

type flusher interface {
	Flush(n ...int) (int, error)
	Size() int
}
type impl struct{ n int }

func (i *impl) Flush(n ...int) (int, error) { i.n += len(n); return i.n, nil }
func (i *impl) Size() int                   { return i.n }

type mid struct{ flusher }
type Flush struct{ mid }
type Size struct{ *mid }

func NewFlush() Flush { return Flush{mid{&impl{1}}} }
func NewSize() *Size  { return &Size{&mid{&impl{5}}} }

type getter[T any] interface{ Get() T }
type val[T any] struct{ v T }

func (v val[T]) Get() T { return v.v }

type Get[T any] struct{ getter[T] }

func NewGet[T any](v T) Get[T] { return Get[T]{val[T]{v}} }

type Two struct {
	flusher
	n int
}

func (t Two) Size() int { return -t.n }

type closer interface{ Close() string }
type cl string

func (c cl) Close() string { return "closed " + string(c) }

type Close struct {
	closer
	Tag string
}

func NewClose(s string) *Close                 { return &Close{cl(s), "t"} }
func (c *Close) Twice() string                 { return c.Close() + c.closer.Close() }
func Use(c interface{ Close() string }) string { return c.Close() }

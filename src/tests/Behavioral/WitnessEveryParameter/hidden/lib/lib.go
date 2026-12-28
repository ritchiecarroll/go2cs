package lib

type hidden struct{ n int }

func (h *hidden) Set(s string) { h.n = len(s) }
func (h hidden) N() int        { return h.n }

func Make() hidden { return hidden{} }
func Ptr() *hidden { return &hidden{1} }

type Setter[T any] interface {
	*T
	Set(string)
}

func Fill[T any, PT Setter[T]](v T, s string) T { PT(&v).Set(s); return v }
func Of[T any, PT Setter[T]](p PT, s string) PT { p.Set(s); return p }

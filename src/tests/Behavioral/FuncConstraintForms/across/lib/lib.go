package lib

import "fmt"

type Handler interface {
	~func(string) error
	Name() string
}

func Serve[H Handler](h H, s string) string {
	err := h(s)
	return fmt.Sprint(h.Name(), " ", err)
}

func ServeAll[H Handler](s string, hs ...H) (out []string) {
	for _, h := range hs {
		out = append(out, Serve(h, s))
	}
	return
}

type Opt[T any] interface {
	~func(*T)
	String() string
}

func Apply[T any, O Opt[T]](t *T, opts ...O) string {
	s := ""
	for _, o := range opts {
		o(t)
		s += o.String()
	}
	return s
}

type IntOrFn interface{ ~int | ~func() int }

func Value[V IntOrFn](v V) int {
	switch x := any(v).(type) {
	case int:
		return x
	case func() int:
		return x()
	}
	return -1
}

func Keep[V IntOrFn](v V) (V, *V, []V, map[string]V) { return v, &v, []V{v}, map[string]V{"v": v} }

type Row = struct {
	ID   int
	Name string
}

func Each[F ~func(struct {
	ID   int
	Name string
}) bool](f F) (n int) {
	for i := range 4 {
		if f(struct {
			ID   int
			Name string
		}{i, "r"}) {
			n++
		}
	}
	return
}

package lib

type Mark struct{ M string }

func (m *Mark) Set(s string) { m.M = s }

// Tagged is under an inline pointer-method constraint and is instantiated here, in its home package.
type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ V T }

func (t Tagged[T, PT]) Size() int { return 1 }

func (t *Tagged[T, PT]) Ptr() PT { return &t.V }

func Home() string {
	tg := Tagged[Mark, *Mark]{V: Mark{M: "home"}}
	tg.Ptr().Set(tg.V.M + "+")
	return tg.V.M
}

// Only is never instantiated in this package.
type Only[T any, PT interface {
	*T
	Set(string)
}] struct{ V T }

func (o *Only[T, PT]) Ptr() PT { return &o.V }

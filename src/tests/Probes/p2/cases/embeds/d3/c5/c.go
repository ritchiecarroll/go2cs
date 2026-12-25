// Package c5: a method of the interface has the interface's name.
package c5

type Handler interface {
	Handler() int
	Serve() int
	Close() int
}

type impl struct{}

func (impl) Handler() int { return 1 }
func (impl) Serve() int   { return 2 }
func (impl) Close() int   { return 3 }

type wrap struct{ Handler }

type S struct{ wrap }

type T struct{ wrap }

func (T) Close() int { return 4 }

func Run() int {
	s := S{wrap{impl{}}}
	t := T{wrap{impl{}}}
	return s.wrap.Handler.Handler() + s.wrap.Serve() + t.Close()
}

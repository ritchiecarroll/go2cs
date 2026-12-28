package lib

type Msg struct{ N int }

var Both = make(chan Msg, 1)

func MakeBoth() chan Msg                        { return make(chan Msg) }
func MakeRecv() <-chan Msg                      { return make(chan Msg) }
func MakeSend() chan<- Msg                      { return make(chan Msg) }
func Three() (chan Msg, <-chan Msg, chan<- Msg) { c := make(chan Msg); return c, c, c }
func Anys() []any                               { a, b, c := Three(); return []any{a, b, c} }
func Of[T any]() (chan T, <-chan T, chan<- T)   { c := make(chan T); return c, c, c }
func AnyOf[T any]() []any                       { a, b, c := Of[T](); return []any{a, b, c} }

type Hub struct {
	C chan Msg
	R <-chan Msg
	S chan<- Msg
}

func NewHub() *Hub { a, b, c := Three(); return &Hub{a, b, c} }

func Is(v any) (string, string) {
	_, b := v.(chan Msg)
	_, r := v.(<-chan Msg)
	_, s := v.(chan<- Msg)
	k := "none"
	switch v.(type) {
	case chan Msg:
		k = "both"
	case <-chan Msg:
		k = "recv"
	case chan<- Msg:
		k = "send"
	}
	return three(b, r, s), k
}

func three(b, r, s bool) string {
	out := ""
	for i, x := range []bool{b, r, s} {
		if x {
			out += "brs"[i : i+1]
		} else {
			out += "-"
		}
	}
	return out
}

func (h *Hub) Recv() <-chan Msg { return h.C }

// Box is a generic type for the channels of another package, and IntBox an alias of one instance.
type Box[T any] struct{ V T }

type IntBox = Box[int]

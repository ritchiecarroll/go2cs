// LiteralInterfaceField guards a POSITIONAL struct literal whose interface field takes a value that
// is already an interface of another type. C# relates two interface types only when one embeds the
// other, so the value needs its generated adapter, as a keyed field, an element and an assignment
// already gave it. The bare value did not build (CS1503).
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type Obj interface{ lock() string }

type Dep interface {
	lock() string
	event()
}

// DepEmbeds embeds Obj, so its C# interface derives from Obj's and takes no adapter.
type DepEmbeds interface {
	Obj
	event()
}

type closer interface{ Close() error }

type node struct{ name string }

func (n *node) lock() string { return n.name }
func (n *node) event()       {}

type holder struct{ O Obj }

type mixed struct {
	S string
	O Obj
	A any
}

type outer struct{ H holder }

type generic[T any] struct {
	V T
	O Obj
}

type embedded struct{ Obj }

type defined holder

// errorLike has error's one method without embedding error.
type errorLike interface{ Error() string }

type closers struct {
	C closer
	R io.Reader
}

type failure struct{ Err error }

type coded interface {
	error
	checked() int
}

type code int

func (c code) Error() string { return fmt.Sprint("code ", int(c)) }
func (c code) checked() int  { return int(c) }

func dep(name string) Dep { return &node{name} }

func pair() (Dep, error) { return &node{"pair"}, nil }

func use(o Obj, err error) string { return fmt.Sprint(o.lock(), " ", err) }

func open(r Dep) Obj { return r }

func inGeneric[T any](v T, d Dep) generic[T] { return generic[T]{v, d} }

func main() {
	dp := dep("c")
	var de DepEmbeds = &node{"e"}
	c := &node{"n"}

	// The forms that did not build.
	h := holder{dp}
	fmt.Println("positional:", h.O.lock())
	fmt.Println("pointer:", (&holder{dp}).O.lock())
	m := mixed{"s", dp, dp}
	fmt.Println("beside any:", m.S, m.O.lock(), m.A.(Dep).lock())
	fmt.Println("nested:", outer{holder{dp}}.H.O.lock())
	fmt.Println("generic:", generic[int]{1, dp}.O.lock(), inGeneric("v", dp).O.lock())
	fmt.Println("generic field:", generic[Obj]{dp, dp}.V.lock(), generic[any]{dp, dp}.V.(Dep).lock())
	fmt.Println("defined:", defined{dp}.O.lock())
	var el errorLike = code(3)
	fmt.Println("error-like:", failure{el}.Err)
	fmt.Println("call:", holder{dep("called")}.O.lock())
	fmt.Println("elided:", []holder{{dp}}[0].O.lock(), []*holder{{dp}}[0].O.lock(), map[string]holder{"a": {dp}}["a"].O.lock())
	fmt.Println("anonymous:", struct{ o Obj }{dp}.o.lock(), []struct {
		s string
		o Obj
	}{{"x", dp}}[0].o.lock())
	unnamed := struct{ I interface{ Error() string } }{errors.New("x")}
	fmt.Println("anonymous interface:", unnamed.I.Error())
	rc := io.NopCloser(strings.NewReader("text"))
	cl := closers{rc, rc}
	text, err := io.ReadAll(cl.R)
	fmt.Println("from another package:", string(text), err, cl.C.Close())

	// A nil interface stays nil, and the value converts back to what it was.
	var none Dep
	fmt.Println("nil:", holder{none}.O == nil, holder{nil}.O == nil)
	back, ok := h.O.(Dep)
	fmt.Println("back:", ok, back == dp, h.O == Obj(dp), h == holder{dp}, h.O.(*node) == dp.(*node))

	// The forms that built before keep their text.
	fmt.Println("keyed:", holder{O: dp}.O.lock())
	fmt.Println("converted:", holder{Obj(dp)}.O.lock())
	fmt.Println("same type:", holder{h.O}.O.lock())
	fmt.Println("concrete:", holder{c}.O.lock())
	fmt.Println("embeds:", holder{de}.O.lock(), embedded{dp}.lock())
	var cd coded = code(7)
	fmt.Println("error:", failure{cd}.Err)
	fmt.Println("elements:", []Obj{dp, de, c}[0].lock(), [1]Obj{dp}[0].lock(), map[string]Obj{"a": dp}["a"].lock(), map[Obj]int{dp: 3}[dp])
	ch := make(chan Obj, 1)
	ch <- dp
	fmt.Println("send:", (<-ch).lock())
	fmt.Println("two results:", use(pair()), open(dp).lock())
}

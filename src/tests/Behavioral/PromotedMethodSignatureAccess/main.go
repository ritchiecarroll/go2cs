// PromotedMethodSignatureAccess guards the types a public member's signature names. go2cs-gen implements an interface
// embedded in a struct on that struct and writes each member as a PUBLIC method of it, so every type in those
// signatures must be public: x/net's websocket.Conn embeds the unexported frameHandler, whose HandleFrame takes and
// returns the unexported frameReader (CS0050, CS0051). Shapes 1-6 are that class (direct, generic, two deep, an
// unexported member); shapes 2 and 3 are methods promoted from an embedded struct, whose types are public too, so that
// another package can call them (PromotedThroughExportedForeignEmbed). Shapes 8 and 9 are a public method's generic type argument and func-typed
// parameter (CS0050, CS0051); shape 7 is the control the rule always covered.
package main

import "fmt"

type reader interface{ Len() int }

type rd struct{ n int }

func (r rd) Len() int { return r.n }

// 1. x/net websocket: an exported struct embeds an unexported interface whose exported method names an unexported type.
type handler interface {
	Handle(r reader) (reader, error)
}

type hImpl struct{}

func (hImpl) Handle(r reader) (reader, error) { return r, nil }

type Conn struct {
	handler
	N int
}

// 2. An exported struct embeds an unexported struct whose exported methods name an unexported type.
type token struct{ s string }

type lexBase struct{}

func (lexBase) Next() token  { return token{"next"} }
func (*lexBase) Prev() token { return token{"prev"} }

type Lexer struct{ lexBase }

// 3. A pointer embed of an unexported struct.
type cursor struct{ i int }

type walker struct{}

func (*walker) At() cursor { return cursor{3} }

type Walk struct{ *walker }

// 4. A generic instantiation: an exported struct embeds an unexported generic interface.
type cell[T any] struct{ v T }

type getter[T any] interface{ Get() cell[T] }

type intGetter struct{}

func (intGetter) Get() cell[int] { return cell[int]{5} }

type Box struct{ getter[int] }

// 5. Depth two: an unexported struct embedding an unexported interface, embedded in an exported struct.
type mark struct{ m int }

type marker interface{ Mark() mark }

type mk struct{}

func (mk) Mark() mark { return mark{9} }

type inner struct{ marker }

type Outer struct{ inner }

// 6. An unexported method of an embedded unexported interface.
type secret struct{ k int }

type sealer interface{ seal() secret }

type sl struct{}

func (sl) seal() secret { return secret{4} }

type Sealed struct{ sealer }

// 7. CONTROL: an exported method naming an unexported type directly.
type stamp struct{ t int }

type Clock struct{}

func (Clock) Stamp() stamp { return stamp{1} }

// 8. An exported method returning an exported generic instantiated over an unexported type.
type Pair[T any] struct{ V T }

type mile struct{ d int }

func (Clock) Pair() Pair[mile] { return Pair[mile]{mile{6}} }

// 9. An exported method taking a func whose parameter is an unexported type.
type tick struct{ n int }

func (Clock) On(f func(tick)) { f(tick{7}) }

func main() {
	c := Conn{handler: hImpl{}, N: 1}
	r, err := c.Handle(rd{2})
	fmt.Println("conn:", r.Len(), err)

	var l Lexer
	fmt.Println("lexer:", l.Next().s, l.Prev().s)

	w := Walk{&walker{}}
	fmt.Println("walk:", w.At().i)

	b := Box{intGetter{}}
	fmt.Println("box:", b.Get().v)

	o := Outer{inner{mk{}}}
	fmt.Println("outer:", o.Mark().m)

	s := Sealed{sl{}}
	fmt.Println("sealed:", s.seal().k)

	fmt.Println("clock:", Clock{}.Stamp().t, Clock{}.Pair().V.d)
	Clock{}.On(func(t tick) { fmt.Println("tick:", t.n) })
}

// Package typed is below a second directory of the module's own name: from its namespace, `NearerNamespaceRoot.gentype_package`
// begins at that nearer one.
package typed

import (
	"NearerNamespaceRoot/defaults"
	"NearerNamespaceRoot/gentype"
	"NearerNamespaceRoot/meta"
)

type Gateway struct {
	name string
	N    int
}

func (g *Gateway) GetName() string { return g.name }

type GatewayList struct {
	name  string
	Items []Gateway
}

func (l *GatewayList) GetName() string { return l.name }

type GatewayInterface interface {
	Get() (*Gateway, string)
	List() (*GatewayList, string)
}

type gateways struct {
	*gentype.ClientWithList[*Gateway, *GatewayList]
	gentype.Pair[string, gentype.Pair[int, bool]]
}

func NewGateways() GatewayInterface { return newGateways() }

func newGateways() *gateways {
	return &gateways{
		gentype.NewClientWithList[*Gateway, *GatewayList]("c:",
			func() *Gateway { return &Gateway{"g", 1} },
			func() *GatewayList { return &GatewayList{"l", []Gateway{{"i", 2}}} }),
		gentype.Pair[string, gentype.Pair[int, bool]]{First: "first", Second: gentype.Pair[int, bool]{First: 3, Second: true}},
	}
}

// Version copies and addresses a struct of a package that this file does not import.
func Version() (string, string) {
	gv := defaults.Version
	at := &gv
	owner := *defaults.Owner()
	named := &owner
	named.Name += "!"

	return at.Bump() + " " + gv.Version, owner.GetName()
}

func Second() (string, int, bool) {
	g := newGateways()

	return g.First, g.Second.First, g.Second.Second
}

// Handler is not generic, and handlerFor is: its instantiation over an interface of another package is named where it
// becomes a Handler.
type Handler interface {
	Handle(at any) string
}

type handlerFor[T any] struct {
	calls int
	name  func(T) string
}

func (h *handlerFor[T]) Handle(at any) string {
	h.calls++

	return h.name(at.(T))
}

type naming[T any] func(T) string

func (n naming[T]) Handle(at any) string { return n(at.(T)) }

func newHandler[T any](name func(T) string) Handler { return &handlerFor[T]{name: name} }

func objectName(o meta.Object) string { return o.GetName() }

func Handled() (string, string, string, int) {
	counted := &handlerFor[meta.Object]{name: objectName}

	var handler Handler = counted
	g := &Gateway{name: "h"}

	return handler.Handle(g), newHandler(objectName).Handle(g), Handler(naming[meta.Object](objectName)).Handle(g), counted.calls
}

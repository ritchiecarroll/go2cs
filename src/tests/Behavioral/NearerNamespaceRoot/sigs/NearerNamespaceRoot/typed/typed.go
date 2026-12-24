// Package typed is below a second directory of the module's own name: from its namespace, `NearerNamespaceRoot.gentype_package`
// begins at that nearer one.
package typed

import (
	"NearerNamespaceRoot/defaults"
	"NearerNamespaceRoot/gentype"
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

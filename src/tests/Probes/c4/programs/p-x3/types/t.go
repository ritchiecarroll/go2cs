package types

type Type interface{ Kind() Kind }
type Kind int
const ( Int Kind = iota + 1; String )
type basic struct{ k Kind }
func (b basic) Kind() Kind { return b.k }
var Typ = [...]Type{Int: basic{Int}, String: basic{String}}
type Func func(Type) Type
func (f Func) Apply(t Type) Type { return f(t) }

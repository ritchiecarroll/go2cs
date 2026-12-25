package mid

import (
	"fmt"

	"example.com/x78c/lib"
)

type Reg[K lib.Named] struct {
	*lib.Set[K]
	Tree lib.NodeOf[K]
	by   map[string]lib.Node[K]
}
type Strs[K lib.Named] = lib.Set[K]

func Make[K lib.Named](ks ...K) Reg[K] {
	r := Reg[K]{lib.NewSet(ks...), lib.Tree(ks...), map[string]lib.Node[K]{}}
	for _, k := range r.All() {
		r.by[k.String()] = lib.Node[K]{V: k}
	}
	return r
}
func (r Reg[K]) Get(s string) (any, bool) { n, ok := r.by[s]; return n, ok }
func Show[K lib.Named](v any) string {
	switch x := v.(type) {
	case lib.Node[K]:
		return "node " + x.V.String()
	case *lib.Node[K]:
		return "*node " + x.V.String()
	case Reg[K]:
		return "reg " + x.Text()
	case *Strs[K]:
		return "set " + x.Text()
	case error:
		return x.Error()
	}
	return fmt.Sprintf("%v", v)
}

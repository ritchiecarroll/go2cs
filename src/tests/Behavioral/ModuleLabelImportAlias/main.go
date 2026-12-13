// Module-label import guard: an import whose name (or explicit alias) equals one LABEL of a dotted module-path
// segment in the closure. The converted namespace for widgets.org/... is go.widgets.org, which declares go.widgets
// too, so a bare `using widgets = ...` inside namespace go collides with it (CS0576), as gonum's blas/gonum did.
// The same holds for a standard-library import: go/ast beside the module ast.dev/y.
package main

import (
	"fmt"
	"go/ast"

	"ast.dev/y"
	misc "beta.io/x"
	"misc.dev/beta"
	"widgets.org/widgets"
)

func main() {
	w := widgets.Widget{N: 21}
	fmt.Println("self", w.Double(), widgets.Count(w, w))
	fmt.Println("cross", beta.Greek(1))
	fmt.Println("alias", misc.Twice(4))
	var ws []widgets.Widget
	ws = append(ws, widgets.Widget{N: 1})
	fmt.Printf("%T %v\n", ws[0], ws)

	// A standard-library import named like a closure module's first label: go/ast beside ast.dev/y.
	fmt.Println("stdlib", ast.NewIdent("a").Name, y.Name("b"))
}

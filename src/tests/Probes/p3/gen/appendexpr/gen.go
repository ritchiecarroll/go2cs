package main

// Generates P3RD: constant expressions appended to a defined []float64 (statement form), each checked with go/types.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"strings"
)

var leaves = []string{"1", "2", "3", "7", "10", "'a'", "'b'", "0.5", "2.0", "seven", "half"}
var ops = []string{"+", "-", "*", "/", "/", "%", "<<", ">>", "&", "|", "^", "&^"}
var unary = []string{"-", "^", "+"}

func gen(r *rand.Rand, depth int) string {
	if depth == 0 || r.Intn(5) == 0 {
		return leaves[r.Intn(len(leaves))]
	}
	switch r.Intn(8) {
	case 0:
		return unary[r.Intn(len(unary))] + "(" + gen(r, depth-1) + ")"
	case 1:
		return "(" + gen(r, depth-1) + ")"
	}
	op := ops[r.Intn(len(ops))]
	x, y := gen(r, depth-1), gen(r, depth-1)
	if r.Intn(2) == 0 {
		x = "(" + x + ")"
	}
	if r.Intn(2) == 0 {
		y = "(" + y + ")"
	}
	return x + " " + op + " " + y
}

func valid(expr string) bool {
	src := "package p\nconst seven = 7\nconst half = 0.5\ntype readings []float64\nvar r readings\nfunc f() { r = append(r, " + expr + ") }\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		return false
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.Default(), Error: func(error) {}}
	if _, err := conf.Check("p", fset, []*ast.File{file}, info); err != nil {
		return false
	}
	// keep values of moderate size so that Println shows every digit
	ok := false
	ast.Inspect(file, func(n ast.Node) bool {
		if call, isCall := n.(*ast.CallExpr); isCall && len(call.Args) == 2 {
			if tv, has := info.Types[call.Args[1]]; has && tv.Value != nil {
				f, _ := constant.Float64Val(tv.Value)
				ok = f > -1e15 && f < 1e15
			}
		}
		return true
	})
	return ok
}

func main() {
	r := rand.New(rand.NewSource(20261223))
	seen := map[string]bool{}
	var lines []string
	for len(lines) < 400 {
		e := gen(r, 1+r.Intn(3))
		if seen[e] || len(e) < 3 || !valid(e) {
			continue
		}
		seen[e] = true
		lines = append(lines, e)
	}
	var b strings.Builder
	b.WriteString("package main\n\nimport \"fmt\"\n\nconst seven = 7\nconst half = 0.5\n\ntype readings []float64\n\nfunc main() {\n\tvar r readings\n")
	for i, e := range lines {
		fmt.Fprintf(&b, "\tr = append(r, %s)\n\tfmt.Println(%d, r[len(r)-1])\n", e, i+1)
	}
	b.WriteString("}\n")
	os.WriteFile(os.Args[1], []byte(b.String()), 0o644)
}

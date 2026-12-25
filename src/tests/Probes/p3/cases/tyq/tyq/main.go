package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
)

const src = `package p
type Name string
const nm Name = "nm"
const uf = 2.0
var s uint = 3
var a = 1.0 << 3
var b int = 1.0 << s
var c uint8 = 1.0 << 3
var d = uf << 3
var e any = nm + "x"
var f Name = "a" + "b"
var g any = Name("a") + "b"
var h = float64(1<<70>>68)
var i any = (1<<100)>>98
var j int64 = -(1 << 63)
func k() { _ = []any{nm + "x", uint8(3) + 1} }
`

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		panic(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("p", fset, []*ast.File{f}, info); err != nil {
		fmt.Println("ERR", err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.BinaryExpr, *ast.BasicLit, *ast.UnaryExpr:
			ex := e.(ast.Expr)
			tv := info.Types[ex]
			fmt.Printf("%-22s %-16v %v\n", src[fset.Position(ex.Pos()).Offset:fset.Position(ex.End()).Offset], tv.Type, tv.Value)
		}
		return true
	})
}

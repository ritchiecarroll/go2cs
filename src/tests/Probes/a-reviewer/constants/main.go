package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
)

func main() {
	prelude, _ := os.ReadFile(os.Args[1])
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "prelude.go", prelude, 0)
	if err != nil {
		panic(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("main", fset, []*ast.File{file}, nil)
	if err != nil {
		panic(err)
	}
	var pos token.Pos
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "anchor" {
			pos = fn.Body.Lbrace + 1
		}
	}
	qual := func(p *types.Package) string {
		if p == pkg {
			return ""
		}
		return p.Name()
	}
	eval := func(e string) (types.TypeAndValue, bool) {
		tv, err := types.Eval(fset, pkg, pos, e)
		return tv, err == nil && tv.Value != nil
	}
	targets := []string{"uint8", "int8", "uint16", "int32", "uint32", "int64", "uint64", "uint", "float32", "float64", "complex128", "Kind", "Dur"}
	in, _ := os.Open(os.Args[2])
	scanner := bufio.NewScanner(in)
	var body, calls strings.Builder
	n, skipped := 0, 0
	for scanner.Scan() {
		e := strings.TrimSpace(scanner.Text())
		if e == "" {
			continue
		}
		tv, ok := eval(e)
		if !ok {
			fmt.Fprintln(os.Stderr, "SKIP not a valid constant:", e)
			skipped++
			continue
		}
		n++
		fmt.Fprintf(&body, "// %03d: %s\nfunc e%03d() {\n", n, e, n)
		basic, isBasic := tv.Type.(*types.Basic)
		untyped := isBasic && basic.Info()&types.IsUntyped != 0
		def := types.TypeString(types.Default(tv.Type), qual)
		direct := true
		if untyped {
			_, direct = eval(def + "(" + e + ")")
		}
		if direct {
			fmt.Fprintf(&body, "\tconst c = %s\n\tvar v %s = %s\n", e, def, e)
			fmt.Fprintf(&body, "\tshow(%d, \"any\", any(%s))\n\tshow(%d, \"gen\", viaGen(%s))\n\tshow(%d, \"var\", v)\n\tshow(%d, \"con\", c)\n\tshow(%d, \"eq \", same(v, %s))\n", n, e, n, e, n, n, n, e)
			fmt.Fprintf(&body, "\tswitch any(v) {\n\tcase %s:\n\t\tshow(%d, \"swi\", \"hit\")\n\tdefault:\n\t\tshow(%d, \"swi\", \"miss\")\n\t}\n", e, n, n)
			fmt.Fprintf(&body, "\tswitch v {\n\tcase %s:\n\t\tshow(%d, \"swt\", \"hit\")\n\tdefault:\n\t\tshow(%d, \"swt\", \"miss\")\n\t}\n", e, n, n)
		}
		if untyped && basic.Info()&types.IsNumeric != 0 {
			for _, t := range targets {
				if _, ok := eval(t + "(" + e + ")"); !ok {
					continue
				}
				fmt.Fprintf(&body, "\tshow(%d, \"gen %s\", viaGen[%s](%s))\n\t{\n\t\tvar t %s = %s\n\t\tshow(%d, \"var %s\", t)\n\t}\n", n, t, t, e, t, e, n, t)
			}
		}
		body.WriteString("}\n\n")
		fmt.Fprintf(&calls, "\te%03d()\n", n)
	}
	fmt.Print(string(prelude))
	fmt.Print("\n" + body.String())
	fmt.Print("func main() {\n" + calls.String() + "}\n")
	fmt.Fprintln(os.Stderr, "expressions:", n, "skipped:", skipped)
}

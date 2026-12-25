// sgen writes a Go program of constant arithmetic around a shift of literals by a named untyped constant, in every
// place a constant can stand: a declaration, an operand, an argument, an element, a case, a compound assignment.
// One unit a function, one output line a unit. Candidates that Go rejects (a constant that overflows its type, a
// division by zero) are dropped by type-checking the program here, so what is written always compiles.
//
//	go run . -seed 1 -n 1500 -out <dir>
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var intTypes = []string{"uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "int", "uint", "uintptr", "U32", "I16", "UP", "U64", "I64", "B8"}

var consts = []string{"b0", "b1", "b3", "b7", "b8", "b15", "b16", "b30", "b31", "b32", "b33", "b40", "b62", "b63"}

var forms = []string{
	"1<<%s", "1<<%s - 1", "1<<%s + 1", "(1<<%s) - 1", "-(1 << %s)", "3<<%s | 1", "1<<%s>>1", "(1<<%s)/3",
	"2*(1<<%s) - 1", "1<<%s - 1<<b1", "1<<(%s-1)", "0xFF<<%s", "(1<<%s - 1) &^ 3", "1<<%s | 1<<b3", "^(1<<%s)",
	"1<<%s * 3", "(1<<%s + 1<<b1) >> b1", "1 << %s << b1", "1<<%s - 1<<(%s-1)", "(1<<%s - 1) >> b3", "5 %% (1<<%s)",
	"-1 << %s", "1<<%s ^ 0x55", "(2 + 1<<%s) * 2",
}

var binOps = []string{"+", "-", "*", "&", "|", "^", "&^"}

func unit(r *rand.Rand, id int) string {
	t := intTypes[r.Intn(len(intTypes))]
	c := consts[r.Intn(len(consts))]
	f := forms[r.Intn(len(forms))]
	e := strings.ReplaceAll(f, "%s", c)
	e = strings.ReplaceAll(e, "%%", "%")
	op := binOps[r.Intn(len(binOps))]
	var body string

	switch r.Intn(22) {
	case 0:
		body = fmt.Sprintf("var v %s = %s\n\treturn fmt.Sprint(v)", t, e)
	case 1:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint(x %s (%s))", t, op, e)
	case 2:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint(x %s %s)", t, op, e)
	case 3:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint((%s) %s x)", t, e, op)
	case 4:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint(x < %s, x == %s, x >= %s)", t, e, e, e)
	case 5:
		body = fmt.Sprintf("return fmt.Sprint(f_%s(%s))", t, e)
	case 6:
		body = fmt.Sprintf("s := []%s{%s, 1}\n\treturn fmt.Sprint(s)", t, e)
	case 7:
		body = fmt.Sprintf("const c %s = %s\n\treturn fmt.Sprint(c)", t, e)
	case 8:
		body = fmt.Sprintf("x := %s(sv)\n\tx %s= %s\n\treturn fmt.Sprint(x)", t, op, e)
	case 9:
		body = fmt.Sprintf("return fmt.Sprint(%s(%s))", t, e)
	case 10:
		body = fmt.Sprintf("n := uint(sv & 3)\n\tvar v %s = (%s) << n\n\treturn fmt.Sprint(v)", t, e)
	case 11:
		body = fmt.Sprintf("n := uint(sv & 3)\n\tvar v %s = (%s) >> n\n\treturn fmt.Sprint(v)", t, e)
	case 12:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint(x + %s - 1, (x | %s) & (%s))", t, e, e, e)
	case 13:
		body = fmt.Sprintf("v := struct{ a %s }{a: %s}\n\treturn fmt.Sprint(v.a)", t, e)
	case 14:
		body = fmt.Sprintf("var a [4]%s\n\ta[1<<b1] = %s\n\treturn fmt.Sprint(a)", t, e)
	case 15:
		body = fmt.Sprintf("x := %s(sv)\n\tif x != %s {\n\t\treturn \"ne\"\n\t}\n\treturn \"eq\"", t, e)
	case 16:
		body = fmt.Sprintf("f := func() %s { return %s }\n\treturn fmt.Sprint(f())", t, e)
	case 17:
		body = fmt.Sprintf("x := %s(sv)\n\treturn fmt.Sprint(x %% (%s), x / (%s))", t, e, e)
	case 18:
		body = fmt.Sprintf("m := map[%s]int{%s: 1}\n\treturn fmt.Sprint(m)", t, e)
	case 19:
		body = fmt.Sprintf("x := %s(sv)\n\tswitch x {\n\tcase %s:\n\t\treturn \"hit\"\n\t}\n\treturn \"miss\"", t, e)
	case 20:
		body = fmt.Sprintf("const c = %s\n\tvar v %s = c\n\treturn fmt.Sprint(v)", e, t)
	case 21:
		ft := []string{"float64", "float32", "F64"}[r.Intn(3)]
		body = fmt.Sprintf("var v %s = %s\n\tx := %s(sv)\n\treturn fmt.Sprint(v, x*(%s))", ft, e, ft, e)
	}

	return fmt.Sprintf("func u%04d() string {\n\t%s\n}\n", id, body)
}

func program(units map[int]string, ids []int) string {
	var sb strings.Builder
	sb.WriteString("package main\n\nimport \"fmt\"\n\n")
	sb.WriteString("const (\n\tb0  = 0\n\tb1  = 1\n\tb3  = 3\n\tb7  = 7\n\tb8  = 8\n\tb15 = 15\n\tb16 = 16\n\tb30 = 30\n\tb31 = 31\n\tb32 = 32\n\tb33 = 33\n\tb40 = 40\n\tb62 = 62\n\tb63 = 63\n)\n\n")
	sb.WriteString("type (\n\tU32 uint32\n\tI16 int16\n\tUP  uintptr\n\tU64 uint64\n\tI64 int64\n\tB8  uint8\n\tF64 float64\n)\n\nvar sv = 5\n\n")

	for _, t := range intTypes {
		fmt.Fprintf(&sb, "func f_%s(v %s) %s { return v }\n", t, t, t)
	}

	sb.WriteString("\nfunc show(id int, f func() string) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tfmt.Printf(\"%04d panic %v\\n\", id, r)\n\t\t}\n\t}()\n\tfmt.Printf(\"%04d %s\\n\", id, f())\n}\n\n")

	for _, id := range ids {
		sb.WriteString(units[id])
		sb.WriteString("\n")
	}

	sb.WriteString("func main() {\n")

	for _, id := range ids {
		fmt.Fprintf(&sb, "\tshow(%d, u%04d)\n", id, id)
	}

	sb.WriteString("}\n")

	return sb.String()
}

// rejected type-checks the program and returns the units an error lies in.
func rejected(src string) map[int]bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, 0)

	if err != nil {
		panic(err)
	}

	bad := map[int]bool{}

	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(err error) {
		terr, ok := err.(types.Error)

		if !ok {
			return
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)

			if !ok || terr.Pos < fn.Pos() || terr.Pos > fn.End() {
				continue
			}

			var id int

			if _, err := fmt.Sscanf(fn.Name.Name, "u%04d", &id); err == nil {
				bad[id] = true
			} else {
				panic("an error outside a unit: " + terr.Error())
			}
		}
	}}

	conf.Check("main", fset, []*ast.File{file}, nil)

	return bad
}

func main() {
	seed := flag.Int64("seed", 1, "seed")
	n := flag.Int("n", 1500, "candidates")
	out := flag.String("out", "", "output directory")
	module := flag.String("module", "sh", "module name")
	flag.Parse()

	r := rand.New(rand.NewSource(*seed))
	units := map[int]string{}
	seen := map[string]bool{}

	for id := 1; id <= *n; id++ {
		u := unit(r, id)
		key := u[strings.Index(u, "\n"):]

		if seen[key] {
			continue
		}

		seen[key] = true
		units[id] = u
	}

	for {
		ids := make([]int, 0, len(units))

		for id := range units {
			ids = append(ids, id)
		}

		sort.Ints(ids)
		src := program(units, ids)
		bad := rejected(src)

		if len(bad) == 0 {
			os.MkdirAll(*out, 0o755)
			os.WriteFile(filepath.Join(*out, "main.go"), []byte(src), 0o644)
			os.WriteFile(filepath.Join(*out, "go.mod"), []byte("module "+*module+"\n\ngo 1.26\n"), 0o644)
			fmt.Println("units", len(ids))
			return
		}

		for id := range bad {
			delete(units, id)
		}
	}
}

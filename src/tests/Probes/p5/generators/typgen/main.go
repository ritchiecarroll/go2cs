// typ SEED N DIR : N random struct types (embedding by value, by pointer, of interfaces, generic, defined, alias) with methods, then every
// legal use of every method and promoted field, found with go/types
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

var r *rand.Rand

func pr(p float64) bool { return r.Float64() < p }

const NM = 6

func main() {
	seed, _ := strconv.Atoi(os.Args[1])
	n, _ := strconv.Atoi(os.Args[2])
	r = rand.New(rand.NewSource(int64(seed)))
	var b strings.Builder
	b.WriteString("package main\n\nimport \"fmt\"\n\n")
	var ifs []string
	for i := 0; i < 5; i++ {
		nm := fmt.Sprintf("I%d", i)
		fmt.Fprintf(&b, "type %s interface {\n", nm)
		if i > 1 && pr(.6) {
			fmt.Fprintf(&b, "\t%s\n", ifs[r.Intn(len(ifs))])
		}
		seen := map[int]bool{}
		for k := 0; k < 1+r.Intn(2); k++ {
			m := r.Intn(NM)
			if !seen[m] {
				fmt.Fprintf(&b, "\tM%d(x int) string\n", m)
			}
			seen[m] = true
		}
		b.WriteString("}\n\n")
		ifs = append(ifs, nm)
	}
	// a type that has every method, to fill embedded interfaces
	b.WriteString("type All struct{ Z int }\n\n")
	for m := 0; m < NM; m++ {
		if m%2 == 0 {
			fmt.Fprintf(&b, "func (a All) M%d(x int) string { a.Z++; return fmt.Sprint(\"All.M%d \", a.Z, x) }\n", m, m)
		} else {
			fmt.Fprintf(&b, "func (a *All) M%d(x int) string { a.Z++; return fmt.Sprint(\"All.M%d \", a.Z, x) }\n", m, m)
		}
	}
	b.WriteString("\n")
	type td struct {
		name    string
		generic bool
	}
	var ts []td
	inst := func(t td) string {
		if t.generic {
			return t.name + []string{"[int]", "[string]", "[[2]int]"}[r.Intn(3)]
		}
		return t.name
	}
	for i := 0; i < n; i++ {
		nm := fmt.Sprintf("T%d", i)
		if len(ts) > 2 && pr(.12) {
			t := ts[r.Intn(len(ts))]
			fmt.Fprintf(&b, "type %s %s\n\n", nm, inst(t))
			if pr(.6) {
				fmt.Fprintf(&b, "func (t *%s) M%d(x int) string { return fmt.Sprint(\"%s.def \", x) }\n\n", nm, r.Intn(NM), nm)
			}
			ts = append(ts, td{nm, false})
			continue
		}
		if len(ts) > 2 && pr(.06) {
			fmt.Fprintf(&b, "type %s = %s\n\n", nm, inst(ts[r.Intn(len(ts))]))
			ts = append(ts, td{nm, false})
			continue
		}
		g := pr(.2) && len(os.Args) < 5
		tp, rc := "", nm
		if g {
			tp, rc = "[P any]", nm+"[P]"
		}
		fmt.Fprintf(&b, "type %s%s struct {\n", nm, tp)
		used := map[string]bool{}
		for k := 0; k < r.Intn(3); k++ {
			if len(ts) == 0 {
				break
			}
			if pr(.2) {
				in := ifs[r.Intn(len(ifs))]
				if !used[in] {
					fmt.Fprintf(&b, "\t%s\n", in)
				}
				used[in] = true
				continue
			}
			t := ts[r.Intn(len(ts))]
			if used[t.name] {
				continue
			}
			used[t.name] = true
			s := inst(t)
			if t.generic && g && pr(.5) {
				s = t.name + "[P]"
			}
			if pr(.4) {
				s = "*" + s
			}
			fmt.Fprintf(&b, "\t%s\n", s)
		}
		fmt.Fprintf(&b, "\tID%d int\n", i)
		if pr(.6) {
			fmt.Fprintf(&b, "\tN    int\n")
		}
		if pr(.3) {
			fmt.Fprintf(&b, "\tA    [2]int\n")
		}
		if g {
			fmt.Fprintf(&b, "\tV    P\n")
		}
		b.WriteString("}\n\n")
		seen := map[int]bool{}
		for k := 0; k < r.Intn(4); k++ {
			m := r.Intn(NM)
			if seen[m] {
				continue
			}
			seen[m] = true
			st := "t"
			if pr(.5) {
				st = "*t"
			}
			if st == "t" {
				fmt.Fprintf(&b, "func (t %s) M%d(x int) string { t.ID%d += x; return fmt.Sprint(\"%s.M%d \", t.ID%d) }\n", rc, m, i, nm, m, i)
			} else {
				fmt.Fprintf(&b, "func (t *%s) M%d(x int) string { t.ID%d += x; return fmt.Sprint(\"%s.*M%d \", t.ID%d) }\n", rc, m, i, nm, m, i)
			}
		}
		b.WriteString("\n")
		ts = append(ts, td{nm, g})
	}
	var vars []string
	for _, t := range ts {
		k := 1
		if t.generic {
			k = 2
		}
		for ; k > 0; k-- {
			vars = append(vars, inst(t))
		}
	}
	src := b.String()
	probe := src + "\nvar (\n"
	for i, v := range vars {
		probe += fmt.Sprintf("\tv%d %s\n", i, v)
	}
	probe += ")\n"
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "t.go", probe, 0)
	if err != nil {
		panic(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil), Error: func(e error) { fmt.Println(e) }}
	pkg, err := conf.Check("main", fs, []*ast.File{f}, nil)
	if err != nil {
		os.Exit(1)
	}
	q := func(*types.Package) string { return "" }
	id := 0
	var build func(t types.Type, d int) string
	build = func(t types.Type, d int) string {
		switch u := t.Underlying().(type) {
		case *types.Struct:
			s := types.TypeString(types.Unalias(t), q) + "{"
			for i := 0; i < u.NumFields(); i++ {
				fl := u.Field(i)
				if fl.Embedded() || true {
					s += fl.Name() + ": " + build(fl.Type(), d+1) + ", "
				}
			}
			return s + "}"
		case *types.Pointer:
			return "&" + build(u.Elem(), d+1)
		case *types.Interface:
			id++
			return fmt.Sprintf("&All{%d}", id*10)
		case *types.Array:
			return "[2]int{1, 2}"
		case *types.Basic:
			id++
			if u.Kind() == types.String {
				return fmt.Sprintf("\"s%d\"", id)
			}
			return fmt.Sprint(id * 10)
		}
		return "?"
	}
	var mb strings.Builder
	mb.WriteString("package main\n\nimport \"fmt\"\n\nfunc lg(a ...any) { fmt.Println(a...) }\n\nfunc try(f func()) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tlg(\"panic\", r)\n\t\t}\n\t}()\n\tf()\n}\n\n")
	for k, in := range ifs {
		fmt.Fprintf(&mb, "func gen%d[T %s](t T) %s { return t }\n\n", k, in, in)
	}
	calls := 0
	for i, v := range vars {
		t := pkg.Scope().Lookup(fmt.Sprintf("v%d", i)).Type()
		fmt.Fprintf(&mb, "func u%d() {\n\tlg(\"== %d %s\")\n\tv := %s\n\tp := &v\n", i, i, v, build(t, 0))
		ms, pms := types.NewMethodSet(t), types.NewMethodSet(types.NewPointer(t))
		for k := 0; k < pms.Len(); k++ {
			m := pms.At(k).Obj().Name()
			calls++
			fmt.Fprintf(&mb, "\tlg(v.%s(1), p.%s(2))\n", m, m)
			fmt.Fprintf(&mb, "\tmv%d := v.%s\n\tmp%d := p.%s\n", k, m, k, m)
			if ms.Lookup(pkg, m) != nil {
				fmt.Fprintf(&mb, "\tlg((%s).%s(v, 3))\n", v, m)
			}
			fmt.Fprintf(&mb, "\tlg((*%s).%s(p, 4))\n\tlg(mv%d(5), mp%d(6))\n", v, m, k, k)
			if pr(.4) {
				fmt.Fprintf(&mb, "\tfunc() { defer func(f func(int) string) { lg(f(7)) }(v.%s); lg(p.%s(8)) }()\n", m, m)
			}
		}
		for k, in := range ifs {
			it := pkg.Scope().Lookup(in).Type().Underlying().(*types.Interface)
			for _, x := range []struct {
				e string
				t types.Type
			}{{"v", t}, {"p", types.NewPointer(t)}} {
				fmt.Fprintf(&mb, "\tif q, ok := any(%s).(%s); ok {\n", x.e, in)
				for z := 0; z < it.NumMethods(); z++ {
					fmt.Fprintf(&mb, "\t\tlg(\"%s %s\", q.%s(1))\n", in, x.e, it.Method(z).Name())
				}
				fmt.Fprintf(&mb, "\t} else {\n\t\tlg(\"%s not %s\")\n\t}\n", x.e, in)
				if types.Implements(x.t, it) {
					fmt.Fprintf(&mb, "\t{\n\t\tvar q %s = %s\n\t\tw := gen%d(%s)\n\t\tf := q.%s\n\t\tlg(\"st\", f(1), w.%s(2), fmt.Sprintf(\"%%T\", q))\n\t\t_, same := q.(%s)\n\t\tlg(same)\n\t}\n", in, x.e, k, x.e, it.Method(0).Name(), it.Method(0).Name(), types.TypeString(x.t, q))
				}
			}
		}
		for _, fn := range []string{"N", "A", "V", "Z"} {
			o, _, _ := types.LookupFieldOrMethod(t, true, pkg, fn)
			if fv, ok := o.(*types.Var); ok {
				switch fv.Type().Underlying().(type) {
				case *types.Basic:
					if fv.Type().Underlying().(*types.Basic).Info()&types.IsInteger != 0 {
						fmt.Fprintf(&mb, "\tv.%s++\n\tp.%s += 2\n\t{\n\t\tz := &v.%s\n\t\t*z++\n\t}\n", fn, fn, fn)
					}
				case *types.Array:
					fmt.Fprintf(&mb, "\tv.%s[1]++\n\t{\n\t\tz := v.%s\n\t\tz[0] = 9\n\t\tlg(z, p.%s)\n\t}\n", fn, fn, fn)
				}
				fmt.Fprintf(&mb, "\tlg(\"%s\", v.%s, p.%s)\n", fn, fn, fn)
			}
		}
		for j := 0; j < n; j++ {
			fn := fmt.Sprintf("ID%d", j)
			o, _, _ := types.LookupFieldOrMethod(t, true, pkg, fn)
			if _, ok := o.(*types.Var); ok {
				fmt.Fprintf(&mb, "\tv.%s--\n\tlg(\"%s\", p.%s)\n", fn, fn, fn)
			}
		}
		fmt.Fprintf(&mb, "\tc := v\n\t_ = c\n\ttry(func() { var zero %s; zero.ID(); })\n}\n\n", v)
		s := mb.String()
		s = strings.Replace(s, "\ttry(func() { var zero "+v+"; zero.ID(); })\n", zeroCall(v, pms), 1)
		mb.Reset()
		mb.WriteString(s)
	}
	mb.WriteString("func main() {\n")
	for i := range vars {
		fmt.Fprintf(&mb, "\ttry(u%d)\n", i)
	}
	mb.WriteString("}\n")
	os.WriteFile(os.Args[3]+"/types.go", []byte(src), 0o644)
	os.WriteFile(os.Args[3]+"/main.go", []byte(mb.String()), 0o644)
	fmt.Println("types", len(vars), "methods", calls)
}

func zeroCall(v string, pms *types.MethodSet) string { // a promoted method of a nil embedded pointer or interface panics
	s := ""
	for k := 0; k < pms.Len(); k++ {
		s += fmt.Sprintf("\ttry(func() { var zero %s; lg(\"zero\", zero.%s(1)) })\n", v, pms.At(k).Obj().Name())
	}
	return s
}

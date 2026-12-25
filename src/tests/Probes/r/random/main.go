// gen writes a random three-package module of embedding structs and a main that calls the promoted Decode every way Go
// allows. go/types decides what is allowed.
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
	"path/filepath"
	"strconv"
	"strings"
)

type typ struct {
	pkg      int
	name     string // declared name
	exported bool
	generic  bool
	ctor     string // body of the constructor
	isIface  bool
}

var pkgNames = []string{"lib2", "lib", "main"}

func main() {
	seed, _ := strconv.Atoi(os.Args[1])
	out := os.Args[2]
	level, _ := strconv.Atoi(os.Args[3])
	fields := len(os.Args) > 4 && strings.Contains(os.Args[4], "f")
	mval := len(os.Args) > 4 && strings.Contains(os.Args[4], "m")
	sealed := len(os.Args) > 4 && strings.Contains(os.Args[4], "s")
	manyGen := len(os.Args) > 4 && strings.Contains(os.Args[4], "g")
	dyn := len(os.Args) > 4 && strings.Contains(os.Args[4], "d")
	nils := len(os.Args) > 4 && strings.Contains(os.Args[4], "n")
	allExp := len(os.Args) > 4 && strings.Contains(os.Args[4], "x") // 0: value and pointer embeds; 1: + fields, interfaces; 2: + generics, aliases, defined types
	r := rand.New(rand.NewSource(int64(seed)))
	mod := fmt.Sprintf("fz%d", seed)
	src := make([]strings.Builder, 3)
	var all []typ
	counts := []int{7, 9, 11}
	letters := []string{"A", "B", "C"}
	for p := 0; p < 3; p++ {
		b := &src[p]
		fmt.Fprintf(b, "package %s\n\n", pkgNames[p])
		if p == 1 {
			fmt.Fprintf(b, "import \"%s/lib2\"\n\nvar _ lib2.Decoder\n\n", mod)
		}
		if p == 0 {
			b.WriteString("type Decoder interface{ Decode() string }\n\ntype Impl struct{}\n\nfunc (Impl) Decode() string { return \"iface\" }\n\n")
		}
		if p < 2 {
			b.WriteString("var Last *string\n\n")
		}
		if sealed && p < 2 {
			fmt.Fprintf(b, "type Sealed interface {\n\tDecode() string\n\tseal() string\n}\n\nfunc Seal(s Sealed) string { return %q + s.seal() + \"+\" + s.Decode() }\n\n", pkgNames[p]+":")
			b.WriteString("func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }\n\nfunc CaseSealed(v any) string {\n\tswitch s := v.(type) {\n\tcase Sealed:\n\t\treturn s.seal()\n\t}\n\treturn \"-\"\n}\n\n")
		}
		for i := 0; i < counts[p]; i++ {
			exp := p == 2 || r.Intn(3) != 0 || allExp
			name := letters[p] + strconv.Itoa(i)
			if !exp {
				name = strings.ToLower(letters[p]) + strconv.Itoa(i)
			}
			t := typ{pkg: p, name: name, exported: exp}
			ctor := "New" + letters[p] + strconv.Itoa(i)
			leaf := i < 2 || r.Intn(5) == 0
			if p == 2 {
				leaf = i < 2 || r.Intn(9) == 0
			}
			var cand []typ
			for _, c := range all {
				if c.pkg == p || c.exported {
					cand = append(cand, c)
				}
			}
			ref := func(c typ, inst bool) string {
				s := c.name
				if c.pkg != p {
					s = pkgNames[c.pkg] + "." + s
				}
				if inst && c.generic {
					s += "[int]"
				}
				return s
			}
			newOf := func(c typ) string {
				s := "New" + strings.ToUpper(c.name[:1]) + c.name[1:]
				if c.pkg != p {
					s = pkgNames[c.pkg] + "." + s
				}
				if c.generic {
					s += "[int]"
				}
				return s + "()"
			}
			if leaf {
				fmt.Fprintf(b, "type %s struct {\n\tS string\n\tN int\n}\n\n", name)
				id := pkgNames[p] + "." + name
				switch r.Intn(5) {
				case 0, 1:
					fmt.Fprintf(b, "func (%s) Decode() string { return %q }\n\n", name, id)
				case 2:
					fmt.Fprintf(b, "func (x %s) Decode() string { return %q + x.S }\n\n", name, id)
				case 3:
					fmt.Fprintf(b, "func (x *%s) Decode() string { x.N++; return %q + x.S }\n\n", name, id+"*")
				case 4:
					last := "Last"
					if p == 2 {
						last = "last"
					}
					fmt.Fprintf(b, "func (x *%s) Decode() string { %s = &x.S; return %q + *%s }\n\n", name, last, id+"&", last)
				}
				if sealed && (i+seed)%3 != 0 {
					rc := "(x " + name + ")"
					if (i+seed)%2 == 0 {
						rc = "(x *" + name + ")"
					}
					fmt.Fprintf(b, "func %s seal() string { return %q + x.S }\n\n", rc, "seal:"+id)
				}
				if nils {
					if (i+seed)%2 == 0 {
						fmt.Fprintf(b, "func (x *%s) Who() string {\n\tif x == nil {\n\t\treturn %q\n\t}\n\treturn %q + x.S\n}\n\n", name, "nil "+id, id)
					} else {
						fmt.Fprintf(b, "func (x %s) Who() string { return %q + x.S }\n\n", name, id)
					}
				}
				fmt.Fprintf(b, "func %s() %s { return %s{S: %q, N: %d} }\n\n", ctor, name, name, "/"+name, i+1)
				all = append(all, t)
				continue
			}
			if level >= 2 && r.Intn(7) == 0 {
				c := cand[len(cand)-1-r.Intn(min(len(cand), 14))]
				if !c.generic && !strings.HasPrefix(c.ctor, "alias") {
					if r.Intn(2) == 0 {
						fmt.Fprintf(b, "type %s %s\n\nfunc %s() %s { return %s(%s) }\n\n", name, ref(c, true), ctor, name, name, newOf(c))
						all = append(all, t)
						continue
					}
					fmt.Fprintf(b, "type %s = %s\n\nfunc %s() %s { return %s }\n\n", name, ref(c, true), ctor, name, newOf(c))
					t.ctor = "alias"
					all = append(all, t)
					continue
				}
			}
			t.generic = level >= 2 && r.Intn(6) == 0
			if manyGen {
				t.generic = r.Intn(2) == 0
			}
			decl, inits := "", ""
			n := 1 + r.Intn(3)
			seen := map[string]bool{}
			for k := 0; k < n; k++ {
				var c typ
				if r.Intn(3) == 0 {
					c = cand[r.Intn(len(cand))]
				} else {
					c = cand[len(cand)-1-r.Intn(min(len(cand), 12))]
				}
				if seen[c.name] || c.ctor == "alias" && r.Intn(2) == 0 {
					continue
				}
				seen[c.name] = true
				if r.Intn(4) == 0 {
					decl += "\t*" + ref(c, true) + "\n"
					inits += fmt.Sprintf("\t{ e := %s; x.%s = &e }\n", newOf(c), c.name)
				} else {
					decl += "\t" + ref(c, true) + "\n"
					inits += fmt.Sprintf("\tx.%s = %s\n", c.name, newOf(c))
				}
			}
			if level >= 1 && r.Intn(9) == 0 {
				d := "Decoder"
				im := "Impl{}"
				if p != 0 {
					d, im = "lib2.Decoder", "lib2.Impl{}"
				}
				decl += "\t" + d + "\n"
				inits += "\tx.Decoder = " + im + "\n"
			}
			if level >= 1 && r.Intn(12) == 0 {
				decl += "\tDecode int\n"
			} else if level >= 1 && r.Intn(12) == 0 {
				decl += "\tN int\n"
			}
			tp, targ := "", ""
			if t.generic {
				tp, targ = "[T any]", "[T]"
				decl += "\tv T\n"
			}
			fmt.Fprintf(b, "type %s%s struct {\n%s}\n\nfunc %s%s() (x %s%s) {\n%s\treturn\n}\n\n", name, tp, decl, ctor, tp, name, targ, inits)
			all = append(all, t)
		}
	}
	// type-check
	fset := token.NewFileSet()
	pk := map[string]*types.Package{}
	std := importer.ForCompiler(fset, "source", nil)
	imp := impFunc(func(path string) (*types.Package, error) {
		if q, ok := pk[path]; ok {
			return q, nil
		}
		return std.Import(path)
	})
	check := func(path, text string) *types.Package {
		f, err := parser.ParseFile(fset, path+".go", text, 0)
		if err != nil {
			panic(err)
		}
		q, err := (&types.Config{Importer: imp}).Check(path, fset, []*ast.File{f}, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "CHECK", err)
			os.Exit(3)
		}
		pk[path] = q
		return q
	}
	check(mod+"/lib2", src[0].String())
	check(mod+"/lib", src[1].String())
	head := strings.Replace(src[2].String(), "package main\n\n", fmt.Sprintf("package main\n\nimport (\n\t\"fmt\"\n\t\"reflect\"\n\n\t\"%s/lib\"\n\t\"%s/lib2\"\n)\n\nvar last *string\nvar _ lib.B0x\nvar _ lib2.Decoder\nvar _ = reflect.TypeOf\nvar _ = last\nvar _ = fmt.Sprint\n\n", mod, mod), 1)
	head = strings.Replace(head, "var _ lib.B0x\n", "var _ = lib.Last\n", 1)
	mainPkg := check(mod, head)
	var body strings.Builder
	calls := 0
	dec := pk[mod+"/lib2"].Scope().Lookup("Decoder").Type().Underlying().(*types.Interface)
	_ = dec
	for _, t := range all {
		if !t.exported || t.pkg == 0 {
			continue
		}
		var scope *types.Scope
		q := ""
		if t.pkg == 2 {
			scope = mainPkg.Scope()
		} else {
			scope = pk[mod+"/"+pkgNames[t.pkg]].Scope()
			q = pkgNames[t.pkg] + "."
		}
		T := scope.Lookup(t.name).Type()
		name, ctor := q+t.name, q+"New"+t.name
		if t.generic {
			T, _ = types.Instantiate(nil, T, []types.Type{types.Typ[types.Int]}, false)
			name += "[int]"
			ctor += "[int]"
		}
		fn := "t" + t.name
		fmt.Fprintf(&body, "func %s() {\n\tv := %s()\n", fn, ctor)
		obj, _, _ := types.LookupFieldOrMethod(T, true, mainPkg, "Decode")
		m, isM := obj.(*types.Func)
		vset := types.NewMethodSet(T).Lookup(mainPkg, "Decode") != nil && isM
		pset := types.NewMethodSet(types.NewPointer(T)).Lookup(mainPkg, "Decode") != nil && isM
		_ = m
		fmt.Fprintf(&body, "\t_, ok1 := any(v).(lib2.Decoder)\n\t_, ok2 := any(&v).(lib2.Decoder)\n\tfmt.Println(%q, ok1, ok2, reflect.TypeOf(v).NumMethod(), reflect.TypeOf(&v).NumMethod())\n", name)
		if isM {
			calls++
			body.WriteString("\tfmt.Println(\"  direct\", v.Decode(), (&v).Decode())\n")
			if vset || mval {
				body.WriteString("\tf := v.Decode\n\tfmt.Println(\"  method value\", f())\n")
			}
		}
		if vset && dyn {
			fmt.Fprintf(&body, "\tif d, ok := any(v).(lib2.Decoder); ok {\n\t\tfmt.Println(\"  value\", d.Decode(), %s.Decode(v), reflect.ValueOf(v).MethodByName(\"Decode\").Call(nil)[0])\n\t}\n", name)
		} else if vset {
			fmt.Fprintf(&body, "\tfmt.Println(\"  value\", lib2.Decoder(v).Decode(), any(v).(lib2.Decoder).Decode(), %s.Decode(v), reflect.ValueOf(v).MethodByName(\"Decode\").Call(nil)[0], reflect.ValueOf(v).Method(0).Call(nil)[0])\n", name)
		}
		if pset && dyn {
			fmt.Fprintf(&body, "\tif d, ok := any(&v).(lib2.Decoder); ok {\n\t\tfmt.Println(\"  pointer\", d.Decode(), (*%s).Decode(&v), reflect.ValueOf(&v).MethodByName(\"Decode\").Call(nil)[0])\n\t}\n", name)
		} else if pset {
			fmt.Fprintf(&body, "\tfmt.Println(\"  pointer\", lib2.Decoder(&v).Decode(), any(&v).(lib2.Decoder).Decode(), (*%s).Decode(&v), reflect.ValueOf(&v).MethodByName(\"Decode\").Call(nil)[0])\n", name)
		}
		for _, f := range []string{"S", "N"} {
			if !fields {
				break
			}
			fo, _, _ := types.LookupFieldOrMethod(T, true, mainPkg, f)
			if fv, ok := fo.(*types.Var); ok && fv.IsField() {
				set := "\"set\""
				if f == "N" {
					set = "77"
				}
				fmt.Fprintf(&body, "\t{\n\t\tp := &v.%s\n\t\told := *p\n\t\t*p = %s\n\t\tfmt.Println(\"  field %s\", old, v.%s, p == &v.%s)\n\t}\n", f, set, f, f, f)
			}
		}
		if sealed {
			for _, l := range []string{"lib2", "lib"} {
				si := pk[mod+"/"+l].Scope().Lookup("Sealed").Type().Underlying().(*types.Interface)
				fmt.Fprintf(&body, "\tfmt.Println(\"  sealed %s\", %s.IsSealed(v), %s.IsSealed(&v), %s.CaseSealed(v), %s.CaseSealed(&v))\n", l, l, l, l, l)
				if types.Implements(T, si) {
					fmt.Fprintf(&body, "\tfmt.Println(\"  seal value\", %s.Seal(v))\n", l)
				}
				if types.Implements(types.NewPointer(T), si) {
					fmt.Fprintf(&body, "\tfmt.Println(\"  seal pointer\", %s.Seal(&v))\n", l)
				}
			}
		}
		if nils {
			wo, _, _ := types.LookupFieldOrMethod(T, true, mainPkg, "Who")
			if _, ok := wo.(*types.Func); ok {
				fmt.Fprintf(&body, "\ttry(\"  who\", func() string { return v.Who() })\n\ttry(\"  who zero\", func() string { var z %s; return z.Who() })\n\ttry(\"  who zero pointer\", func() string { z := new(%s); return z.Who() })\n", name, name)
				if types.NewMethodSet(T).Lookup(mainPkg, "Who") != nil {
					fmt.Fprintf(&body, "\ttry(\"  who zero interface\", func() string { var z %s; return interface{ Who() string }(z).Who() })\n", name)
				}
				fmt.Fprintf(&body, "\ttry(\"  who zero pointer interface\", func() string { z := new(%s); return interface{ Who() string }(z).Who() })\n", name)
			}
		}
		body.WriteString("}\n\n")
	}
	if nils {
		body.WriteString("func try(name string, f func() string) {\n\tdefer func() {\n\t\tif e := recover(); e != nil {\n\t\t\tfmt.Println(name, \"panics\", e)\n\t\t}\n\t}()\n\tfmt.Println(name, f())\n}\n\n")
	}
	body.WriteString("func main() {\n")
	for _, t := range all {
		if t.exported && t.pkg != 0 {
			fmt.Fprintf(&body, "\tt%s()\n", t.name)
		}
	}
	body.WriteString("}\n")
	os.MkdirAll(filepath.Join(out, "lib"), 0o755)
	os.MkdirAll(filepath.Join(out, "lib2"), 0o755)
	w := func(n, s string) {
		if err := os.WriteFile(filepath.Join(out, n), []byte(s), 0o644); err != nil {
			panic(err)
		}
	}
	w("go.mod", "module "+mod+"\n\ngo 1.26\n")
	w("lib/lib.go", src[1].String())
	w("lib2/lib2.go", src[0].String())
	w("main.go", head+body.String())
	fmt.Println(mod, "types with Decode:", calls)
}

type impFunc func(string) (*types.Package, error)

func (f impFunc) Import(p string) (*types.Package, error) { return f(p) }

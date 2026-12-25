// nfscan: reads lines "importpath<TAB>dir<TAB>files" and lists the structs that embed something and have an ordinary field named as its type.
package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func base(e ast.Expr) (string, string) {
	switch t := e.(type) {
	case *ast.Ident:
		return "", t.Name
	case *ast.SelectorExpr:
		if x, ok := t.X.(*ast.Ident); ok {
			return x.Name, t.Sel.Name
		}
	case *ast.StarExpr:
		p, n := base(t.X)
		return "*" + p, n
	case *ast.IndexExpr:
		return base(t.X)
	case *ast.IndexListExpr:
		return base(t.X)
	}
	return "", ""
}

func main() {
	type cand struct {
		pkg, file, strct, field, typ, embeds string
		em                                   []string
	}
	methods := map[string]map[string]bool{}
	embs := map[string][]string{}
	add := func(t, m string) {
		if methods[t] == nil {
			methods[t] = map[string]bool{}
		}
		methods[t][m] = true
	}
	var cands []cand
	ifaces := map[string]bool{} // importpath.Name
	kinds := map[string]string{}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 1<<22)
	pk, structs, embedders := 0, 0, 0
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		pk++
		for _, f := range strings.Fields(p[2]) {
			fs := token.NewFileSet()
			af, err := parser.ParseFile(fs, filepath.Join(p[1], f), nil, parser.SkipObjectResolution)
			if af == nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			imp := map[string]string{}
			for _, i := range af.Imports {
				ip := strings.Trim(i.Path.Value, `"`)
				n := ip[strings.LastIndex(ip, "/")+1:]
				if i.Name != nil {
					n = i.Name.Name
				}
				imp[n] = ip
			}
			full := func(e ast.Expr) string {
				q, nn := base(e)
				q = strings.TrimPrefix(q, "*")
				if q == "" {
					return p[0] + "." + nn
				}
				return imp[q] + "." + nn
			}
			for _, d := range af.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv != nil && len(fd.Recv.List) == 1 {
					add(full(fd.Recv.List[0].Type), fd.Name.Name)
				}
			}
			names := map[ast.Expr]string{}
			ast.Inspect(af, func(n ast.Node) bool {
				if ts, ok := n.(*ast.TypeSpec); ok {
					names[ts.Type] = ts.Name.Name
					k := fmt.Sprintf("%T", ts.Type)
					if fl := map[bool]*ast.FieldList{}; true {
						if x, ok := ts.Type.(*ast.InterfaceType); ok {
							fl[true] = x.Methods
						} else if x, ok := ts.Type.(*ast.StructType); ok {
							fl[true] = x.Fields
						}
						if fl[true] != nil {
							for _, f := range fl[true].List {
								if len(f.Names) == 0 {
									embs[p[0]+"."+ts.Name.Name] = append(embs[p[0]+"."+ts.Name.Name], full(f.Type))
								}
							}
						}
					}
					if q, nn := base(ts.Type); nn != "" {
						k = "= " + q + "." + nn
					}
					kinds[p[0]+"."+ts.Name.Name] = k
					if _, ok := ts.Type.(*ast.InterfaceType); ok {
						ifaces[p[0]+"."+ts.Name.Name] = true
						for _, m := range ts.Type.(*ast.InterfaceType).Methods.List {
							for _, id := range m.Names {
								add(p[0]+"."+ts.Name.Name, id.Name)
							}
						}
					}
				}
				st, ok := n.(*ast.StructType)
				if !ok {
					return true
				}
				structs++
				var em, emf []string
				for _, f := range st.Fields.List {
					if len(f.Names) == 0 {
						q, nn := base(f.Type)
						emf = append(emf, full(f.Type))
						em = append(em, strings.TrimPrefix(q+"."+nn, "."))
					}
				}
				if len(em) == 0 {
					return true
				}
				embedders++
				for _, f := range st.Fields.List {
					for _, id := range f.Names {
						q, nn := base(f.Type)
						if nn != id.Name || strings.HasPrefix(q, "*") {
							continue
						}
						ft := p[0] + "." + nn
						if q != "" {
							ft = imp[q] + "." + nn
							if imp[q] == "" {
								ft = "?" + q + "." + nn
							}
						}
						cands = append(cands, cand{p[0], f0(fs, id), names[st], id.Name, ft, strings.Join(em, ","), emf})
					}
				}
				return true
			})
		}
	}
	var all func(t string, d int, into map[string]bool)
	all = func(t string, d int, into map[string]bool) {
		if t == "error" || strings.HasSuffix(t, ".error") {
			into["Error"] = true
		}
		for m := range methods[t] {
			into[m] = true
		}
		if d < 6 {
			for _, e := range embs[t] {
				all(e, d+1, into)
			}
		}
	}
	n, no := 0, 0
	for _, c := range cands {
		k := kinds[c.typ]
		if ifaces[c.typ] {
			k = "INTERFACE"
			n++
		} else if k == "" {
			k = "unknown"
		}
		if os.Getenv("ALL") == "" && k != "INTERFACE" && k != "unknown" && !strings.HasPrefix(k, "= ") {
			continue
		}
		im, em := map[string]bool{}, map[string]bool{}
		all(c.typ, 0, im)
		for _, e := range c.em {
			all(e, 0, em)
		}
		var both []string
		for m := range im {
			if em[m] {
				both = append(both, m)
			}
		}
		if os.Getenv("OVER") != "" && len(both) == 0 {
			continue
		}
		no++
		sort.Strings(both)
		k += fmt.Sprint(both)
		fmt.Printf("%s\t%s.%s\tfield %s %s\tembeds %s\t%s\n", k, c.pkg, c.strct, c.field, c.typ, c.embeds, c.file)
	}
	fmt.Fprintln(os.Stderr, pk, "packages", structs, "structs", embedders, "embedding", len(cands), "fields named as their type", n, "interfaces", no, "listed")
}

func f0(fs *token.FileSet, id *ast.Ident) string {
	p := fs.Position(id.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
}

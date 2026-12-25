// shapecount DIR...   generic structs whose type parameter is constrained by another package's interface with a method that has a func or map type naming a type of a one-word package
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var ver = regexp.MustCompile(`@[^/]+`)
var decl = regexp.MustCompile(`(?m)^\s*(type\s+)?[A-Za-z_]\w*\[[^\n]*\] struct`)

type hit struct{ file, name, path, sel string }

func imports(f *ast.File) map[string]string {
	m := map[string]string{}
	for _, i := range f.Imports {
		p := strings.Trim(i.Path.Value, `"`)
		n := p[strings.LastIndex(p, "/")+1:]
		if regexp.MustCompile(`^v\d+$`).MatchString(n) {
			q := strings.TrimSuffix(p, "/"+n)
			n = q[strings.LastIndex(q, "/")+1:]
		}
		if i.Name != nil {
			n = i.Name.Name
		}
		m[n] = p
	}
	return m
}

func main() {
	fset := token.NewFileSet()
	byPath := map[string][]string{}
	var files []string
	for _, root := range os.Args[1:] {
		root = filepath.ToSlash(root)
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			p = filepath.ToSlash(p)
			if d.IsDir() {
				if d.Name() == "testdata" || d.Name() == "cache" {
					return filepath.SkipDir
				}
				rel := strings.TrimPrefix(p, root+"/")
				byPath[ver.ReplaceAllString(rel, "")] = append(byPath[ver.ReplaceAllString(rel, "")], p)
				return nil
			}
			if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
				files = append(files, p)
			}
			return nil
		})
	}
	fmt.Println(len(files), "files")
	var mu sync.Mutex
	var hits []hit
	generic := 0
	ch := make(chan string)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range ch {
				b, err := os.ReadFile(p)
				if err != nil || !bytes.Contains(b, []byte("] struct")) || !decl.Match(b) {
					continue
				}
				f, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution)
				if err != nil {
					continue
				}
				imp := imports(f)
				ast.Inspect(f, func(x ast.Node) bool {
					ts, ok := x.(*ast.TypeSpec)
					if !ok || ts.TypeParams == nil {
						return true
					}
					if _, ok := ts.Type.(*ast.StructType); !ok {
						return true
					}
					mu.Lock()
					generic++
					mu.Unlock()
					for _, fl := range ts.TypeParams.List {
						t := fl.Type
						if ix, ok := t.(*ast.IndexExpr); ok {
							t = ix.X
						}
						if ix, ok := t.(*ast.IndexListExpr); ok {
							t = ix.X
						}
						if id, ok := t.(*ast.Ident); ok && id.Name != "any" && id.Name != "comparable" {
							dir := p[:strings.LastIndex(p, "/")]
							mu.Lock()
							hits = append(hits, hit{p, ts.Name.Name, "OWN " + dir, id.Name})
							mu.Unlock()
						}
						if s, ok := t.(*ast.SelectorExpr); ok {
							if id, ok := s.X.(*ast.Ident); ok && imp[id.Name] != "" {
								mu.Lock()
								hits = append(hits, hit{p, ts.Name.Name, imp[id.Name], s.Sel.Name})
								mu.Unlock()
							}
						}
					}
					return true
				})
			}
		}()
	}
	for _, p := range files {
		ch <- p
	}
	close(ch)
	wg.Wait()
	fmt.Println(generic, "generic structs,", len(hits), "type parameters constrained by a name")
	cache := map[string]string{}
	var check func(path, name string, depth int) string
	check = func(path, name string, depth int) string {
		key := path + "." + name
		if r, ok := cache[key]; ok {
			return r
		}
		cache[key] = ""
		dirs := byPath[path]
		if d, own := strings.CutPrefix(path, "OWN "); own {
			dirs = []string{d}
		}
		if len(dirs) == 0 {
			cache[key] = "?"
			return "?"
		}
		for _, d := range dirs {
			ents, _ := os.ReadDir(d)
			for _, e := range ents {
				if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
					continue
				}
				f, err := parser.ParseFile(fset, d+"/"+e.Name(), nil, parser.SkipObjectResolution)
				if err != nil {
					continue
				}
				imp := imports(f)
				found := ""
				ast.Inspect(f, func(x ast.Node) bool {
					ts, ok := x.(*ast.TypeSpec)
					if !ok || ts.Name.Name != name {
						return true
					}
					it, ok := ts.Type.(*ast.InterfaceType)
					if !ok {
						return true
					}
					for _, m := range it.Methods.List {
						switch mt := m.Type.(type) {
						case *ast.FuncType:
							var in func(n ast.Node)
							in = func(n ast.Node) {
								ast.Inspect(n, func(y ast.Node) bool {
									switch y.(type) {
									case *ast.FuncType, *ast.MapType:
										if y != ast.Node(mt) {
											ast.Inspect(y, func(z ast.Node) bool {
												if s, ok := z.(*ast.SelectorExpr); ok {
													if id, ok := s.X.(*ast.Ident); ok && imp[id.Name] != "" && !strings.Contains(imp[id.Name], "/") {
														found += fmt.Sprint(m.Names, " ", id.Name, ".", s.Sel.Name, "; ")
													}
												}
												return true
											})
											return false
										}
									}
									return true
								})
							}
							in(mt)
						case *ast.Ident:
							if depth < 4 {
								if r := check(path, mt.Name, depth+1); r != "" && r != "?" {
									found += "embedded " + mt.Name + ": " + r
								}
							}
						case *ast.SelectorExpr:
							if id, ok := mt.X.(*ast.Ident); ok && depth < 4 {
								if r := check(imp[id.Name], mt.Sel.Name, depth+1); r != "" && r != "?" {
									found += "embedded " + id.Name + "." + mt.Sel.Name + ": " + r
								}
							}
						}
					}
					return true
				})
				if found != "" {
					cache[key] = found
					return found
				}
			}
		}
		return ""
	}
	n, unknown := 0, 0
	for _, h := range hits {
		if strings.Count(h.path, "/") == 0 || strings.HasPrefix(h.path, "golang.org/x/exp/constraints") {
			continue
		}
		switch r := check(h.path, h.sel, 0); r {
		case "":
		case "?":
			unknown++
		default:
			n++
			if len(r) > 160 {
				r = r[:160]
			}
			fmt.Println("HIT", h.file, h.name, h.path+"."+h.sel, r)
		}
	}
	fmt.Println(n, "hits,", unknown, "constraints of packages not in the cache")
}

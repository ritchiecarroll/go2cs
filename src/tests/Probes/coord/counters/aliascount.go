// aliascount DIR...   array aliases (type A = [N]T) in Go sources, and the locals and named results of such a type that are addressed or used in a func literal
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type pkg struct {
	dir   string
	files []*ast.File
}

func main() {
	fset := token.NewFileSet()
	dirs := map[string][]string{}
	for _, root := range os.Args[1:] {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && (d.Name() == "testdata" || d.Name() == "cache") {
				return filepath.SkipDir
			}
			if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
				dirs[filepath.Dir(p)] = append(dirs[filepath.Dir(p)], p)
			}
			return nil
		})
	}
	var mu sync.Mutex
	var pkgs []pkg
	files := 0
	sem := make(chan bool, runtime.NumCPU())
	var wg sync.WaitGroup
	for dir, list := range dirs {
		wg.Add(1)
		sem <- true
		go func() {
			defer func() { <-sem; wg.Done() }()
			p := pkg{dir: dir}
			for _, f := range list {
				if af, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution); err == nil {
					p.files = append(p.files, af)
				}
			}
			mu.Lock()
			pkgs = append(pkgs, p)
			files += len(p.files)
			mu.Unlock()
		}()
	}
	wg.Wait()
	exported := map[string]string{} // pkgname.Alias
	local := map[string]map[string]bool{}
	n := 0
	for _, p := range pkgs {
		for _, f := range p.files {
			ast.Inspect(f, func(x ast.Node) bool {
				if ts, ok := x.(*ast.TypeSpec); ok && ts.Assign.IsValid() {
					if at, ok := ts.Type.(*ast.ArrayType); ok && at.Len != nil {
						n++
						if local[p.dir] == nil {
							local[p.dir] = map[string]bool{}
						}
						local[p.dir][ts.Name.Name] = true
						exported[f.Name.Name+"."+ts.Name.Name] = p.dir
						fmt.Println("ALIAS", fset.Position(ts.Pos()), ts.Name.Name)
					}
				}
				return true
			})
		}
	}
	fmt.Println(files, "files,", len(pkgs), "packages,", n, "array aliases")
	hits := 0
	for _, p := range pkgs {
		for _, f := range p.files {
			isAlias := func(t ast.Expr) bool {
				switch t := t.(type) {
				case *ast.Ident:
					return local[p.dir][t.Name]
				case *ast.SelectorExpr:
					if x, ok := t.X.(*ast.Ident); ok {
						return exported[x.Name+"."+t.Sel.Name] != ""
					}
				}
				return false
			}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				names := map[string]token.Pos{}
				ast.Inspect(fd, func(x ast.Node) bool {
					switch x := x.(type) {
					case *ast.ValueSpec:
						if x.Type != nil && isAlias(x.Type) && len(x.Values) == 0 {
							for _, id := range x.Names {
								names[id.Name] = id.Pos()
							}
						}
					case *ast.FuncType:
						if x.Results != nil {
							for _, r := range x.Results.List {
								if isAlias(r.Type) {
									for _, id := range r.Names {
										names[id.Name] = id.Pos()
									}
								}
							}
						}
					}
					return true
				})
				if len(names) == 0 {
					continue
				}
				why := map[string]string{}
				var root func(e ast.Expr) string
				root = func(e ast.Expr) string {
					switch e := e.(type) {
					case *ast.Ident:
						return e.Name
					case *ast.IndexExpr:
						return root(e.X)
					case *ast.ParenExpr:
						return root(e.X)
					case *ast.SelectorExpr:
						return root(e.X)
					}
					return ""
				}
				ast.Inspect(fd.Body, func(x ast.Node) bool {
					switch x := x.(type) {
					case *ast.UnaryExpr:
						if x.Op == token.AND {
							if r := root(x.X); names[r] != 0 {
								why[r] += "&"
							}
						}
					case *ast.SliceExpr:
						if r := root(x.X); names[r] != 0 {
							why[r] += "[:]"
						}
					case *ast.FuncLit:
						ast.Inspect(x.Body, func(y ast.Node) bool {
							if id, ok := y.(*ast.Ident); ok && names[id.Name] != 0 {
								why[id.Name] += "lit "
							}
							return true
						})
					}
					return true
				})
				for name, w := range why {
					hits++
					if len(w) > 24 {
						w = w[:24]
					}
					fmt.Println("LOCAL", fset.Position(names[name]), name, w)
				}
			}
		}
	}
	fmt.Println(hits, "locals or results of an array alias that are addressed, sliced or used in a func literal")
}

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func main() {
	var files []string
	for _, root := range os.Args[1:] {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
				files = append(files, p)
			}
			return nil
		})
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	ch := make(chan string)
	switches, mid, fell := 0, 0, 0
	for range 10 {
		wg.Go(func() {
			for p := range ch {
				fset := token.NewFileSet()
				f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
				if f == nil || err != nil {
					continue
				}
				ast.Inspect(f, func(n ast.Node) bool {
					s, ok := n.(*ast.SwitchStmt)
					if !ok {
						return true
					}
					mu.Lock()
					defer mu.Unlock()
					switches++
					cnt := len(s.Body.List)
					falls := func(i int) bool {
						body := s.Body.List[i].(*ast.CaseClause).Body
						if len(body) == 0 {
							return false
						}
						b, ok := body[len(body)-1].(*ast.BranchStmt)
						return ok && b.Tok == token.FALLTHROUGH
					}
					any, hit := false, false
					for i := range cnt {
						if falls(i) {
							any = true
						}
						// clause i is a target, two or more clauses stand before it, and a case that is no target itself follows
						if i >= 2 && falls(i-1) && i+1 < cnt && s.Body.List[i+1].(*ast.CaseClause).List != nil && !falls(i) {
							hit = true
						}
					}
					if any {
						fell++
						if s.Tag == nil {
							mid++
							if hit {
								fmt.Println("HIT", fset.Position(s.Pos()))
							}
						}
					}
					return true
				})
			}
		})
	}
	for _, p := range files {
		ch <- p
	}
	close(ch)
	wg.Wait()
	fmt.Println(len(files), "files,", switches, "switches,", mid, "without a tag with a fallthrough,", fell, "switches with a fallthrough")
}

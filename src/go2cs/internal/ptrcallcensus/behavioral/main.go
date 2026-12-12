// A MEASUREMENT TOOL ONLY (never lands): names the behavioral programs that hold a true call whose result type is
// unsafe.Pointer and whose result is used, which is where the converter's (uintptr) prefix sits and where a golden
// moves when the prefix goes.
package main

import (
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/tools/go/packages"
)

func main() {
	root := os.Args[1]
	entries, err := os.ReadDir(root)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	total, loaded, failed := 0, 0, 0
	var named []string

	for _, entry := range entries {
		dir := filepath.Join(root, entry.Name())

		if _, err := os.Stat(filepath.Join(dir, "go.mod")); !entry.IsDir() || err != nil {
			continue
		}

		config := &packages.Config{Dir: dir, Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo}
		pkgs, err := packages.Load(config, "./...")

		if err != nil {
			failed++
			continue
		}

		loaded++
		count := 0

		for _, pkg := range pkgs {
			for _, file := range pkg.Syntax {
				var stack []ast.Node

				ast.Inspect(file, func(n ast.Node) bool {
					if n == nil {
						stack = stack[:len(stack)-1]
						return true
					}

					stack = append(stack, n)
					call, ok := n.(*ast.CallExpr)

					if !ok {
						return true
					}

					if tv, ok := pkg.TypesInfo.Types[call.Fun]; ok && tv.IsType() {
						return true
					}

					if result := pkg.TypesInfo.TypeOf(call); result == nil || result.String() != "unsafe.Pointer" {
						return true
					}

					if _, discarded := stack[len(stack)-2].(*ast.ExprStmt); discarded {
						return true
					}

					count++
					return true
				})
			}
		}

		if count > 0 {
			named = append(named, fmt.Sprintf("%s %d", entry.Name(), count))
			total += count
		}
	}

	sort.Strings(named)
	fmt.Printf("%d behavioral directories loaded, %d failed to load, %d hold such a call, %d calls\n", loaded, failed, len(named), total)

	for _, name := range named {
		fmt.Println(name)
	}
}

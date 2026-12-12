// A MEASUREMENT TOOL ONLY (never lands): the census of calls whose result type is unsafe.Pointer, by how the result is
// consumed. convCallExpr prefixes each such call with (uintptr) unless something else is constructing from it; this
// reads the same Go source the converter does and counts where that prefix turns a carried pointer into a number.
package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	core := os.Args[1]
	config := &packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo}
	loaded, err := packages.Load(config, "std")

	if err != nil {
		fmt.Println("load:", err)
		os.Exit(1)
	}

	classes := map[string]int{}
	asPointer := map[string]int{}
	callees := map[string]int{}
	byPackage := map[string]int{}
	converted, calls := 0, 0

	for _, pkg := range loaded {
		if _, err := os.Stat(core + "/" + pkg.PkgPath); err != nil {
			continue
		}

		converted++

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

				// A conversion is not a call: unsafe.Pointer(p) has its own emission.
				if tv, ok := pkg.TypesInfo.Types[call.Fun]; ok && tv.IsType() {
					return true
				}

				result := pkg.TypesInfo.TypeOf(call)

				if result == nil || result.String() != "unsafe.Pointer" {
					return true
				}

				calls++
				parent := len(stack) - 2

				for parent >= 0 {
					if _, isParen := stack[parent].(*ast.ParenExpr); !isParen {
						break
					}

					parent--
				}

				class := "as unsafe.Pointer"
				how := "other"

				switch p := stack[parent].(type) {
				case *ast.ExprStmt:
					class = "discarded statement"
				case *ast.CallExpr:
					if tv, ok := pkg.TypesInfo.Types[p.Fun]; ok && tv.IsType() {
						switch target := tv.Type.Underlying().(type) {
						case *types.Basic:
							if target.Kind() == types.Uintptr {
								class = "operand of uintptr(...)"
							} else if target.Kind() == types.UnsafePointer {
								how = "a conversion to a named unsafe.Pointer"
							}
						case *types.Pointer:
							class = "operand of a pointer cast"
						}
					} else {
						how = "an argument"
					}
				case *ast.AssignStmt, *ast.ValueSpec:
					how = "a variable"
				case *ast.ReturnStmt:
					how = "a return"
				case *ast.BinaryExpr:
					how = "a comparison"
				case *ast.CompositeLit, *ast.KeyValueExpr:
					how = "a composite literal"
				}

				classes[class]++

				if class == "as unsafe.Pointer" {
					asPointer[how]++
					byPackage[pkg.PkgPath]++
					callee := "a function or method"

					if ident, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && ident.Sel.Name == "Add" {
						if x, ok := ident.X.(*ast.Ident); ok && x.Name == "unsafe" {
							callee = "unsafe.Add"
						}
					}

					callees[callee]++
				}

				return true
			})
		}
	}

	target := os.Getenv("GOOS") + "/" + os.Getenv("GOARCH")
	fmt.Printf("%s: %d std packages loaded, %d with a directory in the corpus, %d calls returning unsafe.Pointer\n", target, len(loaded), converted, calls)
	print := func(title string, counts map[string]int, top int) {
		keys := make([]string, 0, len(counts))

		for key := range counts {
			keys = append(keys, key)
		}

		sort.Slice(keys, func(i, j int) bool {
			if counts[keys[i]] != counts[keys[j]] {
				return counts[keys[i]] > counts[keys[j]]
			}

			return keys[i] < keys[j]
		})

		var parts []string

		for i, key := range keys {
			if top > 0 && i >= top {
				parts = append(parts, fmt.Sprintf("(%d more)", len(keys)-top))
				break
			}

			parts = append(parts, fmt.Sprintf("%s %d", key, counts[key]))
		}

		fmt.Printf("  %s: %s\n", title, strings.Join(parts, "; "))
	}

	print("by consumer", classes, 0)
	print("as unsafe.Pointer, by position", asPointer, 0)
	print("as unsafe.Pointer, by callee", callees, 0)
	print("as unsafe.Pointer, by package", byPackage, 14)
	fmt.Printf("  packages with at least one: %d\n", len(byPackage))
}

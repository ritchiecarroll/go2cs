// arraycensus: every Go array type in the standard library, as go/types sees it, by package. Prints the distinct
// lengths, the distinct (element, length) pairs, how many sites each length appears at, and where arrays appear
// (named types, struct fields, parameters/results, locals, composite literals).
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
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedFiles, Tests: os.Getenv("CENSUS_TESTS") == "1"}
	pkgs, err := packages.Load(cfg, "std")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lengths := map[int64]int{}         // length -> occurrences (each type expression or inferred type at a site)
	pairs := map[string]int{}          // element type string + length
	roles := map[string]int{}          // where
	perPkg := map[string]int{}         // package -> sites
	nested := 0
	zero := 0
	sites := 0
	exported := 0

	record := func(pkg string, a *types.Array, role string) {
		sites++
		lengths[a.Len()]++
		pairs[fmt.Sprintf("%s|%d", types.TypeString(a.Elem(), func(p *types.Package) string { return p.Path() }), a.Len())]++
		roles[role]++
		perPkg[pkg]++
		if _, ok := a.Elem().Underlying().(*types.Array); ok {
			nested++
		}
		if a.Len() == 0 {
			zero++
		}
	}

	seen := map[string]bool{}
	for _, p := range pkgs {
		if p.TypesInfo == nil {
			continue
		}
		for _, f := range p.Syntax {
			name := p.Fset.File(f.Pos()).Name()
			if seen[name] {
				continue
			}
			seen[name] = true
			if strings.HasSuffix(name, "_test.go") && os.Getenv("CENSUS_TESTS") != "1" {
				continue
			}
			ast.Inspect(f, func(n ast.Node) bool {
				at, ok := n.(*ast.ArrayType)
				if !ok || at.Len == nil {
					return true
				}
				tv, ok := p.TypesInfo.Types[at]
				if !ok {
					return true
				}
				a, ok := tv.Type.(*types.Array)
				if !ok {
					return true
				}
				record(p.PkgPath, a, "type expression")
				return true
			})
		}
		// Exported API: package-level objects whose type mentions an array.
		scope := p.Types.Scope()
		for _, nm := range scope.Names() {
			obj := scope.Lookup(nm)
			if !obj.Exported() {
				continue
			}
			if strings.Contains(types.TypeString(obj.Type(), nil), "[") && mentionsArray(obj.Type(), 0) {
				exported++
			}
		}
	}

	ls := make([]int64, 0, len(lengths))
	for l := range lengths {
		ls = append(ls, l)
	}
	sort.Slice(ls, func(i, j int) bool { return lengths[ls[i]] > lengths[ls[j]] })

	fmt.Printf("array type expressions (non-test std files): %d\n", sites)
	fmt.Printf("distinct lengths: %d   distinct (element, length) pairs: %d\n", len(lengths), len(pairs))
	fmt.Printf("nested arrays: %d   [0]T: %d   exported package-level names whose type holds an array: %d\n", nested, zero, exported)
	fmt.Printf("packages with arrays: %d\n", len(perPkg))
	cum := 0
	for i, l := range ls {
		cum += lengths[l]
		if i < 40 || i == len(ls)-1 {
			fmt.Printf("  len %-8d sites %-5d cumulative %5.1f%%\n", l, lengths[l], 100*float64(cum)/float64(sites))
		}
	}
	for _, k := range []int{8, 16, 32, 64, 128, 256} {
		c := 0
		for i := 0; i < k && i < len(ls); i++ {
			c += lengths[ls[i]]
		}
		fmt.Printf("top %3d lengths cover %5.1f%% of sites\n", k, 100*float64(c)/float64(sites))
	}
	under := 0
	for l, c := range lengths {
		if l <= 256 {
			under += c
		}
	}
	fmt.Printf("sites with length <= 256: %5.1f%%; max length %d\n", 100*float64(under)/float64(sites), maxLen(lengths))
}

func maxLen(m map[int64]int) int64 {
	var x int64
	for l := range m {
		if l > x {
			x = l
		}
	}
	return x
}

func mentionsArray(t types.Type, depth int) bool {
	if depth > 6 {
		return false
	}
	switch u := t.(type) {
	case *types.Array:
		return true
	case *types.Named:
		if depth > 0 {
			return false
		}
		return mentionsArray(u.Underlying(), depth+1)
	case *types.Pointer:
		return mentionsArray(u.Elem(), depth+1)
	case *types.Slice:
		return mentionsArray(u.Elem(), depth+1)
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if u.Field(i).Exported() && mentionsArray(u.Field(i).Type(), depth+1) {
				return true
			}
		}
	case *types.Signature:
		for i := 0; i < u.Params().Len(); i++ {
			if mentionsArray(u.Params().At(i).Type(), depth+1) {
				return true
			}
		}
		for i := 0; i < u.Results().Len(); i++ {
			if mentionsArray(u.Results().At(i).Type(), depth+1) {
				return true
			}
		}
	}
	return false
}

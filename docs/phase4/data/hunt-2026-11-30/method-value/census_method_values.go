package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"sort"

	"golang.org/x/tools/go/packages"
)

func valueRecv(s *types.Selection) bool {
	sig, ok := s.Obj().Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return false
	}
	_, ptr := sig.Recv().Type().(*types.Pointer)
	return !ptr && !types.IsInterface(sig.Recv().Type())
}

func crossesPointer(s *types.Selection) bool {
	if len(s.Index()) < 2 {
		return false
	}
	if _, ok := s.Recv().Underlying().(*types.Pointer); ok {
		return true
	}
	owner := s.Recv()
	for _, idx := range s.Index()[:len(s.Index())-1] {
		t := owner
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return false
		}
		f := st.Field(idx)
		if _, ok := f.Type().Underlying().(*types.Pointer); ok {
			return true
		}
		owner = f.Type()
	}
	return false
}

func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			return x
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return nil
		}
	}
}

func main() {
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Tests: os.Getenv("TESTS") == "1"}
	pkgs, err := packages.Load(cfg, os.Args[1:]...)
	if err != nil {
		panic(err)
	}
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, p := range pkgs {
		info := p.TypesInfo
		for _, f := range p.Syntax {
			// mark selectors that are call callees, and assignment RHS method values
			callee := map[*ast.SelectorExpr]bool{}
			assignRHS := map[*ast.SelectorExpr]bool{}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
						callee[s] = true
					}
				case *ast.AssignStmt:
					for _, r := range x.Rhs {
						if s, ok := ast.Unparen(r).(*ast.SelectorExpr); ok {
							assignRHS[s] = true
						}
					}
				}
				return true
			})
			report := func(cls string, n ast.Node, txt string) {
				pos := p.Fset.Position(n.Pos())
				key := cls + pos.String()
				if seen[key] {
					return
				}
				seen[key] = true
				counts[cls]++
				fmt.Printf("%s\t%s\t%s\n", cls, pos, txt)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.GoStmt, *ast.DeferStmt:
					var call *ast.CallExpr
					kind := "go"
					if g, ok := x.(*ast.GoStmt); ok {
						call = g.Call
					} else {
						call = x.(*ast.DeferStmt).Call
						kind = "defer"
					}
					s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					if !ok {
						return true
					}
					sel := info.Selections[s]
					if sel == nil || sel.Kind() != types.MethodVal || !valueRecv(sel) {
						return true
					}
					if id, ok := ast.Unparen(s.X).(*ast.Ident); ok && !sel.Indirect() {
						if v, ok := info.ObjectOf(id).(*types.Var); ok {
							if v.Parent() == p.Types.Scope() {
								report("D-"+kind+"-pkgvar", s, types.ExprString(s))
							} else if _, b := v.Type().Underlying().(*types.Basic); b {
								report("D-"+kind+"-basiclocal", s, types.ExprString(s))
							}
						}
					}
					if crossesPointer(sel) {
						report("C-"+kind+"-promoted-ptr", s, types.ExprString(s))
					}
				case *ast.SelectorExpr:
					if callee[x] {
						return true
					}
					sel := info.Selections[x]
					if sel == nil || sel.Kind() != types.MethodVal || !valueRecv(sel) {
						return true
					}
					if crossesPointer(sel) {
						report("C-promoted-ptr", x, types.ExprString(x))
						return true
					}
					if len(sel.Index()) != 1 {
						return true
					}
					id, isIdent := ast.Unparen(x.X).(*ast.Ident)
					if assignRHS[x] {
						if isIdent {
							if v, ok := info.ObjectOf(id).(*types.Var); ok && v.Parent() != p.Types.Scope() {
								if _, b := v.Type().Underlying().(*types.Basic); b {
									report("B-assign-basiclocal", x, types.ExprString(x))
								}
							}
						}
						return true
					}
					if isIdent {
						return true
					}
					if _, ptr := info.TypeOf(x.X).Underlying().(*types.Pointer); ptr {
						return true // auto-deref arm already hoists
					}
					cls := "A-value-nonident"
					if r := rootIdent(x.X); r != nil {
						if v, ok := info.ObjectOf(r).(*types.Var); ok {
							if _, ptr := v.Type().Underlying().(*types.Pointer); ptr && (v.Parent() != p.Types.Scope()) {
								cls = "A-value-nonident-ptrroot"
							}
						}
					}
					report(cls, x, types.ExprString(x))
				}
				return true
			})
		}
	}
	keys := []string{}
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("COUNT %s %d\n", k, counts[k])
	}
}

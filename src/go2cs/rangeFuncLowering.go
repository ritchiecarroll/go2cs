// rangeFuncLowering.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// Range-over-func as a direct call: `for k, v := range seq { body }` becomes `seq(func(k, v) bool { body })`, the
// loop body running on the ranging goroutine as seq's yield. That is how Go's own compiler lowers the statement
// (cmd/compile/internal/rangefunc/rewrite.go, whose header comment is the specification followed here), and it is
// done at the same place: on the syntax tree, BEFORE every analysis runs. From then on the body is an ordinary
// *ast.FuncLit to the escape analysis, the ref lowering, the heap boxing and every other pass that keys on a
// function literal, so a loop body that uses a `ref` receiver or a `ref` local takes the capture forms a Go closure
// takes, with no range-specific arm in any of them. A hand-written Go program in the lowered shape converts to the
// emission this pass produces; that equivalence is what the pass relies on.
//
// The loop it replaced ran seq on a second goroutine (golib's YieldFunctionEnumerator over a Coro) and handed each
// element across with two semaphore switches. That form stays for every loop this pass does not lower, so a loop
// left alone is still correct:
//
//   - a `defer` in the body: Go registers it on the enclosing function's frame, which a lambda cannot capture;
//   - a body that can park (rangeFuncParks): under the async twins its yield would have to be async, and seq is a
//     func value whose twin is not known. Decided here, the same in every build, so one emission serves both;
//   - a `recover()` in the body, which answers for the function it is written in;
//   - a range expression that is itself a function literal, or whose type is a type parameter.
//
// What the pass writes, for a loop in `func f() (R, error)`:
//
//	// for k, v := range maps.All(m)    (a raw statement, below)
//	seqᴛ1 := maps.All(m)                // only when the range expression is not a name: Go evaluates it once
//	var rangeᴛ1 = new golib.RangeFuncState() // golib: Go's #state, one per loop (a raw statement)
//	var nextᴛ1 int                      // Go's #next, only when the body returns
//	var retᴛ1 R; var retᴛ2 error        // only when f's results are not all named
//	seqᴛ1(func(k K, v V) bool {
//	    rangeᴛ1.Enter()                 // Go's check at the top of the body
//	    ...                             // break    -> return rangeᴛ1.Break()
//	    ...                             // continue -> return rangeᴛ1.Continue()
//	    ...                             // return x, y -> retᴛ1, retᴛ2 = x, y; nextᴛ1 = -1; return rangeᴛ1.Break()
//	    return rangeᴛ1.Continue()
//	})
//	rangeᴛ1.Exit()                      // Go's checks after the call
//	if nextᴛ1 == -1 { return retᴛ1, retᴛ2 }
//
// A `goto`, or a `break` or `continue` with a label, that leaves the body is a jump a lambda cannot make. It is
// lowered as Go lowers it (lowerBranch): #next takes a code for the jump, the yield answers false, and the check
// after each call on the way out either completes the jump or answers false in turn. The codes are Go's: 2N to
// break out of the lowered loop at level N of the nest and 2N-1 to continue it, the outermost being level 1, and a
// negative code below -1 for a jump to any other label, which the function the label stands in makes itself.
//
//	F: for x := range f {               seqᴛ1(func(x X) bool {             // level 1; the label goes unless a goto names it
//	    for y := range g {                  seqᴛ2(func(y Y) bool {         // level 2
//	        continue F                          nextᴛ1 = 1; return rangeᴛ2.Break()
//	        break F                             nextᴛ1 = 2; return rangeᴛ2.Break()
//	        goto Done                           nextᴛ1 = -2; return rangeᴛ2.Break()
//	    }                                   })
//	}                                       rangeᴛ2.Exit()
//	                                        if nextᴛ1 < 0 { return rangeᴛ1.Break() }
//	                                        if nextᴛ1 == 1 { nextᴛ1 = 0; return rangeᴛ1.Continue() }
//	                                        if nextᴛ1 == 2 { nextᴛ1 = 0; return rangeᴛ1.Break() }
//	                                    })
//	                                    rangeᴛ1.Exit()
//	                                    if nextᴛ1 == -2 { nextᴛ1 = 0; goto Done }
//
// Go also writes `if #next > 2*N { panic }` after a nested call, which its own comment leaves unreasoned. It is not
// written here: in a program without a data race, a code above 2*N is cleared by the test of the loop it names, or
// the path ends in one of the four state checks, before control comes back to that point.
//
// Everything Go can spell is a typed go/ast node: the call, the literal, #next, the result temporaries, the
// dispatch. The RangeFuncState operations have no Go spelling, so they are carried as placeholder nodes the
// analyses read as inert (an empty statement, and the constants `true` and `false` in a return) and the visitor
// emits from the side tables below.
//
// One load can hold a file's syntax tree in more than one package: `p` and its test variant `p [p.test]` share the
// tree of each production file and type-check it into separate types.Info records. The tree is rewritten once. Every
// types.Info write the rewrite makes is therefore a rangeFuncRegistration, a function of the record it writes to that
// reads what it needs from that record, and it is replayed into each other package that holds the file.

// rangeFuncRawStmts maps a placeholder empty statement to the C# line the visitor writes for it.
// rangeFuncRawExprs maps a placeholder `true`/`false` identifier to the C# expression the visitor writes for it.
// rangeFuncLits maps every yield literal the pass synthesized to its ordinal among the range literals of its
// declaring function, which Go counts apart from the function's other literals.
// rangeFuncKept maps a range-over-func loop this pass left on the coroutine for one of the two standing reasons to
// that reason. A loop kept for any other reason is counted as rangeFuncKeptOther and is not in the map.
// rangeFuncDefs holds the defining identifier of every variable the pass made: names go2cs generated, which the
// refusal of a SOURCE name spelled like one must not read as the package's own.
// rangeFuncResultDecls maps the declaration of a result temporary to its defining identifier. A function whose defers
// run from a frame declares it ahead of the frame, where the frame's exits can read it.
//
// None is reset per package: a syntax tree outlives the package state (a test variant holds its production files),
// and a lowered tree without its table would emit a loop with no state checks.
var (
	rangeFuncRawStmts = map[*ast.EmptyStmt]string{}
	rangeFuncRawExprs = map[*ast.Ident]string{}
	rangeFuncLits     = map[*ast.FuncLit]bool{}
	rangeFuncKept     = map[*ast.RangeStmt]string{}
	rangeFuncDefs     = map[*ast.Ident]bool{}

	rangeFuncResultDecls = map[*ast.DeclStmt]*ast.Ident{}

	rangeFuncLock sync.RWMutex
)

const (
	rangeFuncKeptDefer = "defer in body"
	rangeFuncKeptPark  = "body can park"
	rangeFuncKeptOther = "other"
)

// isRangeFuncLit reports whether lit is the yield literal of a lowered range-over-func loop.
func isRangeFuncLit(lit *ast.FuncLit) bool {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return rangeFuncLits[lit]
}

// isRangeFuncDef reports whether ident defines a variable the lowering made.
func isRangeFuncDef(ident *ast.Ident) bool {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return rangeFuncDefs[ident]
}

// rangeFuncResultDecl answers the defining identifier of the result temporary stmt declares, nil when stmt is any
// other declaration.
func rangeFuncResultDecl(stmt *ast.DeclStmt) *ast.Ident {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return rangeFuncResultDecls[stmt]
}

// rangeFuncRawStmt answers the C# line a placeholder statement stands for.
func rangeFuncRawStmt(stmt *ast.EmptyStmt) (string, bool) {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	text, found := rangeFuncRawStmts[stmt]

	return text, found
}

// rangeFuncRawExpr answers the C# expression a placeholder identifier stands for.
func rangeFuncRawExpr(ident *ast.Ident) (string, bool) {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	text, found := rangeFuncRawExprs[ident]

	return text, found
}

// rangeFuncKeptReason answers why a range-over-func loop stays on the coroutine, "" when no standing reason holds.
func rangeFuncKeptReason(rangeStmt *ast.RangeStmt) string {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return rangeFuncKept[rangeStmt]
}

// rangeFuncTemplates are go/types' own TypeAndValue records for the shapes the pass synthesizes, taken from a
// type-checked snippet: TypeAndValue's mode is unexported, so a record of the right mode can only be copied.
var rangeFuncTemplates struct {
	once                                                 sync.Once
	variable, value, constant, typeExpr, void, untypedEq types.TypeAndValue
}

func mintRangeFuncTemplates() {
	const source = `package p

var x int

func g() {}

func f() int {
	type T int
	y := x
	g()
	if y == -1 {
		return y + 1
	}
	return int(T(0))
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		panic(fmt.Sprintf("rangeFuncLowering: template source does not parse: %v", err))
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}

	if _, err = (&types.Config{}).Check("p", fset, []*ast.File{file}, info); err != nil {
		panic(fmt.Sprintf("rangeFuncLowering: template source does not type-check: %v", err))
	}

	templates := &rangeFuncTemplates

	for expr, tv := range info.Types {
		switch node := expr.(type) {
		case *ast.BinaryExpr:
			if node.Op == token.EQL {
				templates.untypedEq = tv
			} else {
				templates.value = tv
			}
		case *ast.BasicLit:
			templates.constant = tv
		case *ast.CallExpr:
			if tv.IsVoid() {
				templates.void = tv
			}
		case *ast.Ident:
			if tv.IsType() {
				templates.typeExpr = tv
			} else if tv.Addressable() {
				templates.variable = tv
			}
		}
	}
}

func rangeFuncTV(template types.TypeAndValue, t types.Type, value constant.Value) types.TypeAndValue {
	template.Type = t
	template.Value = value
	return template
}

// rangeFuncRegistration writes the types.Info entries of one synthesized node into one package's record.
type rangeFuncRegistration func(info *types.Info, pkg *types.Package)

// rangeFuncFile is one rewritten syntax tree: what to replay into each further package that holds it.
type rangeFuncFile struct {
	registrations []rangeFuncRegistration
	applied       map[*types.Info]bool
}

// rangeFuncTypeOf answers a type from one package's record.
type rangeFuncTypeOf func(info *types.Info) types.Type

// rangeFuncEnclosing is the function a loop sits in: the declaration or literal a `return` in the body returns from.
type rangeFuncEnclosing struct {
	funcType     *ast.FuncType
	body         *ast.BlockStmt
	signature    func(info *types.Info) *types.Signature
	results      int
	namedResults []*ast.Ident    // the result names when EVERY result has a name other than `_`, else nil
	someNamed    bool            // a result has a name, whether or not every one does
	resultTemps  []*ast.Ident    // the temporaries a lowered `return` assigns when namedResults is nil, made on first use
	labels       map[string]int  // each label of the body to its place among them, from 1
	gotos        map[string]bool // the labels a `goto` of the body names
}

// rangeFuncLoop is one lowered loop while its body is rewritten.
type rangeFuncLoop struct {
	outer     *rangeFuncLoop // the lowered loop this one is nested in, in the same function
	top       *rangeFuncLoop // the outermost lowered loop of the nest; it owns #next
	rangeStmt *ast.RangeStmt
	state     string     // the RangeFuncState local's name
	next      *ast.Ident // top only: #next's defining identifier
	hasReturn bool       // a `return` crosses this loop
	level     int        // 1 for the outermost lowered loop of the nest, one more for each loop inside
	label     string     // the label on the loop statement, "" when it has none
	declared  map[string]bool
	hasJump   bool              // a jump with a negative code other than a return's crosses this loop and the next one out
	jumps     []*ast.BranchStmt // the jumps the function or body this loop stands in completes, after this loop's call
	codes     map[int]bool      // the positive codes set in this loop's body and the bodies nested in it
}

// rangeFuncEnv is where a statement sits while the walk rewrites it.
type rangeFuncEnv struct {
	function *rangeFuncEnclosing
	loop     *rangeFuncLoop // the innermost lowered loop whose body this is, nil outside one
	breaks   int            // statements between here and that loop's body that an unlabeled break targets
	loops    int            // statements between here and that loop's body that an unlabeled continue targets
	label    *ast.Ident     // the label on the statement being rewritten, nil for every other statement
}

type rangeFuncRewriter struct {
	info     *types.Info
	pkg      *types.Package
	file     *rangeFuncFile
	parks    *rangeFuncParks
	counters map[string]int // per top-level declaration, so no two temporaries in one C# method share a name
	lowered  int
	kept     map[string]int
}

// rangeFuncCounts is what lowering one package did: the loops it lowered, and the loops it kept on the coroutine
// for each standing reason.
type rangeFuncCounts struct {
	lowered int
	kept    map[string]int
}

// lowerRangeFuncLoopsInLoad lowers every package one go/packages load returned, the imported ones too: the analyses
// that read another package's syntax (which of its methods capture their receiver, for one) must read the tree its
// own conversion read. It answers each package's counts. Call it once per load, before anything reads the syntax.
func lowerRangeFuncLoopsInLoad(loaded []*packages.Package) map[*packages.Package]rangeFuncCounts {
	files := map[*ast.File]*rangeFuncFile{}
	counts := map[*packages.Package]rangeFuncCounts{}

	// Decided from Go source, so before any loop of the load is rewritten.
	collectPullIterators(loaded)

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if len(pkg.Syntax) == 0 || pkg.TypesInfo == nil || pkg.Types == nil {
			return
		}

		counts[pkg] = lowerRangeFuncLoops(pkg.Syntax, pkg.TypesInfo, pkg.Types, files)
	})

	return counts
}

// reportRangeFuncKept prints one line for a package that keeps a range-over-func loop on the coroutine, counting
// each standing reason, and the loops kept for any other, beside the loops lowered.
func reportRangeFuncKept(pkgPath string, counts rangeFuncCounts) {
	kept := counts.kept[rangeFuncKeptDefer] + counts.kept[rangeFuncKeptPark] + counts.kept[rangeFuncKeptOther]

	if kept == 0 {
		return
	}

	fmt.Printf("Range-over-func loops in %s: %d direct, %d kept on a coroutine (%s: %d, %s: %d, %s: %d)\n", pkgPath, counts.lowered, kept,
		rangeFuncKeptDefer, counts.kept[rangeFuncKeptDefer], rangeFuncKeptPark, counts.kept[rangeFuncKeptPark],
		rangeFuncKeptOther, counts.kept[rangeFuncKeptOther])
}

// lowerRangeFuncLoops rewrites every eligible range-over-func loop of one package's syntax in place. files holds the
// trees already rewritten for another package of the same load.
func lowerRangeFuncLoops(syntax []*ast.File, info *types.Info, pkg *types.Package, files map[*ast.File]*rangeFuncFile) rangeFuncCounts {
	counts := rangeFuncCounts{kept: map[string]int{}}

	if info == nil || pkg == nil || info.Types == nil || info.Defs == nil || info.Uses == nil || info.Scopes == nil {
		return counts
	}

	rangeFuncTemplates.once.Do(mintRangeFuncTemplates)

	rewriter := &rangeFuncRewriter{info: info, pkg: pkg, kept: counts.kept}
	rewriter.parks = newRangeFuncParks(syntax, info, pkg)

	rangeFuncLock.Lock()
	defer rangeFuncLock.Unlock()

	for _, file := range syntax {
		if rewritten := files[file]; rewritten != nil {
			if !rewritten.applied[info] {
				rewritten.applied[info] = true

				for _, registration := range rewritten.registrations {
					registration(info, pkg)
				}
			}

			continue
		}

		rewriter.file = &rangeFuncFile{applied: map[*types.Info]bool{info: true}}
		files[file] = rewriter.file

		for _, decl := range file.Decls {
			rewriter.counters = map[string]int{}

			switch declaration := decl.(type) {
			case *ast.FuncDecl:
				if declaration.Body == nil {
					continue
				}

				name := declaration.Name

				rewriter.function(declaration.Body, rewriter.enclosing(declaration.Type, func(info *types.Info) *types.Signature {
					if function, ok := info.Defs[name].(*types.Func); ok {
						signature, _ := function.Type().(*types.Signature)
						return signature
					}

					return nil
				}))
			case *ast.GenDecl:
				// A package-level initializer can hold a function literal, and that literal a loop.
				rewriter.literals(declaration)
			}
		}
	}

	counts.lowered = rewriter.lowered

	return counts
}

// register writes one synthesized node's entries into the record being rewritten against, and keeps the write for
// each further package that holds the file.
func (r *rangeFuncRewriter) register(registration rangeFuncRegistration) {
	registration(r.info, r.pkg)
	r.file.registrations = append(r.file.registrations, registration)
}

func (r *rangeFuncRewriter) enclosing(funcType *ast.FuncType, signature func(info *types.Info) *types.Signature) *rangeFuncEnclosing {
	function := &rangeFuncEnclosing{funcType: funcType, signature: signature}
	current := signature(r.info)

	if current == nil {
		return function
	}

	function.results = current.Results().Len()

	if funcType.Results == nil || function.results == 0 {
		return function
	}

	var named []*ast.Ident

	for _, field := range funcType.Results.List {
		for _, name := range field.Names {
			function.someNamed = true

			if _, ok := r.info.Defs[name].(*types.Var); ok && name.Name != "_" {
				named = append(named, name)
			}
		}
	}

	if len(named) == function.results {
		function.namedResults = named
	}

	return function
}

// function rewrites one function's body. Go gives the results of a function that holds a range-over-func loop hidden
// names, so a `return` in a loop body stores them where a later exit of the function still finds them. The result
// temporaries are those names here: one set for the function, declared where its body starts.
func (r *rangeFuncRewriter) function(body *ast.BlockStmt, function *rangeFuncEnclosing) {
	function.body = body

	// The function's labels, read before the walk moves any statement: a literal has labels of its own.
	ast.Inspect(body, func(child ast.Node) bool {
		switch node := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.LabeledStmt:
			if function.labels == nil {
				function.labels = map[string]int{}
			}

			function.labels[node.Label.Name] = len(function.labels) + 1
		case *ast.BranchStmt:
			if node.Tok == token.GOTO && node.Label != nil {
				if function.gotos == nil {
					function.gotos = map[string]bool{}
				}

				function.gotos[node.Label.Name] = true
			}
		}

		return true
	})

	list := r.stmtList(body.List, rangeFuncEnv{function: function})

	if len(function.resultTemps) > 0 {
		declarations := make([]ast.Stmt, 0, len(function.resultTemps)+len(list))

		for index, result := range function.resultTemps {
			declaration := r.declare(result, function.resultType(index), body.Lbrace)
			rangeFuncResultDecls[declaration] = result
			declarations = append(declarations, declaration)
		}

		list = append(declarations, list...)
	}

	body.List = list
}

// resultType answers the type of the function's result at index from one package's record.
func (function *rangeFuncEnclosing) resultType(index int) rangeFuncTypeOf {
	return func(info *types.Info) types.Type {
		if signature := function.signature(info); signature != nil && index < signature.Results().Len() {
			return signature.Results().At(index).Type()
		}

		return nil
	}
}

// literals rewrites the body of every function literal under node that is not inside a nested statement list: those
// are reached by the statement walk, which calls this for each statement's own expressions.
func (r *rangeFuncRewriter) literals(node ast.Node) {
	if node == nil {
		return
	}

	ast.Inspect(node, func(child ast.Node) bool {
		switch target := child.(type) {
		case *ast.FuncLit:
			r.function(target.Body, r.enclosing(target.Type, func(info *types.Info) *types.Signature {
				signature, _ := info.TypeOf(target).(*types.Signature)
				return signature
			}))

			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return child == node
		}

		return true
	})
}

func (r *rangeFuncRewriter) stmtList(list []ast.Stmt, env rangeFuncEnv) []ast.Stmt {
	var out []ast.Stmt
	changed := false

	for _, stmt := range list {
		rewritten := r.stmt(stmt, env)

		if len(rewritten) != 1 || rewritten[0] != stmt {
			changed = true
		}

		out = append(out, rewritten...)
	}

	if !changed {
		return list
	}

	return out
}

// single answers one statement for a position that holds exactly one.
func (r *rangeFuncRewriter) single(stmts []ast.Stmt, pos token.Pos) ast.Stmt {
	if len(stmts) == 1 {
		return stmts[0]
	}

	return &ast.BlockStmt{Lbrace: pos, List: stmts, Rbrace: pos}
}

func (r *rangeFuncRewriter) stmt(stmt ast.Stmt, env rangeFuncEnv) []ast.Stmt {
	label := env.label
	env.label = nil
	inner, innerLoop := env, env
	inner.breaks++
	innerLoop.breaks++
	innerLoop.loops++

	switch node := stmt.(type) {
	case *ast.BlockStmt:
		node.List = r.stmtList(node.List, env)
	case *ast.IfStmt:
		r.literals(node.Init)
		r.literals(node.Cond)
		node.Body.List = r.stmtList(node.Body.List, env)

		if node.Else != nil {
			node.Else = r.single(r.stmt(node.Else, env), node.Else.Pos())
		}
	case *ast.ForStmt:
		r.literals(node.Init)
		r.literals(node.Cond)
		r.literals(node.Post)
		node.Body.List = r.stmtList(node.Body.List, innerLoop)
	case *ast.RangeStmt:
		r.literals(node.X)

		if r.eligible(node, env.function) {
			return r.lower(node, env, label)
		}

		// A range-over-func loop kept for a reason that has no comment of its own: a range over a function literal,
		// a recover in the body, loop variables the yield cannot bind, results named in part, a range over a value of
		// a type parameter's type.
		if t := r.info.TypeOf(node.X); rangeFuncKept[node] == "" && !pullLoops[node] && (rangeFuncYieldSignature(t) != nil || rangeFuncTypeParamOverFunc(t)) {
			r.kept[rangeFuncKeptOther]++
		}

		node.Body.List = r.stmtList(node.Body.List, innerLoop)
		r.orderRangeTargets(node)
	case *ast.SwitchStmt:
		r.literals(node.Init)
		r.literals(node.Tag)
		r.clauses(node.Body, inner)
	case *ast.TypeSwitchStmt:
		r.literals(node.Init)
		r.literals(node.Assign)
		r.clauses(node.Body, inner)
	case *ast.SelectStmt:
		r.clauses(node.Body, inner)
	case *ast.LabeledStmt:
		// A lowered loop under a label: every `break` and `continue` that named the label is rewritten (lowerBranch),
		// which leaves a `goto` to the loop as the label's one possible use.
		labeled := env
		labeled.label = node.Label
		rewritten := r.stmt(node.Stmt, labeled)

		// Without a `goto` the label names nothing any more. The lowered statements stand in its place, and the
		// loop's comment keeps the label (lower).
		if _, isRange := node.Stmt.(*ast.RangeStmt); isRange && len(rewritten) > 1 && !env.function.gotos[node.Label.Name] {
			return rewritten
		}

		node.Stmt = r.single(rewritten, node.Stmt.Pos())
	case *ast.BranchStmt:
		if env.loop == nil {
			break
		}

		if node.Label != nil {
			return r.lowerBranch(node, env)
		}

		if node.Tok == token.BREAK && env.breaks == 0 {
			return []ast.Stmt{r.stateReturn(env.loop, false, node.Pos())}
		}

		if node.Tok == token.CONTINUE && env.loops == 0 {
			return []ast.Stmt{r.stateReturn(env.loop, true, node.Pos())}
		}
	case *ast.ReturnStmt:
		r.literals(node)

		if env.loop != nil {
			return r.lowerReturn(node, env)
		}
	default:
		r.literals(stmt)
	}

	return []ast.Stmt{stmt}
}

func (r *rangeFuncRewriter) clauses(body *ast.BlockStmt, env rangeFuncEnv) {
	for _, clause := range body.List {
		switch node := clause.(type) {
		case *ast.CaseClause:
			for _, expr := range node.List {
				r.literals(expr)
			}

			node.Body = r.stmtList(node.Body, env)
		case *ast.CommClause:
			r.literals(node.Comm)
			node.Body = r.stmtList(node.Body, env)
			r.orderReceiveTargets(node)
		}
	}
}

// rangeFuncTypeParamOverFunc reports whether t is a type parameter whose type set holds a function type. A range over a
// value of a type parameter's type compiles only when the type parameter has a core type, so such a range is a range
// over a function, and the loop stays on the coroutine (rangeFuncYieldSignature).
func rangeFuncTypeParamOverFunc(t types.Type) bool {
	if t == nil {
		return false
	}

	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	return ok && rangeFuncTypeSetHoldsFunc(typeParam.Constraint(), map[types.Type]bool{})
}

// rangeFuncTypeSetHoldsFunc reports whether the type set of constraint t holds a function type: a term of a union, an
// embedded constraint, or a function type itself.
func rangeFuncTypeSetHoldsFunc(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}

	seen[t] = true

	switch underlying := t.Underlying().(type) {
	case *types.Signature:
		return true
	case *types.Union:
		for i := range underlying.Len() {
			if rangeFuncTypeSetHoldsFunc(underlying.Term(i).Type(), seen) {
				return true
			}
		}
	case *types.Interface:
		for i := range underlying.NumEmbeddeds() {
			if rangeFuncTypeSetHoldsFunc(underlying.EmbeddedType(i), seen) {
				return true
			}
		}
	}

	return false
}

// rangeFuncYieldSignature answers the signature of the yield function a range expression of type t calls, or nil when
// t is not a range-over-func type this pass lowers: `func(yield func(...) bool)` or a type defined on one. A type
// parameter with that core type is left alone: a value of a type parameter's type has no call in C#.
func rangeFuncYieldSignature(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}

	t = types.Unalias(t)

	if _, isTypeParam := t.(*types.TypeParam); isTypeParam {
		return nil
	}

	seq, ok := t.Underlying().(*types.Signature)

	if !ok || seq.Params().Len() != 1 || seq.Results().Len() != 0 || seq.Variadic() {
		return nil
	}

	yield, ok := seq.Params().At(0).Type().Underlying().(*types.Signature)

	if !ok || yield.Variadic() || yield.Params().Len() > 2 || yield.Results().Len() != 1 {
		return nil
	}

	if result, ok := yield.Results().At(0).Type().Underlying().(*types.Basic); !ok || result.Kind() != types.Bool {
		return nil
	}

	return yield
}

// eligible reports whether the pass lowers a loop, and records the standing reason for one it keeps.
func (r *rangeFuncRewriter) eligible(rangeStmt *ast.RangeStmt, function *rangeFuncEnclosing) bool {
	yield := rangeFuncYieldSignature(r.info.TypeOf(rangeStmt.X))

	if yield == nil {
		return false
	}

	// A range expression that is a function literal would become an immediately-invoked literal.
	if _, isLit := ast.Unparen(rangeStmt.X).(*ast.FuncLit); isLit {
		return false
	}

	// A call of an iterator written as a C# iterator is ranged by `foreach`, which holds whatever the body holds.
	if isPullCall(rangeStmt.X, r.info) {
		pullLoops[rangeStmt] = true
		return false
	}

	variables := []ast.Expr{rangeStmt.Key, rangeStmt.Value}

	for index, variable := range variables {
		if variable == nil {
			continue
		}

		if index >= yield.Params().Len() {
			return false
		}

		if rangeStmt.Tok == token.DEFINE {
			ident, ok := variable.(*ast.Ident)

			if !ok {
				return false
			}

			if _, defined := r.info.Defs[ident].(*types.Var); !defined && ident.Name != "_" {
				return false
			}
		}
	}

	if r.info.Scopes[rangeStmt] == nil {
		return false
	}

	// What a lambda cannot hold.
	hasDefer, hasRecover, returnsResults := false, false, false

	ast.Inspect(rangeStmt.Body, func(child ast.Node) bool {
		switch node := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			hasDefer = true
		case *ast.ReturnStmt:
			returnsResults = returnsResults || len(node.Results) > 0
		case *ast.CallExpr:
			if callee, ok := ast.Unparen(node.Fun).(*ast.Ident); ok && callee.Name == "recover" {
				if _, builtin := r.info.Uses[callee].(*types.Builtin); builtin {
					hasRecover = true
				}
			}
		}

		return true
	})

	if hasDefer {
		rangeFuncKept[rangeStmt] = rangeFuncKeptDefer
		r.kept[rangeFuncKeptDefer]++

		return false
	}

	if r.parks.nodeParks(rangeStmt.Body) {
		rangeFuncKept[rangeStmt] = rangeFuncKeptPark
		r.kept[rangeFuncKeptPark]++

		return false
	}

	if hasRecover {
		return false
	}

	// Results of which some are named and some are not, or are blank: a `return` in the body would store into
	// temporaries that the function's own named exit does not read.
	if returnsResults && function.someNamed && function.namedResults == nil {
		return false
	}

	return true
}

func (r *rangeFuncRewriter) tempName(prefix string) string {
	r.counters[prefix]++
	return fmt.Sprintf("%s%s%d", prefix, TempVarMarker, r.counters[prefix])
}

// rawStmt is a statement the visitor writes as text. It has no width (an implicit semicolon ends where it starts),
// so one placed after the loop's closing brace still ends on the brace's line: the statement gap reads Go's blank
// line after a loop from the line the previous statement ends on.
func (r *rangeFuncRewriter) rawStmt(text string, pos token.Pos) ast.Stmt {
	stmt := &ast.EmptyStmt{Semicolon: pos, Implicit: true}
	rangeFuncRawStmts[stmt] = text
	return stmt
}

// stateReturn is `return state.Continue()` or `return state.Break()`: to the analyses a return of the constant.
func (r *rangeFuncRewriter) stateReturn(loop *rangeFuncLoop, proceed bool, pos token.Pos) ast.Stmt {
	name, method := "false", "Break"

	if proceed {
		name, method = "true", "Continue"
	}

	ident := &ast.Ident{NamePos: pos, Name: name}
	rangeFuncRawExprs[ident] = fmt.Sprintf("%s.%s()", loop.state, method)

	r.register(func(info *types.Info, _ *types.Package) {
		info.Uses[ident] = types.Universe.Lookup(name)
		info.Types[ident] = rangeFuncTV(rangeFuncTemplates.constant, types.Typ[types.Bool], constant.MakeBool(proceed))
	})

	return &ast.ReturnStmt{Return: pos, Results: []ast.Expr{ident}}
}

// define makes the defining identifier of a new variable. Its variable is made per package record, and found again
// through that record by every use of it.
func (r *rangeFuncRewriter) define(name string, pos token.Pos, typeOf rangeFuncTypeOf, scopeOf ast.Node, inner, param bool) *ast.Ident {
	ident := &ast.Ident{NamePos: pos, Name: name}
	rangeFuncDefs[ident] = true

	r.register(func(info *types.Info, pkg *types.Package) {
		t := typeOf(info)

		if t == nil {
			return
		}

		var variable *types.Var

		if param {
			variable = types.NewParam(pos, pkg, name, t)
		} else {
			variable = types.NewVar(pos, pkg, name, t)
		}

		info.Defs[ident] = variable

		if scope := info.Scopes[scopeOf]; scope != nil && name != "_" {
			if !inner {
				scope = scope.Parent()
			}

			if scope != nil {
				scope.Insert(variable)
			}
		}
	})

	return ident
}

// use is a reference to the variable def defines.
func (r *rangeFuncRewriter) use(def *ast.Ident, pos token.Pos) *ast.Ident {
	ident := &ast.Ident{NamePos: pos, Name: def.Name}

	r.register(func(info *types.Info, _ *types.Package) {
		if variable, ok := info.Defs[def].(*types.Var); ok {
			info.Uses[ident] = variable
			info.Types[ident] = rangeFuncTV(rangeFuncTemplates.variable, variable.Type(), nil)
		}
	})

	return ident
}

// typeExpr stands where Go's syntax wants a type: the converter renders a type from the record, never from the node.
func (r *rangeFuncRewriter) typeExpr(typeOf rangeFuncTypeOf, pos token.Pos) ast.Expr {
	ident := &ast.Ident{NamePos: pos, Name: "ᴛtype"}

	r.register(func(info *types.Info, _ *types.Package) {
		if t := typeOf(info); t != nil {
			info.Types[ident] = rangeFuncTV(rangeFuncTemplates.typeExpr, t, nil)
		}
	})

	return ident
}

// declare is `var def T`.
func (r *rangeFuncRewriter) declare(def *ast.Ident, typeOf rangeFuncTypeOf, pos token.Pos) *ast.DeclStmt {
	spec := &ast.ValueSpec{Names: []*ast.Ident{def}, Type: r.typeExpr(typeOf, pos)}

	return &ast.DeclStmt{Decl: &ast.GenDecl{TokPos: pos, Tok: token.VAR, Specs: []ast.Spec{spec}}}
}

func rangeFuncIntType(*types.Info) types.Type {
	return types.Typ[types.Int]
}

func rangeFuncBoolType(*types.Info) types.Type {
	return types.Typ[types.Bool]
}

// rangeFuncReturnCode is Go's #next code for a return.
const rangeFuncReturnCode = -1

// intConst is an int constant: a #next code, or the zero that clears one.
func (r *rangeFuncRewriter) intConst(value int, pos token.Pos) ast.Expr {
	magnitude := value

	if value < 0 {
		magnitude = -value
	}

	literal := &ast.BasicLit{ValuePos: pos, Kind: token.INT, Value: strconv.Itoa(magnitude)}

	if value >= 0 {
		r.register(func(info *types.Info, _ *types.Package) {
			info.Types[literal] = rangeFuncTV(rangeFuncTemplates.constant, types.Typ[types.Int], constant.MakeInt64(int64(magnitude)))
		})

		return literal
	}

	negative := &ast.UnaryExpr{OpPos: pos, Op: token.SUB, X: literal}

	r.register(func(info *types.Info, _ *types.Package) {
		info.Types[literal] = rangeFuncTV(rangeFuncTemplates.constant, types.Typ[types.Int], constant.MakeInt64(int64(magnitude)))
		info.Types[negative] = rangeFuncTV(rangeFuncTemplates.constant, types.Typ[types.Int], constant.MakeInt64(int64(value)))
	})

	return negative
}

// nextOf answers #next of the nest whose outermost lowered loop is top, making it on first use.
func (r *rangeFuncRewriter) nextOf(top *rangeFuncLoop) *ast.Ident {
	if top.next == nil {
		top.next = r.define(r.tempName("next"), top.rangeStmt.For, rangeFuncIntType, top.rangeStmt, false, false)
	}

	return top.next
}

// setNext is `#next = value`.
func (r *rangeFuncRewriter) setNext(top *rangeFuncLoop, value int, pos token.Pos) ast.Stmt {
	return &ast.AssignStmt{Lhs: []ast.Expr{r.use(r.nextOf(top), pos)}, TokPos: pos, Tok: token.ASSIGN, Rhs: []ast.Expr{r.intConst(value, pos)}}
}

// ifNext is one check after a loop's call: `if #next op value { [#next = 0;] then }`. The block closes at the loop's
// own brace, so the statement ends at pos, on the brace's line (see rawStmt).
func (r *rangeFuncRewriter) ifNext(loop *rangeFuncLoop, op token.Token, value int, clear bool, then ast.Stmt, pos token.Pos) ast.Stmt {
	condition := &ast.BinaryExpr{X: r.use(r.nextOf(loop.top), pos), OpPos: pos, Op: op, Y: r.intConst(value, pos)}

	r.register(func(info *types.Info, _ *types.Package) {
		info.Types[condition] = rangeFuncTV(rangeFuncTemplates.untypedEq, rangeFuncTemplates.untypedEq.Type, nil)
	})

	var list []ast.Stmt

	if clear {
		list = append(list, r.setNext(loop.top, 0, pos))
	}

	list = append(list, then)

	return &ast.IfStmt{If: pos, Cond: condition, Body: &ast.BlockStmt{Lbrace: pos, List: list, Rbrace: loop.rangeStmt.Body.Rbrace}}
}

// labelCode answers Go's #next code for a jump to a label that is not a lowered loop's own: the labels of the
// function take three codes each below the return's, in the order they stand, for break, continue and goto.
func (function *rangeFuncEnclosing) labelCode(tok token.Token, label string) int {
	code := rangeFuncReturnCode - 3*function.labels[label]

	switch tok {
	case token.CONTINUE:
		code++
	case token.GOTO:
		code += 2
	}

	return code
}

// lowerBranch rewrites a `goto`, or a `break` or `continue` with a label, in a lowered loop's body. One whose label
// stands in that body is left as it is. Any other leaves the body: #next takes the jump's code, the yield answers
// false, and the checks lower writes after each call on the way out complete it.
func (r *rangeFuncRewriter) lowerBranch(branch *ast.BranchStmt, env rangeFuncEnv) []ast.Stmt {
	inner := env.loop
	name := branch.Label.Name
	pos := branch.Pos()

	if inner.declared[name] {
		return []ast.Stmt{branch}
	}

	// A break or continue of a lowered loop: this one, or one it is nested in.
	if branch.Tok != token.GOTO {
		for target := inner; target != nil; target = target.outer {
			if target.label != name {
				continue
			}

			if target == inner {
				return []ast.Stmt{r.stateReturn(inner, branch.Tok == token.CONTINUE, pos)}
			}

			code := 2 * target.level

			if branch.Tok == token.CONTINUE {
				code--
			}

			for loop := inner; loop != target; loop = loop.outer {
				loop.codes[code] = true
			}

			return []ast.Stmt{r.setNext(inner.top, code, pos), r.stateReturn(inner, false, pos)}
		}
	}

	// A jump to a label of the function, or of an enclosing lowered body: the code crosses every loop the label
	// is outside of, and the jump is made after the call of the last one.
	exit := inner

	for exit.outer != nil && !exit.outer.declared[name] {
		exit.hasJump = true
		exit = exit.outer
	}

	known := false

	for _, jump := range exit.jumps {
		known = known || jump.Tok == branch.Tok && jump.Label.Name == name
	}

	if !known {
		exit.jumps = append(exit.jumps, branch)
	}

	return []ast.Stmt{r.setNext(inner.top, env.function.labelCode(branch.Tok, name), pos), r.stateReturn(inner, false, pos)}
}

// lowerReturn rewrites a `return` in a lowered loop's body: the results are assigned where the function will return
// them from, #next takes -1 and the yield answers false, so seq stops and the dispatch after it returns.
func (r *rangeFuncRewriter) lowerReturn(ret *ast.ReturnStmt, env rangeFuncEnv) []ast.Stmt {
	top := env.loop.top
	function := env.function
	pos := ret.Pos()
	var out []ast.Stmt

	for loop := env.loop; loop != nil; loop = loop.outer {
		loop.hasReturn = true
	}

	if len(ret.Results) > 0 {
		targets := function.namedResults

		if targets == nil {
			if function.resultTemps == nil {
				for index := range function.results {
					function.resultTemps = append(function.resultTemps, r.define(r.tempName("ret"), function.body.Lbrace, function.resultType(index), function.funcType, true, false))
				}
			}

			targets = function.resultTemps
		}

		// `return err` in a function whose result is named err assigns nothing.
		same := len(ret.Results) == len(targets)

		for index := 0; same && index < len(ret.Results); index++ {
			ident, ok := ast.Unparen(ret.Results[index]).(*ast.Ident)
			same = ok && r.info.Uses[ident] != nil && r.info.Uses[ident] == r.info.Defs[targets[index]]
		}

		if !same {
			var lhs []ast.Expr

			for _, target := range targets {
				lhs = append(lhs, r.use(target, pos))
			}

			out = append(out, &ast.AssignStmt{Lhs: lhs, TokPos: pos, Tok: token.ASSIGN, Rhs: ret.Results})
		}
	}

	out = append(out, r.setNext(top, rangeFuncReturnCode, pos))
	out = append(out, r.stateReturn(env.loop, false, pos))

	return out
}

// rangeFuncHeader spells the loop's own line, for the comment above its lowered form.
func rangeFuncHeader(rangeStmt *ast.RangeStmt) string {
	var header strings.Builder
	header.WriteString("// for ")

	if rangeStmt.Key != nil {
		header.WriteString(types.ExprString(rangeStmt.Key))

		if rangeStmt.Value != nil {
			header.WriteString(", ")
			header.WriteString(types.ExprString(rangeStmt.Value))
		}

		header.WriteString(" ")
		header.WriteString(rangeStmt.Tok.String())
		header.WriteString(" ")
	}

	header.WriteString("range ")
	header.WriteString(types.ExprString(rangeStmt.X))

	return strings.Join(strings.Fields(header.String()), " ")
}

// lower replaces one loop with the statements of this file's header comment.
func (r *rangeFuncRewriter) lower(rangeStmt *ast.RangeStmt, env rangeFuncEnv, label *ast.Ident) []ast.Stmt {
	// Positions carry meaning to the analyses: a variable declared before a literal's first position is one the
	// literal captures, and one declared within its extent is its own. So what stands before the call takes the
	// position of `for`, the literal starts one past it (its parameters are the loop's variables, which follow),
	// and what stands after the call sits one past the body's closing brace.
	pos := rangeStmt.For
	inside := pos + 1
	end := rangeStmt.Body.Rbrace
	after := end + 1
	x := rangeStmt.X
	yieldParams := rangeFuncYieldSignature(r.info.TypeOf(x)).Params().Len()

	loop := &rangeFuncLoop{outer: env.loop, rangeStmt: rangeStmt, state: r.tempName("range"), level: 1}
	loop.top = loop
	loop.declared = map[string]bool{}
	loop.codes = map[int]bool{}

	if env.loop != nil {
		loop.top = env.loop.top
		loop.level = env.loop.level + 1
	}

	// The labels that stand in the body: a jump to one of them stays inside the yield literal.
	ast.Inspect(rangeStmt.Body, func(child ast.Node) bool {
		switch node := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.LabeledStmt:
			loop.declared[node.Label.Name] = true
		}

		return true
	})

	// The loop's own line as a comment. A label no `goto` names goes with the loop (stmt), so the comment keeps it
	// and stands on its line.
	header, headerPos := rangeFuncHeader(rangeStmt), pos

	if label != nil {
		loop.label = label.Name

		if !env.function.gotos[label.Name] {
			header, headerPos = "// "+label.Name+": "+strings.TrimPrefix(header, "// "), label.Pos()
		}
	}

	out := []ast.Stmt{r.rawStmt(header, headerPos)}

	// Go evaluates the range expression once, before the loop. A name or a selection is called where it stands; any
	// other expression is evaluated into a local first, which also gives the async twins a callee they can pair.
	var callee ast.Expr = x

	switch ast.Unparen(x).(type) {
	case *ast.Ident, *ast.SelectorExpr:
	default:
		seq := r.define(r.tempName("seq"), pos, func(info *types.Info) types.Type { return info.TypeOf(x) }, rangeStmt, false, false)
		out = append(out, &ast.AssignStmt{Lhs: []ast.Expr{seq}, TokPos: pos, Tok: token.DEFINE, Rhs: []ast.Expr{x}})
		callee = r.use(seq, pos)
	}

	// The yield literal's parameters: the loop's own variables for `:=`, fresh ones assigned to the loop's operands
	// for `=`, and `_` for a parameter the loop does not name.
	variables := []ast.Expr{rangeStmt.Key, rangeStmt.Value}
	var names []*ast.Ident
	var fields []*ast.Field
	var assignLhs, assignRhs []ast.Expr

	for index := range yieldParams {
		yieldType := func(info *types.Info) types.Type {
			if yield := rangeFuncYieldSignature(info.TypeOf(x)); yield != nil && index < yield.Params().Len() {
				return yield.Params().At(index).Type()
			}

			return nil
		}

		variable := variables[index]
		paramType := yieldType
		var name *ast.Ident

		if ident, isIdent := variable.(*ast.Ident); variable == nil || isIdent && ident.Name == "_" {
			name = r.define("_", inside, yieldType, rangeStmt, true, true)
		} else if rangeStmt.Tok == token.DEFINE {
			name = ident

			paramType = func(info *types.Info) types.Type {
				if defined, ok := info.Defs[ident].(*types.Var); ok {
					return defined.Type()
				}

				return nil
			}

			r.register(func(info *types.Info, _ *types.Package) {
				if defined, ok := info.Defs[ident].(*types.Var); ok {
					defined.SetKind(types.ParamVar)
				}
			})
		} else {
			name = r.define(r.tempName("p"), variable.Pos(), yieldType, rangeStmt, true, true)
			assignLhs = append(assignLhs, variable)
			assignRhs = append(assignRhs, r.use(name, variable.Pos()))
		}

		names = append(names, name)
		fields = append(fields, &ast.Field{Names: []*ast.Ident{name}, Type: r.typeExpr(paramType, name.Pos())})
	}

	// The body, rewritten with this loop as the target of its breaks, continues and returns.
	// `for x = range seq` assigns x before the check, as Go's rewrite does: a seq that calls yield once more after the loop
	// ended has changed x by the time it panics.
	var body []ast.Stmt

	// Each variable takes a statement of its own, as in Go's rewrite: `for i, a[i] = range seq` stores a[i] at the new i.
	for index, target := range assignLhs {
		body = append(body, &ast.AssignStmt{Lhs: []ast.Expr{target}, TokPos: rangeStmt.TokPos, Tok: token.ASSIGN, Rhs: []ast.Expr{assignRhs[index]}})
	}

	body = append(body, r.rawStmt(loop.state+".Enter();", rangeStmt.Body.Lbrace))
	body = append(body, r.stmtList(rangeStmt.Body.List, rangeFuncEnv{function: env.function, loop: loop})...)

	if !rangeFuncTerminates(body) {
		body = append(body, r.stateReturn(loop, true, end))
	}

	literal := &ast.FuncLit{
		Type: &ast.FuncType{
			Func:    inside,
			Params:  &ast.FieldList{Opening: inside, List: fields, Closing: inside},
			Results: &ast.FieldList{List: []*ast.Field{{Type: r.typeExpr(rangeFuncBoolType, inside)}}},
		},
		Body: &ast.BlockStmt{Lbrace: rangeStmt.Body.Lbrace, List: body, Rbrace: end},
	}

	rangeFuncLits[literal] = true

	call := &ast.CallExpr{Fun: callee, Lparen: inside, Args: []ast.Expr{literal}, Rparen: after}

	r.register(func(info *types.Info, pkg *types.Package) {
		var params []*types.Var

		for _, name := range names {
			param, ok := info.Defs[name].(*types.Var)

			if !ok {
				return
			}

			params = append(params, param)
		}

		result := types.NewParam(inside, pkg, "", types.Typ[types.Bool])
		signature := types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), types.NewTuple(result), false)

		info.Types[literal] = rangeFuncTV(rangeFuncTemplates.value, signature, nil)
		info.Types[literal.Type] = rangeFuncTV(rangeFuncTemplates.typeExpr, signature, nil)
		info.Scopes[literal.Type] = info.Scopes[rangeStmt]
		info.Types[call] = rangeFuncTV(rangeFuncTemplates.void, types.NewTuple(), nil)
	})

	// The statements that replace the loop. Go's #state is new for each execution of the loop statement, which a
	// declaration where the loop stood gives it.
	out = append(out, r.rawStmt("var "+loop.state+" = new golib.RangeFuncState();", pos))

	if loop.top == loop && loop.next != nil {
		out = append(out, r.declare(loop.next, rangeFuncIntType, pos))
	}

	out = append(out, &ast.ExprStmt{X: call}, r.rawStmt(loop.state+".Exit();", after))

	// The checks after the call, in the order Go writes them. First the jumps that are made here: to a label of
	// the function, or of the lowered body this loop stands in.
	for _, jump := range loop.jumps {
		target := &ast.Ident{NamePos: after, Name: jump.Label.Name}
		source := jump.Label

		r.register(func(info *types.Info, _ *types.Package) {
			if object := info.Uses[source]; object != nil {
				info.Uses[target] = object
			}
		})

		code := env.function.labelCode(jump.Tok, jump.Label.Name)
		out = append(out, r.ifNext(loop, token.EQL, code, true, &ast.BranchStmt{TokPos: after, Tok: jump.Tok, Label: target}, after))
	}

	if loop.outer == nil {
		// Go's `if #next == -1 { return }` at the outermost loop.
		if loop.hasReturn {
			ret := &ast.ReturnStmt{Return: after}

			if env.function.namedResults == nil {
				for _, result := range env.function.resultTemps {
					ret.Results = append(ret.Results, r.use(result, after))
				}
			}

			out = append(out, r.ifNext(loop, token.EQL, rangeFuncReturnCode, false, ret, after))
		}
	} else {
		// Inside another lowered body. Go's `if #next < 0 { return false }` passes a return and a jump to a label
		// further out; where only a return can be pending the test is written for its one code.
		if loop.hasJump {
			out = append(out, r.ifNext(loop, token.LSS, 0, false, r.stateReturn(loop.outer, false, after), after))
		} else if loop.hasReturn {
			out = append(out, r.ifNext(loop, token.EQL, rangeFuncReturnCode, false, r.stateReturn(loop.outer, false, after), after))
		}

		// A continue or a break of the loop this one stands in ends here; one of a loop further out is passed on.
		continueCode, breakCode := 2*loop.outer.level-1, 2*loop.outer.level
		further := false

		for code := range loop.codes {
			further = further || code < continueCode
		}

		if loop.codes[continueCode] {
			out = append(out, r.ifNext(loop, token.EQL, continueCode, true, r.stateReturn(loop.outer, true, after), after))
		}

		if loop.codes[breakCode] {
			out = append(out, r.ifNext(loop, token.EQL, breakCode, true, r.stateReturn(loop.outer, false, after), after))
		}

		if further {
			out = append(out, r.ifNext(loop, token.GTR, 0, false, r.stateReturn(loop.outer, false, after), after))
		}
	}

	r.lowered++

	return out
}

// rangeFuncParks decides whether a loop body can park, per package: by the package's own syntax and a fixed list of
// the standard library's parking calls, so converting one package alone decides as converting the whole corpus does.
//
// A park is a channel send, a channel receive, a `select` with no `default`, a range over a channel, or a call to a
// seed. A body parks when it holds a park or calls a function of its own package that does, through statically
// resolved calls. Not followed: a function literal (it runs only when called), a `go` statement (its call runs on
// another goroutine), a call through a func value or an interface method (which includes the seq a nested
// range-over-func loop calls), and a function of another package that is not a seed.
type rangeFuncParks struct {
	info   *types.Info
	follow bool
	syntax []*ast.File
	decls  map[*types.Func]*ast.FuncDecl
	known  map[*types.Func]bool
}

// rangeFuncParkSeeds are the parking calls of other packages, by types.Func.FullName. sync's locks are left out as
// the async twins leave them out: their twin is weak and never makes a caller a twin. testing's Run waits for the
// subtest it starts.
var rangeFuncParkSeeds = map[string]bool{
	"time.Sleep":             true,
	"(*sync.WaitGroup).Wait": true,
	"(*sync.Cond).Wait":      true,
	"runtime.Gosched":        true,
	"(*testing.T).Run":       true,
	"(*testing.B).Run":       true,
}

// rangeFuncParkOpaque are the packages whose own functions are judged by the seeds alone: their blocking members ARE
// the seeds, and the rest of what they do is the scheduler's own work.
func rangeFuncParkOpaque(path string) bool {
	switch path {
	case "runtime", "sync", "sync/atomic", "internal/sync", "time", "iter":
		return true
	}

	return strings.HasPrefix(path, "internal/runtime/")
}

func newRangeFuncParks(syntax []*ast.File, info *types.Info, pkg *types.Package) *rangeFuncParks {
	return &rangeFuncParks{info: info, follow: !rangeFuncParkOpaque(pkg.Path()), syntax: syntax, known: map[*types.Func]bool{}}
}

func (p *rangeFuncParks) declaration(function *types.Func) *ast.FuncDecl {
	if p.decls == nil {
		p.decls = map[*types.Func]*ast.FuncDecl{}

		for _, file := range p.syntax {
			for _, decl := range file.Decls {
				if funcDecl, ok := decl.(*ast.FuncDecl); ok && funcDecl.Body != nil {
					if defined, ok := p.info.Defs[funcDecl.Name].(*types.Func); ok {
						p.decls[defined] = funcDecl
					}
				}
			}
		}
	}

	return p.decls[function]
}

func (p *rangeFuncParks) functionParks(function *types.Func) bool {
	function = function.Origin()

	if rangeFuncParkSeeds[function.FullName()] {
		return true
	}

	if !p.follow {
		return false
	}

	if parks, seen := p.known[function]; seen {
		return parks // false while the function is being read: a cycle adds no park of its own
	}

	p.known[function] = false

	if decl := p.declaration(function); decl != nil {
		p.known[function] = p.nodeParks(decl.Body)
	}

	return p.known[function]
}

func (p *rangeFuncParks) nodeParks(root ast.Node) bool {
	parks := false

	ast.Inspect(root, func(child ast.Node) bool {
		if parks || child == nil {
			return false
		}

		switch node := child.(type) {
		case *ast.FuncLit:
			// A lowered loop's body is still that loop's body.
			return rangeFuncLits[node]
		case *ast.GoStmt:
			return false
		case *ast.SendStmt:
			parks = true
		case *ast.UnaryExpr:
			parks = node.Op == token.ARROW
		case *ast.SelectStmt:
			// The select is judged as a whole: with a default its cases never wait.
			hasDefault := false

			for _, clause := range node.Body.List {
				if comm, ok := clause.(*ast.CommClause); ok && comm.Comm == nil {
					hasDefault = true
				}
			}

			if !hasDefault {
				parks = true
				return false
			}

			for _, clause := range node.Body.List {
				if comm, ok := clause.(*ast.CommClause); ok {
					for _, stmt := range comm.Body {
						if p.nodeParks(stmt) {
							parks = true
						}
					}
				}
			}

			return false
		case *ast.RangeStmt:
			if t := p.info.TypeOf(node.X); t != nil {
				if _, isChan := types.Unalias(t).Underlying().(*types.Chan); isChan {
					parks = true
				}
			}
		case *ast.CallExpr:
			fun := ast.Unparen(node.Fun)

			if index, ok := fun.(*ast.IndexExpr); ok {
				fun = ast.Unparen(index.X)
			} else if index, ok := fun.(*ast.IndexListExpr); ok {
				fun = ast.Unparen(index.X)
			}

			var name *ast.Ident

			switch callee := fun.(type) {
			case *ast.Ident:
				name = callee
			case *ast.SelectorExpr:
				name = callee.Sel
			}

			if name != nil {
				if function, ok := p.info.Uses[name].(*types.Func); ok && p.functionParks(function) {
					parks = true
				}
			}
		}

		return !parks
	})

	return parks
}

// rangeFuncTerminates reports whether a statement list ends in a terminating statement, by the Go specification's
// rules (go/types return.go), so that the yield literal gets its final `return true` only where control can reach it.
func rangeFuncTerminates(list []ast.Stmt) bool {
	for index := len(list) - 1; index >= 0; index-- {
		if _, empty := list[index].(*ast.EmptyStmt); !empty {
			return rangeFuncStmtTerminates(list[index], "")
		}
	}

	return false
}

func rangeFuncStmtTerminates(stmt ast.Stmt, label string) bool {
	switch node := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return node.Tok == token.GOTO || node.Tok == token.FALLTHROUGH
	case *ast.ExprStmt:
		call, ok := ast.Unparen(node.X).(*ast.CallExpr)

		if !ok {
			return false
		}

		callee, ok := ast.Unparen(call.Fun).(*ast.Ident)

		return ok && callee.Name == "panic" && callee.Obj == nil
	case *ast.BlockStmt:
		return rangeFuncTerminates(node.List)
	case *ast.IfStmt:
		return node.Else != nil && rangeFuncTerminates(node.Body.List) && rangeFuncStmtTerminates(node.Else, "")
	case *ast.LabeledStmt:
		return rangeFuncStmtTerminates(node.Stmt, node.Label.Name)
	case *ast.ForStmt:
		return node.Cond == nil && !rangeFuncHasBreak(node.Body, label, true)
	case *ast.SwitchStmt:
		return rangeFuncClausesTerminate(node.Body, label)
	case *ast.TypeSwitchStmt:
		return rangeFuncClausesTerminate(node.Body, label)
	case *ast.SelectStmt:
		for _, clause := range node.Body.List {
			comm := clause.(*ast.CommClause)

			if !rangeFuncTerminates(comm.Body) || rangeFuncListHasBreak(comm.Body, label, true) {
				return false
			}
		}

		return true
	}

	return false
}

func rangeFuncClausesTerminate(body *ast.BlockStmt, label string) bool {
	hasDefault := false

	for _, clause := range body.List {
		caseClause := clause.(*ast.CaseClause)

		if caseClause.List == nil {
			hasDefault = true
		}

		if !rangeFuncTerminates(caseClause.Body) || rangeFuncListHasBreak(caseClause.Body, label, true) {
			return false
		}
	}

	return hasDefault
}

func rangeFuncListHasBreak(list []ast.Stmt, label string, implicit bool) bool {
	for _, stmt := range list {
		if rangeFuncHasBreak(stmt, label, implicit) {
			return true
		}
	}

	return false
}

// rangeFuncHasBreak reports whether stmt holds a break that targets the statement labeled label, or, when implicit
// is set, an unlabeled break that targets the statement stmt is the body of.
func rangeFuncHasBreak(stmt ast.Stmt, label string, implicit bool) bool {
	switch node := stmt.(type) {
	case *ast.BranchStmt:
		if node.Tok == token.BREAK {
			if node.Label == nil {
				return implicit
			}

			return node.Label.Name == label
		}
	case *ast.BlockStmt:
		return rangeFuncListHasBreak(node.List, label, implicit)
	case *ast.IfStmt:
		return rangeFuncHasBreak(node.Body, label, implicit) || node.Else != nil && rangeFuncHasBreak(node.Else, label, implicit)
	case *ast.CaseClause:
		return rangeFuncListHasBreak(node.Body, label, implicit)
	case *ast.CommClause:
		return rangeFuncListHasBreak(node.Body, label, implicit)
	case *ast.LabeledStmt:
		return rangeFuncHasBreak(node.Stmt, label, implicit)
	case *ast.SwitchStmt:
		return label != "" && rangeFuncHasBreak(node.Body, label, false)
	case *ast.TypeSwitchStmt:
		return label != "" && rangeFuncHasBreak(node.Body, label, false)
	case *ast.SelectStmt:
		return label != "" && rangeFuncHasBreak(node.Body, label, false)
	case *ast.ForStmt:
		return label != "" && rangeFuncHasBreak(node.Body, label, false)
	case *ast.RangeStmt:
		return label != "" && rangeFuncHasBreak(node.Body, label, false)
	}

	return false
}

// hoistRangeFuncResult takes the declaration of a result temporary out of the body of a function whose defers run
// from a frame, and reports whether it did. The body of such a function is the frame's `try` block. A panic that a
// deferred call recovers leaves through the frame's catch arm, and Go returns what the last `return` stored: so the
// temporaries are declared ahead of the frame (see goFrameHead) and the catch arm returns them (see
// rangeFuncCatchReturn).
func (v *Visitor) hoistRangeFuncResult(stmt *ast.DeclStmt) bool {
	ident := rangeFuncResultDecl(stmt)

	if ident == nil || !v.inGoFrame || v.namedReturnDeferMode {
		return false
	}

	// The frame head sits one level out from the `try` block's statements.
	v.indentLevel--
	v.pushBlock()
	v.visitDeclStmt(stmt)
	v.rangeFuncFrameDecls += v.popBlockAppend(false)
	v.indentLevel++

	v.rangeFuncFrameResults = append(v.rangeFuncFrameResults, v.getIdentName(ident))

	return true
}

// rangeFuncCatchReturn is the `return` that ends the catch arm of a frame whose function has unnamed results: Go's
// zero results, or the result temporaries when a lowered range-over-func loop returns from the function.
func (v *Visitor) rangeFuncCatchReturn() string {
	switch len(v.rangeFuncFrameResults) {
	case 0:
		return "return default;"
	case 1:
		return "return " + v.rangeFuncFrameResults[0] + ";"
	default:
		return "return (" + strings.Join(v.rangeFuncFrameResults, ", ") + ");"
	}
}

// stackAppendHints.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
)

// Go 1.25+ gives an append whose result does not escape a 32-byte stack backing store: at a variable's first
// qualifying append in a function, when the slice must grow, is empty and the new length fits K = 32 / the element
// size, the slice takes the buffer, once per call (cmd/compile/internal/ssagen/ssa.go; golib stackAppend.cs). The
// converter mirrors it with one local per qualifying variable at the entry of the innermost function that declares
// the variable and appends to it, and that variable's first qualifying append passes it:
//
//	var xᴷ = new stackAppend<T>();
//	...
//	x = append(xᴷ, x, v);
//
// WHICH sites qualify is the Go compiler's own decision, so the converter reads it from the compiler instead of
// re-deriving escape analysis: per package and per target, `go build` (or `go test -c` for test files) with
// -gcflags='-m -d=variablemakehash=vy'. A site qualifies when its own copy reports "append does not escape", its
// variable's declaration is logged by the backing-store check at least twice (the 1.26 slice pass logs every slice
// local once; a second line means the check ran, which an address-taken variable lowered in place never reaches),
// and every copy of it inlined elsewhere in the package agrees. One copy of a callee's append inlined at a call site
// is reported AT THE CALL; it is attributed only when exactly one callee with appends is inlined there and it has
// exactly one append, and any other inlined copy leaves the site unhinted (G's inlining rule).
//
// The harvest always runs every target of the corpus, whatever this conversion's target is, so a shared file
// converts to the same text on every host and under every -platforms run. A site is hinted when every target that
// reports it agrees it is the variable's first qualifying site and none contradicts it; a site only some targets
// compile (a `runtime.GOOS == "windows"` branch the others fold away) takes the hint from the targets that report it.
//
// Go 1.26 also gives the buffer to a variable that escapes, when its one escape is a single statement outside its
// loops (cmd/compile/internal/slice): a return of it, an assignment of it, or a range over it. The compiler inserts
// `s = move2heap(s)` ahead of that statement, which copies a slice still in the buffer to the heap, and the same pass
// logs the transition's position under -d=variablemakehash. So a variable whose one such statement is logged
// qualifies whatever -m said of its appends, and that statement is emitted with `x = move2heap(xᴷ, x);` ahead of it.
// When the variable's capacity is observed (cap(x), x = x[i:j], x = []T{...}, or x passed to a call), Go's capUsed,
// every append passes the buffer and grows inside it a size class at a time (UseBuf), and the move keeps the
// capacity. A moving variable's buffer is declared `new stackAppend<T>(moves: true)`, or with `capacityUsed: true`.
//
// THE HARVEST'S WORKING DIRECTORY AND -trimpath ARE LOAD-BEARING. cmd/go replays a cached compile's -m output
// verbatim, with paths as they were printed by the FIRST compile, relative to THAT compile's working directory. A
// census run once from GOROOT/src replayed every later `strings` test build as `strings/...`, so none of its sites
// joined and the package read as a target disagreement. So the harvest runs go from the package's own directory,
// with -trimpath (whose positions are import-path relative and independent of any working directory), and joins
// positions by file base name, line and column, which every form of the path agrees on. The replay can also be EMPTY,
// with exit 0, when the cache's record of that output is damaged: stackAppendHarvestAnswer checks for it.

// stackAppendHarvestTargets are the targets every harvest reads: the corpus's (platformUniverse, platformLattice.go).
var stackAppendHarvestTargets = platformUniverse

// stackAppendStoreBytes is the buffer Go reserves: base.Debug.VariableMakeThreshold's default.
const stackAppendStoreBytes = 32

// packageStackAppendSites maps each hinted append call to the variable whose buffer it passes, and
// packageStackAppendBuffers each function (*ast.FuncDecl or *ast.FuncLit) to the buffers its entry declares, in the
// order of their first sites, and packageStackAppendMoves each move2heap transition to the buffers it moves out of,
// one per variable that escapes there (a return of several slices moves each). All are filled by
// collectStackAppendHints before any file emits and read during the visits; resetPackageState clears them.
var (
	packageStackAppendSites   map[*ast.CallExpr]*stackAppendBuffer
	packageStackAppendBuffers map[ast.Node][]*stackAppendBuffer
	packageStackAppendMoves   map[ast.Stmt][]*stackAppendBuffer

	// packageStackAppendMovesWritten records each variable's move as it is written, so a file's end can name one that
	// was not.
	packageStackAppendMovesWritten map[*stackAppendBuffer]bool
)

// stackAppendBuffer is one qualifying variable's buffer: the variable, the operand naming it at its first qualifying
// append (the buffer's C# name is that operand's plus StackBufferMarker), the slice's element type, the function whose
// entry declares it, and its C# name once stackAppendBufferName has assigned it.
type stackAppendBuffer struct {
	variable     *types.Var
	operand      *ast.Ident
	element      types.Type
	frame        ast.Node
	name         string
	moves        bool // Go moves the variable to the heap ahead of its one escape: the buffer keeps its store
	capacityUsed bool // moved, and the variable's capacity is observed: Go's UseBuf and PreserveCapacity
}

// appendSite is one builtin append call of the package, with what the selection reads.
type appendSite struct {
	call      *ast.CallExpr
	key       string // base:line:col of the Lparen, where -m reports the append
	funcName  string // the enclosing FuncDecl's name as -m prints it: F, T.M, (*T).M
	frame     ast.Node
	candidate bool // element 1..32 bytes, not a spread, operand a variable of the innermost function
	variable  *types.Var
	operand   *ast.Ident
	element   types.Type
	declKey   string // base:line:col of the variable's declaration

	transition     ast.Stmt // the statement of a list the variable's one move2heap transition is emitted ahead of, or nil
	transitionKey  string   // base:line:col where -m logs that transition
	transitionKeys []string // every statement Go's pass treats as the variable's transition, where -m would log it
	unmovedReason  string   // why the variable cannot move here although Go may move it, or ""
	capUsed        bool     // the variable's capacity is observed (Go's capUsed)
	moved          bool     // selected as a move2heap variable
}

// stackAppendStatus is one target's verdict on a candidate site.
type stackAppendStatus int

const (
	stackAppendAbsent       stackAppendStatus = iota // the target reports nothing there (dead code, or no build)
	stackAppendRefused                               // the target reports it and it does not qualify
	stackAppendQualify                               // the target reports it and it qualifies
	stackAppendQualifyMoved                          // it qualifies because the target logged its variable's move2heap
)

// appendVerdicts is one target's parsed -m output.
type appendVerdicts struct {
	direct    map[string][]bool   // position -> one entry per report, true when the append escapes
	inlinedAt map[string][]string // call position -> the callee names -m inlined there
	hashCount map[string]int      // declaration position -> backing-store check log lines
}

var stackAppendMessage = regexp.MustCompile(`^(.*?):(\d+):(\d+): (.*)$`)

// stackAppendClosureName matches a function literal's name as -m prints it, F.func1 or F.func1.2, capturing F.
var stackAppendClosureName = regexp.MustCompile(`^(.*?)\.func\d+(\.\d+)*$`)

// stackAppendPositionKey reduces a position to base:line:col, the form every printing of the path agrees on.
func stackAppendPositionKey(path, line, col string) string {
	return filepath.Base(filepath.FromSlash(strings.TrimPrefix(path, "./"))) + ":" + line + ":" + col
}

func parseAppendVerdicts(output string) *appendVerdicts {
	verdicts := &appendVerdicts{direct: map[string][]bool{}, inlinedAt: map[string][]string{}, hashCount: map[string]int{}}

	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		if rest, ok := strings.CutPrefix(line, "variablemake triggered "); ok {
			// "<pos>[; <pos of an inline chain>...] <hash>": only a plain position (no chain) is the declaration's own.
			chain := rest

			if i := strings.LastIndexByte(rest, ' '); i >= 0 {
				chain = rest[:i]
			}

			if !strings.Contains(chain, ";") {
				if m := stackAppendMessage.FindStringSubmatch(chain + ": x"); m != nil {
					verdicts.hashCount[stackAppendPositionKey(m[1], m[2], m[3])]++
				}
			}

			continue
		}

		m := stackAppendMessage.FindStringSubmatch(line)

		if m == nil {
			continue
		}

		key := stackAppendPositionKey(m[1], m[2], m[3])

		switch message := m[4]; {
		case message == "append does not escape":
			verdicts.direct[key] = append(verdicts.direct[key], false)
		case message == "append escapes to heap":
			verdicts.direct[key] = append(verdicts.direct[key], true)
		case strings.HasPrefix(message, "inlining call to "):
			verdicts.inlinedAt[key] = append(verdicts.inlinedAt[key], strings.TrimPrefix(message, "inlining call to "))
		}
	}

	return verdicts
}

// collectAppendSites lists every builtin append of the files, marking the candidates.
func collectAppendSites(files []FileEntry, fset *token.FileSet, info *types.Info) []*appendSite {
	sizes := types.SizesFor("gc", "amd64")
	var sites []*appendSite

	key := func(pos token.Pos) string {
		p := fset.Position(pos)
		return fmt.Sprintf("%s:%d:%d", filepath.Base(p.Filename), p.Line, p.Column)
	}

	for _, entry := range files {
		for _, decl := range entry.file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			funcName := stackAppendFuncName(funcDecl)
			frames := []ast.Node{funcDecl}

			var visit func(node ast.Node) bool

			visit = func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit:
					frames = append(frames, n)
					ast.Inspect(n.Body, visit)
					frames = frames[:len(frames)-1]
					return false

				case *ast.CallExpr:
					ident, ok := ast.Unparen(n.Fun).(*ast.Ident)

					if !ok || len(n.Args) == 0 {
						return true
					}

					if builtin, ok := info.Uses[ident].(*types.Builtin); !ok || builtin.Name() != "append" {
						return true
					}

					site := &appendSite{call: n, key: key(n.Lparen), funcName: funcName, frame: frames[len(frames)-1]}
					sites = append(sites, site)

					slice, ok := info.TypeOf(n.Args[0]).Underlying().(*types.Slice)

					if !ok || n.Ellipsis.IsValid() || len(n.Args) < 2 {
						return true
					}

					operand, ok := ast.Unparen(n.Args[0]).(*ast.Ident)

					if !ok {
						return true
					}

					variable, ok := info.Uses[operand].(*types.Var)

					// A variable of the innermost function: never a package var, a field, or a variable an enclosing
					// function declares (a hint never crosses a FuncLit boundary).
					if !ok || variable.IsField() || variable.Parent() == nil || variable.Pkg() == nil || variable.Parent() == variable.Pkg().Scope() ||
						variable.Pos() < site.frame.Pos() || variable.Pos() > site.frame.End() {
						return true
					}

					if size, ok := stackAppendElementSize(sizes, slice.Elem()); !ok || size < 1 || size > stackAppendStoreBytes {
						return true
					}

					site.candidate, site.variable, site.operand, site.element, site.declKey = true, variable, operand, slice.Elem(), key(variable.Pos())
				}

				return true
			}

			ast.Inspect(funcDecl.Body, visit)
		}
	}

	moveFacts := map[*types.Var]stackAppendMoveFacts{}
	appendSites := map[*types.Var]int{}

	for _, site := range sites {
		if site.candidate {
			appendSites[site.variable]++
		}
	}

	for _, site := range sites {
		if !site.candidate {
			continue
		}

		facts, found := moveFacts[site.variable]

		if !found {
			facts = readStackAppendMoveFacts(site.frame, site.variable, info)
			moveFacts[site.variable] = facts
		}

		site.capUsed = facts.capUsed
		site.unmovedReason = facts.unmovedReason

		for _, pos := range facts.transitionPositions {
			site.transitionKeys = append(site.transitionKeys, key(pos))
		}

		// A moving variable of the standard strategy passes its buffer at its first append only, so with a second
		// append site a growth there could not let go of the store (stackAppend.store): one site, or the capacity used,
		// where every site passes it.
		if site.unmovedReason == "" && !site.capUsed && appendSites[site.variable] > 1 {
			site.unmovedReason = "it appends at more than one site without observing its capacity"
		}

		if facts.anchor != nil && site.unmovedReason == "" {
			site.transition, site.transitionKey = facts.anchor, key(facts.transitionPositions[0])
		}
	}

	return sites
}

// stackAppendMoveFacts is what Go's slice pass reads of a variable in its function: every statement that can be its
// exclusive->nonexclusive transition and where -m logs it, the statement of a list the one transition is emitted ahead
// of (anchor), why there is none when there is not, and whether its capacity is observed.
type stackAppendMoveFacts struct {
	transitionPositions []token.Pos
	anchor              ast.Stmt
	unmovedReason       string
	capUsed             bool
}

// readStackAppendMoveFacts walks the variable's function, not its function literals (a mention there is one Go's
// pass does not understand, so it never moves the variable), for the statements Go's pass treats as a transition: a
// return of the variable (or a bare return of it as a named result), an assignment of it, and a range over it.
// It keeps the one transition only when it is the only one, as Go does. Go logs a return at its keyword, an assignment at
// its token and a range at its range keyword. The move is emitted ahead of the transition's statement of a list: the
// transition itself, or the if or switch whose init it is, or the labeled statement it is, as Go prepends the move to
// the transition's own init. One that reaches no such statement (an else-if's init) is reported, not emitted.
func readStackAppendMoveFacts(frame ast.Node, variable *types.Var, info *types.Info) stackAppendMoveFacts {
	var body *ast.BlockStmt
	var results *ast.FieldList

	switch f := frame.(type) {
	case *ast.FuncDecl:
		body, results = f.Body, f.Type.Results
	case *ast.FuncLit:
		body, results = f.Body, f.Type.Results
	}

	var facts stackAppendMoveFacts

	if body == nil {
		return facts
	}

	is := func(expr ast.Expr) bool {
		ident, ok := ast.Unparen(expr).(*ast.Ident)
		return ok && info.Uses[ident] == variable
	}

	namedResult := false

	if results != nil {
		for _, field := range results.List {
			for _, name := range field.Names {
				namedResult = namedResult || info.Defs[name] == variable
			}
		}
	}

	listed := map[ast.Stmt]bool{}
	enclosing := map[ast.Stmt]ast.Stmt{}
	var transitions []ast.Stmt
	var positions []token.Pos

	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			for _, stmt := range n.List {
				listed[stmt] = true
			}
		case *ast.CaseClause:
			for _, stmt := range n.Body {
				listed[stmt] = true
			}
		case *ast.CommClause:
			for _, stmt := range n.Body {
				listed[stmt] = true
			}
		case *ast.IfStmt:
			if n.Init != nil {
				enclosing[n.Init] = n
			}
		case *ast.SwitchStmt:
			if n.Init != nil {
				enclosing[n.Init] = n
			}
		case *ast.TypeSwitchStmt:
			if n.Init != nil {
				enclosing[n.Init] = n
			}
		case *ast.LabeledStmt:
			enclosing[n.Stmt] = n
		case *ast.ReturnStmt:
			mentions := len(n.Results) == 0 && namedResult

			for _, result := range n.Results {
				mentions = mentions || is(result)
			}

			if mentions {
				transitions, positions = append(transitions, n), append(positions, n.Return)
			}
		case *ast.AssignStmt:
			for _, rhs := range n.Rhs {
				if is(rhs) {
					transitions, positions = append(transitions, n), append(positions, n.TokPos)
					break
				}
			}

			for i, lhs := range n.Lhs {
				if is(lhs) && i < len(n.Rhs) {
					switch rhs := ast.Unparen(n.Rhs[i]).(type) {
					case *ast.SliceExpr:
						facts.capUsed = facts.capUsed || is(rhs.X)
					case *ast.CompositeLit:
						facts.capUsed = true
					}
				}
			}
		case *ast.RangeStmt:
			if is(n.X) {
				transitions, positions = append(transitions, n), append(positions, n.Range)
			}
		case *ast.CallExpr:
			if ident, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				if builtin, ok := info.Uses[ident].(*types.Builtin); ok {
					facts.capUsed = facts.capUsed || builtin.Name() == "cap" && len(n.Args) == 1 && is(n.Args[0])
					return true
				}
			}

			if tv, ok := info.Types[n.Fun]; ok && tv.IsType() {
				return true
			}

			for _, arg := range n.Args {
				facts.capUsed = facts.capUsed || is(arg)
			}

			if selector, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && is(selector.X) {
				facts.capUsed = true
			}
		}

		return true
	})

	facts.transitionPositions = positions

	switch {
	case len(transitions) == 0:
	case len(transitions) > 1:
		facts.unmovedReason = "it has more than one transition, which Go does not move"
	default:
		anchor := transitions[0]

		for !listed[anchor] && enclosing[anchor] != nil {
			anchor = enclosing[anchor]
		}

		if listed[anchor] {
			facts.anchor = anchor
		} else {
			facts.unmovedReason = "its transition is in no statement list the move can be emitted ahead of"
		}
	}

	return facts
}

// stackAppendElementSize is the element's amd64 Go size, or false for one whose size mentions a type parameter.
func stackAppendElementSize(sizes types.Sizes, element types.Type) (size int64, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return sizes.Sizeof(element), true
}

// stackAppendFuncName is a FuncDecl's name as -m prints it: F, T.M or (*T).M.
func stackAppendFuncName(funcDecl *ast.FuncDecl) string {
	name := funcDecl.Name.Name

	if funcDecl.Recv == nil || len(funcDecl.Recv.List) != 1 {
		return name
	}

	if star, ok := funcDecl.Recv.List[0].Type.(*ast.StarExpr); ok {
		return "(*" + types.ExprString(star.X) + ")." + name
	}

	return types.ExprString(funcDecl.Recv.List[0].Type) + "." + name
}

// stackAppendStatuses is one target's verdict on every candidate site, by Go's rules (see the file comment).
func stackAppendStatuses(sites []*appendSite, packageName string, verdicts *appendVerdicts) map[*appendSite]stackAppendStatus {
	statuses := map[*appendSite]stackAppendStatus{}

	if verdicts == nil {
		return statuses
	}

	siteAt := map[string]*appendSite{}
	byCallee := map[string][]*appendSite{}

	// A function literal's append is F's when F is inlined, since the literal is copied with F's body, and is
	// F.funcN's when the literal itself is inlined, so it is listed under both names (every closure of F under one).
	for _, site := range sites {
		siteAt[site.key] = site
		byCallee[site.funcName] = append(byCallee[site.funcName], site)

		if _, ok := site.frame.(*ast.FuncLit); ok {
			byCallee[site.funcName+".func"] = append(byCallee[site.funcName+".func"], site)
		}
	}

	// An inlined copy is reported at its outermost call. -m names a callee of this package bare and one of another
	// package with its package name, and only this package's appends are sites.
	copies := map[*appendSite][]bool{}
	ambiguous := map[*appendSite]bool{}

	for position, reports := range verdicts.direct {
		if siteAt[position] != nil {
			continue
		}

		var callees []string

		for _, name := range verdicts.inlinedAt[position] {
			name = strings.TrimPrefix(name, packageName+".")

			if m := stackAppendClosureName.FindStringSubmatch(name); m != nil {
				name = m[1] + ".func"
			}

			if len(byCallee[name]) > 0 {
				callees = append(callees, name)
			}
		}

		if len(callees) == 1 && len(byCallee[callees[0]]) == 1 {
			only := byCallee[callees[0]][0]
			copies[only] = append(copies[only], reports...)
			continue
		}

		for _, callee := range callees {
			for _, site := range byCallee[callee] {
				ambiguous[site] = true
			}
		}
	}

	for _, site := range sites {
		if !site.candidate {
			continue
		}

		reports := verdicts.direct[site.key]
		moved := site.transition != nil && verdicts.hashCount[site.transitionKey] > 0

		switch {
		case len(reports) == 0:
			statuses[site] = stackAppendAbsent
		case verdicts.hashCount[site.declKey] < 2, ambiguous[site], anyTrue(copies[site]):
			statuses[site] = stackAppendRefused
		case moved:
			statuses[site] = stackAppendQualifyMoved
		case anyTrue(reports):
			statuses[site] = stackAppendRefused
		default:
			statuses[site] = stackAppendQualify
		}
	}

	return statuses
}

func anyTrue(values []bool) bool {
	for _, value := range values {
		if value {
			return true
		}
	}

	return false
}

// selectStackAppendSites unions the targets' verdicts: per variable of a function, the first qualifying site, when
// every target that has a first site agrees on it, and on whether the variable moves, and no target refuses it there.
// A moving variable's selected site is marked moved.
func selectStackAppendSites(sites []*appendSite, perTarget []map[*appendSite]stackAppendStatus) []*appendSite {
	type variableKey struct {
		frame    ast.Node
		variable *types.Var
	}

	ordered := make([]*appendSite, 0, len(sites))

	for _, site := range sites {
		if site.candidate {
			ordered = append(ordered, site)
		}
	}

	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].call.Lparen < ordered[j].call.Lparen })

	chosen := map[variableKey]*appendSite{}
	moves := map[variableKey]bool{}
	vetoed := map[variableKey]bool{}

	for _, statuses := range perTarget {
		firsts := map[variableKey]*appendSite{}

		for _, site := range ordered {
			key := variableKey{site.frame, site.variable}

			if _, found := firsts[key]; !found && (statuses[site] == stackAppendQualify || statuses[site] == stackAppendQualifyMoved) {
				firsts[key] = site
			}
		}

		for key, first := range firsts {
			moved := statuses[first] == stackAppendQualifyMoved

			if previous, found := chosen[key]; found && (previous != first || moves[key] != moved) {
				vetoed[key] = true
			}

			chosen[key] = first
			moves[key] = moved
		}
	}

	var selected []*appendSite

	for key, site := range chosen {
		if vetoed[key] {
			continue
		}

		refused := false

		for _, statuses := range perTarget {
			refused = refused || statuses[site] == stackAppendRefused
		}

		if !refused {
			site.moved = moves[key]
			selected = append(selected, site)
		}
	}

	sort.Slice(selected, func(i, j int) bool { return selected[i].call.Lparen < selected[j].call.Lparen })

	return selected
}

// stackAppendHarvestCommand is one target's harvest invocation: the go tool, its arguments and the environment
// entries the harvest sets over the inherited environment. The harvest runs exactly this, and its cache key is built
// from it, so the two cannot disagree.
type stackAppendHarvestCommand struct {
	goTool string
	args   []string
	env    []string
}

// stackAppendHarvestInherited names the variables the harvest inherits that change what the compiler inlines or proves
// does not escape: the architecture levels (GOAMD64 and its peers), GOEXPERIMENT, and GOFIPS140, which selects the
// crypto sources compiled.
var stackAppendHarvestInherited = []string{"GOAMD64", "GO386", "GOARM", "GOARM64", "GOMIPS", "GOMIPS64", "GOPPC64", "GORISCV64", "GOWASM", "GOEXPERIMENT", "GOFIPS140"}

func newStackAppendHarvestCommand(tests bool, target string, options Options) stackAppendHarvestCommand {
	goos, goarch, _ := strings.Cut(target, "/")
	goTool := "go"

	if options.goRoot != "" {
		if candidate := filepath.Join(options.goRoot, "bin", "go"); fileExists(candidate) || fileExists(candidate+".exe") {
			goTool = candidate
		}
	}

	args := []string{"build"}

	if tests {
		args = []string{"test", "-c"}
	}

	args = append(args, "-trimpath", "-gcflags=-m -d=variablemakehash=vy", "-o", os.DevNull)
	args = append(args, options.loaderBuildFlags()...)
	args = append(args, ".")

	return stackAppendHarvestCommand{
		goTool: goTool,
		args:   args,
		env:    []string{"GOOS=" + goos, "GOARCH=" + goarch, "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOFLAGS=", "GOCACHE=" + probeCacheDirOrExit()},
	}
}

// stackAppendHarvest runs one target's harvest: the compiler's -m output for the package in dir, from `go build`, or
// for its test packages from `go test -c`, and the go command's error. With force it passes -a, which rebuilds the
// package and its dependencies instead of taking them from the probe cache, and so writes every record again.
var stackAppendHarvest = func(dir string, tests bool, target string, options Options, force bool) (string, error) {
	command := newStackAppendHarvestCommand(tests, target, options)
	args := command.args

	if force {
		// -a goes after the subcommand words: "build", or "test -c".
		words := 1

		if tests {
			words = 2
		}

		args = append(append(append([]string{}, args[:words]...), "-a"), args[words:]...)
	}

	// The package's own directory, always: see the file comment.
	cmd := exec.Command(command.goTool, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), command.env...)

	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()

	return output.String(), err
}

// stackAppendHarvests holds every harvest this process has run, by stackAppendHarvestKey (and a forced harvest under
// that key marked -a). A multi-target -stdlib run converts each package once per target, and each pass reads the same
// three harvests, so each runs once.
var (
	stackAppendHarvestsLock sync.Mutex
	stackAppendHarvests     = map[string]*stackAppendHarvestResult{}
)

type stackAppendHarvestResult struct {
	once   sync.Once
	output string
	err    error
}

// stackAppendHarvestKey holds every input that changes the compiler's -m answer for a package: its directory, the
// toolchain (GOROOT and the go tool), the arguments (build or test -c, the -gcflags, the -tags), the environment the
// harvest sets (GOOS, GOARCH, CGO_ENABLED, GOTOOLCHAIN, GOFLAGS) and the inherited variables in
// stackAppendHarvestInherited. A key that missed one would serve one configuration's -m output to another.
func stackAppendHarvestKey(dir string, tests bool, target string, options Options) string {
	command := newStackAppendHarvestCommand(tests, target, options)
	fields := append([]string{dir, options.goRoot, command.goTool}, command.args...)
	fields = append(fields, command.env...)

	for _, name := range stackAppendHarvestInherited {
		fields = append(fields, name+"="+os.Getenv(name))
	}

	return strings.Join(fields, "\x00")
}

// cachedStackAppendHarvest is stackAppendHarvest, run at most once per key and force.
func cachedStackAppendHarvest(dir string, tests bool, target string, options Options, force bool) (string, error) {
	key := stackAppendHarvestKey(dir, tests, target, options)

	if force {
		key += "\x00-a"
	}

	stackAppendHarvestsLock.Lock()
	result := stackAppendHarvests[key]

	if result == nil {
		result = &stackAppendHarvestResult{}
		stackAppendHarvests[key] = result
	}

	stackAppendHarvestsLock.Unlock()

	result.once.Do(func() { result.output, result.err = stackAppendHarvest(dir, tests, target, options, force) })

	return result.output, result.err
}

// The compile units a harvest reports, by the header cmd/go prints above each one's compiler output: "# p" for the
// package a `go build` compiles, "# p [p.test]" for the package with its internal test files, and "# p_test [p.test]"
// for the external test package.
const (
	stackAppendUnitPackage      = "package"
	stackAppendUnitInternalTest = "internal test package"
	stackAppendUnitExternalTest = "external test package"
)

// stackAppendUnitHeader matches cmd/go's header above a compile unit's output, with the test binary it is built for.
var stackAppendUnitHeader = regexp.MustCompile(`^# (\S+)(?: \[(\S+)\.test\])?$`)

// stackAppendExpectedUnits is the compile units a harvest must report: the ones that compile a candidate site. A unit
// the compiler runs on prints the -d=variablemakehash line of every slice local, so a unit that compiles a candidate
// always has output.
func stackAppendExpectedUnits(subset []FileEntry, sites []*appendSite, fset *token.FileSet, tests bool) []string {
	if !tests {
		return []string{stackAppendUnitPackage}
	}

	external := map[string]bool{}

	for _, entry := range subset {
		external[filepath.Base(entry.filePath)] = strings.HasSuffix(entry.file.Name.Name, "_test")
	}

	var units []string

	for _, site := range sites {
		if !site.candidate {
			continue
		}

		unit := stackAppendUnitInternalTest

		if external[filepath.Base(fset.Position(site.call.Pos()).Filename)] {
			unit = stackAppendUnitExternalTest
		}

		if !slices.Contains(units, unit) {
			units = append(units, unit)
		}
	}

	return units
}

// missingStackAppendUnits is the units of want for which output carries no header, so no compiler output.
func missingStackAppendUnits(output string, want []string) []string {
	reported := map[string]bool{}

	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		m := stackAppendUnitHeader.FindStringSubmatch(line)

		switch {
		case m == nil:
		case m[2] == "":
			reported[stackAppendUnitPackage] = true
		case m[1] == m[2]:
			reported[stackAppendUnitInternalTest] = true
		case m[1] == m[2]+"_test":
			reported[stackAppendUnitExternalTest] = true
		}
	}

	var missing []string

	for _, unit := range want {
		if !reported[unit] {
			missing = append(missing, unit)
		}
	}

	return missing
}

// stackAppendBuildsNothing reports a harvest that failed because the target compiles none of the package's files, or
// none but its test files.
func stackAppendBuildsNothing(output string) bool {
	return strings.Contains(output, "build constraints exclude all Go files") || strings.Contains(output, "no non-test Go files")
}

// stackAppendFailure is the first line of a failed harvest's output that is not a unit header.
func stackAppendFailure(output string) string {
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			return line
		}
	}

	return "no output"
}

// stackAppendHarvestRefuse ends the run: a harvest whose answers contradict each other cannot be trusted for any
// hint. Tests replace it.
var stackAppendHarvestRefuse = func(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

// stackAppendHarvestWarned holds each harvest warning printed, so a multi-target run names a package's once.
var stackAppendHarvestWarned sync.Map

func warnStackAppendHarvest(format string, args ...any) {
	message := fmt.Sprintf(format, args...)

	if _, seen := stackAppendHarvestWarned.LoadOrStore(message, true); !seen {
		fmt.Fprintln(os.Stderr, message)
	}
}

// stackAppendHarvestAnswer is the harvest one target contributes, checked against the probe's own invariant: a harvest
// that succeeded reports every unit that compiles a candidate (stackAppendExpectedUnits). cmd/go replays a cached
// compile's output from a "stdout" record kept apart from the compile's own entry, and when that record is missing or
// fails its checksum it replays nothing and still exits 0 (cmd/go/internal/work/buildid.go, showStdout, whose error
// every caller discards); the compile entry keeps hitting, so the record is never written again. Such a target read
// "" and every site it reports lost its hint, silently. So a harvest that is missing a unit, or that failed for any
// reason but a target compiling none of the package's files, runs again with -a, which rewrites the records:
//
//   - a forced harvest that reports what the first did not is used, and the probe cache is named on stderr;
//   - a forced harvest that still reports nothing for the unit is the compiler's own answer (a target that compiles
//     no candidate there), used as is;
//   - a harvest that succeeded from the probe cache but fails with -a refuses the run by name;
//   - a harvest that fails both ways is a package the target cannot build, named on stderr, and contributes nothing.
func stackAppendHarvestAnswer(dir string, tests bool, target string, options Options, units []string) string {
	output, err := cachedStackAppendHarvest(dir, tests, target, options, false)

	if err != nil && stackAppendBuildsNothing(output) {
		return ""
	}

	missing := missingStackAppendUnits(output, units)

	if err == nil && len(missing) == 0 {
		return output
	}

	forced, forcedErr := cachedStackAppendHarvest(dir, tests, target, options, true)
	probeCache := probeCacheDirOrExit()

	switch {
	case err != nil && forcedErr != nil:
		warnStackAppendHarvest("WARNING: the escape probe cannot build %s for %s (%s); its append sites take no hint from that target", dir, target, stackAppendFailure(forced))
		return ""
	case err != nil:
		warnStackAppendHarvest("WARNING: the escape probe's build of %s for %s failed from the probe cache %s (%s) and succeeded with -a: a cached record was bad; recomputed, and the records are rewritten", dir, target, probeCache, stackAppendFailure(output))
		return forced
	case forcedErr != nil:
		stackAppendHarvestRefuse(fmt.Sprintf("the escape probe's build of %s for %s succeeded from the probe cache %s without reporting its %s, and fails with -a (%s): no stack-append hint from that cache can be trusted; clear it or pass -probe-cache <dir>", dir, target, probeCache, strings.Join(missing, " and "), stackAppendFailure(forced)))
		return ""
	}

	if still := missingStackAppendUnits(forced, units); len(still) < len(missing) {
		warnStackAppendHarvest("WARNING: the probe cache %s replayed no compiler output for the %s of %s for %s (a missing or corrupt cached record); recomputed with -a, which rewrote the records", probeCache, strings.Join(missing, " and "), dir, target)
	}

	return forced
}

// collectStackAppendHints decides the package's hinted append sites and the buffers each function declares. The
// test files of a -tests conversion read `go test -c`; every other file reads `go build`.
func collectStackAppendHints(files []FileEntry, fset *token.FileSet, pkg *types.Package, info *types.Info, dir string, options Options) {
	packageStackAppendSites = map[*ast.CallExpr]*stackAppendBuffer{}
	packageStackAppendBuffers = map[ast.Node][]*stackAppendBuffer{}
	packageStackAppendMoves = map[ast.Stmt][]*stackAppendBuffer{}
	packageStackAppendMovesWritten = map[*stackAppendBuffer]bool{}

	if pkg == nil || dir == "" || !stackAppendEnabled(options) {
		return
	}

	for _, tests := range []bool{false, true} {
		var subset []FileEntry

		for _, entry := range files {
			if strings.HasSuffix(entry.filePath, "_test.go") == tests {
				subset = append(subset, entry)
			}
		}

		sites := collectAppendSites(subset, fset, info)
		hasCandidate := false

		for _, site := range sites {
			hasCandidate = hasCandidate || site.candidate
		}

		// A package with no candidate append never runs the compiler.
		if !hasCandidate {
			continue
		}

		var perTarget []map[*appendSite]stackAppendStatus
		var verdicts []*appendVerdicts
		units := stackAppendExpectedUnits(subset, sites, fset, tests)

		for _, target := range stackAppendHarvestTargets {
			output := stackAppendHarvestAnswer(dir, tests, target, options, units)

			if output == "" {
				continue
			}

			targetVerdicts := parseAppendVerdicts(output)
			verdicts = append(verdicts, targetVerdicts)
			perTarget = append(perTarget, stackAppendStatuses(sites, pkg.Name(), targetVerdicts))
		}

		defer reportUnmovedStackAppendTransitions(fset, sites, verdicts)

		for _, site := range selectStackAppendSites(sites, perTarget) {
			buffer := &stackAppendBuffer{variable: site.variable, operand: site.operand, element: site.element, frame: site.frame}
			packageStackAppendSites[site.call] = buffer
			packageStackAppendBuffers[site.frame] = append(packageStackAppendBuffers[site.frame], buffer)

			if !site.moved {
				continue
			}

			packageStackAppendMoves[site.transition] = append(packageStackAppendMoves[site.transition], buffer)
			buffer.moves = true

			// Go's UseBuf: every append of a variable whose capacity is observed grows inside the buffer.
			if site.capUsed {
				buffer.capacityUsed = true

				for _, other := range sites {
					if other.candidate && other.frame == site.frame && other.variable == site.variable {
						packageStackAppendSites[other.call] = buffer
					}
				}
			}
		}
	}
}

// reportUnmovedStackAppendTransitions names, on stderr, each variable whose transition Go logged as a move2heap but the
// converter does not emit, with the reason: its appends then keep the plain growth Go's do not.
func reportUnmovedStackAppendTransitions(fset *token.FileSet, sites []*appendSite, verdicts []*appendVerdicts) {
	reported := map[*types.Var]bool{}

	for _, site := range sites {
		if !site.candidate || reported[site.variable] {
			continue
		}

		moved := false

		for _, other := range sites {
			moved = moved || other.variable == site.variable && other.moved
		}

		if moved {
			continue
		}

		for _, key := range site.transitionKeys {
			logged := false

			for _, target := range verdicts {
				logged = logged || target.hashCount[key] > 0 && target.hashCount[site.declKey] >= 2
			}

			if !logged {
				continue
			}

			reason := site.unmovedReason

			if reason == "" {
				reason = "the targets or an inlined copy disagree on its appends"
			}

			reported[site.variable] = true
			fmt.Fprintf(os.Stderr, "WARNING: Go moves %s to the heap at %s (move2heap), not emitted: %s\n", site.variable.Name(), key, reason)

			break
		}
	}
}

// stackAppendNamesLock guards the buffer names, which the files of a package assign as they emit.
var stackAppendNamesLock sync.Mutex

// stackAppendBufferName is a buffer's C# name: its variable's, as the operand renders, plus StackBufferMarker. The
// marker makes a keyword-named variable's buffer an ordinary name, so its @ is dropped (@out's buffer is outᴷ), as
// AddressPrefix drops it.
//
// The names are unique among the buffers one entry declares. Two Go variables of one function can share a name in
// sibling scopes (strconv's unquote has two `buf`s in separate cases), but their buffers are declared together at the
// entry, where one name twice is CS0128. So the second buffer of a name takes ShadowVarMarker and an ordinal (bufᴷΔ1),
// as a second declaration of a Go name does; an entry with no repeated name keeps the plain names. A literal's buffer
// may share an enclosing function's buffer name: C# lets a lambda's local shadow an enclosing one.
func (v *Visitor) stackAppendBufferName(buffer *stackAppendBuffer) string {
	stackAppendNamesLock.Lock()
	defer stackAppendNamesLock.Unlock()

	if buffer.name == "" {
		used := map[string]int{}

		for _, owned := range packageStackAppendBuffers[buffer.frame] {
			name := strings.TrimPrefix(getSanitizedIdentifier(v.getIdentName(owned.operand)), "@") + StackBufferMarker

			if count := used[name]; count > 0 {
				owned.name = fmt.Sprintf("%s%s%d", name, ShadowVarMarker, count)
			} else {
				owned.name = name
			}

			used[name]++
		}
	}

	return buffer.name
}

// stackAppendBufferPrologue is the declarations a function's entry holds for its buffers, one line each at indent.
func (v *Visitor) stackAppendBufferPrologue(frame ast.Node, indent int) string {
	var prologue strings.Builder

	for _, buffer := range packageStackAppendBuffers[frame] {
		argument := ""

		if buffer.moves {
			argument = "moves: true"
		}

		if buffer.capacityUsed {
			argument = "moves: true, capacityUsed: true"
		}

		fmt.Fprintf(&prologue, "%s%svar %s = new stackAppend<%s>(%s);", v.newline, v.indent(indent), v.stackAppendBufferName(buffer), v.getCSharpTypeName(buffer.element), argument)
	}

	return prologue.String()
}

// reportUnwrittenStackAppendMoves names, on stderr, each variable's move in the file that was not written: its appends
// took the buffer, but nothing copies the slice out of it where Go does, so the converted code keeps the buffer's
// capacity. A body displaced to a hand-owned file is not visited and is named too.
func reportUnwrittenStackAppendMoves(fset *token.FileSet, file *ast.File) {
	stackAppendNamesLock.Lock()
	defer stackAppendNamesLock.Unlock()

	var unwritten []string

	for stmt, buffers := range packageStackAppendMoves {
		if stmt.Pos() < file.Pos() || stmt.Pos() >= file.End() {
			continue
		}

		for _, buffer := range buffers {
			if !packageStackAppendMovesWritten[buffer] {
				unwritten = append(unwritten, fmt.Sprintf("WARNING: move2heap of %s ahead of %s was not written", buffer.variable.Name(), fset.Position(stmt.Pos())))
			}
		}
	}

	sort.Strings(unwritten)

	for _, warning := range unwritten {
		fmt.Fprintln(os.Stderr, warning)
	}
}

// writeStackAppendMove writes Go's `s = move2heap(s)` ahead of the statement where a buffered variable stops being the
// only reference to its backing store (packageStackAppendMoves), one line per variable that escapes there.
func (v *Visitor) writeStackAppendMove(stmt ast.Stmt) {
	for _, buffer := range packageStackAppendMoves[stmt] {
		name := getSanitizedIdentifier(v.getIdentName(buffer.operand))

		stackAppendNamesLock.Lock()
		packageStackAppendMovesWritten[buffer] = true
		stackAppendNamesLock.Unlock()

		v.outputBuilder.WriteString(v.newline)
		v.outputBuilder.WriteString(v.indent(v.indentLevel))
		fmt.Fprintf(v.outputBuilder, "%s = builtin.move2heap(%s, %s);", name, v.stackAppendBufferName(buffer), name)
	}
}

// probeCacheEnv overrides the default probe cache directory; -probe-cache (probeCacheFlag) overrides it in turn.
const probeCacheEnv = "GO2CS_PROBE_CACHE"

// probeCacheFlag is -probe-cache, set by main; empty when the flag was not passed.
var probeCacheFlag string

// resolveProbeCacheDir resolves the probe cache: -probe-cache, else GO2CS_PROBE_CACHE, else go2cs/probe-cache under the
// user cache directory, else a per-user directory under the temporary directory (probeCacheTempFallback). The harvest
// builds the standard library once per target under its own flags (-trimpath, CGO_ENABLED=0, four targets), which no
// ordinary build shares, so those entries are kept out of the user's GOCACHE: they cost a cold run about 175 MB and
// 17 s on a ten-package module and are reused by every later run of any module. Go trims this cache by its own rule
// (entries unused for five days), and deleting the directory is always safe. Go refuses a relative GOCACHE, so the
// result is absolute.
func resolveProbeCacheDir() (string, error) {
	dir := probeCacheFlag

	if dir == "" {
		dir = os.Getenv(probeCacheEnv)
	}

	if dir == "" {
		base, err := os.UserCacheDir()

		if err != nil {
			return probeCacheTempFallback()
		}

		dir = filepath.Join(base, "go2cs", "probe-cache")
	}

	if absolute, err := filepath.Abs(dir); err == nil {
		dir = absolute
	}

	return dir, nil
}

// probeCacheTempFallback is the probe cache when the user has no cache directory (HOME and XDG_CACHE_HOME unset):
// go2cs-probe-cache-<uid> under the temporary directory, created 0700. The temporary directory is shared and, on
// Linux, world-writable, so a fixed name there could be created first by another user and fed to this user's builds
// as GOCACHE; the directory is used only when it is a real directory (not a link), owned by this user, and closed to
// group and others. Anything else, and any system with no user id (Windows), is refused, naming -probe-cache.
func probeCacheTempFallback() (string, error) {
	uid := os.Getuid()

	if uid < 0 {
		return "", fmt.Errorf("no user cache directory for the escape probe's build cache; pass -probe-cache <dir> or set %s", probeCacheEnv)
	}

	dir := filepath.Join(os.TempDir(), fmt.Sprintf("go2cs-probe-cache-%d", uid))

	if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
		return "", fmt.Errorf("cannot create the escape probe's build cache %s: %w; pass -probe-cache <dir> or set %s", dir, err, probeCacheEnv)
	}

	info, err := os.Lstat(dir)

	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 || !probeCacheOwnerIs(info, uid) {
		return "", fmt.Errorf("refusing %s as the escape probe's build cache: it must be a directory owned by this user with mode 0700; pass -probe-cache <dir> or set %s", dir, probeCacheEnv)
	}

	return dir, nil
}

// probeCacheDirOrExit is the GOCACHE of every harvest command, resolved when the command is built rather than at
// start-up, so only a run that would probe can be refused: a mode that converts nothing (the ref-lowering census,
// -test-action build, run or compare) never resolves the cache. The refusal ends the run before the first probe,
// because without a cache every harvest's go command fails, and every target would contribute no hint.
func probeCacheDirOrExit() string {
	dir, err := resolveProbeCacheDir()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	return dir
}

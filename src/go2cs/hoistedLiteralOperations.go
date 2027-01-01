// hoistedLiteralOperations.go - Gbtc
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
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// Go string literals live in RODATA: `return "true"`, `HasPrefix(line, "//go:build")` and
// `counts["build"]++` allocate NOTHING in a Go binary. The converted C# pays a fresh backing
// byte[] at EVERY evaluation, because each literal -> @string materialization copies the u8 span.
// This pass HOISTS each package-unique literal that materializes a VALUE to one
// `private static readonly` field declared immediately above the function that first consumes it,
// so the literal costs at most one allocation per program run — Go's own cost model.
//
// It is a whole-package PRE-pass, not an emission-time decision, for three reasons the design
// (docs/phase4/DESIGN-string-literal-allocation.md §4) pins:
//
//  1. A literal is emitted PRE-BOXED (`static readonly object`) only when EVERY use in the
//     package is an `any` target — a property no forward-only emission walk can know.
//  2. collectMovedInitVars must know, BEFORE any file is emitted, which functions read a hoisted
//     field: a package-level var initializer that transitively reads one would otherwise run as a
//     C# field initializer in UNSPECIFIED cross-part order and could observe `default(@string)`
//     ("") instead of the literal (§4.4's init-order rule).
//  3. Placement is first-USE, which is only defined against the whole package's file order.
//
// Emission is then a pure substitution: convExpr's BasicLit arm renders the field name for any
// node this pass registered, and visitFuncDecl emits the declarations the function owns.
//
// PLAIN LITERALS (owner ruling 2026-10-17). Hoisting is the STANDARD LIBRARY's mode, now the HYBRID (owner
// rulings 2026-10-30, seat #51), and an opt-in for everything else (-hoist-literals). The hybrid keeps a
// healthy-slug literal's field, and every site it would leave as a per-evaluation copy takes the form plain
// mode gives it (consider's fallback). By default a literal in a value slot typed exactly Go
// `string` renders as the bare C# literal, `F("hello")`, the way Go reads: golib's
// `implicit operator @string(string)` converts each C# literal once and shares the result
// (StringLiteralCache.cs), so the slot still costs 0 B per evaluation. Such a literal claims no field,
// so it has no init order and no name, which is why the init, init-reachable and degenerate-slug
// exclusions below do not apply to it. Every slot where a bare C# string would bind the wrong C#
// type keeps a typed form, the cached cast `(@string)"…"` in plain mode (J626) and the field in hoist
// mode: an `any` slot (System.String is the wrong dynamic type), a named string type (no single
// conversion reaches the wrapper, CS0029), an argument of a generic callee (C# would infer T = string),
// an sstring twin (a bare C# string binds the twin's sstring overload through a conversion that
// transcodes on every call, where today's form is a zero-copy view), and a multi-line raw literal
// (`.Raw()` must strip the checkout's CRs). A go/defer argument claims no field either: it moves into
// the thunk's call and takes that call's rule there, or, when it stays an eager argument, renders
// `(@string)"…"` so the capture list infers @string (seat #33, goDeferConstArgs.go). The cached cast
// stands where `"…"u8` built an @string per evaluation (packageCastLits, seat #51). Plain mode claims no
// field anywhere, so a default conversion reads as the Go source does and hoisting is -hoist-literals'
// alone (J626, asked for by the owner).

// packageHoistsLiterals is the literal mode of the package being converted: true is hoist mode, the hybrid,
// false emits plain literals. It is a property of the PACKAGE, never of the invocation (see
// literalsHoistedFor), and each driver sets it beside currentPackageGorootVendored.
var packageHoistsLiterals bool

// literalsHoistedFor decides a package's literal mode. The standard library takes hoist mode, the hybrid (owner
// rulings 2026-10-30: user code calling small standard library functions measured faster against hoisted
// fields): a package is the standard library's when its source is under GOROOT/src (vendored packages
// included), which is the same answer under -stdlib, under -tests (which runs with convertStdLib false and
// re-emits the package's production .cs into the corpus) and in the -tests seed recomputation, so a package's
// production and test passes can never disagree. -hoist-literals opts any other package in.
func literalsHoistedFor(packageDir string, options Options) bool {
	return options.hoistLiterals || stdLibImportPathOf(packageDir, options.goRoot) != ""
}

// packagePlainLits holds every string-literal NODE that renders as a plain C# literal (see the file
// comment). convExpr's BasicLit arm consults it through isPlainStringLiteral.
var packagePlainLits map[*ast.BasicLit]bool

// packageCastLits holds, in plain mode, every string-literal NODE in a value or `any` slot that takes no
// plain form and no field: it renders `(@string)"…"`. StringLiteralCache converts the C# literal once, so
// a value slot costs 0 B per evaluation where `"…"u8` built a fresh @string, and the cast fixes the C# type
// at @string (seat #51, COORD rulings A and B). The sites: an append argument (a bare C# string would bind
// append's ISlice overload with T = System.String); a named string type's composite element, map key or
// field value; every other value slot the bare literal would bind wrongly; and, boxed per evaluation (32 B where
// `(@string)"…"u8` cost 72), an `any` slot no interceptor reaches. Hoist mode takes the cast there only where the
// slug is degenerate or no field may be claimed. A literal spread into append, `append(b, "x"...)`, takes it too, its
// `.ꓸꓸꓸ` projecting the cached @string's bytes, and so do a print or println builtin's argument and a range
// over a literal. An sstring twin's position keeps `"…"u8`, a zero-copy view, and a
// literal with no bare C# form keeps its own. convExpr's BasicLit arm consults it through isCastStringLiteral.
var packageCastLits map[*ast.BasicLit]bool

// packageBoxesBareLiterals reports whether a literal in an any slot of the package renders bare, for go2cs-gen's
// interceptor to box. A hoist-mode package carries the [GoHoistedLiterals] stamp, which turns the generator off, only
// while it reports false (applyHoistedLiteralsStamp).
var packageBoxesBareLiterals bool

// testAssemblyBoxesBareLiterals is packageBoxesBareLiterals over a whole test assembly: every variant of one -tests
// conversion rewrites package_test_info.cs, and each variant's collection resets the package flag, so the stamp is
// decided from the union (convertTestVariants clears it; convertTestVariant accumulates it).
var testAssemblyBoxesBareLiterals bool

// literalFallback is a use's form when its literal does not survive naming as a field.
type literalFallback int

const (
	fallbackCast     literalFallback = iota + 1 // `(@string)"…"`
	fallbackPlain                               // `"…"`, a string slot
	fallbackPlainAny                            // `"…"`, an interceptable any slot
)

// packageGoDeferLits holds, in plain mode, every string literal that is a direct argument of a go/defer
// call, which claims no field (seat #33, goDeferConstArgs.go). The value is whether the literal renders
// as a plain C# literal when it moves into the thunk's call, which is the plain rule of the same literal
// as an ordinary call's argument. A literal that stays an eager argument renders `(@string)"…"` at
// the site, so the capture list infers @string. convExpr's BasicLit arm consults it through
// goDeferArgLiteral.
var packageGoDeferLits map[*ast.BasicLit]bool

// packageHoistedLits maps every string-literal NODE this pass resolved to the package-scoped
// static field that stands in for it. convExpr's BasicLit arm consults it; a node absent here
// renders exactly as it always has.
var packageHoistedLits map[*ast.BasicLit]*hoistedLiteral

// packageHoistedDecls maps each function declaration to the hoisted fields it OWNS — the ones
// whose first package-wide use is inside it. visitFuncDecl writes them into the function-prefix
// builder, which lands them immediately above the function's doc comment.
var packageHoistedDecls map[*ast.FuncDecl][]*hoistedLiteral

// packageHoistLitReaders holds every package function whose body READS a hoisted field. It is the
// extra dependency edge collectMovedInitVars needs: a package-level var initializer that reaches
// one of these transitively must be relocated into the ordered static constructor, which C# runs
// after ALL static field initializers (§4.4).
var packageHoistLitReaders map[*types.Func]bool

// packageHoistedLocalConsts holds every FUNCTION-LOCAL string const this pass hoists (§8 arm C). A
// local `const fnAtoi = "Atoi"` renders as a C# local, materialised on every call (strconv/atoi.cs);
// hoisted, it becomes one `static readonly` field under the const's OWN name (claimHoistedConstFieldName,
// the big-const pattern) that the local copies — an @string struct copy, which allocates nothing. The
// decision is made here, beside Tier C's, so the reading function joins packageHoistLitReaders and a
// package-level initializer that reaches it is relocated exactly as for a hoisted literal (§4.4).
var packageHoistedLocalConsts map[*types.Const]bool

// packageHoistNames maps a literal's Go SOURCE TOKEN to the field the pass claimed for it — the
// production-side map a `-tests` conversion is seeded with (see collectHoistedLiterals).
var packageHoistNames map[string]hoistSeed

// hoistedLiteral is one package-unique string literal hoisted to a static field.
type hoistedLiteral struct {
	token     string        // Go literal SOURCE token text — the dedupe key AND the emitted spelling
	node      *ast.BasicLit // the first-use node, re-rendered for the field initializer
	name      string        // emitted C# field name (slug + HoistedLiteralMarker [+ ordinal])
	owner     *ast.FuncDecl // function whose prefix declares the field (nil = seeded, declared elsewhere)
	anyUses   int           // uses whose target slot is `any`
	valueUses int           // uses whose target slot is a string / named-string type
	preBoxed  bool          // anyUses > 0 && valueUses == 0 -> `static readonly object`
	seeded    bool          // declared by the production conversion (`-tests` pass) — reference only
}

// hoistSeed is one production-side declaration a `-tests` conversion may reference.
type hoistSeed struct {
	name     string
	preBoxed bool
}

// hoistUseKind is the target-slot shape of one use site: a plain value slot (a Go `string` or a
// named type over one) or an `any` slot, which boxes. A literal whose every use is `any` is emitted
// pre-boxed, so its call sites allocate nothing at all.
type hoistUseKind int

const (
	hoistUseValue hoistUseKind = iota
	hoistUseAny
)

// maxHoistSlugLength is the §4.3 budget: identifier-safe words, camelCase-joined, truncated at a
// WORD boundary. Long enough that `goBuildIgnoreDirective` survives, short enough that a sentence
// literal does not become an unreadable identifier.
const maxHoistSlugLength = 24

// minHoistSlugLength is the degenerate-slug floor (§4.2, as amended by §4.10): degenerate = empty
// slug OR a slug of two characters or fewer. A literal whose slug carries no information — a bare
// verb (`"%v"` -> `v`), punctuation only (`"; "` -> nothing), a one- or two-letter word (`"OK"` ->
// `ok`) — is NOT hoisted at all: it stays inline in its Tier-B rendering, where it is still
// readable. Three-character slugs (`"MD4"` -> `md4ˢ`) DO hoist per the user-accepted §4.10
// amendment, which unifies tables where the old ≤3 floor landed mid-function (crypto's
// `Hash.String()` kept `"MD4"u8` inline beside fifteen hoisted siblings). The `strˢN` fallback the
// design mentions therefore exists only as a collision ordinal among HEALTHY slugs, never as a
// naming dump.
const minHoistSlugLength = 3

// collectHoistedLiterals runs the whole-package hoist analysis (see the file comment). It must run
// BEFORE collectMovedInitVars, whose graph consults packageHoistLitReaders.
//
// seed is nil for a production conversion. On the `-tests` path it carries the PRODUCTION
// literal→field map: a seeded literal may only be REFERENCED by the test files (the production
// `.cs` on disk already declares it, and an internal `_test.go` emits into the same package class
// and can sort BEFORE its production owner — the seed, not name luck, is what prevents CS0102).
// Only `_test.go` files may claim a NEW field in that mode, since the production files are not
// re-emitted.
//
// initOrderRelocated says whether this conversion's DRIVER runs collectMovedInitVars, i.e. whether
// a package-level var initializer that reads a hoisted field can be relocated into the ordered
// static constructor (§4.4). processConversion does; the `-tests` variant conversion deliberately
// does NOT (the test project has no package_init.cs emission path, and the internal variant shares
// the production class, which may already own a static ctor — a second one is CS0111). Where the
// relocation is unavailable the ordering hazard is real and was observed: `encoding/pem`'s
// `var pemData = testingKey(…)` is declared 300 lines ABOVE the `testingKey` whose two hoisted
// fields it depends on, so as a plain field initializer it ran `strings.ReplaceAll(s, "", "")` and
// left every "TESTING KEY" in place (TestDecode/TestEncode). So with the relocation unavailable,
// no literal inside a function a package-level initializer can REACH is hoisted at all — those
// sites keep their inline Tier-B rendering, and the same literal still hoists from any other use.
func collectHoistedLiterals(files []FileEntry, pkg *types.Package, info *types.Info, target string, seed map[string]hoistSeed, initOrderRelocated bool) {
	packageHoistedLits = make(map[*ast.BasicLit]*hoistedLiteral)
	packageHoistedDecls = make(map[*ast.FuncDecl][]*hoistedLiteral)
	packageHoistLitReaders = make(map[*types.Func]bool)
	packageHoistNames = make(map[string]hoistSeed)
	packageHoistedLocalConsts = make(map[*types.Const]bool)
	packagePlainLits = make(map[*ast.BasicLit]bool)
	packageBoxesBareLiterals = false
	packageGoDeferLits = make(map[*ast.BasicLit]bool)
	packageCastLits = make(map[*ast.BasicLit]bool)

	pkgPath := ""

	if pkg != nil {
		pkgPath = pkg.Path()
	}

	c := &hoistCollector{
		info:    info,
		pkgPath: pkgPath,
		target:  target,
		seed:    seed,
		byToken: make(map[string]*hoistedLiteral),
		uses:    make(map[*ast.BasicLit]*hoistedLiteral),
		useFunc: make(map[*ast.BasicLit]*ast.FuncDecl),

		fallback: make(map[*ast.BasicLit]literalFallback),
	}

	if !initOrderRelocated {
		c.initReachable = initializerReachableFuncs(files, info)
	}

	// Sequential, sorted-filename order — the same order emission uses, so first-use placement and
	// collision ordinals are reproducible run to run.
	for _, fileEntry := range files {
		// A [module: GoManualConversion] file's emission is redirected to a non-compiled
		// `.cs.auto`, so it must never CLAIM a field (nothing would declare it) — and since its
		// own literals then have no declaration to reference, they simply stay inline. Skipping
		// the file entirely gives both properties at once (§4.4). A Phase-4D compile-excluded
		// test file (emissionExcluded) renders no C# at all and is fenced for the same reason.
		if fileEntry.manualConversion || fileEntry.emissionExcluded {
			continue
		}

		// In seeded (`-tests`) mode only the `_test.go` files are EMITTED; a production file's
		// literal is either already seeded (declared in the production `.cs` on disk) or must stay
		// exactly as that `.cs` renders it — a claim here would declare a field into a file that is
		// never rewritten.
		c.emitted = seed == nil || strings.HasSuffix(strings.ToLower(fileEntry.filePath), "_test.go")

		for _, decl := range fileEntry.file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			// A declaration owned by a manual conversion emits only a placeholder comment (see
			// visitFuncDecl's isManualFuncDecl early return) — it renders no FunctionPrefixMarker,
			// so it can neither declare a field nor reference one from a body that is discarded.
			if isManualFuncDeclInPackage(c.pkgPath, c.target, funcDecl) {
				continue
			}

			// `func init()` runs exactly once by construction — hoisting buys nothing and would
			// move real work into the type initializer. A deterministic AST filter, not a
			// hotness heuristic (§4.2). Reachable from a package-level var initializer with no
			// relocation available (see the initOrderRelocated parameter): a field declared above
			// this function could be read before its own initializer runs, so nothing here hoists.
			// Neither reason touches a PLAIN literal, which declares no field, so those still go plain, in both
			// modes (the hybrid, owner ruling 2026-10-30).
			if (funcDecl.Recv == nil && funcDecl.Name.Name == "init") || c.initReachable[funcDecl] {
				c.plainOnly = true
				c.collectFunc(funcDecl)
				c.collectPlainLocalConsts(funcDecl)
				c.plainOnly = false

				continue
			}

			c.collectFunc(funcDecl)

			if !packageHoistsLiterals {
				c.collectPlainLocalConsts(funcDecl)
				continue
			}

			// Arm C: this function's string consts. Only an EMITTED file may declare the field (a
			// seeded `-tests` pass does not rewrite a production file, whose `.cs` already has them).
			if c.emitted && c.collectLocalConsts(funcDecl) {
				if obj, ok := info.Defs[funcDecl.Name].(*types.Func); ok && obj != nil {
					packageHoistLitReaders[obj] = true
				}
			}
		}

		c.collectPlainPackageVars(fileEntry.file)
	}

	c.assignNames(pkg)

	// Publish only the literals that survived naming (a degenerate slug drops the literal and
	// every one of its uses back to inline rendering).
	for lit, hl := range c.uses {
		if hl.name == "" {
			continue
		}

		packageHoistedLits[lit] = hl
	}

	// A use whose literal claimed no surviving field takes its fallback instead of `"…"u8`: the cached cast
	// (packageCastLits), or, where the slot takes it, the bare literal (packagePlainLits). A bare literal in an
	// any slot is boxed by go2cs-gen's interceptor, so the package can carry no [GoHoistedLiterals] stamp.
	for lit, fallback := range c.fallback {
		if packageHoistedLits[lit] != nil {
			continue
		}

		switch fallback {
		case fallbackCast:
			packageCastLits[lit] = true
		case fallbackPlainAny:
			packageBoxesBareLiterals = true
			fallthrough
		case fallbackPlain:
			packagePlainLits[lit] = true
		}
	}

	for _, hl := range c.ordered {
		if hl.name == "" {
			continue
		}

		// Every field is a member of the package class (a method's body sits there too, hoistClassKey), so
		// every one seeds a `-tests` conversion.
		packageHoistNames[hl.token] = hoistSeed{name: hl.name, preBoxed: hl.preBoxed}

		// owner == nil means the field is SEEDED — declared by the production conversion's own
		// output, which this pass does not re-emit.
		if hl.owner != nil {
			packageHoistedDecls[hl.owner] = append(packageHoistedDecls[hl.owner], hl)
		}
	}

	// Which package functions READ a hoisted field — the input to collectMovedInitVars' rule.
	// Computed from the SURVIVING literals only: a function whose every literal was dropped as
	// degenerate reads no field and must not drag its callers' initializers into the static ctor.
	for lit := range packageHoistedLits {
		funcDecl := c.useFunc[lit]

		if funcDecl == nil {
			continue
		}

		if obj, ok := info.Defs[funcDecl.Name].(*types.Func); ok && obj != nil {
			packageHoistLitReaders[obj] = true
		}
	}
}

type hoistCollector struct {
	info    *types.Info
	pkgPath string
	target  string
	seed    map[string]hoistSeed
	byToken map[string]*hoistedLiteral
	ordered []*hoistedLiteral
	uses    map[*ast.BasicLit]*hoistedLiteral
	useFunc map[*ast.BasicLit]*ast.FuncDecl

	// inferred maps each variable that funcDecl declares without a type in C# (`x := e`, a range variable) to the
	// expression C# infers it from; built for inferredFunc on first use (inferredFrom).
	inferred     map[types.Object]ast.Expr
	inferredFunc *ast.FuncDecl

	// initReachable is non-nil only when the driver cannot relocate an out-of-order package-level
	// initializer; its members are the functions such an initializer can reach, which therefore
	// hoist nothing (see collectHoistedLiterals' initOrderRelocated parameter).
	initReachable map[*ast.FuncDecl]bool

	// per-file walk state: whether this file's literals may CLAIM a field declaration.
	emitted bool

	// plainOnly marks a function whose literals may go plain but may claim no field (see the
	// init and init-reachable arm of collectHoistedLiterals).
	plainOnly bool

	// fallback holds every use's form when its literal does not survive naming as a field: the cached cast
	// `(@string)"…"` (packageCastLits), or the bare literal where its slot takes one (packagePlainLits).
	fallback map[*ast.BasicLit]literalFallback

	// per-function walk state
	funcDecl *ast.FuncDecl
}

// collectLocalConsts registers every string const declared inside funcDecl's body (its function
// literals included: they emit into the same function's prefix) and reports whether it found one. The
// §4.2 exclusions that apply to a const are the function-level ones collectHoistedLiterals already
// applied before calling it (a hand-owned file or function, `func init()`, an init-reachable function
// without relocation); an EMPTY value is not hoisted, since the empty @string already costs 0 B. A
// package-level const is untouched: it is already the constant's own `static readonly` field.
func (c *hoistCollector) collectLocalConsts(funcDecl *ast.FuncDecl) bool {
	found := false

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		genDecl, ok := n.(*ast.GenDecl)

		if !ok || genDecl.Tok != token.CONST {
			return true
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)

			if !ok {
				continue
			}

			for _, name := range valueSpec.Names {
				obj, ok := c.info.Defs[name].(*types.Const)

				if !ok || obj == nil || name.Name == "_" || obj.Val().Kind() != constant.String || constant.StringVal(obj.Val()) == "" {
					continue
				}

				packageHoistedLocalConsts[obj] = true
				found = true
			}
		}

		return true
	})

	return found
}

// collectPlainLocalConsts is arm C's plain-mode counterpart: a function-local const of type `string`
// whose value is a single literal renders as a C# local with a plain initializer,
// `@string fnAtoi = "Atoi";`, and claims no field. A const of a NAMED string type keeps its u8
// initializer (a C# string has no single conversion to the wrapper), and so do a multi-line raw
// literal and a raw-byte literal, for the reasons the file comment gives.
func (c *hoistCollector) collectPlainLocalConsts(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		genDecl, ok := n.(*ast.GenDecl)

		if !ok || genDecl.Tok != token.CONST {
			return true
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)

			if !ok || len(valueSpec.Values) != len(valueSpec.Names) {
				continue
			}

			for i, name := range valueSpec.Names {
				obj, ok := c.info.Defs[name].(*types.Const)
				lit, isLit := valueSpec.Values[i].(*ast.BasicLit)

				if !ok || obj == nil || !isLit || lit.Kind != token.STRING || !isPlainStringSlot(obj.Type()) || !hasBareCSharpForm(lit) {
					continue
				}

				packagePlainLits[lit] = true
			}
		}

		return true
	})
}

// collectPlainPackageVars is plain mode's walk of a file's package-level `var` initializers, which the
// hoist never visits (a package-level initializer runs once): `var greeting = "hello"` and
// `var names = []string{"a", "b"}` read as Go does. A literal there claims no field, so it is
// plain-only; an argument of an inferred generic call keeps today's form by the same plainContext rule
// as in a function body.
func (c *hoistCollector) collectPlainPackageVars(file *ast.File) {
	c.funcDecl = nil
	c.plainOnly = true
	defer func() { c.plainOnly = false }()

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)

		if !ok || genDecl.Tok != token.VAR {
			continue
		}

		var stack []ast.Node

		ast.Inspect(genDecl, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && len(stack) > 0 {
				c.consider(lit, stack)
			}

			stack = append(stack, n)
			return true
		})
	}
}

// compositeElemSlot returns the slot type of a literal that is a composite literal's element, map key,
// map value or struct field value, or nil when it is none of those.
func (c *hoistCollector) compositeElemSlot(lit *ast.BasicLit, stack []ast.Node) types.Type {
	if len(stack) == 0 {
		return nil
	}

	var composite *ast.CompositeLit
	isKey := false

	switch parent := stack[len(stack)-1].(type) {
	case *ast.CompositeLit:
		composite = parent
	case *ast.KeyValueExpr:
		if len(stack) < 2 {
			return nil
		}

		composite, _ = stack[len(stack)-2].(*ast.CompositeLit)
		isKey = parent.Key == lit

		if composite != nil {
			if fields, ok := c.compositeUnder(composite).(*types.Struct); ok {
				name, ok := parent.Key.(*ast.Ident)

				if !ok || isKey {
					return nil
				}

				for i := range fields.NumFields() {
					if fields.Field(i).Name() == name.Name {
						return fields.Field(i).Type()
					}
				}

				return nil
			}
		}
	}

	if composite == nil {
		return nil
	}

	switch under := c.compositeUnder(composite).(type) {
	case *types.Slice:
		return under.Elem()
	case *types.Array:
		return under.Elem()
	case *types.Map:
		if isKey {
			return under.Key()
		}

		return under.Elem()
	case *types.Struct:
		if idx := exprIndexOf(composite.Elts, lit); idx >= 0 && idx < under.NumFields() {
			return under.Field(idx).Type()
		}
	}

	return nil
}

// initializerReachableFuncs returns every package function a package-level `var` initializer can
// reach — directly in its RHS (function literals included, exactly as Go's own initialization-order
// analysis counts them) or transitively through another package function. Built over the FULL file
// set including manual conversions: this is Go semantics, not emission. Mirrors the reference walk
// collectMovedInitVars performs; kept separate because that pass answers a different question (which
// VARS must move) and does not run on the `-tests` path at all.
func initializerReachableFuncs(files []FileEntry, info *types.Info) map[*ast.FuncDecl]bool {
	declOf := map[*types.Func]*ast.FuncDecl{}
	callees := map[*types.Func]map[*types.Func]bool{}

	collectFuncRefs := func(node ast.Node, out map[*types.Func]bool) {
		ast.Inspect(node, func(n ast.Node) bool {
			if ident, ok := n.(*ast.Ident); ok {
				if fn, ok := info.Uses[ident].(*types.Func); ok {
					out[fn] = true
				}
			}

			return true
		})
	}

	for _, fileEntry := range files {
		for _, decl := range fileEntry.file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			fn, ok := info.Defs[funcDecl.Name].(*types.Func)

			if !ok || fn == nil {
				continue
			}

			declOf[fn] = funcDecl
			refs := map[*types.Func]bool{}
			collectFuncRefs(funcDecl.Body, refs)
			callees[fn] = refs
		}
	}

	var queue []*types.Func
	seen := map[*types.Func]bool{}

	for _, fileEntry := range files {
		for _, decl := range fileEntry.file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)

			if !ok || genDecl.Tok != token.VAR {
				continue
			}

			for _, spec := range genDecl.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)

				if !ok {
					continue
				}

				for _, value := range valueSpec.Values {
					roots := map[*types.Func]bool{}
					collectFuncRefs(value, roots)

					for fn := range roots {
						if !seen[fn] {
							seen[fn] = true
							queue = append(queue, fn)
						}
					}
				}
			}
		}
	}

	reachable := map[*ast.FuncDecl]bool{}

	for len(queue) > 0 {
		fn := queue[len(queue)-1]
		queue = queue[:len(queue)-1]

		if funcDecl := declOf[fn]; funcDecl != nil {
			reachable[funcDecl] = true
		}

		for callee := range callees[fn] {
			if !seen[callee] {
				seen[callee] = true
				queue = append(queue, callee)
			}
		}
	}

	return reachable
}

func (c *hoistCollector) collectFunc(funcDecl *ast.FuncDecl) {
	c.funcDecl = funcDecl

	var stack []ast.Node

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			c.consider(lit, stack)
		}

		stack = append(stack, n)
		return true
	})
}

// consider registers lit when its context materializes a VALUE that a shared static field can
// stand in for. Every §4.2 exclusion is applied here.
func (c *hoistCollector) consider(lit *ast.BasicLit, stack []ast.Node) {
	value, err := strconv.Unquote(lit.Value)

	if err != nil {
		return // unparsable token — leave it exactly as it renders today
	}

	// A raw-byte-escape literal takes the byte-array-backed @string path, not the u8 span (§4.2), and
	// has no plain form either: a C# literal cannot hold its bytes.
	if !strings.HasPrefix(lit.Value, "`") && stringLiteralNeedsByteArray(lit.Value) {
		return
	}

	kind, slot, ok := c.hoistTarget(lit, stack)

	if !ok {
		// Both modes (hoist mode is the hybrid, owner ruling 2026-10-30): a literal spread into append, `append(b, "x"...)`: the spread projects an @string's
		// bytes, and the cached cast makes that @string once per literal (convExprList wraps it).
		// The same for a print or println builtin's argument (golib's overload set takes the @string) and for
		// a range over a literal, which enumerates an @string.
		if c.isAppendSpreadArg(lit, stack) || c.isPrintArg(lit, stack) || isRangeOverLiteral(lit, stack) {
			if value != "" && hasBareCSharpForm(lit) {
				packageCastLits[lit] = true
			}

			return
		}

		// Both modes also reach a composite ELEMENT (or key, or field value) and an append argument,
		// which the hoist excludes (Tier B, and a builtin): the composite's own type, or the appended
		// slice's element type, fixes the slot's C# type. An exact `string` slot of a composite takes the
		// bare literal. Every other string slot there takes the cached cast (a bare C# string would bind
		// append's ISlice overload, and reaches a named string type through no single conversion), and an
		// `any` slot takes the pre-boxed field below.
		if slot = c.compositeElemSlot(lit, stack); slot == nil {
			slot = c.appendElemSlot(lit, stack)
		} else if isPlainStringSlot(slot) && hasBareCSharpForm(lit) {
			packagePlainLits[lit] = true
			return
		}

		if kind, ok = c.classifyTarget(slot); !ok || !hasBareCSharpForm(lit) {
			return
		}

		if kind == hoistUseValue {
			if value != "" {
				packageCastLits[lit] = true
			}

			return
		}
	}

	// Plain mode, a go/defer call's argument: no field. It moves into the thunk's call when that form
	// applies (goDeferConstArgs.go), where it takes an ordinary argument's plain rule, recorded here; an
	// argument that stays eager renders `(@string)"…"` at the site.
	if !packageHoistsLiterals && isGoDeferArg(lit, stack) && hasBareCSharpForm(lit) {
		packageGoDeferLits[lit] = kind == hoistUseValue && isPlainStringSlot(slot) && c.plainContextAs(lit, stack, false) ||
			kind == hoistUseAny && c.interceptableAnyArgAs(lit, stack, false)

		return
	}

	// A FORMAT position claims no field in either mode: a format string slugs badly (`"%v"` -> `vˢ`, `"invalid %s
	// at %d"` -> `invalidSAtD`). Bound to an exact `string` parameter it takes the bare literal; an sstring twin's
	// keeps `"…"u8`, the zero-copy view; any other (a hoist-mode go/defer argument) takes the cached cast.
	if c.isFormatPositionArg(lit, stack) {
		switch {
		case kind == hoistUseValue && isPlainStringSlot(slot) && hasBareCSharpForm(lit) && c.plainContext(lit, stack):
			packagePlainLits[lit] = true
		case value != "" && hasBareCSharpForm(lit) && !c.atSStringTwinPosition(lit, stack):
			packageCastLits[lit] = true
		}

		return
	}

	// A value slot typed exactly `string` takes the bare C# literal. Plain mode claims no field for it; hoist mode
	// keeps a healthy slug's field and takes the bare literal where the slug is degenerate (the fallback). The empty
	// literal goes plain in plain mode; it reads as Go does and converts to the zero @string.
	plainSlot := kind == hoistUseValue && isPlainStringSlot(slot) && hasBareCSharpForm(lit) && c.plainContext(lit, stack)

	// An `any` slot: the argument of a call go2cs-gen's LiteralInterceptorGenerator can intercept takes the bare C#
	// literal too, and the generated interceptor writes a cached, pre-boxed Go string into the slot. The same
	// bare-form predicate as the string slot, so the any slot admits no literal the string slot refuses. Every other
	// any slot keeps the pre-boxed field.
	plainAnySlot := kind == hoistUseAny && hasBareCSharpForm(lit) && c.interceptableAnyArg(lit, stack)

	if (plainSlot || plainAnySlot) && (!packageHoistsLiterals || c.plainOnly) {
		packagePlainLits[lit] = true
		packageBoxesBareLiterals = packageBoxesBareLiterals || plainAnySlot

		return
	}

	// Plain mode claims no field (owner's request, J626): every other slot takes the cached cast where it stands,
	// `any i = (@string)"hey"`, as a literal whose words name nothing always did. An sstring twin's position keeps
	// `"…"u8`, and the empty literal and one with no bare C# form keep their own.
	if !packageHoistsLiterals {
		if value != "" && hasBareCSharpForm(lit) && !c.atSStringTwinPosition(lit, stack) {
			packageCastLits[lit] = true
		}

		return
	}

	// Every use below that ends without a surviving field takes its fallback: the bare literal where the slot takes
	// one, else the cached cast, except at an sstring twin's position, where `"…"u8` is already a zero-copy view.
	// Hoist mode leaves the empty literal's `""u8`, which allocates nothing.
	switch {
	case value == "" || !hasBareCSharpForm(lit):
	case plainSlot:
		c.fallback[lit] = fallbackPlain
	case plainAnySlot:
		c.fallback[lit] = fallbackPlainAny
	case !c.atSStringTwinPosition(lit, stack):
		c.fallback[lit] = fallbackCast
	}

	// The empty literal already costs 0 B (ToArray() of an empty span returns Array.Empty). A
	// plain-only function claims no field (see collectHoistedLiterals).
	if value == "" || c.plainOnly {
		return
	}

	// A field is a private member of the class its owner is emitted into: the package class for a
	// function, and for a method its receiver type's holder (methodHolder.go). So a literal has one
	// field in each class that uses it, each declared above that class's first use. A seeded field is
	// the production package class's, which every class of a `-tests` unit reads by its simple name.
	_, isSeeded := c.seed[lit.Value]
	key := hoistClassKey(c.info, c.funcDecl, isSeeded) + lit.Value
	hl := c.byToken[key]

	if hl == nil {
		if seeded, isSeeded := c.seed[lit.Value]; isSeeded {
			// Already declared by the production conversion — REFERENCE only (owner nil), with
			// the production field's TYPE, which this pass cannot change.
			hl = &hoistedLiteral{token: lit.Value, node: lit, name: seeded.name, preBoxed: seeded.preBoxed, seeded: true}
		} else if !c.emitted {
			return // a non-emitted file cannot declare the field its own use would need
		} else {
			hl = &hoistedLiteral{token: lit.Value, node: lit, owner: c.funcDecl}
		}

		c.byToken[key] = hl
		c.ordered = append(c.ordered, hl)
	}

	// A SEEDED field the production pass emitted PRE-BOXED is an `object`; a value slot needs an
	// @string, so that use keeps its inline rendering. (Cannot arise for a literal this pass owns:
	// preBoxed is derived from its complete use set.)
	if hl.seeded && hl.preBoxed && kind == hoistUseValue {
		return
	}

	if kind == hoistUseAny {
		hl.anyUses++
	} else {
		hl.valueUses++
	}

	c.uses[lit] = hl
	c.useFunc[lit] = c.funcDecl
}

// hoistTarget classifies lit's immediate context and reports the target-slot kind, or ok=false
// when the site is one §4.2 excludes. The classification is by IMMEDIATE PARENT, which is what
// makes the composite-literal exclusion exact: a literal that is a call ARGUMENT inside a
// composite (`[]error{fmt.Errorf("x")}`) still qualifies, while a composite ELEMENT does not.
// Everything not listed here — comparison and concat operands, switch-case values, composite
// elements and keys, struct tags, index expressions over a non-map — is excluded by falling
// through.
func (c *hoistCollector) hoistTarget(lit *ast.BasicLit, stack []ast.Node) (hoistUseKind, types.Type, bool) {
	if len(stack) == 0 {
		return 0, nil, false
	}

	parent := stack[len(stack)-1]

	switch p := parent.(type) {
	case *ast.ReturnStmt:
		idx := exprIndexOf(p.Results, lit)
		sig := c.enclosingSignature(stack)

		if idx < 0 || sig == nil || sig.Results() == nil || len(p.Results) != sig.Results().Len() {
			return 0, nil, false
		}

		return c.targetOf(sig.Results().At(idx).Type())

	case *ast.AssignStmt:
		// `s += "…"` is a CONCAT in assignment clothing and is excluded with the other concat
		// operands (§4.2): golib's `operator +(@string, ReadOnlySpan<byte>)` already consumes the
		// span without materializing it.
		if p.Tok != token.ASSIGN && p.Tok != token.DEFINE {
			return 0, nil, false
		}

		idx := exprIndexOf(p.Rhs, lit)

		if idx < 0 || len(p.Lhs) != len(p.Rhs) {
			return 0, nil, false
		}

		return c.targetOf(c.info.TypeOf(p.Lhs[idx]))

	case *ast.ValueSpec:
		// A CONST spec's value is emitted as the constant's own `static readonly` field — there is
		// nothing to hoist it to, and doing so would just rename the declaration.
		for i := len(stack) - 1; i >= 0; i-- {
			if genDecl, ok := stack[i].(*ast.GenDecl); ok {
				if genDecl.Tok == token.CONST {
					return 0, nil, false
				}

				break
			}
		}

		idx := exprIndexOf(p.Values, lit)

		if idx < 0 || len(p.Names) != len(p.Values) {
			return 0, nil, false
		}

		if p.Type != nil {
			return c.targetOf(c.info.TypeOf(p.Type))
		}

		if obj := c.info.Defs[p.Names[idx]]; obj != nil {
			return c.targetOf(obj.Type())
		}

		return 0, nil, false

	case *ast.SendStmt:
		if p.Value != lit {
			return 0, nil, false
		}

		chanType, ok := c.typeUnder(c.info.TypeOf(p.Chan)).(*types.Chan)

		if !ok {
			return 0, nil, false
		}

		return c.targetOf(chanType.Elem())

	case *ast.IndexExpr:
		// A standalone map-index key (`counts["build"]++`, `m["k"] = v`, `x := m["k"]`) rebuilds
		// the key @string on every evaluation.
		if p.Index != lit {
			return 0, nil, false
		}

		mapType, ok := c.typeUnder(c.info.TypeOf(p.X)).(*types.Map)

		if !ok {
			return 0, nil, false
		}

		return c.targetOf(mapType.Key())

	case *ast.CallExpr:
		return c.callArgTarget(p, lit)
	}

	return 0, nil, false
}

func (c *hoistCollector) callArgTarget(call *ast.CallExpr, lit *ast.BasicLit) (hoistUseKind, types.Type, bool) {
	idx := exprIndexOf(call.Args, lit)

	// A SPREAD call (`append(b, "x"...)`) renders its arguments through the ellipsis machinery,
	// which wraps a literal in its own `((@string)…)ꓸꓸꓸ` form — leave the whole call alone.
	if idx < 0 || call.Ellipsis.IsValid() {
		return 0, nil, false
	}

	// A UNIVERSE BUILTIN is not an ordinary call: go/types records a call-site-specific signature
	// for it (so `panic("…")` reads as an `any` parameter), but the converter emits each builtin
	// through its own special path — `panic` deliberately keeps the bare interned literal (zero
	// cost until a panic actually fires), `print`/`println` take a golib overload set, and
	// `[]byte("…")`/`copy` must materialize fresh storage. None of them hoist.
	if callIsUniverseBuiltin(c.info, call.Fun) {
		return 0, nil, false
	}

	// A CONVERSION, not a call. `[]byte("x")` / `[]rune("x")` must materialize FRESH mutable
	// storage and already emit the single mandatory allocation; only a named type whose underlying
	// is `string` re-materializes the same shared value through the wrapper's ctor (§4.2).
	if tv, ok := c.info.Types[call.Fun]; ok && tv.IsType() {
		named, isNamed := types.Unalias(c.info.TypeOf(call)).(*types.Named)

		if !isNamed {
			return 0, nil, false
		}

		if basic, isBasic := named.Underlying().(*types.Basic); !isBasic || basic.Kind() != types.String {
			return 0, nil, false
		}

		return hoistUseValue, c.info.TypeOf(call), true
	}

	sig, ok := c.typeUnder(c.info.TypeOf(call.Fun)).(*types.Signature)

	if !ok {
		return 0, nil, false
	}

	params := sig.Params()

	if params == nil {
		return 0, nil, false
	}

	var target types.Type

	if sig.Variadic() && idx >= params.Len()-1 {
		slice, isSlice := params.At(params.Len() - 1).Type().(*types.Slice)

		if !isSlice {
			return 0, nil, false
		}

		target = slice.Elem()
	} else if idx < params.Len() {
		target = params.At(idx).Type()
	} else {
		return 0, nil, false
	}

	return c.targetOf(target)
}

// isFormatPosition reports whether argument idx of call is a FORMAT position, recognised structurally: a
// variadic function whose name ends in `f`, with a `string` parameter immediately before the variadic. That
// covers fmt/log/testing's whole *f family and any user wrapper shaped like one.
func isFormatPosition(call *ast.CallExpr, idx int, sig *types.Signature) bool {
	params := sig.Params()

	if !sig.Variadic() || params.Len() < 2 || idx != params.Len()-2 || !callFuncNameEndsWithF(call.Fun) {
		return false
	}

	basic, isBasic := params.At(idx).Type().Underlying().(*types.Basic)

	return isBasic && basic.Kind() == types.String
}

// isFormatPositionArg reports whether lit is a call argument in a format position (isFormatPosition).
func (c *hoistCollector) isFormatPositionArg(lit *ast.BasicLit, stack []ast.Node) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok || call.Ellipsis.IsValid() || callIsUniverseBuiltin(c.info, call.Fun) {
		return false
	}

	sig, ok := c.typeUnder(c.info.TypeOf(call.Fun)).(*types.Signature)

	return ok && isFormatPosition(call, exprIndexOf(call.Args, lit), sig)
}

// atSStringTwinPosition reports whether lit is the argument of a twinned `string` parameter of an sstring
// twin, where `"…"u8` binds the twin's zero-copy view (sstringTwinOperations.go).
func (c *hoistCollector) atSStringTwinPosition(lit *ast.BasicLit, stack []ast.Node) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok {
		return false
	}

	idx := exprIndexOf(call.Args, lit)

	for _, twinned := range sstringTwinIndices(calleeFunc(c.info, call)) {
		if twinned == idx {
			return true
		}
	}

	return false
}

// appendElemSlot returns the element type of the slice a literal is appended to, `append(s, "x")`, or nil
// when the literal is no such argument (a spread `append(b, "x"...)` keeps the ellipsis machinery's form).
func (c *hoistCollector) appendElemSlot(lit *ast.BasicLit, stack []ast.Node) types.Type {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok || call.Ellipsis.IsValid() || exprIndexOf(call.Args, lit) < 1 {
		return nil
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok {
		return nil
	}

	if builtin, isBuiltin := c.info.Uses[ident].(*types.Builtin); !isBuiltin || builtin.Name() != "append" {
		return nil
	}

	if slice, isSlice := c.typeUnder(c.info.TypeOf(call.Args[0])).(*types.Slice); isSlice {
		return slice.Elem()
	}

	return nil
}

// isAppendSpreadArg reports whether lit is the spread argument of append, `append(b, "x"...)`.
func (c *hoistCollector) isAppendSpreadArg(lit *ast.BasicLit, stack []ast.Node) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok || !call.Ellipsis.IsValid() || len(call.Args) != 2 || call.Args[1] != lit {
		return false
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok {
		return false
	}

	builtin, isBuiltin := c.info.Uses[ident].(*types.Builtin)

	return isBuiltin && builtin.Name() == "append"
}

// isPrintArg reports whether lit is an argument of the print or println builtin.
func (c *hoistCollector) isPrintArg(lit *ast.BasicLit, stack []ast.Node) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok || exprIndexOf(call.Args, lit) < 0 {
		return false
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok {
		return false
	}

	builtin, isBuiltin := c.info.Uses[ident].(*types.Builtin)

	return isBuiltin && (builtin.Name() == "print" || builtin.Name() == "println")
}

// isRangeOverLiteral reports whether lit is the operand of a range statement, `for _, c := range "x"`.
func isRangeOverLiteral(lit *ast.BasicLit, stack []ast.Node) bool {
	rangeStmt, ok := stack[len(stack)-1].(*ast.RangeStmt)

	return ok && rangeStmt.X == lit
}

// classifyTarget maps a target slot's type to the hoist kind. Only two slots qualify: a Go
// `string` (or a named type over one — the wrapper converts implicitly from @string) and the
// EMPTY interface. A NON-empty interface is excluded on purpose: its value needs an adapter, not
// an @string; a type PARAMETER is excluded because its instantiation, not the slot, decides.
func (c *hoistCollector) classifyTarget(t types.Type) (hoistUseKind, bool) {
	if t == nil {
		return 0, false
	}

	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return 0, false
	}

	if isEmptyInterfaceTarget(t) {
		return hoistUseAny, true
	}

	if isIface, _ := isInterface(t); isIface {
		return 0, false
	}

	if basic, ok := t.Underlying().(*types.Basic); ok && basic.Kind() == types.String {
		return hoistUseValue, true
	}

	return 0, false
}

// targetOf classifies a slot (classifyTarget) and also reports its type, which plain mode reads.
func (c *hoistCollector) targetOf(t types.Type) (hoistUseKind, types.Type, bool) {
	kind, ok := c.classifyTarget(t)
	return kind, t, ok
}

// isPlainStringSlot reports whether a slot is typed exactly Go `string`, the one slot a bare C#
// string literal reaches in a single conversion. A named string type is not: its wrapper converts
// from @string and from a u8 span, never from a C# string (CS0029).
func isPlainStringSlot(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := types.Unalias(t).(*types.Basic)

	return ok && (basic.Kind() == types.String || basic.Kind() == types.UntypedString)
}

// hasBareCSharpForm reports whether a literal can render as a bare C# literal: the one predicate every plain
// arm shares (a `string` slot, a composite element, a function-local constant and an interceptable `any`
// slot). A raw-byte literal (stringLiteralNeedsByteArray) has none, since a C# literal cannot hold bytes that
// are not valid UTF-8, and neither does a multi-line raw literal (plainLiteralForm).
func hasBareCSharpForm(lit *ast.BasicLit) bool {
	return (strings.HasPrefix(lit.Value, "`") || !stringLiteralNeedsByteArray(lit.Value)) && plainLiteralForm(lit)
}

// interceptableAnyArg reports whether the call an `any`-slot literal is an argument of is one
// go2cs-gen's LiteralInterceptorGenerator intercepts: an ordinary invocation of a non-generic function or
// method, which the generator can resolve. These shapes are not:
//   - a go/defer argument, which reaches the callee through the capture list's inferred type arguments;
//   - a func value, whose C# call is a delegate Invoke, which no interceptor can replace;
//   - a generic function or method, or a method of a generic type, a generic interface's included: its
//     interceptor would itself have to be generic, which is deferred;
//   - a method the generator cannot resolve because what the call binds is GENERATED in the same compilation,
//     and every generator reads the same input compilation, so none sees another's output: a method of a
//     non-interface type declared in this package (go2cs-gen's RecvGenerator writes its pointer-receiver
//     forwarders here, so `p.Info("x")` binds to a ж<T> overload the interceptor generator cannot see), a
//     promoted method (the forwarder is generated on the embedding type), and a method whose receiver is not a
//     plain identifier (a field reached through a pointer is a generated ref property), or is one whose C# type is
//     inferred from such a member (`logger := a.Log`, see readsGeneratedMember);
//   - a method of a type parameter that has a shape witness, whose C# call is a static member of the witness type
//     (`TΔlogger.Logf(x, …)`), a type parameter itself.
//
// Each keeps the pre-boxed field. A method expression (`T.M(x, "s")`) is excluded with them. A function call
// whose OTHER arguments use generated members still binds once all generators have run, and the generator
// resolves it from its one-member method group.
func (c *hoistCollector) interceptableAnyArg(lit *ast.BasicLit, stack []ast.Node) bool {
	return c.interceptableAnyArgAs(lit, stack, true)
}

// interceptableAnyArgAs is interceptableAnyArg with the go/defer exclusion optional: false asks how the
// literal would render as an ordinary call's argument, which a go/defer constant that moves into the
// thunk's call is (seat #33).
func (c *hoistCollector) interceptableAnyArgAs(lit *ast.BasicLit, stack []ast.Node, excludeGoDefer bool) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok {
		return false
	}

	if excludeGoDefer && isGoDeferArg(lit, stack) {
		return false
	}

	fn := calleeFunc(c.info, call)

	if fn == nil {
		return false
	}

	sig, ok := fn.Origin().Type().(*types.Signature)

	if !ok || sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0 {
		return false
	}

	recv := sig.Recv()

	if recv == nil {
		return true
	}

	sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !isSel {
		return false
	}

	selection := c.info.Selections[sel]

	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) > 1 {
		return false
	}

	if _, isIdent := ast.Unparen(sel.X).(*ast.Ident); !isIdent || c.readsGeneratedMember(sel.X) || c.calledThroughWitness(sel.X) {
		return false
	}

	if isIface, _ := isInterface(recv.Type()); isIface {
		// A method of an instantiated generic interface (`var l Limiter[any]; l.When("x")`) is a method of a
		// generic type, as `b.Note` on a Box[T] is, though its signature carries no receiver type parameters: the
		// interface's own type parameters are on the receiver type. That holds when a non-generic interface embeds
		// the instantiation too, since the method's receiver is the interface that declares it.
		named, isNamed := types.Unalias(recv.Type()).(*types.Named)

		if !isNamed {
			// An interface literal is lifted to a declaration of its own, and inside a generic function that
			// declaration is generic exactly when the literal mentions the function's type parameters
			// (`interface{ M(v any, t T) int }` becomes `anonT_x<T>`), so its method is a method of a generic type.
			return len(liftCapturedTypeParams(recv.Type())) == 0
		}

		return named.TypeParams().Len() == 0
	}

	return fn.Pkg() != nil && fn.Pkg().Path() != c.pkgPath
}

// calledThroughWitness reports whether a method call on expr goes through a shape witness: expr is of a type parameter
// that the current function, or its receiver's type, has a witness for (shapeWitness.go).
func (c *hoistCollector) calledThroughWitness(expr ast.Expr) bool {
	tp, ok := types.Unalias(c.info.TypeOf(expr)).(*types.TypeParam)

	if !ok || c.funcDecl == nil {
		return false
	}

	fn, ok := c.info.Defs[c.funcDecl.Name].(*types.Func)

	if !ok {
		return false
	}

	var owner types.Object = fn

	if sig := fn.Type().(*types.Signature); sig.RecvTypeParams().Len() > 0 {
		named := shapeWitnessReceiverNamed(sig.Recv().Type())

		if named == nil {
			return false
		}

		owner = named
	}

	return shapeWitnessed(owner, tp.Index())
}

// readsGeneratedMember reports whether the C# type of expr is known only once go2cs-gen has run: it is, or is inferred
// from, a field read through a box or a promoted member, which are generated. A variable declared from one
// (`var logger = a.Log;`) has no type yet for the interceptor generator, so no call on it can be resolved there.
func (c *hoistCollector) readsGeneratedMember(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		source := c.inferredFrom(c.info.Uses[e])
		return source != nil && c.readsGeneratedMember(source)
	case *ast.SelectorExpr:
		selection := c.info.Selections[e]

		if selection == nil {
			return false // a package's own member, `pkg.Name`
		}

		if selection.Kind() == types.FieldVal && c.readsThroughBox(e.X) || len(selection.Index()) > 1 && c.declaresPromotions(selection.Recv()) {
			return true
		}

		return c.readsGeneratedMember(e.X)
	case *ast.CallExpr:
		if tv, ok := c.info.Types[e.Fun]; ok && tv.IsType() {
			return false // a conversion names its type
		}

		// C# infers the type arguments of a generic call from its arguments, unless they are written.
		if fn := calleeFunc(c.info, e); fn != nil {
			if sig, ok := fn.Origin().Type().(*types.Signature); ok && sig.TypeParams().Len() > 0 {
				if !isExplicitInstantiation(e.Fun) && slices.ContainsFunc(e.Args, c.readsGeneratedMember) {
					return true
				}
			}
		}

		return c.readsGeneratedMember(e.Fun)
	case *ast.IndexExpr:
		return c.readsGeneratedMember(e.X)
	case *ast.IndexListExpr:
		return c.readsGeneratedMember(e.X)
	case *ast.SliceExpr:
		return c.readsGeneratedMember(e.X)
	case *ast.StarExpr:
		return c.readsGeneratedMember(e.X)
	case *ast.UnaryExpr:
		return c.readsGeneratedMember(e.X)
	case *ast.BinaryExpr:
		return c.readsGeneratedMember(e.X) || c.readsGeneratedMember(e.Y)
	}

	return false
}

// readsThroughBox reports whether a field of expr is read through its ж<T> box, a ref property that go2cs-gen writes for
// a named struct. The function's own pointer receiver and parameters are not: C# names the struct itself by them
// (exprIsDerefAliasedPointer). Nor is an anonymous struct's pointer, which has no such properties (`p.Value.X`).
func (c *hoistCollector) readsThroughBox(expr ast.Expr) bool {
	ptr, isPtr := c.info.TypeOf(expr).Underlying().(*types.Pointer)

	if !isPtr {
		return false
	}

	if _, isAnonymous := types.Unalias(ptr.Elem()).(*types.Struct); isAnonymous {
		return false
	}

	ident, isIdent := ast.Unparen(expr).(*ast.Ident)

	if !isIdent {
		return true
	}

	fn, isFunc := c.info.Defs[c.funcDecl.Name].(*types.Func)

	if !isFunc {
		return true
	}

	sig, obj := fn.Signature(), c.info.Uses[ident]

	if recv := sig.Recv(); recv != nil && obj == recv {
		return false
	}

	for param := range sig.Params().Variables() {
		if obj == param {
			return false
		}
	}

	return true
}

// declaresPromotions reports whether t's promoted members are generated in this compilation: t is this package's type
// or has no name. Another package's are in its assembly already, where the interceptor generator sees them.
func (c *hoistCollector) declaresPromotions(t types.Type) bool {
	if ptr, isPtr := types.Unalias(t).(*types.Pointer); isPtr {
		t = ptr.Elem()
	}

	named, isNamed := types.Unalias(t).(*types.Named)

	return !isNamed || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() == c.pkgPath
}

// isExplicitInstantiation reports whether a call's function has its type arguments written: `F[int](x)`.
func isExplicitInstantiation(fun ast.Expr) bool {
	switch ast.Unparen(fun).(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		return true
	}

	return false
}

// inferredFrom returns the expression that a variable of the current function takes its C# type from, `var x = e;` or
// a foreach variable, or nil when its declaration names the type (a parameter, `var x T`, a type switch's variable).
func (c *hoistCollector) inferredFrom(obj types.Object) ast.Expr {
	if obj == nil || c.funcDecl == nil || c.funcDecl.Body == nil {
		return nil
	}

	if c.inferredFunc != c.funcDecl {
		c.inferredFunc, c.inferred = c.funcDecl, make(map[types.Object]ast.Expr)

		define := func(target ast.Expr, source ast.Expr) {
			if ident, ok := target.(*ast.Ident); ok && c.info.Defs[ident] != nil {
				c.inferred[c.info.Defs[ident]] = source
			}
		}

		ast.Inspect(c.funcDecl.Body, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				if stmt.Tok == token.DEFINE {
					for i, target := range stmt.Lhs {
						define(target, stmt.Rhs[min(i, len(stmt.Rhs)-1)])
					}
				}
			case *ast.RangeStmt:
				if stmt.Tok == token.DEFINE {
					define(stmt.Key, stmt.X)
					define(stmt.Value, stmt.X)
				}
			}

			return true
		})
	}

	return c.inferred[obj]
}

// plainLiteralForm reports whether a literal has a plain C# form at all. A multi-line raw literal does
// not: its value is Go's only after `.Raw()` strips the CRs every checkout gives a .cs file
// (.gitattributes pins *.cs eol=crlf), and a cached plain literal would keep them. A raw-byte literal
// does not either (consider filters it before this is asked).
func plainLiteralForm(lit *ast.BasicLit) bool {
	return !(strings.HasPrefix(lit.Value, "`") && strings.Contains(lit.Value, "\n"))
}

// plainContext reports whether a call argument's C# binding is fixed by the callee's declared
// parameter, which is what a bare C# string needs. Three shapes are not:
//   - a go/defer argument, which the lowering passes through the capture list's own inferred type
//     arguments (`defer(ᴛ1 => f(ᴛ1), helloˢ, ref ᒐ)`, the standard library's hoisted form);
//   - an argument whose callee's ORIGIN parameter mentions a type parameter: the converter emits an
//     inferred call without type arguments, so C# infers T from the argument, and a plain "key" makes
//     `Pair("key", 1)` a map<string, nint> that compiles and diverges;
//   - an argument of an sstring twin, where @string and sstring both convert from a C# string. The
//     twin registry (sstringTwins) is one process-wide table keyed by package path, so it answers for
//     a twin of any package, the importing ones included.
//
// Every other parent is already a fixed-type slot.
func (c *hoistCollector) plainContext(lit *ast.BasicLit, stack []ast.Node) bool {
	return c.plainContextAs(lit, stack, true)
}

// plainContextAs is plainContext with the go/defer exclusion optional (see interceptableAnyArgAs).
func (c *hoistCollector) plainContextAs(lit *ast.BasicLit, stack []ast.Node, excludeGoDefer bool) bool {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok {
		return true
	}

	if excludeGoDefer && isGoDeferArg(lit, stack) {
		return false
	}

	fn := calleeFunc(c.info, call)

	if fn == nil {
		return true // a func value or a conversion: the slot type is the value's own
	}

	if len(sstringTwinIndices(fn)) > 0 {
		return false
	}

	sig, ok := fn.Origin().Type().(*types.Signature)

	if !ok || sig.Params() == nil {
		return true
	}

	params := sig.Params()
	idx := exprIndexOf(call.Args, lit)

	switch {
	case idx < 0 || params.Len() == 0:
		return true
	case sig.Variadic() && idx >= params.Len()-1:
		return !typeContainsTypeParams(params.At(params.Len() - 1).Type())
	case idx < params.Len():
		return !typeContainsTypeParams(params.At(idx).Type())
	}

	return true
}

// calleeFunc returns the function or method a call names, or nil for a func value, a conversion or a
// builtin. An explicit instantiation (`F[string](…)`) names the same function.
func calleeFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)

	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}

	var ident *ast.Ident

	switch f := fun.(type) {
	case *ast.Ident:
		ident = f
	case *ast.SelectorExpr:
		ident = f.Sel
	default:
		return nil
	}

	fn, _ := info.Uses[ident].(*types.Func)

	return fn
}

// isGoDeferArg reports whether lit is a direct argument of a go or defer statement's call.
func isGoDeferArg(lit *ast.BasicLit, stack []ast.Node) bool {
	if len(stack) < 2 {
		return false
	}

	call, ok := stack[len(stack)-1].(*ast.CallExpr)

	if !ok || exprIndexOf(call.Args, lit) < 0 {
		return false
	}

	switch owner := stack[len(stack)-2].(type) {
	case *ast.GoStmt:
		return owner.Call == call
	case *ast.DeferStmt:
		return owner.Call == call
	}

	return false
}

// goDeferArgLiteral reports whether basicLit is a plain-mode go/defer argument (packageGoDeferLits), and
// whether it renders plain once it moves into the thunk's call.
func goDeferArgLiteral(basicLit *ast.BasicLit) (plainIfInlined, ok bool) {
	if packageGoDeferLits == nil {
		return false, false
	}

	plainIfInlined, ok = packageGoDeferLits[basicLit]

	return plainIfInlined, ok
}

// isCastStringLiteral reports whether basicLit renders as the cached cast `(@string)"…"` (packageCastLits).
func isCastStringLiteral(basicLit *ast.BasicLit) bool {
	return packageCastLits != nil && packageCastLits[basicLit]
}

// isPlainStringLiteral reports whether basicLit renders as a plain C# literal (packagePlainLits).
func isPlainStringLiteral(basicLit *ast.BasicLit) bool {
	return packagePlainLits != nil && packagePlainLits[basicLit]
}

// compositeUnder is a composite literal's underlying type, through the pointer go/types records for an element
// whose `&T` the outer literal elides (`[]*[2]any{{1, "p"}}`).
func (c *hoistCollector) compositeUnder(composite *ast.CompositeLit) types.Type {
	under := c.typeUnder(c.info.TypeOf(composite))

	if pointer, ok := types.Unalias(under).(*types.Pointer); ok {
		return pointer.Elem().Underlying()
	}

	return under
}

func (c *hoistCollector) typeUnder(t types.Type) types.Type {
	if t == nil {
		return nil
	}

	return t.Underlying()
}

// enclosingSignature resolves the signature a `return` belongs to — the innermost enclosing func
// LITERAL if there is one, else the function declaration being walked.
func (c *hoistCollector) enclosingSignature(stack []ast.Node) *types.Signature {
	for i := len(stack) - 1; i >= 0; i-- {
		if funcLit, ok := stack[i].(*ast.FuncLit); ok {
			sig, _ := c.info.TypeOf(funcLit).(*types.Signature)
			return sig
		}
	}

	if c.funcDecl == nil {
		return nil // a package-level initializer: a `return` there belongs to a func literal
	}

	if obj, ok := c.info.Defs[c.funcDecl.Name].(*types.Func); ok && obj != nil {
		sig, _ := obj.Type().(*types.Signature)
		return sig
	}

	return nil
}

// assignNames turns each registered literal into a field name, dropping the ones whose slug is
// degenerate (§4.2) and giving same-slug literals a deterministic first-occurrence ordinal.
func (c *hoistCollector) assignNames(pkg *types.Package) {
	claimed := map[string]bool{}

	// Package-declared C# names are off limits — performNameCollisionAnalysis walks GO
	// declarations only and never sees a synthetic name, so the check has to run here (§4.3).
	if pkg != nil && pkg.Scope() != nil {
		for _, name := range pkg.Scope().Names() {
			claimed[getSanitizedIdentifier(name)] = true
		}
	}

	// Seeded names are already declared by the production conversion — reserve them before any new
	// test-side literal can pick the same identifier.
	for _, hl := range c.ordered {
		if hl.seeded {
			claimed[hl.name] = true
		}
	}

	// One literal has one name, in every class that declares a field for it.
	named := map[string]string{}

	for _, hl := range c.ordered {
		if hl.seeded {
			continue // the production declaration decides both the name AND the field type
		}

		if name, isNamed := named[hl.token]; isNamed {
			hl.name = name
			hl.preBoxed = hl.anyUses > 0 && hl.valueUses == 0
			continue
		}

		value, err := strconv.Unquote(hl.token)

		if err != nil {
			continue
		}

		slug := literalSlug(value)

		if len(slug) < minHoistSlugLength {
			continue // degenerate — the literal and all its uses stay inline
		}

		name := slug + HoistedLiteralMarker

		for ordinal := 2; claimed[name]; ordinal++ {
			name = fmt.Sprintf("%s%s%d", slug, HoistedLiteralMarker, ordinal)
		}

		claimed[name] = true
		named[hl.token] = name
		hl.name = name
		hl.preBoxed = hl.anyUses > 0 && hl.valueUses == 0
	}
}

// literalSlug renders a string literal's VALUE as an identifier-safe camelCase slug: word runs of
// ASCII letters/digits, joined, truncated at a WORD boundary within the §4.3 budget. Returns ""
// when the value has no usable word content (the literal then stays inline — §4.2's degenerate
// rule).
//
// ASCII, not `unicode.IsLetter`: a C# identifier is lexed over UTF-16 CODE UNITS, so a letter
// outside the BMP is a surrogate pair and is never a valid identifier character even though Go
// classifies it Lu — go/types' universe type set is spelled `"𝓤"` (U+1D4E4), and a rune-wide slug
// emitted `𝓤ˢ`, a CS1056/CS1519 cascade in typeset.cs and typeterm.cs. Restricting the alphabet to
// ASCII closes that class outright (along with combining marks, format characters, and RTL
// content) and is what keeps a content-derived name readable in the first place; a literal with no
// ASCII word content simply is not hoisted.
func literalSlug(value string) string {
	var words []string
	var current strings.Builder

	for _, r := range value {
		if isASCIILetter(r) || (r >= '0' && r <= '9') {
			current.WriteRune(r)
			continue
		}

		if current.Len() > 0 {
			words = append(words, current.String())
			current.Reset()
		}
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	// An identifier cannot start with a digit: drop leading all-digit words rather than mangle.
	for len(words) > 0 && !startsWithLetter(words[0]) {
		words = words[1:]
	}

	if len(words) == 0 {
		return ""
	}

	var slug strings.Builder

	for i, word := range words {
		next := camelCaseSlugWord(word, i == 0)

		// Truncate at a WORD boundary — never mid-word, which is where unreadable names come from.
		//
		// The budget binds the FIRST word too (2026-08-15, crypto/tls). It did not, and that
		// exemption was unbounded: a literal that is ONE long word — a hex test vector, a base64
		// blob, an alphabet string — became an identifier of exactly its own length. crypto/tls
		// key_schedule_test.go's 2,176-character hex vector minted a 2,176-character field name and
		// the compile died `CS7013: Name '…' exceeds the maximum length allowed in metadata`, the
		// package's last build error. Raising a number would not close that class; making the budget
		// total does — `len(literalSlug(v)) <= maxHoistSlugLength` is now an invariant, so a literal
		// of any size mints a name within budget or no name at all. A word that alone overflows has
		// no word-boundary truncation available, so the slug is empty and §4.2's degenerate rule
		// keeps the literal inline — which is where an unreadable identifier was the alternative.
		// Corpus footprint: 33 of 5,928 hoisted literals, all but a handful hex/base64/alphabet.
		if slug.Len()+len(next) > maxHoistSlugLength {
			break
		}

		slug.WriteString(next)

		if slug.Len() >= maxHoistSlugLength {
			break
		}
	}

	return slug.String()
}

// camelCaseSlugWord folds one slug word into its camelCase position. An ALL-CAPS word is folded
// whole (`"TESTING KEY"` -> `testingKey`, `"CONTENT-TYPE"` -> `contentType`, `"GET"` -> `get`) —
// touching only its first character would leave `tESTINGKEY`, which is not camelCase in any useful
// sense and was 9% of the corpus' hoisted names on the first cut (ALL-CAPS constants, HTTP verbs
// and header names, DNS record types). A word that already MIXES case keeps its interior verbatim,
// so `"ParseBool"` stays `parseBool`.
func camelCaseSlugWord(word string, first bool) string {
	allUpper := true
	hasLetter := false

	for i := 0; i < len(word); i++ {
		if isASCIILetter(rune(word[i])) {
			hasLetter = true

			if word[i] >= 'a' && word[i] <= 'z' {
				allUpper = false
			}
		}
	}

	if hasLetter && allUpper {
		word = strings.ToLower(word)
	}

	// ASCII-only alphabet (see literalSlug), so byte indexing is rune-safe here.
	if first {
		// §4.10 mixed-case leading-word fold: a word OPENING with an uppercase run reads as an
		// acronym or product prefix ("BLAKE2s", "HTTPServer") — lowering only its first character
		// produced `bLAKE2s256ˢ`. Lower the whole leading run; when the run is immediately
		// followed by a lowercase letter, the run's last upper is that interior word's real
		// initial ("HTTPServer" -> httpServer) and keeps its case.
		run := 0
		for run < len(word) && word[run] >= 'A' && word[run] <= 'Z' {
			run++
		}

		if run > 1 {
			if run < len(word) && word[run] >= 'a' && word[run] <= 'z' {
				run--
			}

			return strings.ToLower(word[:run]) + word[run:]
		}

		return strings.ToLower(word[:1]) + word[1:]
	}

	return strings.ToUpper(word[:1]) + word[1:]
}

func startsWithLetter(s string) bool {
	for _, r := range s {
		return isASCIILetter(r)
	}

	return false
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// callFuncNameEndsWithF reports whether a call's callee is named `…f` (Printf, Errorf, Fatalf,
// Logf, a user wrapper) — the structural half of the format-position test.
func callFuncNameEndsWithF(fun ast.Expr) bool {
	var name string

	switch f := fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		name = f.Sel.Name
	case *ast.IndexExpr:
		return callFuncNameEndsWithF(f.X)
	case *ast.IndexListExpr:
		return callFuncNameEndsWithF(f.X)
	case *ast.ParenExpr:
		return callFuncNameEndsWithF(f.X)
	default:
		return false
	}

	return strings.HasSuffix(name, "f")
}

// callIsUniverseBuiltin reports whether a call's callee resolves to a universe (or unsafe)
// builtin — `panic`, `print`, `copy`, `unsafe.Slice`, … go/types records a call-specific
// SIGNATURE for these, so a signature check alone cannot tell them apart from a real function.
func callIsUniverseBuiltin(info *types.Info, fun ast.Expr) bool {
	for {
		if paren, ok := fun.(*ast.ParenExpr); ok {
			fun = paren.X
			continue
		}

		break
	}

	var ident *ast.Ident

	switch f := fun.(type) {
	case *ast.Ident:
		ident = f
	case *ast.SelectorExpr:
		ident = f.Sel
	default:
		return false
	}

	_, isBuiltin := info.Uses[ident].(*types.Builtin)

	return isBuiltin
}

func exprIndexOf(exprs []ast.Expr, target ast.Expr) int {
	for i, expr := range exprs {
		if expr == target {
			return i
		}
	}

	return -1
}

// hoistedLiteralName returns the field name standing in for basicLit, or "" when the node was not
// hoisted. convExpr's BasicLit arm consults this: emission for Tier C is a pure substitution.
func hoistedLiteralName(basicLit *ast.BasicLit) string {
	if packageHoistedLits == nil {
		return ""
	}

	if hl, ok := packageHoistedLits[basicLit]; ok {
		return hl.name
	}

	return ""
}

// funcReadsHoistedLiteral reports whether fn's body reads a hoisted field (see
// packageHoistLitReaders) — collectMovedInitVars' extra dependency edge.
func funcReadsHoistedLiteral(fn *types.Func) bool {
	if packageHoistLitReaders == nil || fn == nil {
		return false
	}

	return packageHoistLitReaders[fn]
}

// structStaticReadAccessorsApply is the ONE scope switch of seat #53's accessor form: whether the package being
// converted reads its struct-typed statics through accessors. Every writer goes through structStaticReadAccessorDecl,
// so returning packageHoistsLiterals here limits the form to the hoist mode (the standard library and
// -hoist-literals), and true applies it to every package. The owner ruled the hoist mode (2026-10-30): a plain-mode
// user package keeps one line per Go constant, and -hoist-literals documents the accessor as an optimization option.
func structStaticReadAccessorsApply() bool {
	return packageHoistsLiterals
}

// structStaticReadAccessorDecl opens a struct-typed `static readonly` declaration, up to its initializer, as a
// `ref readonly` accessor under the declared name over a private backing field (StaticBackingFieldMarker). The JIT
// refuses to inline any method that reads a struct-typed static by value (`ldsfld` of a value class); a read through
// the accessor is an address (`ldsflda`), which inlines (seat #53, docs/phase4/DESIGN-jit-inlining-tiering-publish.md
// s.2). The accessor keeps the declared name, so no use site moves. It comes first, so a doc comment written above
// the declaration stays on the declared name, and a trailing comment written after it lands on the value.
func structStaticReadAccessorDecl(access, typeName, name, newline, indent string) string {
	if !structStaticReadAccessorsApply() {
		return fmt.Sprintf("%s static readonly %s %s = ", access, typeName, name)
	}

	backing := name + StaticBackingFieldMarker

	return fmt.Sprintf("%s static ref readonly %s %s => ref %s;%s%sprivate static readonly %s %s = ", access, typeName, name, backing, newline, indent, typeName, backing)
}

// writeHoistedLiteralDecls emits the `static readonly` field declarations funcDecl OWNS into the
// function-prefix builder, which visitFuncDecl back-patches immediately above the function's doc
// comment — the same declaration-injection path a lifted anonymous struct/interface rides. Fields
// are normally `private`; a package with same-package tests widens them to `internal` so its friend-assembly bridge can reuse the single production allocation.
func (v *Visitor) writeHoistedLiteralDecls(funcDecl *ast.FuncDecl) {
	decls := packageHoistedDecls[funcDecl]

	if len(decls) == 0 {
		return
	}

	prefix := v.hoistPrefix()

	if prefix.Len() > 0 {
		prefix.WriteString(v.newline)
	}

	prefix.WriteString("// Hoisted @string literals (single allocation; Go keeps these in RODATA)")
	prefix.WriteString(v.newline)

	for _, hl := range decls {
		litContext := DefaultBasicLitContext()
		litContext.u8StringOK = true
		// A PRE-BOXED field is an `object`, so its initializer needs the same `(@string)` cast an
		// inline `any`-slot literal takes — the span has no conversion to object on its own.
		litContext.castToGoString = hl.preBoxed
		litContext.spanTargetUnsupported = hl.preBoxed

		fieldType := "@string"

		if hl.preBoxed {
			fieldType = "object"
		}

		access := "private"
		if v.options.testFriendAssembly {
			access = "internal"
		}

		if hl.preBoxed {
			// A reference type: the inliner refuses value-class loads only, so the field stays as it is.
			prefix.WriteString(fmt.Sprintf("%s static readonly %s %s = %s;", access, fieldType, hl.name, v.convBasicLit(hl.node, litContext)))
		} else {
			prefix.WriteString(structStaticReadAccessorDecl(access, fieldType, hl.name, v.newline, "") + v.convBasicLit(hl.node, litContext) + ";")
		}

		prefix.WriteString(v.newline)
	}
}

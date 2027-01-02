// visitorState.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the Visitor and the per-file state it carries.
//
// A Visitor is created per Go source file and walks that file's AST, appending C# to an output
// builder. Nearly every conv*/visit* file in the converter is a method on this type, so its field
// set is effectively the converter's working memory: what is being emitted, what has been
// discovered about the current function, and what the analysis passes recorded earlier.
//
// Only PER-FILE state lives here. State shared across a whole package — the registries the
// concurrently-visited files publish to each other — lives in packageGlobalState.go, whose
// lifecycle is owned by packageStateOperations.go.

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

type FileEntry struct {
	file             *ast.File
	filePath         string
	identEscapesHeap map[types.Object]bool

	// sstringEligible flags a `s := string(x)` / `var s = string(x)` string LOCAL that the escape
	// pass has proven may be emitted as a stack-only `sstring` (a zero-copy view over x's bytes)
	// instead of the heap `@string` — non-escaping, not returned, used only through safe reads, and
	// with no write to the conversion's source for the lifetime of the view. Keyed by the local's
	// types.Object. Computed per file (no cross-file sharing) in performEscapeAnalysis.
	sstringEligible map[types.Object]bool

	// ssliceEligible flags a variadic parameter whose uses are proven not to let its slice header
	// escape the function frame. Its params Span<T> prologue may therefore bind through the
	// stack-only sslice<T> instead of copying into the heap slice<T>. Keyed by the parameter's
	// types.Object and computed per file in performEscapeAnalysis.
	ssliceEligible map[types.Object]bool

	// packForwardOnly flags an ssliceEligible variadic parameter whose ONLY use is one spread into a
	// non-builtin call outside any loop (`f(x, xs...)`). Its prologue binds the pack itself
	// (`var xs = xsʗp;`), so the callee receives the caller's own pack: a spread `g(s...)` stays the
	// caller's slice through the forward, as Go hands it on. Keyed like ssliceEligible.
	packForwardOnly map[types.Object]bool

	// sstringConvExprs flags the specific `string(x)` conversion CallExprs that must emit `(sstring)x`
	// (the zero-copy view) rather than `(@string)x` (the heap copy): the RHS of an eligible local
	// (above) and unnamed `string(x)` temporaries consumed within a comparison against a literal
	// (`string(buf) == "…"`), which never outlive the expression so are safe unconditionally. Keyed
	// by the *ast.CallExpr node.
	sstringConvExprs map[*ast.CallExpr]bool

	// manualConversion marks a file whose DESTINATION `.cs` is a hand-owned manual conversion
	// ([module: go.GoManualConversion]). The file is still fully analyzed and visited with the
	// rest of its package — its package-wide state contributions (anonymous-struct lifts,
	// package-var registrations, escape/addressed-global analysis, imports) must match an
	// unseeded conversion exactly, or sibling files emit corrupted — but its EMISSION is
	// redirected to the non-compiled `<name>.cs.auto` review sibling instead of overwriting
	// the hand-owned `<name>.cs`.
	manualConversion bool
	// handOwnedTypeNames is, for a manualConversion file, the set of type names the package's C# sources
	// declare (csharpDeclaredTypeNames); nil for any other file.
	handOwnedTypeNames map[string]bool
	// emissionExcluded marks a `-tests` variant file the Phase-4D file-exclusion ruling drops from
	// emission entirely (an Example/Benchmark-only `_test.go`, selectCompileExcludedTestFiles). It
	// stays in the variant's analysis entry list — pkg.Syntax feeds the shared passes — but no C#
	// is ever written for it, so, like a manualConversion file, it must never CLAIM a hoisted
	// string-literal field: a claim would assign the declaration to a file that renders nothing,
	// leaving every other use of that literal referencing a name that does not exist (strings'
	// `"abc"` in ExampleClone did exactly this once 3-char slugs became hoistable — CS0103 across
	// reader_test/replace_test).
	emissionExcluded bool
	// outputBase names a cgo tree's converted file for the import "C" source it was rewritten from, and cgoBindings
	// marks cmd/cgo's types file, which becomes the package's bindings file (cgoRoute.go).
	outputBase  string
	cgoBindings bool
}

// outputStem is the name of the file's converted C#, with no extension.
func (entry FileEntry) outputStem() string {
	if entry.outputBase != "" {
		return entry.outputBase
	}

	return goFileOutputStem(entry.filePath)
}

// CapturedVarInfo tracks information about captured variables
type CapturedVarInfo struct {
	origIdent *ast.Ident // Original identifier
	copyIdent *ast.Ident // Temporary copy identifier
	varType   types.Type // Type of the variable
	used      bool       // Whether the capture has been used
}

// LambdaCapture handles analysis and tracking of captured variables
type LambdaCapture struct {
	capturedVars    map[*ast.Ident]*CapturedVarInfo  // Map of original idents to their capture info
	stmtCaptures    map[ast.Node]map[*ast.Ident]bool // Track which vars are captured by which stmt
	pendingCaptures map[string]*CapturedVarInfo      // Variables that need declarations before lambda

	currentLambdaVars map[string]string // Original var name to capture name tracking within current lambda

	// currentLambdaVarObjs records, per captured NAME, the types.Object of the OUTER variable that was
	// captured. currentLambdaVars maps by name, so a same-named variable DECLARED inside the lambda (an
	// `s := f(s)` self-shadow, where the inner `s` shadows the captured outer `s`) would otherwise be
	// renamed to the capture name too — conflating the two (`var sʗ3 = …(~sʗ3)…`, CS0841). The capture
	// name is applied only when an ident resolves to this exact captured object; a distinct inner binding
	// falls through to its own name.
	currentLambdaVarObjs map[string]types.Object

	// boxRefVars holds heap-boxed local variables whose address is taken inside a lambda. Such a
	// variable must NOT be snapshot-captured (the value copy loses the box, so writes through the
	// captured `&m` are lost — and the copy declaration is invalid in expression position, e.g. a
	// func literal passed as a call argument). Instead the lambda references the box directly: `&m`
	// emits `Ꮡm` (a capturable reference) and value uses emit `Ꮡm.Value` — the ref-local alias
	// `ref var m = ref Ꮡm.Value` itself can't be captured (CS8175). Keyed by the var's types.Object.
	boxRefVars map[types.Object]bool

	// Analysis phase tracking
	analysisInLambda  bool     // Currently analyzing a lambda
	currentLambda     ast.Node // Current lambda being analyzed
	detectingCaptures bool

	// Conversion phase tracking
	conversionInLambda bool     // Currently converting a lambda
	currentConversion  ast.Node // Current node being converted

	// conversionStack saves the conversion-phase fields above (plus the per-lambda var maps) on each
	// enterLambdaConversion so a NESTED lambda restores the ENCLOSING lambda's state on exit rather
	// than clobbering it. Without it, a nested func literal's exit reset conversionInLambda to false
	// (and nil'd the var maps), so every receiver/box reference in the enclosing lambda's body AFTER
	// the nested lambda rendered as the un-boxed ref-local — uncapturable inside a closure (CS8175;
	// database/sql (*Stmt).QueryContext read `s.cg` after the inner releaseConn closure).
	conversionStack []lambdaConversionState
}

// lambdaConversionState snapshots the conversion-phase LambdaCapture fields that
// enter/exitLambdaConversion mutate, so nested lambdas nest correctly (LIFO save/restore).
type lambdaConversionState struct {
	conversionInLambda   bool
	currentConversion    ast.Node
	currentLambdaVars    map[string]string
	currentLambdaVarObjs map[string]types.Object
}

type Visitor struct {
	// pullYields holds the yield statements of the iterator literal being written as a C# iterator, nil in every
	// other body (pullIterator.go).
	pullYields map[ast.Stmt]*ast.CallExpr

	// funcParents holds the parent of each node in the function funcParentsOf (arrayLengthFold.go).
	funcParents   map[ast.Node]ast.Node
	funcParentsOf *ast.FuncDecl

	// inlineArrayLiterals marks the array literals that initialize an inline array field (inlineArrayEmission.go),
	// each with the array type the go.arrays member is named after.
	inlineArrayLiterals map[*ast.CompositeLit]*types.Array

	// inlineArrayStoredValues marks the values of a defined array type that an inline array takes (inlineArrayNamed.go).
	inlineArrayStoredValues map[ast.Expr]bool

	// inlineArrayFieldAddressOf is the inline array whose field address convUnaryExpr is asked for, without the
	// pointer to its elements it adds elsewhere (inlineArrayFieldAddress).
	inlineArrayFieldAddressOf ast.Expr

	// The slices of copy's arguments that take the Go-image view, marked before the call's arguments convert
	// (goImageCopyView.go).
	goImageCopySlices map[*ast.SliceExpr]bool

	// gotoBlockLabeled is the labeled statement whose own statement starts the C# block gotoBlockOfLabeled
	// (gotoLoopBlocks.go).
	gotoBlockLabeled   *ast.LabeledStmt
	gotoBlockOfLabeled gotoBlock

	// The selector of the deferred or spawned call whose own text visitDeferStmt/visitGoStmt are rendering, or nil.
	// That text is split at its last dot into the receiver Go evaluates at the statement and the method, so a value
	// method's receiver there must be the copied value, never the box a twin would copy from later (convSelectorExpr).
	deferGoCallSelector *ast.SelectorExpr

	// The callee expression of the call convCallExpr is rendering, unparenthesized, or nil. An explicit instantiation
	// there is called, not a value, so it takes the call's route rather than a func value's (nonSelfConstraintProxyFuncValue.go).
	calleeExpr ast.Expr

	// True while an assignment's operand-order plan is computed (visitAssignStmt): a method value written as a whole
	// right-hand side there renders through the assignment arm, whose receiver copies differ from the value-argument
	// arm's (methodValueReceiverSources).
	operandOrderAssigns bool

	// plansWithinHoists is what each hoist of the statement being ordered moves inside it, while orderWithinHoists runs.
	plansWithinHoists map[ast.Expr][]ast.Expr

	// The types the operands of the next beginOperandOrder are converted to, one for each, or nil: an assignment's left
	// sides, a function's results, a channel's element (operandCopies.go). The plan takes and clears it.
	operandOrderTargets []types.Type

	// operandOrderAhead is the end of what the statement about to be ordered evaluates ahead of itself, a header's pointer
	// (interfaceHeaderFieldCommits) or a target's place (lastTargetTakenAhead): the calls before it move. operandOrderPlan
	// takes it and clears it.
	operandOrderAhead token.Pos

	// The multi-value call that is the whole right side of the next beginOperandOrder's statement: it never moves, and its
	// arguments' calls do (tupleOperands).
	operandOrderRoot ast.Expr

	// The prelude of the defer or go statement whose call visitDeferStmt/visitGoStmt are converting, or nil. Its
	// arguments convert with no statement sink, so a value-receiver method value among them would read its receiver
	// when the deferred or spawned call runs; Go saves it at the statement. The method-value argument arm declares its
	// receiver temp here, which the statement writes ahead of itself (convSelectorExpr). A literal's body detaches it.
	deferGoArgSink *strings.Builder

	// The selector whose address convUnaryExprCore last took through a pointer hop its base crosses, rather than
	// boxing a copy of the base (addressBaseCrossesPointerHop); an outer address overwrites an inner one. The
	// promoted-method arm of convSelectorExpr compares it with the embed selector of its one `&` render: where that
	// render used to be a copy box, the call goes on the plain ref chain, which writes through the hop already.
	addressPointerHopNode *ast.SelectorExpr

	// routeProbe marks the pre-pass visitor (newGenericRouteVisitor): it asks which route a generic site takes and
	// must record nothing. Its options are zero and it has no lifted names, so a record or an imported-package cache
	// it filled would be keyed or answered wrongly for the conversion that follows.
	routeProbe bool

	// recordingConstraint is set while convertToInterfaceType records a type argument against its constraint
	// (recordConstraintImplementation), where no value is converted.
	recordingConstraint bool

	// convertingToConstraint is set while convertToInterfaceType is asked for the constraint of a type parameter: the value
	// passes unchanged, and only a record under which the type itself implements the interface serves it.
	convertingToConstraint bool

	// qualifiedProxies is set while a name that has to hold outside the file is rendered: a constraint proxy in it is
	// qualified by its package class rather than by the file's own using directive (qualifiedConstraintProxyArg).
	qualifiedProxies bool

	fset               *token.FileSet
	pkg                *types.Package
	info               *types.Info
	file               *token.File
	outputBuilder      *strings.Builder
	standAloneComments map[token.Pos]string
	sortedCommentPos   []token.Pos
	commentGroups      []*ast.CommentGroup // the file's, with or without -comments (goBlankLineBetween)
	lastDeclShape      declShape           // the shape of the top-level declaration just emitted (topLevelSeparation.go)
	callParens         [][3]token.Pos      // the `(`, `)` and first argument of each call being converted, innermost last (convExprList)
	// The interface-literal conversions a type assertion or selector applies to (interfaceLiteralPostfix.go).
	postfixConversions map[*ast.CallExpr]bool
	processedComments  hashset.HashSet[token.Pos]
	multiNameComment   *ast.CommentGroup // a multi-name var spec's trailing comment, whose offset writeCommentString records
	multiNameCommentAt int               // where multiNameComment was written in the output builder, -1 before (visitValueSpec.go)
	trailingRuns       map[token.Pos]int // each Go trailing // comment's gofmt-aligned run (trailingCommentAlignment.go)
	alignedRuns        []alignedRun      // the runs alignEmittedTrailingComments padded in the finished text
	newline            string
	indentLevel        int
	options            Options
	globalIdentNames   map[*ast.Ident]string // Global identifiers to adjusted names map
	globalScope        map[string]*types.Var // Global variable scope
	needsNoInlining    map[types.Object]bool // package-wide computeNoInliningClosure result — see callerInliningAnalysis.go
	rangeIterationVars map[types.Object]bool // the variables range clauses declare — see twinMapElemStore.go

	// pendingSyscallKeepAlive names the temps a syscall-funnel call's pointer-derived arguments
	// were routed through (see convSyscallFunnelCall, syscallKeepAliveAnalysis.go) — populated
	// while converting the call expression itself, and drained by the enclosing statement
	// (visitAssignStmt/visitExprStmt) into a GC.KeepAlive call emitted right after it. Reset to
	// nil once drained; a non-empty leftover at the next statement would misattribute a keepalive
	// to the wrong call, so every drain site clears it unconditionally.
	pendingSyscallKeepAlive []string

	// syscallKeepAliveDeclSink is where convSyscallFunnelCall declares a pointer argument's keep-alive temp when the
	// statement it is in has no hoistedDecls: a var declaration of several names sets it around its initializer and
	// writes it before the declaration, as a var of one name writes its hoistedDecls. It takes no other hoist.
	syscallKeepAliveDeclSink *strings.Builder

	// syscallFunnelRootCalls holds the file's calls that are the whole value of their statement, with nothing the
	// statement evaluates before them (collectSyscallFunnelRoots): there a pointer argument's keep-alive temp may take
	// the box ahead of the statement, and everywhere else it takes the box at the argument (convSyscallFunnelCall).
	syscallFunnelRootCalls map[*ast.CallExpr]bool

	// heldPointerCall is the call convUintptrEscapesCall is converting, and heldPointerArgs its pointer arguments not yet
	// converted, true where the box is taken ahead of the statement. heldPointerIndent is the indent of the names.
	heldPointerCall   *ast.CallExpr
	heldPointerArgs   map[ast.Expr]bool
	heldPointerIndent int

	// heldPointerInExpression is set where no statement can keep the call's pointers, and heldPointerTaken names those
	// that the call's expression keeps instead.
	heldPointerInExpression bool
	heldPointerInThunk      bool
	heldPointerTaken        []string

	// thunkKeepAlive names the boxes that the thunk of the deferred or spawned call being converted keeps (heldByThunk).
	thunkKeepAlive []string

	// keepsNothing is set in a return that no keep-alive can precede (visitReturnStmt). There convUintptrEscapesCall
	// keeps the pointers in the expression.
	keepsNothing bool

	// syscallKeepAliveAheadDecls counts the keep-alive temps convSyscallFunnelCall declared with their box read ahead of
	// the statement, so visitForStmt can tell whether a loop condition that did not spill declared one. A function
	// literal's body restores it (convFuncLit): its temps live in the literal.
	syscallKeepAliveAheadDecls int

	// syscallKeepAliveCounter numbers every temp convSyscallFunnelCall ever creates, monotonically,
	// for this Visitor's whole run — never reset alongside pendingSyscallKeepAlive above. Naming
	// each statement's temps from 0 (len of the per-statement slice) collided as CS0128 the moment
	// two sibling funnel-call statements shared one enclosing C# block with no scope of their own
	// between them (syscall/linux/lsf_linux.go's SIOCGIFFLAGS/SIOCSIFFLAGS pair, both direct
	// children of one try block): each independently declared `var ᴋ0 = …;`. A monotonic counter
	// makes every temp name unique for the file regardless of how its statement nests, at the cost
	// of not restarting at 0 per function — free, since the name is synthesized and never read back.
	syscallKeepAliveCounter int

	liftedTypeNames hashset.HashSet[string]
	liftedTypeMap   map[types.Type]string

	// localDefinedTypeBases holds the struct each type declared in a function body of this file is defined over
	// (localDefinedTypeBase).
	localDefinedTypeBases map[types.Object]*types.Named

	// structLiftCasts holds the casts the visit wrote between two lifts of one unnamed struct type, as
	// (operand type, cast type) pairs, until the file's lifts all have their names and the pairs can be
	// recorded (recordNamedUnnamedStructMoves).
	structLiftCasts [][2]types.Type

	// capturedLiftNames dedups lifts that close over type parameters (liftedTypeParams.go) WITHIN the
	// declaration owning those parameters, where one signature is one Go type; liftBaseMarked records the
	// lifts whose instantiation base parts are written (dynamicInterfaceBase.go).
	capturedLiftNames map[string]string
	liftBaseMarked    map[string]bool
	subStructTypes    map[types.Type][]types.Type

	// inUsingAliasTarget is set only while a type alias's `global using` RHS is being rendered.
	// That RHS resolves at COMPILATION scope — outside `namespace go` and outside the emitted
	// `<pkg>_package` class — so every same-package name in it needs a qualification the code-body
	// renderings deliberately elide (see usingAliasTypeQualifier). Set and cleared around the
	// single render call in visitTypeSpec's alias branch.
	inUsingAliasTarget bool

	// inShapeWitnessDecl is set only while shapeWitnessDeclType spells a type for package_info.cs, where a converted file's
	// import aliases are not in scope: getFullyQualifiedTypeName then renders a func or map type element by element.
	inShapeWitnessDecl bool

	// shapeWitnessAliasPackages are the packages of the aliases and methods a shape witness is spelling the types of, the innermost
	// last, and shapeWitnessLiftOwners the import paths of the packages whose lifts it named (shapeWitnessLift).
	shapeWitnessAliasPackages []*types.Package
	shapeWitnessLiftOwners    []string

	// Lifted ANONYMOUS struct types deduplicated by structural signature within a function:
	// structurally identical anonymous structs are ONE Go type, so repeated occurrences must
	// lift to a single C# type or reflect.Type identity splits per occurrence (see
	// visitStructType). Keyed `<funcName>\x00<signature>` → lifted name.
	liftedAnonStructNames map[string]string

	// hoistedDecls, when non-nil, collects func-literal capture declarations that would otherwise
	// be emitted inline (a `var mʗ1 = m;` statement) at the func literal's position — invalid C#
	// when the literal sits in an expression slot (a call argument, an assignment RHS, a composite-
	// literal element). The enclosing statement emitter (visitAssignStmt, …) sets this to a buffer,
	// converts its expressions, then writes the collected decls before the statement. convFuncLit
	// consults it (after context.deferredDecls, which go/defer/return thread explicitly). Save and
	// restore around nested statements so an inner statement's decls don't leak to the outer buffer.
	hoistedDecls *strings.Builder

	// caseLabelDecls collects the capture declarations of a func literal written in a case label (`case func() string {
	// … }():`), which visitSwitchStmt puts ahead of the switch. Only convFuncLit writes here: anything a label EVALUATES
	// ahead of itself must stay in its place among the labels.
	caseLabelDecls *strings.Builder

	// keptLiteralFloatConsts holds the literal-only float sub-expressions of an enclosing literal
	// expression that foldedInexactLiteralFloatConst decided to keep in operator form; folding one of
	// them on its own would change the value the enclosing expression computes (literalFloatConstFold.go).
	keptLiteralFloatConsts map[*ast.BinaryExpr]bool

	// resultDiscardedExpr is the expression of the statement currently being emitted as a bare
	// EXPRESSION STATEMENT — the one syntactic slot where C# admits a call but not a cast. A call
	// returning `unsafe.Pointer` takes a `(uintptr)` construct prefix (convCallExpr's pointer-cast
	// note), which is harmless where a value is consumed but turns `SwapPointer(nil, nil);` into
	// `(uintptr)SwapPointer(nil, nil);` — CS0201. Held by NODE IDENTITY, not by a boolean, so a
	// nested call inside the same statement (whose result IS consumed) keeps its conversion.
	resultDiscardedExpr ast.Expr

	// instantiationTypeArgs is the C# spelling of each type argument in the list convForeignGenericValueCall gives the
	// call it is converting, by the expression that stands for it there.
	instantiationTypeArgs map[ast.Expr]string

	// globalDeclHoist, when non-nil, is the PACKAGE-LEVEL var-initializer spill sink: a
	// multi-value inner call spread at a package-level initializer (`var debug = template.Must(
	// template.New(…).Parse(…))`) has no statement sink, so convExprList emits a hidden static
	// tuple FIELD here and visitValueSpec flushes it before the var's own field (C# static field
	// initializers run in textual order). Only the tuple-spread arm writes to it.
	globalDeclHoist *strings.Builder

	// globalDeclHoistStatements makes that spill a LOCAL statement (`var (ᴛ1, ᴛ2) = call;`)
	// instead of a hidden field: set for a package var whose initializer is relocated into its
	// per-file init method (collectMovedInitVars), so the spill moves into the method WITH the
	// var. A field keeps its own initializer and runs in file order, ahead of the dependencies
	// the relocation exists to wait for.
	globalDeclHoistStatements bool

	// inLazyInitializer is set while a lazy package var's initializer converts (visitValueSpec): a read of an exported
	// lazy var there renders its holder's initial-value snapshot (convIdent), the value Go's init-time build saw.
	inLazyInitializer bool

	// collectionExpressionElements is set while a slice literal writes its elements into a C# collection
	// expression (`slice<nint>([1, 2])`, sliceLiteralTakesBuiltin): convExprList takes it for that one list and
	// escapes an element spelled `with(…)` (escapeCollectionWithElement). It is cleared for every list nested
	// inside an element, so a call's arguments keep their bare spelling.
	collectionExpressionElements bool

	// targetedSliceLiterals marks the slice literals whose position gives C# their slice<T> target, which render as
	// a bare collection expression, `[1, 2]` (see markTargetedSliceLiterals).
	targetedSliceLiterals map[*ast.CompositeLit]bool

	// slicedLiteralStrings marks the sliced string literals whose slot takes no span, which render as an @string,
	// `(@string)"abc"u8[1..]` (see markSlicedLiteralStrings).
	slicedLiteralStrings map[*ast.SliceExpr]bool

	// ImportSpec variables
	currentImportPath     string
	packageImports        *strings.Builder
	importQueue           hashset.HashSet[string]
	requiredUsings        hashset.HashSet[string]
	methodNamespaceUsings hashset.HashSet[string] // see collectMethodNamespaceUsings
	transitiveAliases     hashset.HashSet[string] // see collectTransitiveUsingAliases
	typeAliasDeclarations *strings.Builder
	// emittedClassName is the `partial class <name>` this FILE's declarations are emitted into —
	// `<pkg>_package`, or the per-variant override under -tests (visitFile computes it; this is the
	// same expression, recorded so emitters running INSIDE the class body can ask what encloses
	// them). Read by forcingTargetShadowed, which needs to know which class's nested types can
	// occlude a namespace-qualified reference written into that class's body.
	emittedClassName string
	// fileClassName is the class this file's own class block names, and openClassName the class whose
	// block is open where the file's emission stands: fileClassName, or the method holder of the
	// receiver type whose methods are being emitted (methodHolder.go).
	fileClassName string
	openClassName string
	// astFile is the Go file being converted. fileUsesSelfAlias records that a method of the file named
	// the package's own class through the self-alias, which the file then declares; the two fields after
	// it cache whether the file may take that alias at all (fileSelfAliasBlocked).
	astFile                *ast.File
	fileUsesSelfAlias      bool
	fileSelfAliasDecided   bool
	fileSelfAliasIsBlocked bool
	// namespaceHiddenTypes is the package's types a method holder cannot name bare, each with its
	// declaring class (holderHiddenTypes), read once per file.
	namespaceHiddenTypes map[string]string
	// A cross-package type reference emits a short-alias form (`pkg.Type`, `@unsafe.Pointer`) that
	// resolves only through a file-local alias `using <alias> = <namespace>;`. That alias is emitted
	// when the file imports the package under its canonical (unaliased) name; a file can reference the
	// type WITHOUT such an import — via type INFERENCE (a same-package function returns a foreign type,
	// so the caller need not import it — e.g. `fd := funcdata(...)`, funcdata returns unsafe.Pointer),
	// a BLANK import (`_ "pkg"`, whose C# alias is `_`), or an alias that differs from the canonical
	// name — and then the reference fails to resolve (CS0246). referencedForeignPackages collects the
	// import paths whose types getAliasQualifiedTypeName emits; canonicalAliasImported records the paths whose
	// canonical alias a file import already emitted. visitFile supplies the alias for the difference.
	referencedForeignPackages hashset.HashSet[string]
	canonicalAliasImported    hashset.HashSet[string]
	// importAliasesEmitted holds the C# alias NAMES a file's real imports already bound (`asn1`,
	// `encoding_asn1`, `time`). visitFile's synthesized canonical-alias `using` is skipped when its
	// alias collides with one of these — a same-named subpackage plus an aliased parent import both
	// resolving to alias `asn1` (cryptobyte's `encoding/asn1` + `.../cryptobyte/asn1`, CS1537).
	importAliasesEmitted hashset.HashSet[string]

	// importAliasTargets maps each C# alias name a file's imports bound to the TARGET that using
	// resolves to (`@unsafe` → `unsafe_package`, `ast` → `go.ast_package`). C# resolves a using-alias
	// REFERENT with the compilation unit's own using directives NOT in effect, so a referent may not
	// name another file-local alias — variadicElementType substitutes the recorded target to keep the
	// ellipsis alias legal (`using ꓸꓸꓸPointer = Span<unsafe_package.Pointer>;`, never
	// `Span<@unsafe.Pointer>` which fails CS0246). Recorded at the emit sites rather than re-derived,
	// so the `-tests` package-under-test rebinding (visitImportSpec's isPackageUnderTest) is honored
	// automatically instead of silently diverging.
	importAliasTargets map[string]string

	// suppliedAliasTargets maps each package name no import of the file binds to the target that took the using
	// visitFile supplies for it (claimSuppliedAlias).
	suppliedAliasTargets map[string]string

	// importPathAliases maps a Go import PATH to the C# alias THIS FILE bound for it, for the
	// EXPLICITLY-ALIASED imports only. getAliasQualifiedTypeName consults it so a foreign type renders via the
	// file's ACTUAL alias, not the canonical package name: cryptobyte's asn1.go imports
	// `encoding/asn1` under the NON-canonical alias `encoding_asn1` (the vendored
	// `.../cryptobyte/asn1` subpackage claims the canonical `asn1`), so a `*asn1.BitString` type
	// reference must render `encoding_asn1.BitString`, not `asn1.BitString` (which resolves to the
	// subpackage — CS0426). Unaliased / blank / dot / Δ-collision-renamed imports are absent and fall
	// back to importQualifier(pkg.Name()) (the prior behavior), so this only changes explicit-alias
	// renders — no churn elsewhere. types.Type carries no source alias, so this map supplies it.
	importPathAliases map[string]string

	// fileAmbiguousReferents maps each ambiguous import qualifier (ambiguousQualifiers.go) THIS FILE imports to the
	// `global::go.<namespace>` its records in package_info.cs spell it through. Set by visitFile.
	fileAmbiguousReferents map[string]string

	// fileQualifierPaths maps each import qualifier THIS FILE binds, as the emitted C# spells it, to the package path
	// it names (qualifierPathsOf).
	fileQualifierPaths map[string]string

	// dotImportTargets maps a Go import PATH this file DOT-imports to the class its `using static`
	// names. A dot-imported package's type renders through its package NAME, which is correct only
	// while no other import of the file binds that name. dotImportCollisionQualifier consults it.
	dotImportTargets map[string]string

	// FuncDecl variables
	inFunction      bool
	currentFuncDecl *ast.FuncDecl

	// The `:=` locals declared with a named func type in place of Go's unnamed one (stateFuncLocalType).
	stateFuncLocals map[types.Object]*types.Named

	// currentCgoLift is the //go:cgo_unsafe_args block lift of the declaration being emitted, or nil
	// (cgoUnsafeArgsLift.go): the block-prefix assembly renders its construction line and convCallExpr
	// renders its `unsafe.Pointer(&first)` as the block's pinned box.
	currentCgoLift *cgoUnsafeArgsLift

	// cgoClosureArguments holds, while an unwrapped call through cmd/cgo's check closure converts, what each of the
	// closure's variables stands for (cgoRoute.go).
	cgoClosureArguments map[types.Object]cgoClosureArgument
	// cgoHoistCounter and cgoHoistRendered name and track door 1's once-evaluated element-form operands (ᴍindexN).
	cgoHoistCounter  int
	cgoHoistRendered map[string]bool
	// liftAtCallBoundary marks an anonymous-struct/interface lift reached from a function's OWN
	// parameter/result declaration or from a call argument being passed to a known callee's
	// matching parameter — positions whose type is externally significant ACROSS function scopes,
	// unlike an ordinary function-body-local lift. visitStructType's package-wide dedup registry
	// is otherwise populated only for package-level (!inFunction) lifts, so two different
	// functions referencing the identical anonymous-struct shape purely through their own
	// signatures/call sites could never unify (CS1503: runtime's
	// testTracebackArgs2/testTracebackArgs5, the traceback pre-pass sizing census). Toggled around
	// exactly the four call sites that reach a signature, call-argument or written TYPE-ARGUMENT
	// position (visitFuncDecl's parameter/result loops, convCallExpr's argument classification, and
	// liftExplicitAnonStructTypeArgs) — never left set across an intervening visit.
	//
	// ⚠ The type-argument position was added 2026-09-20 and is the one the original three did not
	// enumerate. It is the same property for the same reason — `F[struct{ f int }]()` written in two
	// functions is ONE Go type — but it failed differently: a call-argument miss unified two lifts
	// badly (CS1503), while a type-argument miss left the reference with no C# name at all, so the
	// deferred marker resolved to raw Go text and the `-tests` gate refused the package outright.
	// See liftExplicitAnonStructTypeArgs for the measured shape and the three-step resolution that
	// makes the registry the only route from that position.
	liftAtCallBoundary bool
	// golibCallScope is the function declaration, or package-level function literal, whose
	// declarations golibCall consults (setGolibCallScope); golibCallScopeNames caches the names it
	// declares, collected on first use.
	golibCallScope      ast.Node
	golibCallScopeNames hashset.HashSet[string]
	// currentFuncSignature is the signature of the function being converted. Invariant: while
	// inFunction is true it is non-nil. Each place that sets inFunction also sets it: visitFuncDecl
	// and manualSignatureLiftPrefix from the declaration's own *types.Func, and convFuncLit with the
	// literal's signature when there is no enclosing declaration (funcSignatureIsLiteralSeed, below).
	// leaveFuncDecl clears it when the declaration ends. Two readers rely on the invariant and call
	// Recv() without a nil check, guarded by inFunction alone: the receiver test in convSelectorExpr
	// and isPointerReceiver. A new route that sets inFunction must set this field as well.
	currentFuncSignature *types.Signature
	// funcSignatureIsLiteralSeed records that currentFuncSignature is a func LITERAL's own signature,
	// seeded by convFuncLit because there was no enclosing declaration to take it from — the state a
	// package-level `var` initializer's literal converts in. The seed exists for nil-safety (the
	// receiver/parameter detection dereferences the field unguarded), but it is NOT an enclosing
	// signature: a literal's pointer parameter is the raw box `ж<T>` with no deref alias, where a
	// DECLARATION's is a value alias over one. Every predicate that reads the signature to decide
	// "is this ident a parameter of the function being emitted" must decline while this is set.
	funcSignatureIsLiteralSeed bool
	// currentReturnSignature is the signature whose RESULTS a `return` currently emits against — the
	// enclosing function's, or a nested function literal's own (set with save/restore in convFuncLit).
	// Distinct from currentFuncSignature (which stays the enclosing func for receiver/param detection).
	currentReturnSignature *types.Signature
	currentFuncName        string
	currentFuncPrefix      *strings.Builder
	// currentFuncHoists receives what is hoisted for a METHOD's body alone, which is emitted beside
	// the method in its holder; nil for a function, whose one prefix takes it (hoistPrefix).
	currentFuncHoists *strings.Builder
	// packageInitLiftName is the name of the PACKAGE-LEVEL declaration whose initializer is
	// currently being converted — the name seed a type lifted from inside a func literal in that
	// initializer takes, standing in for the enclosing function name it has no access to.
	// currentFuncName/currentFuncPrefix are owned by visitFuncDecl and are STALE at package level
	// (see convFuncLit's package-level lift block).
	packageInitLiftName string
	// promotedInterfaceForwarders collects the `this ref` forwarders a DUAL-embed struct owes for
	// methods only its embedded-interface field provides in *T's method set (the pointer-only
	// satisfaction arm in visitStructType); emitted immediately after the struct declaration
	// closes, so the extension surface is complete before go2cs-gen composes the pointer-form
	// adapter the arm's GoImplement record asks for.
	promotedInterfaceForwarders []promotedInterfaceForwarder
	paramNames                  hashset.HashSet[string]
	paramObjects                map[types.Object]bool
	// currentRefReturnPrimary marks the function being visited as a B′-S0 arm-(a) ref-return
	// primary (packageRefReturnPrimaryMethods): its declared return is `ref T` and its bare
	// receiver-returns emit `return ref v;` (visitReturnStmt). Set per function declaration in
	// visitFuncDecl, stale outside one — the same ownership convention as currentFuncName.
	currentRefReturnPrimary bool
	// erasedTypeParams holds the current FUNCTION declaration's pointer-core (erased) type
	// parameters, identity-keyed to their pointer types (see collectErasedTypeParams) — the
	// single source every renderer/classifier consults so the erasure flips coherently, and
	// declined shapes (generic named types, receiver type params) never half-erase. Reset per
	// function declaration; func literals inside the declaration inherit it.
	erasedTypeParams map[*types.TypeParam]*types.Pointer
	// currentFuncCompanionNames holds the current FUNCTION declaration's DESCRIPTOR COMPANION type
	// parameters (see descriptorCompanion.go) — identity-keyed to the declaration's OWN type
	// parameters, so a generic named type's list, or a CALLED generic's parameters, are simply never
	// in the map and no renderer can half-apply the threading. Reset per function declaration; func
	// literals inside the declaration inherit it, which is what lets a `reflect.TypeFor[T]` written
	// inside a closure render the companion the enclosing declaration declared.
	currentFuncCompanionNames map[*types.TypeParam]string
	// currentFuncArrayDimsNames holds the current FUNCTION declaration's ARRAY-DIMS COMPANION type
	// parameters (see arrayDimsCompanion.go), keyed like currentFuncCompanionNames and inherited by
	// func literals the same way, so a `var x T` inside a closure reads the enclosing declaration's
	// companion.
	currentFuncArrayDimsNames map[*types.TypeParam]string
	// shapeWitnessTypeOwner is the generic named type whose declaration is being emitted, so a field naming a witness
	// carrier (`Index[T]`) passes the declaring type's own witness parameter (shapeWitness.go).
	shapeWitnessTypeOwner *types.Named

	// shapeWitnessRefusalExtras is, in the refusal pass, the extra witness parameters the declaration being checked carries
	// (shapeWitnessExtrasOf); emission reads its own (currentShapeWitnessExtras).
	shapeWitnessRefusalExtras map[shapeWitnessExtraKey]string
	// closedConstraintsRecorded holds the (type argument, closed constraint) pairs
	// recordClosedConstraintImplementation has recorded, so each records once. It is also what
	// ends the recursion of a SELF-referential constraint, whose recording renders the closed
	// constraint and so reaches the same pair again. Lazily initialized.
	closedConstraintsRecorded map[string]bool
	// identAddressTakenCache memoizes per-object `&ident` scans of the current function
	// (see identAddressTaken); lazily initialized, keyed by the *types.Object so entries
	// from prior functions are simply never consulted again.
	identAddressTakenCache map[types.Object]bool
	// typeParamArrayAddressCache memoizes typeParamArrayElementAddressTaken per object; lazily initialized and never
	// cleared, on the same per-object reasoning as the cache above.
	typeParamArrayAddressCache map[types.Object]bool
	// nativeFieldViewLocalCache memoizes isNativeFieldArrayViewLocal per local (nativeFieldArrayView.go);
	// lazily initialized and never cleared, on the same per-object reasoning as the cache above.
	nativeFieldViewLocalCache map[types.Object]bool
	// keptArrayDoorConversions marks each `(*[N]E)(p)` rendered through door C's unnamed form, and
	// keptArrayDoorLocalCache memoizes isKeptArrayDoorLocal per local (keptArrayDoor.go), on the same reasoning.
	keptArrayDoorConversions map[*ast.CallExpr]bool
	keptArrayDoorLocalCache  map[types.Object]bool
	// inlineArrayValueReads holds each expression of the file that reads an inline array as a value, with the array's
	// type, or nil where it fills another inline array (inlineArrayValueRead.go); nil until the first question.
	inlineArrayValueReads map[ast.Expr]*types.Array

	// boundedArrayViews marks each conversion that is indexed, or sliced up to a bound, where it is written
	// (outerArrayArgument, keptArrayDoor.go).
	boundedArrayViews map[*ast.CallExpr]bool

	// fieldAccessLocalCache memoizes fieldAccessLocal per local (fieldAccess.go), on the same per-object
	// reasoning: the pointee struct type of a local the provenance rule admits, or nil.
	fieldAccessLocalCache map[types.Object]types.Type
	// fieldAccessResultCache memoizes fieldAccessReturnsReinterpret per callee result (fieldAccess.go).
	fieldAccessResultCache map[fieldAccessResult]bool
	// captureAnalysisDecl is the declaration whose body performVariableAnalysis is currently
	// walking — the real FuncDecl, or visitValueSpec's SYNTHETIC wrapper for a package-level
	// func-literal initializer. The shared-capture routing's write scan (varShareFacts) reads
	// it: it must match the tree processPotentialCapture is analyzing, which currentFuncDecl
	// does not during synthetic analysis (it still points at the previously visited function).
	captureAnalysisDecl *ast.FuncDecl
	// captureShareFactsCache memoizes varShareFacts per captured variable (reset per
	// performVariableAnalysis; variable objects are function-unique so entries never collide).
	captureShareFactsCache map[types.Object]captureShareFacts
	// funcLitHeapBoxParamNames holds the RENDERED names of the function literal parameters that
	// need an entry-time heap box (see funcLitHeapBoxParamIdents) — set transiently by
	// convFuncLit around exactly the signature-generation calls (convFuncType for a plain
	// literal, iifeParamNames for an IIFE) so the parameter emits under its incoming `ʗp` name,
	// and nil otherwise. A literal's signature is generated from SYNTHESIZED vars (see
	// getSignature) that can never match the identEscapesHeap entries paramNeedsHeapBox keys
	// on, so the box decision travels by name here.
	funcLitHeapBoxParamNames hashset.HashSet[string]
	// packageLevelFuncLitBody is the body of the function literal whose signature is being written, for a literal
	// outside every function declaration, and nil otherwise (bodyUsesBlankDiscard).
	packageLevelFuncLitBody *ast.BlockStmt
	// funcLitProxyParamTypes maps a function literal parameter's Go name to the CONSTRAINT-PROXY
	// C# type it must be DECLARED as — for a literal passed to a generic call whose type argument
	// resolved to a proxy (see constraintProxyLitTypes). Set transiently by convFuncLit around
	// exactly the signature-generation call, like funcLitHeapBoxParamNames beside it, and nil
	// otherwise: the parameter then arrives under a synthesized name at the proxy type and the
	// body prologue re-declares the Go name at its natural type. Same incoming-name-plus-prologue
	// shape the heap-box parameters use.
	funcLitProxyParamTypes map[string]string
	// funcLitEntries collects this FILE's function-literal name records — the Go source-line span
	// and the dotted counter suffix Go's compiler names each literal with (`1` for Outer.func1,
	// `1.2` for the second literal nested directly inside it) — appended per function declaration
	// by collectFuncLitNames and emitted as the file's GoPositionMap record's funcLits argument
	// (see finalizePositionMap). Pure AST facts, recorded at declaration-visit time so no emission
	// reordering, collapse, or double conversion of an expression can perturb the counter.
	funcLitEntries []funcLitEntry
	// deferredClosureLit is the Go func literal a defer statement hands straight to defer (`defer func() { … }()`),
	// set by visitDeferStmt for the conversion of its call only; convFuncLit marks that literal's lambda with the
	// deferred-closure sentinels (markDeferredClosureBody) and clears it, so no other literal (a nested one, an
	// argument of the deferred call) is ever marked.
	deferredClosureLit *ast.FuncLit
	// deferGoResultLit is the func literal with results that a defer or go statement calls (resultLiteralCallee), set for
	// the conversion of that call only; convFuncLit states its result type.
	deferGoResultLit *ast.FuncLit
	// methodValueEntries collects this FILE's value-receiver method values -- the Go line and the
	// `pkg.Recv.Method` Go names the `-fm` wrapper by -- appended per function declaration beside the
	// literal names (collectMethodValueNames) and emitted as the record's methodValues argument.
	methodValueEntries []methodValueEntry
	varNames           map[*types.Var]string
	hasDefer           bool
	hasRecover         bool
	// pendingTypeAccess carries an explicit C# access modifier ("public ") for the type
	// declaration currently being emitted — set by visitTypeSpec for an unexported type that
	// must be publicized (used as an exported struct field; see packagePublicizedTypes), and
	// consumed (read and cleared) by the type-kind emitter (visitArrayType/visitStructType/…).
	pendingTypeAccess string

	// pendingConstraintLift says the next visitInterfaceType lifts a type parameter's constraint written in place
	// (liftTypeParamConstraints). Read and cleared on entry, as pendingTypeAccess is.
	pendingConstraintLift bool

	// pendingTypeDoc carries the doc comment of the type spec being declared to the forward-declaration
	// type-kind emitters (named ident, array/slice, map, chan, func, pointer and cross-package types),
	// which write it after their leading line break; see writePendingTypeDoc. The struct and interface
	// emitters take the doc as an argument instead.
	pendingTypeDoc    *ast.CommentGroup
	pendingTypeDocPos token.Pos

	// pendingTypeComment carries the TRAILING comment of the type spec being declared (Go's
	// `type sortedHint int // hint for pdqsort`) to the emitter that writes the declaration line, which
	// writes it after the line's code and any /*fact*/ block; see writePendingTypeComment. It is keyed by
	// the declared type, so a lifted or nested declaration written first never takes it.
	pendingTypeComment       *ast.CommentGroup
	pendingTypeCommentAnchor token.Pos
	pendingTypeCommentType   types.Type
	// clauseSpans maps the colon of each case and select clause to the source span its leading comments
	// are taken from; noteClauseSpans fills it per switch and select, writeLeadingBodyComments reads it.
	clauseSpans map[token.Pos]clauseSpan
	// heldComments holds, by colon, the pending comments of a clause the lowering emits after clauses
	// that follow it in the source; holdClauseComments fills it, releaseClauseComments empties it.
	heldComments map[token.Pos][]token.Pos
	// inValueSpec is set while visitValueSpec converts a spec, so a struct it lifts ahead of the var does
	// not open a second line after the spec's own (visitStructType, class L).
	inValueSpec bool
	// funcLitRbrace is the closing brace of the func literal whose body is being visited; a comment past it
	// on a statement's line labels the literal, not the statement (writeTrailingComment).
	funcLitRbrace token.Pos
	// trailingCommentAnchor is where, in outputBuilder, the first line of the statement just written ends,
	// when that statement emitted more lines after it: a tuple assignment's follow-up lines (`lhs =
	// (tmp is {} fnᴛ1 ? new T(fnᴛ1) : null);`). The statement's Go end-of-line comment belongs on that first
	// line, beside the call it describes (writeTrailingComment); visitListStmt clears it.
	trailingCommentAnchor commentAnchor
	// manualConversion mirrors the file entry's flag: this file's destination `.cs` is a hand-owned
	// manual conversion, so the visit still feeds package-wide state but the emitted text lands in
	// the non-compiled `.cs.auto` review sibling. Consulted by recordTypeAccessibility, which must
	// not declare the accessibility of types the hand-written file owns.
	manualConversion bool
	// handOwnedTypeNames mirrors the file entry's set: for a hand-owned file, the type names the package's
	// C# sources declare (funcDeclClass writes a holder only for one of them); nil for any other file.
	handOwnedTypeNames map[string]bool
	// sourceFilePath is the ABSOLUTE-able path of the Go file this visitor is converting, kept so
	// the position map can record the source identity Go itself would have baked for the same build
	// (goSourceIdentity). Mirrors the file entry, which the driver does not hand back to the writer.
	sourceFilePath string
	// lineComments are the file's spans between line comments, once lineCommentsRead (lineCommentSpans).
	lineComments     []lineCommentSpan
	lineCommentsRead bool
	// cgoBindings mirrors the file entry's: this tree is cmd/cgo's types file, which no Go source of the package wrote.
	cgoBindings bool
	// namedReturnDeferMode is set when the current function has named return values AND uses
	// defer/recover. Such a function is emitted as a block body that declares the named returns
	// *outside* the `func((defer, recover) => …)` wrapper (so deferred code, including recover,
	// mutates them by closure) and returns them *after* the wrapper runs — matching Go, where a
	// `return` assigns the result params, runs the defers, then returns the (possibly-mutated)
	// result params. namedReturnNames holds those result identifiers in order.
	namedReturnDeferMode bool
	namedReturnNames     []string
	// inGoFrame is set while emitting the body of a function whose defer/recover scope is a
	// GoFrame — the ref-struct frame declared beside an INLINE body inside try/catch/finally
	// (docs/Phase4/DESIGN-closure-emission.md §4) — rather than the `func((defer, recover) => …)`
	// execution-context lambda. It is what visitDeferStmt consults to register into the frame
	// (`deferǃ(f, a, ref ᒐ)`) instead of calling the wrapper's `defer` delegate, so it must be
	// FALSE while a nested function literal's own body is converted: that literal owns its own
	// defer scope, and a ref struct cannot be captured by a lambda in any case. convFuncLit saves
	// and restores it for exactly that reason.
	inGoFrame bool
	// rangeFuncFrameDecls and rangeFuncFrameResults belong to the function whose frame is being emitted, when its
	// results are unnamed and a lowered range-over-func loop returns from it: the declarations of the result
	// temporaries, which go ahead of the frame, and their names, which the frame's catch arm returns (see
	// hoistRangeFuncResult). convFuncLit saves and restores both, as it does inGoFrame.
	rangeFuncFrameDecls   string
	rangeFuncFrameResults []string
	// openGoFrames counts the GoFrame scopes currently open around the emission point — the
	// enclosing function's, plus one per nested function literal that carries its own. The frame
	// LOCALS need no numbering: a C# lambda or local function may shadow an enclosing method local,
	// so every frame in every emitted function reads under the same name. The named-result exit
	// LABEL does need it, because labels do NOT shadow — repeating one from the enclosing method
	// inside a lambda is CS0158. Zero when no frame is open.
	openGoFrames int
	// goFrameNamedExit records that the body emitted at least one `goto ᒐdone;` — the named-result
	// form's early exit (§4.4). The label is emitted only when something targets it, so a function
	// whose body simply falls off the end carries no unreferenced label.
	goFrameNamedExit bool
	// loweredDefers holds the current function's defer→finally lowered sites in SOURCE order, and
	// loweredDeferIndex maps each admitted DeferStmt to its position in that slice so
	// visitDeferStmt can find its own entry. Both are empty for every function that does not
	// qualify, which is the overwhelming majority — see deferFinallyLowering.go for the gates.
	loweredDefers     []*loweredDefer
	loweredDeferIndex map[*ast.DeferStmt]int
	// renderingInlinedGoDeferArg is set while convExprList renders a go/defer call's constant argument
	// that stays inside the thunk's call (goDeferConstArgs.go): its string literal takes an ordinary
	// argument's form rather than the at-site `(@string)` cast an eager argument takes.
	renderingInlinedGoDeferArg bool

	// renderingTypeParamConst is set while convExpr renders the inside of a constant it materializes through
	// ConvertToType<T> (see convExpr), so a constant nested in it is not materialized a second time.
	renderingTypeParamConst bool
	// entryAliasBoxPaths maps a parameter's entry deref ALIAS to the box expression it was declared
	// from (`c` → `Ꮡc.DerefOrNull()`). The alias is declared INSIDE the frame's try, so the finally
	// cannot name it and a lowered defer's call is re-rooted on the box instead.
	entryAliasBoxPaths map[string]string
	// closureRepointedParams holds the current declaration's pointer parameters that a func literal
	// assigns: they keep their box, take no entry alias, and every value read renders `Ꮡp.Value`
	// (see closureRepointedPointerParams).
	closureRepointedParams map[types.Object]bool

	// literalPointerParamCache keeps the answers of literalPointerParamIsBoxedLocal.
	literalPointerParamCache map[types.Object]bool

	// addressTakenPointerParamsSet memoizes addressTakenPointerParams for addressTakenPointerParamsDecl: the current
	// declaration's pointer parameters whose own address is taken, declared as heap-boxed locals
	// (see pointerParamIsBoxedLocal).
	addressTakenPointerParamsDecl *ast.FuncDecl
	addressTakenPointerParamsSet  map[types.Object]bool
	// blankResultNames interns the generated slot name for each BLANK (`_`) result of a
	// namedReturnDefer signature — Go allows mixing blank and named results
	// (`func parse(…) (_ *Regexp, err error)`), and the blank slot still needs a C# local so
	// returns can write it and the post-defer return can read it back. Keyed by the result's
	// *types.Var so every render site of the same slot agrees on one name.
	blankResultNames map[*types.Var]string
	useUnsafeFunc    bool
	capturedVarCount map[string]int
	tempVarCount     map[string]int
	// The names getBindingTempVarName handed out in the current function, and those getTempVarName handed out that a
	// statement now being visited can see (visitRangeStmt drops its loop's when it ends).
	bindingTempNames    map[string]bool
	tempVarNamesInScope []string

	// BlockStmt variables
	blocks                 Stack[*strings.Builder]
	firstStatementIsReturn bool
	// tupleTempIndex numbers the multi-value-call expansion temp markers monotonically per
	// file (see convExprList's tuple-arg expansion).
	tupleTempIndex int
	// functionTemps caches the emitting function's type-switch label count and expression-switch nesting, which bound
	// where its statement temps start (tempNumbering.go).
	functionTemps functionTempRanges
	// packageLevelFuncLit is the outermost func literal of a package-level initializer while its body is emitted, the
	// scope tempRanges counts when there is no enclosing function declaration (convFuncLit sets and restores it).
	packageLevelFuncLit *ast.FuncLit
	// operandTemps maps each call or receive the current statement hoisted into its prelude to the temp that holds
	// its result (operandOrder.go); convExpr renders the temp in its place.
	operandTemps map[ast.Expr]string

	// spanOperandTemps tells, by temp name, whether a hoisted operand is a string literal sliced in place, a
	// ReadOnlySpan<byte> that an append takes with no spread marker (isSlicedU8StringLiteral).
	spanOperandTemps map[string]bool
	// operandOrderCall is the call of the go or defer statement being ordered (beginCallOperandOrder), whose callee and
	// arguments are the statement's operands.
	operandOrderCall *ast.CallExpr

	// operandHoistCount counts the hoists beginOperandOrder has written, so a loop header can tell that its condition
	// spilled a prelude (visitForStmt), as it tells a tuple spread by tupleTempIndex.
	operandHoistCount int
	// assignIsPermutation: the assignment being converted only rearranges its own operands (tupleIsPermutation).
	assignIsPermutation bool

	// receiverCopyCount counts the method-value receiver copies declareReceiverCopy has written to a statement's prelude.
	// A loop condition that wrote one spilled an evaluating pre-statement, which must run before every pass, never once
	// ahead of the loop (visitForStmt).
	receiverCopyCount int
	// operandHoistSink and operandHoistEnd mark where the last hoist ended, so a capture declaration written straight
	// after it does not open with a blank line.
	operandHoistSink *strings.Builder
	operandHoistEnd  int
	// shortCircuitPrefix collects, while the right operand of an && or || converts, the sequencing patterns a
	// multi-value spread in it needs (`g() is var (ᴛ1, ᴛ2) && `); convBinaryExpr writes them at the operand's head,
	// so they run only when the operand does (operandOrder.go, convShortCircuitOperand). nil outside one, and inside
	// a func literal's body, whose statements have preludes of their own.
	shortCircuitPrefix *strings.Builder
	// overlappedDoorSpreadSink is set while a spread's inner call converts into a statement prelude
	// (convExprList), which writes the user-owned IOCP door's after-call statements right after the spread's
	// tuple: a package-level initializer relocated into its init method then has a statement for them to follow.
	overlappedDoorSpreadSink bool
	// shortCircuitTempCount counts the tuple temps a short-circuit prefix numbered from tupleTempIndex: they live in
	// the operand, not in a prelude, so a loop condition that took one did not spill (visitForStmt, spilledTupleTemps).
	shortCircuitTempCount int
	// operandSharedLocals caches, for operandSharedLocalsFile, the locals a call can write (operandOrderSharedLocals).
	operandSharedLocals     map[*types.Var]bool
	operandSharedLocalsFile *ast.File

	// operandLiteralReturns caches, for operandLiteralReturnsFile, the func literal of each return statement inside one
	// (operandReturnLiterals).
	operandLiteralReturns     map[*ast.ReturnStmt]*ast.FuncLit
	operandLiteralReturnsFile *ast.File
	// inForPost is set while emitting a for-loop's POST statement. A deref-aliased pointer
	// param/box repointed in the post (`for ; scope != nil; scope = scope.Outer`) expands to a
	// box-repoint PLUS a value re-alias (`Ꮡscope = scope.Outer; scope = ref Ꮡscope…`). The
	// post clause holds no `;`, so each re-alias is collected in forPostReAlias and visitForStmt
	// appends it to the clause as an expression list (`Ꮡscope = scope.Outer, scope = ref Ꮡscope…`),
	// or as statements after a post that spilled out of the header.
	inForPost      bool
	forPostReAlias []string
	// forPerIterVars holds the `for i := …` clause variables currently emitted with Go 1.22+
	// per-iteration semantics (see forClausePerIterVars): the clause drives a renamed carrier
	// and the body re-declares the variable fresh each pass. convertToHeapTypeDecl consults it
	// so the carrier stays a plain value — a boxed variable's fresh box is emitted inside the
	// body per iteration, never hoisted at the declaration site.
	forPerIterVars map[types.Object]bool
	// forClauseIdents holds every ident in such a loop's init, condition and post: each names the
	// plain carrier, so convIdent never reads it through a box, even inside a func literal whose
	// closures capture the variable by box.
	forClauseIdents map[*ast.Ident]bool
	// perLoopVarFiles caches, per source file, whether its loops declare one variable per loop
	// (a file before go1.22, see loopVarsPerLoop). sharedVarRanges holds the `for k, v := range`
	// loops of such a file whose variables were declared before the loop, which visitRangeStmt
	// then assigns each iteration exactly as it does for `for k, v = range`. sharedVarFors holds the
	// three-clause loops of such a file already wrapped in their own block (visitSharedVarForStmt).
	perLoopVarFiles map[*token.File]bool
	sharedVarRanges map[*ast.RangeStmt]bool
	sharedVarFors   map[*ast.ForStmt]bool
	// loopCopyBackStack parallels the enclosing loop nesting during body emission. Each entry
	// holds the per-iteration copy-back statements (`iᴛ1 = i;`) an unlabeled `continue` must
	// emit before transferring to the post clause (nil for range loops and for loops whose
	// per-iteration variables are never written in the body).
	loopCopyBackStack [][]string
	// continueTargetStack parallels the enclosing C# ITERATION-statement nesting during body
	// emission: a loop entry per Go for/range loop, a wrapper entry per `do { … } while (false)`
	// switch-break wrap (visitSwitchStmtCore). When the top is a wrapper, an unlabeled `continue`
	// cannot be emitted bare — C# would bind it to the wrapper — so it emits `goto` to the nearest
	// enclosing LOOP entry's end-of-body label, marking the label used so the loop declares it
	// (see wrappedContinueLoopLabel / prepareLoopContinueTarget).
	continueTargetStack     []*continueTargetEntry
	patternSwitchDepth      int // pattern switches open around the emission point; names the next one's `ᴛ`, then ᴛ<labels+depth> (switchTagTempName)
	typeSwitchTempBase      int // labels of the type-switch clauses enclosing the emission point; a nested clause's `ᴛ<n>` temps start past them (visitTypeSwitchStmtCore)
	lastStatementWasReturn  bool
	lastReturnIndentLevel   int
	identEscapesHeap        map[types.Object]bool
	tightenedConsts         map[*types.Const]*types.Basic // Function-local untyped consts declared at their single concrete use type (see performUntypedConstAnalysis)
	sstringEligible         map[types.Object]bool         // String locals emittable as stack-only sstring (see FileEntry.sstringEligible)
	ssliceEligible          map[types.Object]bool         // Variadic params emittable as stack-only sslice (see FileEntry.ssliceEligible)
	packForwardOnly         map[types.Object]bool         // Variadic params whose only use is a forward (see FileEntry.packForwardOnly)
	sstringConvExprs        map[*ast.CallExpr]bool        // `string(x)` conversions that emit `(sstring)x` (see FileEntry.sstringConvExprs)
	emitStringConvAsSString bool                          // Transient: while emitting an eligible decl's RHS, a string([]byte) conversion emits `(sstring)` not `(@string)`
	sstringHoistedConvExprs map[*ast.CallExpr]string      // Per-func: eligible `string(x)` uses lifted to a shared sstring temp — each emits the temp NAME (see planSStringHoists)
	sstringHoistsByStmt     map[ast.Stmt][]sstringHoist   // Per-func: hoisted sstring temp decls to inject before a top-level body statement (its anchor)
	suppressSStringHoist    bool                          // Transient: while rendering a hoisted temp's OWN initializer, ignore sstringHoistedConvExprs so the real `((sstring)x)` view is emitted
	deadUnsafePointerBoxes  map[*ast.CallExpr]bool        // `unsafe.Pointer(x)` conversions whose wrapper object an enclosing `uintptr(…)` reads straight back — emitted without it (see markDeadUnsafePointerBox)
	systemCallPointers      map[*ast.CallExpr]bool        // `unsafe.Pointer(x)` conversions in a system call's arguments (see markSystemCallPointers)
	carriedPointerCasts     map[*ast.CallExpr]bool        // `unsafe.Pointer(x)` conversions handed to golib as a POINTER: unsafe.Add's first argument and the P of an arithmetic form (see pointerArithmetic.go)
	pointerArithmeticBase   *ast.CallExpr                 // the `uintptr(P)` leaf of the arithmetic form being rendered; it renders as pointerArithmeticSentinel
	identNames              map[*ast.Ident]string         // Local identifiers to adjusted names map
	isReassigned            map[*ast.Ident]bool           // Local identifiers to reassignment status map
	initScopeShapes         map[ast.Stmt]initScopeShape   // Per-func: how a head if/switch/type switch emits its init (analyzeInitScopes)

	// fileCaptureModeBoxIdents is set only on a per-file escape-analysis worker: its capture-mode box marks, merged
	// into packageCaptureModeBoxIdents after every worker finishes (see markCaptureModeBoxIdent).
	fileCaptureModeBoxIdents map[types.Object]bool

	// The per-file warning entry facts (warningEntries.go): the locals the emission referenced by
	// name, the locals it declared with a constant initializer, and the package variables it
	// declared with no initializer.
	renderedLocals            map[types.Object]bool
	constantInitializedLocals []types.Object
	unassignedFieldCandidates []unassignedFieldCandidate

	// narrowArithmeticCasts maps a non-constant narrow-integer arithmetic expression to the C# type
	// its own emission is cast back to, because its consumer is not wrap-invariant (see
	// markNarrowArithmeticContexts). convBinaryExpr and convUnaryExpr consult it.
	narrowArithmeticCasts map[ast.Expr]string

	// chanDirNarrowSlots maps an expression that fills a DIRECTIONAL channel slot of a composite
	// literal, or a send operand, with a bidirectional channel to that slot type (see
	// markChanDirNarrowSlots). convExpr re-stamps its rendering through chanDirNarrowedSlot.
	chanDirNarrowSlots map[ast.Expr]types.Type

	// sliceIntoTypeParamSlots maps an expression of an unnamed slice type to the type parameter that Go assigns it to
	// (see markSliceIntoTypeParamSlots). convExpr wraps its rendering through sliceIntoTypeParamSlot.
	sliceIntoTypeParamSlots map[ast.Expr]types.Type

	// foreignStructMoveSlots maps an expression to the struct types it moves between, both of other packages and one of
	// them unnamed (see markForeignStructMove).
	foreignStructMoveSlots map[ast.Expr]foreignStructMove

	// emptyInterfaceFuncLits marks the func literals whose Go destination is an empty interface, at
	// any position (see markEmptyInterfaceFuncLits). convFuncLit then states the declared result type.
	emptyInterfaceFuncLits map[*ast.FuncLit]bool

	// runeLiteralForms marks the rune literals that render without `(rune)` (see markRuneLiteralForms);
	// convBasicLit consults it, and an unmarked literal keeps the cast.
	runeLiteralForms map[*ast.BasicLit]runeLiteralForm

	// fileFuncDecls is the current file's function declarations by object (collectFileFuncDecls), for
	// the recursive callee question methodSetConstraintNeeded asks.
	fileFuncDecls map[*types.Func]*ast.FuncDecl

	// unsizedZeroExempt marks the file's comma-ok map reads whose value a miss never shows
	// (collectUnsizedZeroExemptReads); their miss passes no builtin.GoZero factory.
	unsizedZeroExempt map[*ast.IndexExpr]bool

	// unsizedNewStores maps a `p := new(T)` whose zero a type parameter can leave short to the `*p = x` that overwrites
	// it on the next statement (collectUnsizedNewStores); the pair emits as one box built from x, and
	// unsizedNewStoreStmts holds the store statements that pairing absorbs.
	unsizedNewStores     map[*ast.CallExpr]*ast.AssignStmt
	unsizedNewStoreStmts map[ast.Stmt]bool

	// untypedConstContexts maps an UNTYPED constant subexpression to the resolved type of its
	// enclosing typed constant expression — the context go/types drops when it leaves constant
	// operands untyped (see markUntypedConstContexts). convBasicLit consults it for the F/D
	// float-literal suffix and the postfix `.i()` complex64/complex128 overload choice.
	untypedConstContexts map[ast.Expr]types.Type

	// constConversionArgs holds the constant argument of every conversion, `complex128(c)`, whose rendering has the
	// cast already (see markUntypedConstContexts and realConstInComplexSlot).
	constConversionArgs map[ast.Expr]bool

	// complexShiftCounts holds the count of every shift by a complex constant, `1 << (2 + 0i)` or `x << 0i`.
	complexShiftCounts map[ast.Expr]bool

	// typedShiftCounts holds the constant shift counts that typeFractionalShiftCount gave the type uint.
	typedShiftCounts map[ast.Expr]bool

	// boolSlots holds every expression of a bool type parameter's type that stands where C# needs a bool (markBoolSlots).
	boolSlots map[ast.Expr]bool

	// zeroSizeFieldStores maps an assignment TARGET that selects a readonly zero-size layout field to
	// the generated accessor its store is lowered through (see markZeroSizeFieldStores).
	// convSelectorExpr consults it.
	zeroSizeFieldStores map[*ast.SelectorExpr]string

	// headerFieldStores holds the store targets that select a field of a slice's or string's header through a pointer,
	// each with that store (see markHeaderFieldStores).
	headerFieldStores map[*ast.SelectorExpr]*headerFieldStore

	// headerFieldStoreBoxes holds the variable each store target of an interface's header reads its pointer from, where
	// that pointer is an expression its statement evaluates once (see interfaceHeaderFieldCommits).
	headerFieldStoreBoxes map[*ast.SelectorExpr]string
	// zeroSizeStorePlain is the zero-size store target whose PLAIN selector convSelectorExpr is rendering for
	// zeroSizeFieldStoreTarget, which cuts the field off that rendering to reach its struct; the field property
	// route (fieldPropertySelector) leaves it to the box form, whose base is that struct.
	zeroSizeStorePlain *ast.SelectorExpr

	// discardedDereferences holds the current function's pointer names that are dereferenced for a value nothing takes
	// (discardedDereference.go).
	discardedDereferences map[*ast.Ident]bool
	// discardedMethodValues holds the interface method values that go to a local variable nothing reads.
	discardedMethodValues map[*ast.SelectorExpr]bool
	// fieldAddressFused is the field selection `p.arr` whose address convUnaryExpr is rendering for an element
	// address to fuse with, `&p.arr[i]` as `p.at(T.Ꮡarr, i)`: the address property route (fieldAddressProperty)
	// leaves it to the accessor's view, whose accessor the fusion takes.
	fieldAddressFused *ast.SelectorExpr
	funcLevelDecls    map[string]*types.Var // Function-level local declarations of the current function (for global-shadow qualification)
	// funcScopeVarNames holds the Go name of every variable declared ANYWHERE in the current
	// function — receiver, parameters, results and locals at every nesting depth, including inside
	// func literals. A bare type name spelled by the EMITTER (the `Type.Ꮡfield` box accessor) binds
	// to such a variable rather than to the type wherever one exists, so boxAccessorType qualifies
	// against this set. Repopulated per function by performVariableAnalysis.
	funcScopeVarNames hashset.HashSet[string]
	scopeStack        []map[string]*types.Var // Stack of local variable scopes
	lambdaCapture     *LambdaCapture          // Lambda capture tracking
}

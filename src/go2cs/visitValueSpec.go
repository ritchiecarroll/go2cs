// visitValueSpec.go - Gbtc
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
	"unicode/utf8"
)

// varPlaceholderFormat is the line the converter writes where a manualConversionVars registration
// displaces a package-level var declaration (funcPlaceholderFormat's twin for vars).
const varPlaceholderFormat = "// go2cs generated this placeholder — var %s is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])"

// constPlaceholderFormat is varPlaceholderFormat's twin for a manualConversionConsts registration.
const constPlaceholderFormat = "// go2cs generated this placeholder — const %s is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])"

// visitValueSpec converts one spec of a const or var declaration. doc is the comment it writes above the
// spec (visitGenDecl's specDoc); declDoc is the declaration's own doc, which the //go:linkname and
// //go:embed reads take together with valueSpec.Doc.
func (v *Visitor) visitValueSpec(valueSpec *ast.ValueSpec, doc, declDoc *ast.CommentGroup, tok token.Token) {
	defer func(saved bool) { v.inValueSpec = saved }(v.inValueSpec)
	v.inValueSpec = true

	// A local `var` declaration reads its values after the calls in them, as `:=` does (operandOrder.go); the
	// prelude goes before the declaration. A package-level one has no statement slot (a named limit).
	if v.inFunction && tok == token.VAR && len(valueSpec.Values) == len(valueSpec.Names) {
		names := make([]ast.Expr, len(valueSpec.Names))

		for i, name := range valueSpec.Names {
			names[i] = name
		}

		v.operandOrderTargets = v.operandStoreTargets(names)
		endOperandOrder := v.beginOperandOrderPrelude(valueSpec.Values...)
		defer endOperandOrder()
	} else if v.inFunction && tok == token.VAR && len(valueSpec.Values) == 1 {
		endOperandOrder := v.beginOperandOrderPrelude(v.tupleOperands(len(valueSpec.Names), valueSpec.Values)...)
		defer endOperandOrder()
	}

	v.outputBuilder.WriteString(v.newline)

	// The comments before the spec go above its doc; those inside it are written where the spec's own
	// emission reaches them (a composite literal's, writeListComments). Any it does not reach are put
	// above the doc once the spec is written, where every comment inside a spec used to go.
	if v.options.includeComments {
		v.writeStandAloneCommentString(v.outputBuilder, valueSpec.Pos(), doc, "")

		defer func(docOffset int) {
			unreached := &strings.Builder{}
			v.writeStandAloneCommentString(unreached, valueSpec.End(), nil, "")
			v.spliceOutput(docOffset, unreached.String())
		}(v.outputBuilder.Len())
	}

	v.writeDoc(doc, token.NoPos)

	// A var displaced by manualConversionVars, or a const by manualConversionConsts: its hand-owned member
	// replaces the declaration. Only a spec that declares that one name can be displaced; a registered
	// name sharing a spec is refused rather than split, since nothing in the corpus needs it.
	if (tok == token.VAR || tok == token.CONST) && !v.inFunction {
		for _, name := range valueSpec.Names {
			placeholder := varPlaceholderFormat

			if tok == token.CONST {
				if !v.isManualConst(name.Name) {
					continue
				}

				placeholder = constPlaceholderFormat
			} else if !v.isManualVar(name.Name) {
				continue
			}

			if len(valueSpec.Names) != 1 {
				panic(fmt.Sprintf("@visitValueSpec - manual conversion entry %s shares its spec with other names; declare it alone", name.Name))
			}

			v.writeOutput(placeholder, name.Name)
			v.discardStandAloneComments(valueSpec.Pos(), valueSpec.End())
			return
		}
	}

	if tok == token.VAR {
		// A PACKAGE-LEVEL var whose initializer contains a func LITERAL (`var Support =
		// sync.OnceValue(func() bool { … })` — internal/syscall/windows) needs the same
		// per-function variable analysis a declared function gets — shadow renames,
		// reassignment tracking, capture state — for the literal's body. Wrap the initializers
		// in a synthetic function so the analysis walks them; without it the body's locals
		// emitted against stale/empty analysis state (`nint n += i` — CS1002 cascade).
		if !v.inFunction && len(valueSpec.Values) > 0 {
			hasFuncLit := false

			for _, value := range valueSpec.Values {
				ast.Inspect(value, func(n ast.Node) bool {
					if _, ok := n.(*ast.FuncLit); ok {
						hasFuncLit = true
						return false
					}

					return !hasFuncLit
				})
			}

			if hasFuncLit {
				stmts := make([]ast.Stmt, 0, len(valueSpec.Values))

				for _, value := range valueSpec.Values {
					stmts = append(stmts, &ast.ExprStmt{X: value})
				}

				syntheticDecl := &ast.FuncDecl{
					Name: ast.NewIdent(""),
					Type: &ast.FuncType{Params: &ast.FieldList{}},
					Body: &ast.BlockStmt{List: stmts},
				}

				// performVariableAnalysis writes v.varNames, which visitFuncDecl allocates
				// per REAL function — a global func-literal var declared BEFORE any function
				// in the file hit a nil map (recovered panic that silently DROPPED the rest
				// of the file, csproj references included — CrossPkgUser's CheckFunc), and
				// one declared after inherited the PREVIOUS function's stale rename table.
				// Give the synthetic decl its own fresh table.
				v.varNames = make(map[*types.Var]string)

				v.performVariableAnalysis(syntheticDecl, types.NewSignatureType(nil, nil, nil, nil, nil, false))
				v.performUntypedConstAnalysis(syntheticDecl)
			}
		}

		// A package-level `var a, b = f()` — ONE call initializer whose result tuple Go
		// deconstructs across the names. C# field initializers cannot deconstruct, so the
		// per-name loop below assigned the WHOLE ValueTuple to the first field (CS0029 —
		// edwards25519's `var identity, _ = new(Point).SetBytes(…)`) and left the rest
		// uninitialized. Route through the ValueTuple component-read emission instead.
		// In-function specs keep the existing path (`:=` tuples are visitAssignStmt's).
		//
		// A two-value TYPE ASSERTION (`var y, ok = x.(T)`) deconstructs the identical way — Go's
		// comma-ok form is not exclusive to `:=`, and go/types marks the assertion's own type a
		// 2-tuple in EITHER declaration form (the isTuple check below already accounts for it
		// correctly). The CallExpr-only gate simply never considered the shape: runtime's
		// gc_test.go testAssertVar assigned the whole `(error?, bool)` tuple to a bare `error y`
		// with `ok` left `default` (CS0029) — same defect this branch exists to prevent, one
		// expression kind short of catching it.
		//
		// A TYPED package-level spec (`var ga, gb any = anys()`) takes the same route, each component
		// converted to the declared type (see visitPackageTupleVarSpec).
		//
		// The comma-ok map index and channel receive (`var v, ok = m[k]`, `= <-ch`) and a parenthesized
		// initializer take it too: typedTupleSpecContexts names every tuple form and the contexts that render it.
		if !v.inFunction && len(valueSpec.Names) > 1 && len(valueSpec.Values) == 1 {
			if contexts, ok := v.typedTupleSpecContexts(valueSpec.Values[0]); ok {
				if tuple, isTuple := v.info.TypeOf(valueSpec.Values[0]).(*types.Tuple); isTuple && tuple.Len() == len(valueSpec.Names) {
					v.visitPackageTupleVarSpec(valueSpec, tuple, contexts)
					return
				}
			}
		}

		// A FUNCTION-LOCAL `var a, b T = pair()` — a TYPED spec fed by ONE multi-value expression — takes each
		// result in turn, converted to T, as an assignment does. The per-name loop below has no such form: it
		// assigned the WHOLE tuple to the first name and defaulted the rest, which C# accepts silently wherever
		// the tuple converts to T (`any`, an interface: `{1 x} <nil>` where Go prints `1 x`) and refuses
		// elsewhere (a func type, CS0029). Deconstruct into temps, then declare each name from its temp through
		// typedTupleElementConversion. The expression is a call, or one of Go's comma-ok forms (`var v, ok any =
		// m[k]`, `= x.(T)`, `= <-ch`), which go/types types as a 2-tuple in a declaration exactly as in `:=`. A
		// name that gets a heap box (its address is taken) is declared through its box and then assigned, so
		// the write lands in the box the `Ꮡname` pointer reads.
		//
		// An UNTYPED spec (`var name, offset, abs = t.locabs()` — a grouped var spec is not a `:=`, so
		// visitAssignStmt never sees it) takes the same branch, each name typed by its own result. With no
		// boxed name it is the plain C# deconstruction (`var (name, offset, abs) = t.locabs();`), matching the
		// `:=` form; with one it takes the temps and the box like the typed spec. The box gate is "does this
		// name get a `Ꮡname` BOX" (identHasHeapBox), NOT the raw identEscapesHeap flag, which the escape
		// analysis blanket-sets for every inherently heap-allocated local (pointer/slice/map/chan/interface/func)
		// with no box behind it: reading the raw flag rejected `var ctx, cancel = context.WithCancel(ctx)` (net
		// sendfile_test), the trap paramAddressTakenNeedsBox documents.
		if v.inFunction && len(valueSpec.Names) > 1 && len(valueSpec.Values) == 1 {
			if contexts, ok := v.typedTupleSpecContexts(valueSpec.Values[0]); ok {
				tuple, isTuple := v.info.TypeOf(valueSpec.Values[0]).(*types.Tuple)

				if isTuple && tuple.Len() == len(valueSpec.Names) {
					// A funnel call passing a pointer declares its keep-alive temp before the declaration, as a var of
					// one name does (syscallKeepAliveDeclSink); the statement drain keeps it alive after.
					keepAliveSink := &strings.Builder{}
					savedKeepAliveSink := v.syscallKeepAliveDeclSink
					v.syscallKeepAliveDeclSink = keepAliveSink

					// What the call needs ahead of the statement, a multi-value call spread into it included
					// (`var r, n = two(first(three()))`, convExprList), goes before the declaration.
					hoistBuf := &strings.Builder{}
					savedHoist := v.hoistedDecls
					v.hoistedDecls = hoistBuf
					value := v.convExpr(ast.Unparen(valueSpec.Values[0]), contexts)
					v.hoistedDecls = savedHoist
					v.syscallKeepAliveDeclSink = savedKeepAliveSink

					if hoistBuf.Len() > 0 {
						v.outputBuilder.WriteString(strings.TrimRight(hoistBuf.String(), v.newline+" \t"))
					}

					prelude := v.newline

					if keepAliveSink.Len() > 0 {
						prelude = strings.TrimRight(keepAliveSink.String(), " \t")
					}

					if valueSpec.Type == nil && !v.anyNameHasHeapBox(valueSpec.Names) {
						names := make([]string, len(valueSpec.Names))

						for i, ident := range valueSpec.Names {
							names[i] = getSanitizedIdentifier(v.getIdentName(ident))
						}

						v.outputBuilder.WriteString(prelude)
						v.writeOutput("var (%s) = %s;", strings.Join(names, ", "), value)
						return
					}

					temps := make([]string, len(valueSpec.Names))

					for i, ident := range valueSpec.Names {
						if ident.Name == "_" {
							temps[i] = "_"
						} else {
							temps[i] = v.getTempVarName(getSanitizedIdentifier(v.getIdentName(ident)))
						}
					}

					v.outputBuilder.WriteString(prelude)
					v.writeOutput("var (%s) = %s;", strings.Join(temps, ", "), value)

					for i, ident := range valueSpec.Names {
						if ident.Name == "_" {
							continue
						}

						declared := tuple.At(i).Type()

						if valueSpec.Type != nil {
							declared = v.info.TypeOf(valueSpec.Type)
						}

						name := getSanitizedIdentifier(v.getIdentName(ident))
						converted := v.typedTupleElementConversion(declared, tuple.At(i).Type(), temps[i])
						v.outputBuilder.WriteString(v.newline)

						if obj := v.info.Defs[ident]; obj != nil && v.identHasHeapBox(obj, obj.Type()) {
							if heapDecl := v.convertToHeapTypeDecl(ident, false); heapDecl != "" {
								v.writeOutput("%s", heapDecl)
								v.outputBuilder.WriteString(v.newline)
								v.writeOutput("%s = %s;", name, converted)
								continue
							}

							panic(fmt.Sprintf("multi-value var spec: no heap declaration for address-taken name %q", ident.Name))
						}

						v.writeOutput("%s %s = %s;", v.getCSharpTypeName(declared), name, converted)
					}

					return
				}
			}
		}

		// In valid Go a var spec with several names and ONE value is always a tuple form, and both branches
		// above take every tuple form. One that reaches the per-name loop below would get the whole tuple
		// assigned to its first name and the zero value in the rest, silently, so refuse it by name instead.
		if len(valueSpec.Names) > 1 && len(valueSpec.Values) == 1 {
			panic(fmt.Sprintf("multi-value var spec %q has no tuple deconstruction for its initializer (%T)", valueSpec.Names[0].Name, ast.Unparen(valueSpec.Values[0])))
		}

		// A spec with several names declares a run of them in one C# declaration when each one's emitted head
		// is the same (mergeMultiNameDeclarations), so the loop records where each name's emission begins.
		// Where the spec's trailing comment lands is recorded as it is written, so the merge splits it off by offset
		// rather than by searching text an initializer's literal could also hold.
		var nameStarts []int
		var nameIDs []string
		var namesGuard string

		if len(valueSpec.Names) > 1 {
			nameStarts = make([]int, 0, len(valueSpec.Names))
			nameIDs = make([]string, len(valueSpec.Names))
			namesGuard = multiNameGuard(v.outputBuilder.String())
			savedComment, savedCommentAt := v.multiNameComment, v.multiNameCommentAt
			v.multiNameComment, v.multiNameCommentAt = valueSpec.Comment, -1

			defer func() {
				v.multiNameComment, v.multiNameCommentAt = savedComment, savedCommentAt
			}()
		}

		for i, ident := range valueSpec.Names {
			if nameStarts != nil {
				nameStarts = append(nameStarts, v.outputBuilder.Len())
			}

			var isAnyType bool
			var isInterfaceType bool
			var ifaceDeclType types.Type
			// The declared type when it is the EMPTY interface — the slot convInterfaceDeclValue
			// needs to apply the pointer boundary treatment (typedNilInterfaceBoxing.go); the
			// non-empty case is carried by ifaceDeclType and routes through the adapter instead.
			var emptyIfaceDeclType types.Type

			// Check if this is an interface type being assigned a value
			if len(valueSpec.Values) > i {
				// Get the type - either from explicit type or from value's type
				var declType types.Type

				if valueSpec.Type != nil {
					declType = v.info.TypeOf(valueSpec.Type)
				} else {
					declType = v.info.TypeOf(ident)
				}

				// A numeric or string TYPE PARAMETER's underlying type is its constraint interface, but a value of
				// it is no interface value: `var step T = 2` and `var s T = "a"` declare a T, never an `any`, and
				// convExpr materializes the constant as a T (ConvertToType<T>, or StringToType<T> for ~string).
				declTypeParam, _ := types.Unalias(declType).(*types.TypeParam)
				declIsValueTypeParam := declTypeParam != nil && (typeParamIsNumeric(declTypeParam) || typeParamIsString(declTypeParam) || typeParamIsBool(declTypeParam))

				if declType != nil && !declIsValueTypeParam {
					// Check if it's an interface type
					if isInterface, isEmpty := isInterface(declType); isInterface {
						isInterfaceType = true

						if isEmpty {
							isAnyType = true
							emptyIfaceDeclType = declType
						} else {
							// Get the concrete type from the RHS
							rhsType := v.info.TypeOf(valueSpec.Values[i])

							// Record the implementation; the render sites below route the RHS
							// through the interface conversion (pointer-adapter wrapping).
							if rhsType != nil {
								v.convertToInterfaceType(declType, rhsType, "")
								ifaceDeclType = declType
							}
						}
					}
				}
			}

			goIDName := v.getIdentName(ident)
			csIDName := getSanitizedIdentifier(goIDName)

			// NOTE — a package-level VAR's Δ-rename is NOT registered here, and a block that tried
			// could never fire: performGlobalVariableAnalysis has already renamed the declarator
			// (globalIdentNames), so `goIDName` above is the POST-rename `ΔLock`, against which
			// `nameCollisions` answers false while `csIDName` comes out correct anyway (the
			// sanitizers are idempotent). That is the split that made the emission right and the
			// cross-variant record empty. The registration lives at the rename site instead —
			// variableAnalysisOperations.go's performGlobalVariableAnalysis — so the decision and
			// the record are one statement pair. The CONST arm below keeps its own registration:
			// performGlobalVariableAnalysis skips non-`*types.Var` objects, so a const reaches this
			// visitor with its raw Go name and this is its only rename site.

			if csIDName == "_" {
				if v.inFunction {
					csIDName = v.getTempVarName("_")
				} else {
					csIDName = getGlobalTempVarName("_") + CapturedVarMarker
				}
			}

			if nameIDs != nil {
				nameIDs[i] = csIDName
			}

			// A func literal inside a PACKAGE-LEVEL initializer converts its body with
			// inFunction = true but has no enclosing function DECLARATION, so a type it lifts has
			// no name seed of its own. Record the declaration being initialized as that seed —
			// `var readers = []struct{…}{{…, func(s string) io.Reader { return struct{ io.Reader
			// }{…} }}}` (fmt's scan_test.go) lifts to `readers_type`, alongside the outer anonymous
			// struct's `readersᴛ1`. Package-level value specs do not nest, and the in-function arms
			// never read this, so a plain assignment (no save/restore) is sufficient.
			if !v.inFunction {
				v.packageInitLiftName = csIDName
			}

			context := DefaultBasicLitContext()
			// An EMPTY-interface declared type boxes a string LITERAL through @string
			// (`var v any = "x"` → `(@string)"x"u8`), the same rendering the assignment form takes —
			// a bare C# string boxes System.String where Go boxes `string`, and the cast is what
			// lets the u8 span reach the object slot at all. A NON-EMPTY interface target keeps
			// today's bare form (its value needs an adapter, not an @string).
			context.u8StringOK = !isInterfaceType || isAnyType
			context.castToGoString = isAnyType
			context.spanTargetUnsupported = isInterfaceType

			// `var p *[N]T = nil` is the zero value spelled out, so it takes the zero-value emission, which carries
			// the array lengths (nilArrayPtrSpecValue), rather than the dims-less `default` a bare nil renders.
			if len(valueSpec.Values) <= i || v.nilArrayPtrSpecValue(valueSpec, i) {
				def := v.info.Defs[ident]

				if def != nil {
					// A package var carrying a two-arg //go:linkname PULL (`//go:linkname overflowError
					// runtime.overflowError`, math/bits) is emitted as a forwarding PROPERTY to the remote
					// symbol — Go's linkname aliases their storage, so reads and writes both hit the remote —
					// not the null field this bodyless var would otherwise become. The remote is public via
					// its definition-side one-arg handle (packageVarAccess), and its package is queued for a
					// project reference; the fully-qualified `go.<pkg>_package.<remote>` resolves inside
					// `namespace go;` without a using. See linknameOperations.
					// An ADDRESS-TAKEN pull keeps its heap-box form below: a forwarding property has no
					// address, so `&zeroVal[0]` (reflect, pulling runtime.zeroVal) would reference a
					// nonexistent `ᏑzeroVal` box (CS0103). Such a pull falls through to the addressed-
					// global emission — the pre-feature behavior, which compiles.
					if ref, pkgPath, lateBound, ok := varLinknamePull(goIDName, v.options, declDoc, valueSpec.Doc); ok && !v.inFunction && !v.isAddressedGlobal(ident) {
						if i > 0 {
							v.outputBuilder.WriteString(v.newline)
						}

						csTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(def.Type(), false))

						// A pull whose direct reference would close a project cycle (math/bits pulling
						// runtime.overflowError at go1.26.9, where runtime imports math/bits) reaches the
						// remote by name instead: the same storage, no ProjectReference. The one
						// DynamicDependency keeps the remote's field under a trimmed or Native AOT publish.
						if lateBound {
							dot := strings.LastIndex(ref, ".")
							class, remote := ref[:dot], ref[dot+1:]
							assembly := linknameAssemblyName(pkgPath)
							typeName := fmt.Sprintf("%s, %s", class, assembly)
							v.writeOutput("%s static %s %s { [global::System.Diagnostics.CodeAnalysis.DynamicDependency(global::System.Diagnostics.CodeAnalysis.DynamicallyAccessedMemberTypes.PublicFields, \"%s\", \"%s\")] get => global::go.LinknameVar<%s>.Get(\"%s\", \"%s\"); set => global::go.LinknameVar<%s>.Set(\"%s\", \"%s\", value); }",
								getGoAccess(ident.Name), csTypeName, csIDName, class, assembly, csTypeName, typeName, remote, csTypeName, typeName, remote)
							v.writeComment(valueSpec.Comment, valueSpec.End())
							continue
						}

						v.importQueue.Add(pkgPath)
						v.writeOutput("%s static %s %s { get => %s; set => %s = value; }", getGoAccess(ident.Name), csTypeName, csIDName, ref, ref)
						// The spec's trailing comment rides the property line (os's `var executablePath string // set by
						// ../runtime/os_darwin.go`), as every other var's does.
						v.writeComment(valueSpec.Comment, valueSpec.End())
						continue
					}

					// The INVERTED alias (linknameVarAliasTargets): this var is the side that FORWARDS
					// and another package holds the storage. Same emitted shape as the pull arm above and
					// for the same reason — Go's alias makes the two declarations one variable, so reads
					// and writes must both reach the one field — but the directive that pairs them lives
					// in the OTHER package and is invisible here, so the registry supplies it. The
					// storage member is public via packageVarAccess's mirror arm.
					//
					// The pull arm's address-taken guard is INHERITED rather than reasoned about again: a
					// forwarding property has no address, so an addressed global would emit `Ꮡ<name>`
					// against a box this arm never declares (CS0103) — reflect's pull of runtime.zeroVal
					// is the recorded case of that shape. Such a var falls through to the addressed-global
					// field emission below, which compiles and is the pre-feature behavior; it also
					// severs the alias, so if a future row ever lands on an addressed var the storage must
					// move to golib (S3) rather than be forwarded from here.
					if ref, ok := v.varLinknameAliasForward(goIDName); ok && !v.inFunction && !v.isAddressedGlobal(ident) {
						if i > 0 {
							v.outputBuilder.WriteString(v.newline)
						}

						access := v.testDeclaredValueAccess(packageVarAccess(ident.Name, v.getIdentType(ident)), ident.Pos(), v.getIdentType(ident))
						csTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(def.Type(), false))
						v.writeOutput("%s static %s %s { get => %s; set => %s = value; }", access, csTypeName, csIDName, ref, ref)
						v.writeComment(valueSpec.Comment, valueSpec.End())
						continue
					}

					if i > 0 {
						v.outputBuilder.WriteString(v.newline)
					}

					// The lift of a blank package variable is named from Go's `_`, as for the other declarations below: the name
					// given to its field is in no Go scope, so the type took it as well (CS0102).
					liftName := goIDName

					if v.inFunction {
						liftName = csIDName
					}

					// Check if value spec type is a struct or a pointer to a struct
					valueSpecType := valueSpec.Type

					if subStructType, exprType := v.extractStructType(valueSpecType); subStructType != nil && !v.liftedTypeExists(subStructType) {
						v.visitStructType(subStructType, exprType, liftName, valueSpec.Comment, true, nil)
					}

					// A type ARGUMENT of the declared type, `var seen Set[struct{…}]` (see liftDeclaredAnonStructTypeArgs).
					v.liftDeclaredAnonStructTypeArgs(valueSpecType, liftName)

					// A struct inside a FUNC type of the declared type, `var f func(struct{…})` (see liftFuncTypeAnonStructs).
					v.liftFuncTypeAnonStructs(valueSpecType, liftName, nil)

					// This name's own type object takes the spec's lifts (see aliasPerNameLifts).
					if v.inFunction && valueSpecType != nil {
						v.aliasPerNameLifts(v.info.TypeOf(valueSpecType), def.Type())
					}

					// Check if value spec type is an interface or a pointer to an interface
					if subInterfaceType, exprType := v.extractInterfaceType(valueSpecType); subInterfaceType != nil && !v.liftedTypeExists(subInterfaceType) {
						v.visitInterfaceType(subInterfaceType, exprType, csIDName, valueSpec.Comment, true, nil)
					}

					goTypeName := v.getAliasQualifiedTypeName(def.Type(), false)
					csTypeName := convertToCSTypeName(goTypeName)

					// An ANONYMOUS func-typed var — or a methodless NAMED func type, which the
					// converter collapses to (and renders everywhere as) its base delegate
					// (methodlessNamedFuncSignature, its own declaration skipped) — renders through
					// the signature-aware path (Func<…>/Action<…> via iifeDelegateType). The raw
					// getAliasQualifiedTypeName text mangles under convertToCSTypeName: an anonymous
					// `func(string, string) ([]byte, error)` collapses to `(<>byte, error)` (time
					// zoneinfo_read's loadTzinfoFromTzdata, CS1003), and a methodless named func type
					// whose signature carries a slash-bearing cross-package element — go/parser's
					// `var f parseSpecFunction` (`func(*go/ast.CommentGroup, go/token.Token, int)
					// ast.Spec`) — mangles those elements to the nonexistent `go.go.ast.CommentGroup`/
					// `go.go.token.Token` (CS0234), while its matching parameter and assigned-lambda
					// sites render structurally through getCSharpTypeName. getCSharpTypeName routes the
					// anonymous form through iifeDelegateType, whose aliasedElementTypeName keeps each
					// element's `pkg.Type` alias. A NAMED func type keeps its delegate name.
					_, isSig := types.Unalias(def.Type()).(*types.Signature)

					if isSig {
						csTypeName = v.getCSharpTypeName(def.Type())
					} else if aliased, ok := v.foreignAliasedTypeName(def.Type()); ok {
						// A local declared as a foreign RENAMED type routes through the recorded
						// alias (`syscallꓸSockaddr sa`, not the nonexistent `Δsyscall.Sockaddr` —
						// CS0426, internal/poll sockaddrToRaw).
						csTypeName = aliased
					}

					typeLenDeviation := token.Pos(len(csTypeName) - len(goTypeName) + len(goIDName) + (len(csIDName) - len(goIDName)))

					if v.inFunction {
						heapTypeDecl := v.convertToHeapTypeDecl(ident, true)

						if len(heapTypeDecl) > 0 {
							v.writeOutput("%s", heapTypeDecl)
						} else {
							if arrayType, ok := valueSpecType.(*ast.ArrayType); ok && arrayType.Len != nil {
								// Handle array type
								var arrayLenValue string
								arrayLenExpr := v.convExpr(arrayType.Len, nil)

								// Check if length expression is in type information
								if tv, ok := v.info.Types[arrayType.Len]; ok {
									// Check if it's a constant
									if tv.Value != nil {
										// constArrayLength, not a bare constant.Int64Val: a legal
										// float- or complex-kind length constant (`const S = 1e6`)
										// panics that call — see visitArrayType.go.
										if length, ok := constArrayLength(tv.Value); ok {
											arrayLenValue = length
										}
									}
								}

								if len(arrayLenValue) > 0 && arrayLenValue != arrayLenExpr {
									v.writeOutput("%s %s = new(%s); /* %s */", csTypeName, csIDName, v.arrayZeroValueArgs(arrayLenValue, def.Type()), v.arrayLengthNote(arrayType.Len, arrayLenExpr))
								} else {
									v.writeOutput("%s %s = new(%s);", csTypeName, csIDName, v.arrayZeroValueArgs(arrayLenExpr, def.Type()))
								}
							} else if arrayType, ok := types.Unalias(def.Type()).(*types.Array); ok {
								// A type ALIAS to a fixed-size array (`type words = [4]uint64`,
								// *types.Alias in Go 1.22+): the spec's type syntax is an Ident, so
								// the ast.ArrayType check above misses — resolve the length through
								// types.Unalias or the local gets `default` with a null backing
								// array (NRE on first element write).
								v.writeOutput("%s %s = new(%s);", csTypeName, csIDName, v.arrayZeroValueArgs(strconv.FormatInt(arrayType.Len(), 10), arrayType))
							} else if v.structHasPromotedEmbeds(def.Type()) {
								// A struct with a promoted embed must construct through the NilType
								// ctor, which builds each embed field (a value embed by its own
								// `new T(nil)`, a pointer embed as a nil `ж<T>` box): `default` leaves
								// a pointer embed a raw null, so a promoted access NREs where Go panics.
								v.writeOutput("%s %s = new(nil);", csTypeName, csIDName)
							} else if v.structZeroValueNeedsConstruction(def.Type()) {
								// A struct whose default(T) is broken by a fixed-size array
								// field (its `= new(N)` backing, at any nesting depth) must run
								// the generated parameterless constructor so those field
								// initializers (and AppendZeroValueInitializers) execute —
								// `default` skips them, leaving a null backing (len 0 / NRE on
								// index). Mirrors go2cs-gen's NeedsConstruction.
								v.writeOutput("%s %s = %s;", csTypeName, csIDName, v.constructedStructZero(def.Type()))
							} else if nilChan := v.chanDirNilValue(def.Type()); nilChan != "" {
								// A DIRECTIONAL channel local (`var left chan<- chan T`): the
								// direction is part of the Go type and `default` erases it, so
								// the zero value is the directional nil factory — the same arm
								// zeroValueInitializer carries for the named-result prologues.
								// This inline ladder is a DELIBERATE copy of that helper (it
								// resolves array lengths from the AST for the symbolic-length
								// comment), and the chan rung had never joined the copy:
								// reflect's TestChanOf read TypeOf(left) as bidirectional off
								// exactly this gap.
								v.writeOutput("%s %s = %s;", csTypeName, csIDName, nilChan)
							} else if zero := v.typeParamZero(def.Type()); zero != "" {
								// A TYPE-PARAMETER local (`var z T`): the zeroValueInitializer rung
								// this ladder copies, for a type argument whose `default` is broken.
								v.writeOutput("%s %s = %s;", csTypeName, csIDName, zero)
							} else if nilArray := v.nilArrayPtrValueForTarget(def.Type()); nilArray != "" {
								// A POINTER-TO-ARRAY local (`var p *[4]int32`): its zero is the typed nil, and
								// `default` erases the length that `(*[4]int32)(nil)` carries everywhere else
								// (arrayDimsNilCargo.go), so TypeOf(p).Elem().Len() refused. The same rung the
								// directional channel takes, one cargo over (slice-array-addr-dims M2).
								v.writeOutput("%s %s = %s;", csTypeName, csIDName, nilArray)
							} else {
								v.writeOutput("%s %s = default;", csTypeName, csIDName)
								v.recordConstantInitializedLocal(def)
							}
						}
					} else {
						access := v.testDeclaredValueAccess(packageVarAccess(ident.Name, v.getIdentType(ident)), ident.Pos(), v.getIdentType(ident))
						typeLenDeviation += token.Pos(len(access) + 6)

						// A fixed-size array global must be allocated (`new(N)`); the default
						// `array<T>` value is empty, so indexing it NREs (e.g. runtime's stackpool).
						// Locals already get this in the in-function branch above.
						var arrayLenValue string

						if arrayType, ok := valueSpecType.(*ast.ArrayType); ok && arrayType.Len != nil {
							arrayLenValue = v.convExpr(arrayType.Len, nil)

							if tv, ok := v.info.Types[arrayType.Len]; ok && tv.Value != nil {
								// constArrayLength, not a bare constant.Int64Val: see the local
								// branch above and visitArrayType.go.
								if length, ok := constArrayLength(tv.Value); ok {
									arrayLenValue = length
								}
							}
						} else if arrayType, ok := types.Unalias(def.Type()).(*types.Array); ok {
							// Alias-typed global (`var gw words` where `type words = [4]uint64`):
							// same types.Unalias resolution as the local path above.
							arrayLenValue = strconv.FormatInt(arrayType.Len(), 10)
						}

						// A nested/needy element type must be constructed per element — the bare
						// length would leave every element `default(T)` (see arrayZeroValueArgs).
						if len(arrayLenValue) > 0 {
							arrayLenValue = v.arrayZeroValueArgs(arrayLenValue, def.Type())
						}

						// A promoted-embed struct global has the same hazard as the local
						// branch above: its embed fields (a pointer embed's nil box) are built
						// only when a constructor runs, so the zero value must be `new(nil)`,
						// not the field's implicit default.
						hasPromotedEmbeds := v.structHasPromotedEmbeds(def.Type())

						// A struct global whose default(T) is broken by a fixed-size array field
						// (at any nesting depth) must likewise construct — `new()` runs the
						// generated parameterless constructor's field initializers. Mirrors the
						// local branch above (structZeroValueNeedsConstruction / go2cs-gen); the
						// promoted-embed case above already covers its own superset, so exclude it.
						needsConstruction := !hasPromotedEmbeds && v.structZeroValueNeedsConstruction(def.Type())

						// A `//go:embed` variable is declared with NO initializer in Go and gets its
						// bytes from the toolchain, so it arrives here — in the branch for a global
						// with no value — and left alone it emits uninitialized, which is the whole
						// defect (crypto/internal/fips140test's TestACVP read a zero-byte config;
						// internal/trace/traceviewer shipped an empty FS in a PRODUCTION assembly).
						// The directive resolves to a resource-backed initializer instead. Nothing
						// here fires for a variable without a directive, which is every other global
						// in the corpus — see embedDirective.go for the rule and its scope.
						if target, kind, elementType := v.embedTargetForSpec(valueSpec, declDoc, v.getIdentType(ident)); kind != embedKindNone {
							initializer := embedInitializerExpr(kind, target, v.emittedClassName, elementType)

							// The declared type may be a NAMED string or byte-slice type
							// (embedtest's EmbedString / EmbedBytes / []T): the helpers return the
							// BASE shape, so a cast carries it to the declared type through the
							// alias conversions go2cs-gen already emits for named types. Identical
							// spellings take no cast, so the common case stays byte-clean.
							if base := embedBaseCSTypeName(kind, elementType); base != "" && base != csTypeName {
								initializer = castOf(csTypeName, initializer)
							}

							if v.isAddressedGlobal(ident) {
								v.writeAddressedGlobalDecl(access, csTypeName, csIDName, initializer, isInherentlyHeapAllocatedType(v.getIdentType(ident)))
							} else {
								v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, initializer)
							}
						} else if initializer, ok := v.cgoTrampolineAddrInitializer(goIDName, v.getIdentType(ident), ident.Pos()); ok {
							// golang.org/x/sys's darwin libc address: its assembly is the only thing that sets
							// it, so it resolves the dynamic symbol it stands for (cgoDynamicImports.go).
							if v.isAddressedGlobal(ident) {
								v.writeAddressedGlobalDecl(access, csTypeName, csIDName, initializer, false)
							} else {
								v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, initializer)
							}
						} else if v.isAddressedGlobal(ident) {
							// Box an N-sized array, not the empty default, so writes through the
							// pointer (and indexing) hit real storage.
							initExpr := ""

							if len(arrayLenValue) > 0 {
								initExpr = fmt.Sprintf("new %s(%s)", csTypeName, arrayLenValue)
							} else if hasPromotedEmbeds {
								initExpr = fmt.Sprintf("new %s(nil)", csTypeName)
							} else if needsConstruction {
								initExpr = fmt.Sprintf("new %s()", csTypeName)
							} else if nilArray := v.nilArrayPtrValueForTarget(def.Type()); nilArray != "" {
								// The box holds the pointer-to-array zero that carries its lengths, as an
								// unaddressed global's field initializer does.
								initExpr = nilArray
							}

							v.writeAddressedGlobalDecl(access, csTypeName, csIDName, initExpr, isInherentlyHeapAllocatedType(v.getIdentType(ident)))
						} else if len(arrayLenValue) > 0 {
							v.writeOutput("%s static %s %s = new(%s);", access, csTypeName, csIDName, arrayLenValue)
						} else if hasPromotedEmbeds {
							v.writeOutput("%s static %s %s = new(nil);", access, csTypeName, csIDName)
						} else if needsConstruction {
							v.writeOutput("%s static %s %s = new();", access, csTypeName, csIDName)
						} else if nilChan := v.chanDirNilValue(def.Type()); nilChan != "" {
							// A directional-channel GLOBAL: same rung as the local branch above,
							// for the same reason — the implicit field default erases the
							// direction the type carries.
							v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, nilChan)
						} else if nilArray := v.nilArrayPtrValueForTarget(def.Type()); nilArray != "" {
							// A pointer-to-array GLOBAL: the local branch's rung. The implicit field default is the
							// dims-less nil, so `reflect.TypeOf(&p).Elem().Elem()` had no length to read.
							v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, nilArray)
						} else {
							v.writeOutput("%s static %s %s;", access, csTypeName, csIDName)

							if access != "public" {
								v.recordUnassignedFieldCandidate(def, ident.Name == "_")
							}
						}
					}

					v.writeComment(valueSpec.Comment, ident.End()+typeLenDeviation-token.Pos(len(csTypeName)))
				}
				continue
			}

			tv := v.info.Types[valueSpec.Values[i]]

			if tv.Value == nil {
				def := v.info.Defs[ident]

				if def != nil {
					if i > 0 {
						v.outputBuilder.WriteString(v.newline)
					}

					// A package-global var whose type is inferred from an anonymous-struct
					// composite literal: lift the struct with the var name up front so the
					// declaration type resolves to that lifted name (and the composite
					// literal reuses it) instead of emitting raw `struct{…}` text. Mirrors
					// the explicit-type path used for uninitialized vars.
					if !v.inFunction && valueSpec.Type == nil {
						if compositeLit, ok := valueSpec.Values[i].(*ast.CompositeLit); ok {
							// The literal's type is composed, so the struct can sit at any depth inside it: a
							// slice/array ELEMENT, a map VALUE (crypto/internal/hpke's `var SupportedKEMs =
							// map[uint16]struct{…}{…}`), or either of those through a pointer (net's `var
							// ipStringTests = []*struct{…}{…}`). Lifting it up front under the var's name is
							// what lets both the declaration type (getCSharpTypeName → getAliasQualifiedTypeName) and the literal
							// type (convMapType/getExpressionTypeName) resolve through liftedTypeMap to the lifted
							// name; without it the raw Go `struct{…}` syntax lands in the C# type and does not
							// parse. Keyed element literals stay the target-typed `new(…)` ctor form.
							if subStructType, exprType := v.extractStructType(compositeLit.Type); subStructType != nil && !v.liftedTypeExists(subStructType) {
								v.visitStructType(subStructType, exprType, goIDName, valueSpec.Comment, true, nil)
							}
						} else if callExpr, ok := valueSpec.Values[i].(*ast.CallExpr); ok && len(callExpr.Args) == 1 {
							// A builtin `new` over an anonymous struct — `var reserved =
							// new(struct{ types.Type })` (go/internal/gccgoimporter): lift the struct
							// with the var name up front so the declaration type (`ж<reservedᴛ1>`) and
							// the `@new<…>()` type argument both resolve through liftedTypeMap, instead
							// of the declaration falling to the raw `struct{…}` t.String() mangle and
							// the lift arriving from the call-argument path under builtin new's UNNAMED
							// parameter (an empty lift name — a whole-package syntax cascade). Mirrors
							// the composite-literal lift above.
							// Go 1.26's `new(expr)` names a VALUE: for a composite literal (`var cfg =
							// new(struct{ … }{ … })`) the struct to lift is the literal's TYPE, under the var's
							// name as for `new(T)`. Unlifted here, it arrived from builtin new's parameter path
							// named after that parameter (`Δtype`).
							typeArg := callExpr.Args[0]

							if compositeLit, isLit := typeArg.(*ast.CompositeLit); isLit && v.info.Types[typeArg].IsValue() {
								typeArg = compositeLit.Type
							}

							if funIdent, isIdent := callExpr.Fun.(*ast.Ident); isIdent && funIdent.Name == "new" && typeArg != nil && v.info.Types[typeArg].IsType() {
								if _, isBuiltin := v.info.ObjectOf(funIdent).(*types.Builtin); isBuiltin {
									if subStructType, exprType := v.extractStructType(typeArg); subStructType != nil && !v.liftedTypeExists(subStructType) {
										v.visitStructType(subStructType, exprType, goIDName, valueSpec.Comment, true, nil)
									}
								}
							}
						}
					}

					// `var table = func() []struct{…} {…}()`: the struct is written as the result of a function literal in
					// the initializer, and the var's type reaches it. Left to the literal, it took a name from there that
					// the declaration never read (CS0029).
					if !v.inFunction && valueSpec.Type == nil {
						for _, writtenType := range v.funcLitTypesWithin(valueSpec.Values[i], def.Type()) {
							v.liftWrittenValueType(writtenType, goIDName, valueSpec.Comment)
						}
					}

					// An EXPLICITLY typed spec whose declared type is (or reaches) an anonymous
					// struct/interface literal AND which carries an initializer — crypto/ecdh's
					// documented-interface witnesses, `var _ interface{ Equal(x crypto.PublicKey)
					// bool } = &ecdh.PublicKey{}`. Only the BODYLESS arm above lifted an explicit
					// anonymous type, so the initialized form had nothing to resolve to and the raw
					// Go `interface{…}` text landed in BOTH the declaration type and the value
					// adapter's class name (whose `{`/`}` then break the member declaration —
					// CS1519/CS1002/CS1513, and every following member reads as a namespace-level
					// declaration: CS0106 on each one, a whole-file cascade). Lift under the var
					// name so both sites resolve to the lifted C# type. The adapter name is minted
					// earlier in this iteration (convertToInterfaceType, above) as a DEFERRED
					// marker, so registering the lift here still resolves it at the file-visit
					// barrier. Mirrors the bodyless arm's lift exactly.
					// The lift is named from the GO identifier, not from csIDName. For every
					// ordinary name the two agree (csIDName is that name sanitized, and
					// getUniqueLiftedTypeName re-sanitizes its argument), but a BLANK `_` var's
					// csIDName is a synthesized temp (`_ᴛ1ʗ`) that exists in no Go scope — so
					// getUniqueLiftedTypeName's typeExists check cannot see it and hands the type
					// the field's own name back, giving one class a type and a field both called
					// `_ᴛ1ʗ` (CS0102). Passing `_` finds the blank var among the package's defs and
					// bumps the type to `_ᴛ1`, distinct from the field by construction.
					v.liftDeclaredValueType(valueSpec, goIDName)

					var csTypeName string
					var typeLenDeviation token.Pos

					if v.inFunction {
						// A func-literal initializer (`var f T = func(){ …capture… }`) emits its
						// captured-variable snapshot decls inline; collect them in the hoist buffer
						// and write them on their own line(s) before this declaration.
						hoistBuf := &strings.Builder{}
						savedHoist := v.hoistedDecls
						v.hoistedDecls = hoistBuf
						valExpr := v.convInterfaceDeclValue(valueSpec.Values[i], ifaceDeclType, emptyIfaceDeclType, context)
						v.hoistedDecls = savedHoist

						// Render the declared type only AFTER converting the initializer: a
						// composite literal over an anonymous struct (`var sects = []struct{…}{…}`)
						// lifts the struct type during value conversion, so the declaration
						// resolves to the lifted name instead of raw `struct{…}` Go syntax.
						csTypeName = v.getCSharpTypeName(def.Type())
						typeLenDeviation = token.Pos(len(csTypeName) + (len(csIDName) - len(goIDName)))

						// A narrow-integer arithmetic initializer (`var x uint8 = a + b`) needs the
						// same cast back to the declared type as the assignment forms — Go wraps the
						// arithmetic at the operand width, C# promotes it to int (CS0266 / lost wrap).
						if narrowCast := v.narrowArithmeticCastTypeFor(def.Type(), valueSpec.Values[i], valExpr); len(narrowCast) > 0 {
							valExpr = castOf(narrowCast, valExpr)
						}

						// A directional channel var taking a BIDIRECTIONAL value narrows the Go
						// type without constructing anything (`var s <-chan T = ch`), so the
						// direction has to be re-stamped onto the value here — the live-copy
						// position chanDirectionCargo.go's exclusion deferred until reflect
						// measured a consumer. Same shape as the narrow-arithmetic wrap above:
						// a post-conversion wrap keyed on the DECLARED type versus the value's.
						if narrowedChan := v.chanDirNarrowedValue(def.Type(), v.info.TypeOf(valueSpec.Values[i]), valExpr); narrowedChan != "" {
							valExpr = narrowedChan
						}

						// A func value reaching a slot of a different func type: a defined func type and its unnamed
						// signature convert implicitly in Go (see funcValueForSlot).
						valExpr = v.funcValueForSlot(def.Type(), valueSpec.Values[i], valExpr)

						// A value of a parameter with one core pointer type declared as the unnamed `*T` (`var q *node =
						// p`) is the box it holds (pointerIntoUnerasedPointerCore).
						if _, isPointer := types.Unalias(def.Type()).(*types.Pointer); isPointer {
							if converted, ok := v.pointerIntoUnerasedPointerCore(def.Type(), valueSpec.Values[i], valExpr); ok {
								valExpr = converted
							}
						}

						// A slice- or map-cored type parameter as a typed var's value (see coreTypeParamValue).
						if materialized := v.coreTypeParamValue(def.Type(), v.info.TypeOf(valueSpec.Values[i]), valExpr); materialized != "" {
							valExpr = materialized
						}

						if hoistBuf.Len() > 0 {
							// The decls carry their own leading newline + per-line indentation;
							// writeOutput below re-indents the declaration line that follows.
							v.outputBuilder.WriteString(strings.TrimRight(hoistBuf.String(), " \t"))
						}

						// A box for a type parameter's value, or for a struct that holds one, takes the value at once, as `v := x`
						// does: the zero value it would hold first has no length where the type argument is an unnamed array,
						// and asking for it stops the program (typeParamZero).
						takesValue := v.typeParamZero(v.info.TypeOf(ident)) != ""
						heapTypeDecl := v.convertToHeapTypeDecl(ident, !takesValue)

						if len(heapTypeDecl) > 0 && takesValue {
							v.writeOutput("%s;", heapTypeDeclWithValue(heapTypeDecl, valExpr))
						} else if len(heapTypeDecl) > 0 {
							v.writeOutputLn("%s", heapTypeDecl)
							v.outputBuilder.WriteString(v.newline)
							v.writeOutput("%s = %s;", csIDName, valExpr)
						} else {
							// Following declarations must use explicit type, do not use `v.options.preferVarDecl` for these:
							v.writeOutput("%s %s = %s;", csTypeName, csIDName, valExpr)
						}
					} else {
						csTypeName = v.getCSharpTypeName(def.Type())

						access := v.testDeclaredValueAccess(packageVarAccess(ident.Name, v.getIdentType(ident)), ident.Pos(), v.getIdentType(ident))
						typeLenDeviation = token.Pos(len(csTypeName)+(len(csIDName)-len(goIDName))) - token.Pos(len(access)+9)

						// A var built on its first read (lazyPackageVarOperations.go): a ref property over a holder
						// class, never relocated into package_init.cs (collectMovedInitVars skips it). A var
						// lazyPackageVars LISTS but the predicate refuses is refused here by name.
						if refusal, listed := packageLazyVarRefusals[def]; listed {
							panic(fmt.Sprintf("@visitValueSpec - lazyPackageVars entry %s cannot be built on its first read: %s", goIDName, refusal))
						}

						if isLazyPackageVar(def) {
							globalHoist := &strings.Builder{}
							savedGlobalHoist := v.globalDeclHoist
							v.globalDeclHoist = globalHoist
							v.inLazyInitializer = true
							valExpr := v.convInterfaceDeclValue(valueSpec.Values[i], ifaceDeclType, emptyIfaceDeclType, context)
							// A func value reaching a package var of another func type, as the in-function branch converts it.
							valExpr = v.funcValueForSlot(def.Type(), valueSpec.Values[i], valExpr)

							if narrowedChan := v.chanDirNarrowedValue(def.Type(), v.info.TypeOf(valueSpec.Values[i]), valExpr); narrowedChan != "" {
								valExpr = narrowedChan
							}

							v.inLazyInitializer = false
							v.globalDeclHoist = savedGlobalHoist

							if globalHoist.Len() > 0 {
								panic(fmt.Sprintf("@visitValueSpec - lazy package var %s cannot be built on its first read: its initializer spills a hoisted holder", goIDName))
							}

							v.writePositionSentinelCalls(ident.Pos(), specValueCallRoots(valueSpec, i)...)

							writeTrailing := func() {
								v.writeComment(valueSpec.Comment, valueSpec.Values[i].End()-typeLenDeviation)
							}

							// An addressed var keeps its box: the holder holds it, so `&X` and `X` read one storage.
							if v.isAddressedGlobal(ident) {
								v.writeLazyAddressedPackageVar(access, csTypeName, csIDName, valExpr, isInherentlyHeapAllocatedType(v.getIdentType(ident)), writeTrailing)
							} else {
								v.writeLazyPackageVar(access, csTypeName, csIDName, valExpr, lazyPackageVarSnapshot(def), writeTrailing)
							}

							continue
						}

						// A package var whose initializer's Go init-order dependencies C#'s
						// static-field-initializer order cannot reproduce (cross-file / same-file
						// forward reference / dependency on another relocated var — see
						// collectMovedInitVars) is emitted BARE here, with the initializer relocated
						// into an adjacent per-file init method that the ordered static ctor
						// (package_init.cs) calls in InitOrder. The method lives in this file so the
						// rendered expression keeps the file's own using aliases. An addressed global
						// relocates too (its box is declared with the default value; the ctor
						// assignment writes through the ref property into the same box), else a moved
						// dependency of an addressed global would still read zero.
						ordinal, moved := v.movedInitOrdinal(def)

						// A multi-value inner call spread in the initializer (`var debug =
						// template.Must(template.New(…).Parse(…))`, net/rpc debug.go) spills
						// into a hidden static tuple field via v.globalDeclHoist; flush it
						// BEFORE this var's field so the once-evaluated holder precedes its
						// readers (C# static field initializers run in textual order). For a
						// RELOCATED var the spill is a local statement of its init method
						// instead, so the call waits for the same dependencies the var does.
						globalHoist := &strings.Builder{}
						savedGlobalHoist := v.globalDeclHoist
						savedGlobalHoistStatements := v.globalDeclHoistStatements
						v.globalDeclHoist = globalHoist
						v.globalDeclHoistStatements = moved
						savedIndentLevel := v.indentLevel

						if moved && len(v.spreadSources(valueSpec.Values[i:i+1])) > 0 {
							v.indentLevel++ // the spilled statements are lines of the init method's body
						}

						// What Go runs before a spread in the initializer spills ahead of the spread, in order.
						endSpreadOrder := v.beginPackageSpreadOrder(valueSpec.Values[i])
						valExpr := v.convInterfaceDeclValue(valueSpec.Values[i], ifaceDeclType, emptyIfaceDeclType, context)
						// A func value reaching a package var of another func type: a defined func type and its unnamed
						// signature convert implicitly in Go (x/text secure/precis: `IgnoreCase Option = ignoreCase`), and
						// the in-function branch above converts it the same way (funcValueForSlot).
						valExpr = v.funcValueForSlot(def.Type(), valueSpec.Values[i], valExpr)

						// `var done <-chan T = ch` narrows a package var as it does a local (see the in-function branch).
						if narrowedChan := v.chanDirNarrowedValue(def.Type(), v.info.TypeOf(valueSpec.Values[i]), valExpr); narrowedChan != "" {
							valExpr = narrowedChan
						}

						endSpreadOrder()
						v.indentLevel = savedIndentLevel
						v.globalDeclHoist = savedGlobalHoist
						v.globalDeclHoistStatements = savedGlobalHoistStatements

						// The initializer's line gets its own position marker. Without one, a frame the
						// initializer creates (a call reading runtime.Caller) inherited the last marker
						// above it, some earlier function's statement, where Go reports the spec's own
						// line. It marks the line the initializer RUNS on: the relocated init method, else
						// the hoisted tuple holder when there is one (its call is the one that runs), else
						// the field.
						if moved {
							if v.isAddressedGlobal(ident) {
								v.writeAddressedGlobalDecl(access, csTypeName, csIDName, "", isInherentlyHeapAllocatedType(v.getIdentType(ident)))
							} else {
								v.writeOutput("%s static %s %s;", access, csTypeName, csIDName)
							}

							methodName := packageInitMethodName(csIDName)
							v.outputBuilder.WriteString(v.newline)
							v.writePositionSentinelCalls(ident.Pos(), specValueCallRoots(valueSpec, i)...)

							if globalHoist.Len() > 0 {
								// The spilled tuple locals precede the assignment that reads them:
								// `var (ᴛ1, ᴛ2) = build(B);` then `A = must(ᴛ1, ᴛ2);`.
								v.writeSpilledInitMethod(methodName, globalHoist.String(), fmt.Sprintf("%s = %s;", csIDName, valExpr))
							} else {
								v.writeOutput("internal static void %s() { %s = %s; }", methodName, csIDName, valExpr)
							}

							recordMovedInitMethod(ordinal, methodName)
						} else {
							v.writePositionSentinelCalls(ident.Pos(), specValueCallRoots(valueSpec, i)...)

							if globalHoist.Len() > 0 {
								v.outputBuilder.WriteString(globalHoist.String())
							}

							if v.isAddressedGlobal(ident) {
								v.writeAddressedGlobalDecl(access, csTypeName, csIDName, valExpr, isInherentlyHeapAllocatedType(v.getIdentType(ident)))
							} else {
								v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, valExpr)
							}
						}
					}

					v.writeComment(valueSpec.Comment, valueSpec.Values[i].End()-typeLenDeviation)
				}
				continue
			}

			if i > 0 {
				v.outputBuilder.WriteString(v.newline)
			}

			var csTypeName string

			if isAnyType {
				csTypeName = "any"
			} else if valueSpec.Type != nil {
				// `var g interface{ Get() int } = getter(7)`: a constant converts to the unnamed interface as any other value.
				v.liftDeclaredValueType(valueSpec, goIDName)

				// An EXPLICITLY typed spec keeps its DECLARED type — this constant-initializer
				// arm otherwise retypes the var from the VALUE (os's `var Kill Signal =
				// syscall.SIGKILL` emitted syscall's ΔSignal where the os.Signal INTERFACE was
				// declared — CS1503 at every Signal-typed use).
				csTypeName = convertToCSTypeName(v.getAliasQualifiedTypeName(v.info.TypeOf(valueSpec.Type), false))
			} else {
				csTypeName = convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false))
			}

			goValue := tv.Value.ExactString()
			csValue := v.convExpr(valueSpec.Values[i], []ExprContext{context})

			// A constant of a defined narrow type whose C# form is computed when the program runs is an `int`, `2 + (1 << (int)(bits))`.
			// One of a predeclared type is cast where it is converted (markNarrowArithmeticContexts).
			if operands, isBinary := ast.Unparen(valueSpec.Values[i]).(*ast.BinaryExpr); isBinary && (v.isNoConstantInCSharp(operands.X) || v.isNoConstantInCSharp(operands.Y)) {
				if narrowCast := v.narrowArithmeticCastTypeFor(tv.Type, valueSpec.Values[i], csValue); narrowCast != "" {
					csValue = castOf(narrowCast, csValue)
				}
			}

			// A declared INTERFACE type over a constant initializer wraps the value in the
			// interface conversion (the constant's named type implements the interface —
			// SIGKILL's syscall.Signal implementing os.Signal).
			if valueSpec.Type != nil {
				if declType := v.info.TypeOf(valueSpec.Type); declType != nil {
					if needsCast, isEmpty := isInterface(declType); needsCast && !isEmpty {
						// A constant initializer folds its own named conversion away
						// (`Errno(errnoERROR_IO_PENDING)` renders as the bare reference), so
						// the value loses the type that implements the interface - re-impose
						// it before the interface conversion (syscall zsyscall_windows,
						// UntypedInt -> error CS0029).
						if named, ok := types.Unalias(tv.Type).(*types.Named); ok {
							if _, isBasic := named.Underlying().(*types.Basic); isBasic {
								namedCS := v.getCSharpTypeName(named)

								// Skip when the render already leads with its own cast
								// (`((errorString)(@string)"..."u8)` needs no second wrap).
								if !strings.HasPrefix(csValue, "(("+namedCS+")") {
									csValue = fmt.Sprintf("((%s)%s)", namedCS, csValue)
								}
							}
						}

						csValue = v.convertToInterfaceType(declType, tv.Type, csValue)
					}

					// An EMPTY-interface declared type (`var x any = 1`) boxes an untyped CONSTANT at
					// Go's default type for its kind — the numeric twin of the non-empty wrap above
					// and the @string boxing family — so a later `x.(int)` matches Go's boxed `int`.
					// A no-op for a non-empty/non-interface declared type and a non-constant value.
					csValue = v.boxUntypedConstAsDefaultType(declType, valueSpec.Values[i], csValue)
				}
			}
			typeLenDeviation := token.Pos(len(csTypeName) + len(csValue) + (len(csIDName) - len(goIDName)) + (len(csValue) - len(goValue)))

			if v.inFunction {
				headTypeDecl := v.convertToHeapTypeDecl(ident, true)

				if len(headTypeDecl) > 0 {
					v.writeOutput("%s", headTypeDecl)

					if len(csValue) > 0 {
						v.outputBuilder.WriteString(v.newline)
						v.writeOutput("%s = %s;", csIDName, csValue)
					}
				} else {
					if len(csValue) > 0 {
						v.writeOutput("%s %s = %s;", csTypeName, csIDName, csValue)
					} else {
						v.writeOutput("%s %s;", csTypeName, csIDName)
					}
				}
			} else {
				access := v.testDeclaredValueAccess(packageVarAccess(ident.Name, v.getIdentType(ident)), ident.Pos(), v.getIdentType(ident))
				typeLenDeviation += token.Pos(len(access) + 4)

				// A Go-CONSTANT-valued initializer is still order-sensitive in C#. Go folds the
				// value at compile time, but the emission KEEPS the source expression for
				// readability — and that expression can reference a named/string/untyped const
				// emitted as a `static readonly` FIELD (`var pipeLabel = string(labelPipe) + "!"`),
				// whose own field initializer C# may run later. So this arm needs the same
				// relocation the non-constant arm above performs; collectMovedInitVars already
				// flags it.
				ordinal, moved := v.movedInitOrdinal(v.info.Defs[ident])

				if moved {
					if v.isAddressedGlobal(ident) {
						v.writeAddressedGlobalDecl(access, csTypeName, csIDName, "", isInherentlyHeapAllocatedType(v.getIdentType(ident)))
					} else {
						v.writeOutput("%s static %s %s;", access, csTypeName, csIDName)
					}

					methodName := packageInitMethodName(csIDName)
					v.outputBuilder.WriteString(v.newline)
					v.writeOutput("internal static void %s() { %s = %s; }", methodName, csIDName, csValue)
					recordMovedInitMethod(ordinal, methodName)
				} else if v.isAddressedGlobal(ident) {
					// An addressed package var must be heap-boxed even when its initializer folds to
					// a constant (runtime's `var uint16Eface any = uint16InterfacePtr(0)`, addressed
					// via `efaceOf(&uint16Eface)`): convUnaryExpr emits the box form `Ꮡuint16Eface`,
					// so without boxing here that identifier would not exist (CS0103).
					v.writeAddressedGlobalDecl(access, csTypeName, csIDName, csValue, isInherentlyHeapAllocatedType(v.getIdentType(ident)))
				} else {
					v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, csValue)
				}
			}

			v.writeComment(valueSpec.Comment, ident.End()+typeLenDeviation)
		}

		if nameStarts != nil {
			v.mergeMultiNameDeclarations(namesGuard, nameStarts, nameIDs, v.multiNameCommentAt)
		}
	} else if tok == token.CONST {
		for i, ident := range valueSpec.Names {
			goIDName := v.getIdentName(ident)
			csIDName := getSanitizedIdentifier(goIDName)

			// The const twin of performGlobalVariableAnalysis's var registration — see the NOTE in
			// the VAR arm above and testTypeRenames's doc comment. A const is not a `*types.Var`,
			// so the global analysis pass never renames it and `goIDName` here is still the raw Go
			// name: this IS the rename site for a const, and the record belongs with it.
			if nameCollisions[goIDName] && testTypeRenames != nil {
				if obj := v.info.ObjectOf(ident); obj != nil {
					testTypeRenames[obj] = true
				}
			}

			if csIDName == "_" {
				if v.inFunction {
					csIDName = v.getTempVarName("_")
				} else {
					csIDName = getGlobalTempVarName("_") + CapturedVarMarker
				}
			}

			c := v.info.ObjectOf(ident).(*types.Const)

			// A function-local untyped const whose every use resolves to ONE concrete basic
			// type is DECLARED at that type (see performUntypedConstAnalysis): the wrapper
			// indirection and the per-use casts disappear, C#'s `const` keyword applies where
			// legal for the type, and the existing typed-const machinery below (native-int
			// demotion, uintptr `static readonly`, the float32 `f` suffix) applies unchanged.
			declType := types.Type(c.Type())

			tightenedType, isTightened := v.tightenedConsts[c]

			if isTightened {
				declType = tightenedType
			}

			// The width of a float or complex const comes from the UNDERLYING kind, never the C# type
			// name: a defined `type F32 float32` or `type C64 complex64` is named for itself, and a
			// value rendered at the 64-bit width has no implicit conversion to it (CS0266, CS0029).
			declBasic, _ := declType.Underlying().(*types.Basic)
			isFloat32Decl := declBasic != nil && declBasic.Kind() == types.Float32
			isComplex64Decl := declBasic != nil && declBasic.Kind() == types.Complex64

			goTypeName := v.getAliasQualifiedTypeName(declType, false)
			csTypeName := convertToCSTypeName(goTypeName)
			access := v.testDeclaredValueAccess(getGoAccess(ident.Name), ident.Pos(), declType)
			typeLenDeviation := token.Pos(len(csTypeName) + len(access) + (len(csIDName) - len(goIDName)))

			// Check if the type is a named type (user-defined), not a basic type. Unalias first: a
			// const typed through a type ALIAS to a named type (Go 1.23 renders `type Errno =
			// syscall.Errno` as *types.Alias, not *types.Named) still needs `static readonly` — the
			// aliased type is a [GoType] struct C# cannot declare `const` (golang.org/x/sys/windows's
			// `ERROR_… Errno = …`, CS0283/CS0133). Unalias to a *types.Basic (an alias to a primitive)
			// stays non-named, so those remain plain `const`.
			isNamedType := false

			if _, ok := types.Unalias(c.Type()).(*types.Named); ok {
				isNamedType = true
			} else if csTypeName == "UntypedInt" || csTypeName == "UntypedFloat" || csTypeName == "UntypedComplex" {
				isNamedType = true
			}

			var tokEnd token.Pos
			var srcVal string
			var constVal string

			// Whether a broken byte-array constant (brokenByteArrayConst) already wrote the spec's
			// trailing comment after its last operand.
			specCommentTaken := false

			// Whether a COMPLEX-kind constant's value fits the declaration's complex width; one that does not has no
			// declaration in the C# (constPastFloat64.go).
			complexRepresentable := false

			if c.Val().Kind() == constant.String && len(valueSpec.Values) >= i+1 {
				if lit, ok := valueSpec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if isPlainStringLiteral(lit) {
						// A function-local const in plain mode (collectPlainLocalConsts).
						constVal = v.convBasicLit(lit, plainBasicLitContext())
					} else {
						constVal = v.convBasicLit(lit, DefaultBasicLitContext())
					}
				} else if s := constant.StringVal(c.Val()); !utf8.ValidString(s) || stringLiteralNeedsByteArray(c.Val().ExactString()) {
					// A CONCATENATED string const folds to one value here; unlike a single *ast.BasicLit
					// (handled by convBasicLit's byte-array machinery above) it bypassed that path, so a
					// raw-byte table like math/bits' `rev8tab` ("\x00\x80…", built by "" + … concatenation)
					// rendered a UTF-16 string literal whose @string byte view UTF-8-re-encodes each >=0x80
					// byte (`rev8tab[1]` == 0xC2, not 0x80 → Reverse8 wrong). A value that is not valid
					// UTF-8 cannot round-trip through a C# string/u8 literal, so emit its exact bytes; a
					// valid-UTF-8 value keeps the readable getStringLiteral form.
					//
					// Valid UTF-8 is NOT the only way that round-trip fails, which is why convBasicLit's
					// own predicate gates this arm too. C#'s `\x` escape is GREEDY — one to FOUR hex
					// digits — where Go's is exactly two, so a `\xHH` followed by a hex-digit CHARACTER
					// re-parses as a different, longer escape. net/http/fcgi's
					// `"\x0f\x01" + "FCGI_MPXS_CONNS1"` folds to this arm and emitted `\x01F`: U+001F,
					// with the 'F' eaten. Every byte in it is ASCII, so the UTF-8 test alone reported
					// that the value round-trips, and TestGetValues then compared the response against
					// its own silently-wrong constant.
					constVal = byteArrayStringLiteral(s)

					if broken, tookSpecComment := v.brokenByteArrayConst(valueSpec, valueSpec.Values[i], s); broken != "" {
						constVal = broken
						specCommentTaken = tookSpecComment
					}
				} else {
					var isRawStr bool
					constVal, isRawStr = v.getStringLiteral(c.Val().ExactString())

					// A const of a NAMED string type whose value expression is NOT a bare literal —
					// a CONVERSION (`const opLoad = mapOp("Load")`, sync map_test) or a folded
					// concatenation — never reached convBasicLit above, so it renders as a plain C#
					// string literal. That does not reach the [GoType("@string")] wrapper: `string`
					// → wrapper would need string→@string→wrapper, two user-defined conversions,
					// which C# forbids (CS0029 ×9). The u8 form the BasicLit path emits binds the
					// wrapper's ReadOnlySpan<byte> operator in ONE conversion, so state it here too;
					// a plain @string const is unaffected (string→@string is already single-step)
					// and keeps its current rendering. A RAW (backtick) literal has no u8-suffixable
					// verbatim form, so it takes the explicit @string cast — also one conversion.
					if isNamedType {
						if isRawStr {
							constVal = fmt.Sprintf("((@string)%s)", constVal)
						} else {
							constVal += "u8"
						}
					}
				}
			} else if c.Val().Kind() == constant.Float {
				if basic, ok := declType.(*types.Basic); ok && basic.Info()&types.IsInteger != 0 {
					// A float-KIND value under an INTEGER declared type — an integral untyped
					// float like `const infinity = 1e6` TIGHTENED to its int use type
					// (go/printer nodeSize) — must emit the integer form: C# has no implicit
					// double→int constant conversion (a `1e6` literal is CS0266 against nint),
					// and the tightening pass guaranteed integral representability.
					constVal = constant.ToInt(c.Val()).ExactString()
				} else {
					// The COMPILED value must be exact — Value.String() shortens to ~6 significant
					// digits, truncating the emitted literal (the exact value survived only in the
					// `/* … */` comment; math cbrt's C/D/E/F/G). Emit the source literal verbatim
					// when it is valid C#, else the shortest round-trip form (see exactFloatConstString).
					var srcExpr ast.Expr

					if len(valueSpec.Values) >= i+1 {
						srcExpr = valueSpec.Values[i]
					}

					constVal = exactFloatConstString(c.Val(), srcExpr, isFloat32Decl)
				}
			} else if c.Val().Kind() == constant.Complex {
				// Rendered from the two EXACT halves; the whole-text ParseComplex representability
				// test it replaces could never succeed — see exactComplexConstString.
				constVal, complexRepresentable = exactComplexConstString(c.Val(), isComplex64Decl)

				if !complexRepresentable {
					constVal = c.Val().ExactString()
				}
			} else {
				constVal = c.Val().ExactString()
			}

			if valueSpec.Type == nil && len(valueSpec.Values) >= i+1 {
				tokEnd = valueSpec.Values[i].End()

				if ident := getIdentifier(valueSpec.Values[i]); ident != nil {
					srcVal = ident.Name
				} else if lit, ok := valueSpec.Values[i].(*ast.BasicLit); ok {
					srcVal = lit.Value
				}

				typeLenDeviation += token.Pos(len(constVal) - len(srcVal) - 4)
			} else {
				tokEnd = ident.End()
			}

			constHandled := false

			if isConstPastFloat64(c.Val()) {
				source := ""

				if len(valueSpec.Values) >= i+1 {
					source = v.getPrintedNode(valueSpec.Values[i])
				}

				if i > 0 {
					v.outputBuilder.WriteString(v.newline)
				}

				v.writeOutput("%s", constPastFloat64Note(goIDName, c.Val(), source))
				v.writeComment(valueSpec.Comment, tokEnd)

				constHandled = true
			}

			writeUntypedConst := func() {
				if i > 0 {
					v.outputBuilder.WriteString(v.newline)
				}

				// A Go constant has no runtime existence — its value lives in the instruction
				// stream — and GoBigConst is the one C# projection with a real per-evaluation cost:
				// BigInteger.Parse allocates its bits array on every run. A FUNCTION-LOCAL int-kind
				// big const therefore hoists the parse to one `static readonly` field above the
				// function (the hoisted-string-literal pattern) and the local copies it — a
				// BigInteger struct copy, which allocates nothing. net/textproto's
				// validHeaderFieldByte paid the parse 14 times per canonicalMIMEHeaderKey call
				// (560 B against Go's 0) on a want-zero AllocsPerRun path, and the local was not
				// even referenced — every use had been folded into the emitted literal (L11).
				hoistedFieldName := ""

				if v.inFunction {
					hoistedFieldName = claimHoistedConstFieldName(csIDName)

					prefix := v.hoistPrefix()

					if prefix.Len() > 0 {
						prefix.WriteString(v.newline)
					}

					prefix.WriteString("// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)")
					prefix.WriteString(v.newline)
					prefix.WriteString(structStaticReadAccessorDecl("private", "GoBigConst", hoistedFieldName, v.newline, "") + fmt.Sprintf("GoBigConst.Parse(\"%s\");", constVal))
					prefix.WriteString(v.newline)
				}

				if v.inFunction {
					v.writeOutput("GoBigConst %s = /* ", csIDName)
				} else {
					v.writeOutput("%s/* ", structStaticReadAccessorDecl(access, "GoBigConst", csIDName, v.newline, v.indent(v.indentLevel)))
				}

				if len(valueSpec.Values) >= i+1 {
					v.outputBuilder.WriteString(v.getPrintedNode(valueSpec.Values[i]))
				}

				v.outputBuilder.WriteString(" */")
				v.writeComment(valueSpec.Comment, tokEnd+token.Pos(len(access)-5))
				v.outputBuilder.WriteString(v.newline)

				if hoistedFieldName != "" {
					v.writeOutput("%s%s;", v.indent(v.indentLevel+1), hoistedFieldName)
				} else {
					v.writeOutput("%sGoBigConst.Parse(\"%s\");", v.indent(v.indentLevel+1), constVal)
				}

				constHandled = true
			}

			if c.Val().Kind() == constant.Int {
				// Use an untyped (BigInteger) const only when the value fits in
				// neither uint64 nor int64. ParseUint alone rejects negatives, which
				// would wrongly promote ordinary negative consts (e.g. -1) to GoBigConst.
				_, errUint := strconv.ParseUint(constVal, 0, 64)
				_, errInt := strconv.ParseInt(constVal, 0, 64)
				if errUint != nil && errInt != nil {
					writeUntypedConst()
				}
			}

			if c.Val().Kind() == constant.String {
				if i > 0 {
					v.outputBuilder.WriteString(v.newline)
				}

				// A typed const of a NAMED string type keeps that type: materializing it as
				// @string makes every comparison against a value of the named type ambiguous —
				// the [GoType("@string")] wrapper and @string convert implicitly BOTH ways
				// (CS0034 ×20, net/http pattern.go's `const equivalent relationship =
				// "equivalent"`). The u8-literal initializer binds through the wrapper's
				// ReadOnlySpan<byte> implicit operator (StringSurfaceMembers).
				strTypeName := "@string"

				if isNamedType {
					strTypeName = csTypeName
				}

				if v.inFunction && packageHoistedLocalConsts[c] {
					// Arm C (§8): the function-local const is hoisted to one `static readonly` field
					// under its own name, and the local copies it, so every reference is unchanged and
					// the value is materialised once per process rather than once per call.
					fieldName := claimHoistedConstFieldName(csIDName)

					fieldAccess := "private"

					if v.options.testFriendAssembly {
						fieldAccess = "internal"
					}

					prefix := v.hoistPrefix()

					if prefix.Len() > 0 {
						prefix.WriteString(v.newline)
					}

					prefix.WriteString("// Hoisted Go string constant (single allocation; Go keeps it in RODATA)")
					prefix.WriteString(v.newline)
					prefix.WriteString(structStaticReadAccessorDecl(fieldAccess, strTypeName, fieldName, v.newline, "") + constVal + ";")
					prefix.WriteString(v.newline)

					if valueSpec.Type == nil && len(valueSpec.Values) >= i+1 {
						typeLenDeviation += token.Pos(utf8.RuneCountInString(fieldName) - utf8.RuneCountInString(constVal))
					}

					v.writeOutput("%s %s = %s;", strTypeName, csIDName, fieldName)
				} else if v.inFunction {
					v.writeOutput("%s %s = %s;", strTypeName, csIDName, constVal)
				} else {
					v.writeOutput("%s%s;", structStaticReadAccessorDecl(access, strTypeName, csIDName, v.newline, v.indent(v.indentLevel)), constVal)
				}

				if !specCommentTaken {
					v.writeComment(valueSpec.Comment, tokEnd+typeLenDeviation-1)
				}

				constHandled = true
			}

			// A native-sized integer constant (nint/nuint, incl. the uintptr alias) whose value
			// does not fit a C# constant of that type — e.g. `uintptr MaxUintptr = ^uintptr(0)`
			// = 0xFFFFFFFFFFFFFFFF, a ulong literal needing a non-constant nuint conversion
			// (CS0133/CS0266) — must be emitted as `static readonly` with an unchecked cast
			// rather than `const`. Small native-int consts (e.g. `const nint iota = 0`) are fine.
			nativeIntConst := false
			uintptrConst := false

			// complex128 is System.Numerics.Complex and complex64 is a golib struct; C# forbids
			// `const` of a library struct entirely (CS0283) — the same gap uintptr has — so a
			// representable complex const is `static readonly`. An UntypedComplex-typed one is
			// already routed there by isNamedType.
			complexConst := complexRepresentable && (csTypeName == "complex128" || csTypeName == "complex64")

			// A NAMED type over uintptr (`type Handle uintptr`) has the same gap as raw uintptr:
			// its generated struct bridges the numeric world only through nuint/UntypedInt
			// (UintptrBridgeOperators), so a beyond-int32 folded constant renders as a ulong
			// literal with no implicit path (CS0266 — syscall InvalidHandle = ^Handle(0)).
			namedUintptrType := false

			if isNamedType {
				if basic, ok := c.Type().Underlying().(*types.Basic); ok {
					// A named type over a WIDE UNSIGNED integer (uintptr / uint / uint64) whose folded
					// constant value exceeds int32 needs the same unchecked cast as a native-int const:
					// `^Class(0)` (bidi) / `^big.Word(0)` (go/constant) fold to the underlying's all-ones
					// value (a `ulong` literal in C#), which has no implicit conversion to the named
					// `[GoType]` wrapper (CS0266). Narrow-unsigned underlyings (byte/uint16) fold to
					// small values that the wrapper's int operator still accepts, so they are excluded.
					//
					// A named type over SIGNED `int` (C# nint) has the same gap from the other side: its wrapper
					// converts implicitly from nint but not from `long`, so a beyond-int32 value, positive or
					// negative, was CS0266 (`type Native int; const minNative = Native(-maxInt - 1)`). Named
					// int64 types (C# long) bind the literal directly and stay out.
					switch basic.Kind() {
					case types.Uintptr, types.Uint, types.Uint64, types.Int:
						namedUintptrType = true
					}
				}
			}

			if c.Val().Kind() == constant.Int && (csTypeName == "nint" || csTypeName == "nuint" || csTypeName == "uintptr" || namedUintptrType) {
				// A C# constant of a native-int type only accepts an int-range literal; a value
				// beyond int32 (e.g. runtime/alg's `uintptr c0 = 33054211828000289`) has no
				// implicit/constant conversion to nint/nuint (CS0133/CS0266), so it must be emitted
				// as `static readonly` with an unchecked cast rather than `const`.
				if _, errInt := strconv.ParseInt(constVal, 0, 32); errInt != nil {
					nativeIntConst = true
				}

				// uintptr is a golib STRUCT (golib/uintptr.cs — distinct from uint), and C# forbids
				// `const` of a user struct entirely: every uintptr const is `static readonly`. An
				// int-range value still initializes via the constant-conversion chain (`= 1`), so
				// the unchecked cast stays reserved for the beyond-int32 case above.
				if csTypeName == "uintptr" {
					uintptrConst = true
				}
			}

			if !constHandled {
				if i > 0 {
					v.outputBuilder.WriteString(v.newline)
				}

				// golib's builtin declares `const nint iota = 0`, so a const initialized by
				// exactly the builtin `iota` references that constant directly when it can
				// express the SAME value at an ACCEPTING emitted type: an UntypedInt wrapper
				// takes the nint implicitly, and a declaration EMITTED at nint (explicit Go
				// `int`, or tightened to it) matches golib's constant type exactly —
				// `const nint stateInit = iota;` (compress/flate's stepState group). The `0`
				// gate keeps LATER group positions folded (`x = iota` at position 1 folds to
				// 1, which golib's constant cannot express), and any other emitted type —
				// named wrappers, non-int widths — keeps the folded `/* iota */ N` form
				// rather than casting golib's nint.
				if constVal == "0" && (csTypeName == "nint" || csTypeName == "UntypedInt") && len(valueSpec.Values) >= i+1 {
					if iotaIdent, ok := valueSpec.Values[i].(*ast.Ident); ok && iotaIdent.Name == "iota" {
						if obj := v.info.Uses[iotaIdent]; obj != nil && obj.Parent() == types.Universe && !v.localIotaInScope(iotaIdent) {
							constVal = "iota"
						}
					}
				}

				// A plain integer-literal initializer keeps its Go source formatting when it is
				// also a valid C# literal (hex/binary/`_` separators — preserveGoIntLiteral):
				// `const m5 = 0x1d8e4e27c47d124f` emits the hex directly, which also elides the
				// now-redundant `/* original */` comment below. Folded expressions/iota keep the
				// comment form; the GoBigConst path above keeps the decimal (BigInteger.Parse).
				if c.Val().Kind() == constant.Int && len(valueSpec.Values) >= i+1 {
					if lit, ok := valueSpec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.INT {
						constVal = preserveGoIntLiteral(lit.Value, constVal)
					}
				}

				orgExpr := ""

				if len(valueSpec.Values) >= i+1 {
					orgExpr = strings.TrimSpace(v.getPrintedNode(valueSpec.Values[i]))
				}

				if constVal == orgExpr {
					orgExpr = ""
				} else {
					// Try parse both constVal and orgExpr as floating point numbers to see if they are same
					if constNum, err := strconv.ParseFloat(constVal, 64); err == nil {
						if orgNum, err := strconv.ParseFloat(orgExpr, 64); err == nil {
							if constNum == orgNum {
								orgExpr = ""
							}
						}
					}

					if len(orgExpr) > 0 {
						if strings.Contains(orgExpr, "unsafe.Sizeof") {
							v.showWarning("Go const converted to C# using 'unsafe.Sizeof' may not match run-time value - verify usage: const %s = %s", goIDName, orgExpr)
						}

						orgExpr = fmt.Sprintf(" /* %s */", orgExpr)
					}
				}

				var constExpr string
				constValExpr := constVal

				// A float32 const initialized from a (double) literal needs an `f` suffix —
				// `const float hashLoad = 6.5` is CS0664 without it, and a defined float32 type's
				// `static readonly F32 x => 0.25` is CS0266. Applied to the emitted value only
				// (constVal is still used above for the doc-comment elision check).
				if c.Val().Kind() == constant.Float && isFloat32Decl {
					constValExpr += "f"
				}

				if isNamedType {
					constExpr = "static readonly"

					// Beyond-int32 named-uintptr const: same unchecked cast the native-int
					// consts use — `unchecked((ΔHandle)18446744073709551615)`.
					if nativeIntConst {
						// A named type whose WRITTEN base is a CROSS-PACKAGE named type (registry's
						// `type Key syscall.Handle` — [GoType("syscall_package.ΔHandle")]) has NO
						// numeric bridge of its own; the literal hops through the base, one user
						// conversion per cast: `unchecked((Key)(syscall_package.ΔHandle)2147483648)`.
						baseHop := ""

						// foreignWrittenBase is the one rule for "the wrapper keeps a foreign named base".
						if named, ok := types.Unalias(c.Type()).(*types.Named); ok {
							if rhsNamed := foreignWrittenBase(named); rhsNamed != nil {
								baseHop = fmt.Sprintf("(%s)", v.getCSharpTypeName(rhsNamed))
							}
						}

						operand := castOperand(constVal)

						// A defined type over Go `uint` converts from `nuint` alone. A literal past uint32
						// that fits int64 is a C# `long`, which has no conversion to it (CS0030:
						// `const c = word * 5000000000` with `type Word uint`); spelled `UL` it is a
						// `ulong`, which narrows, as the literals past int64 already do.
						if baseHop == "" && definedUintConstNeedsULongLiteral(c, constVal) {
							operand += "UL"
						}

						constValExpr = fmt.Sprintf("unchecked((%s)%s%s)", csTypeName, baseHop, operand)
					}
				} else if nativeIntConst {
					constExpr = "static readonly"
					constValExpr = fmt.Sprintf("unchecked((%s)%s)", csTypeName, castOperand(constVal))
				} else if uintptrConst || complexConst {
					constExpr = "static readonly"
				} else {
					constExpr = "const"
				}

				if v.inFunction {
					// C# locals cannot be declared "static readonly"; for named
					// (custom) types "const" is also invalid, so emit a plain local
					// variable. Primitive/string consts can still use "const" locally.
					if isNamedType || nativeIntConst || uintptrConst || complexConst {
						v.writeOutput("%s %s =%s %s;", csTypeName, csIDName, orgExpr, constValExpr)

						// `unchecked((nint)…)` is a C# constant, so this local is the CS0219 shape
						// when every use folded (bufio's `maxInt/2`); the struct-typed forms
						// initialize through a conversion operator and are not.
						if nativeIntConst && !isNamedType && (csTypeName == "nint" || csTypeName == "nuint") {
							v.recordConstantInitializedLocal(c)
						}
					} else {
						v.writeOutput("%s %s %s =%s %s;", constExpr, csTypeName, csIDName, orgExpr, constValExpr)
					}
				} else if constExpr == "const" {
					v.writeOutput("%s %s %s %s =%s %s;", access, constExpr, csTypeName, csIDName, orgExpr, constValExpr)
				} else {
					// A Go constant has NO initialization: it is a compile-time value usable from
					// anywhere in the package regardless of declaration order. When C# cannot say
					// `const` — a [GoType] struct (UntypedInt/UntypedFloat/UntypedComplex, a named
					// type, uintptr, complex) is not a legal constant type — a `static readonly`
					// FIELD reintroduces initialization, and C# runs static field initializers in
					// class-TEXTUAL order. A package-level variable declared ahead of the constant
					// then reads it as the type's DEFAULT, silently: compress/flate declares
					// `var fixedHuffmanDecoder huffmanDecoder` before `huffmanNumChunks`, so the
					// struct's `chunks = new(huffmanNumChunks)` field initializer allocated a
					// length-0 table (Go: 512) — `init` filled nothing and every later
					// `chunks[i]` read panicked with "index out of range with length 0"; the same
					// order trap zeroed `maxNumLit` for `fixedLiteralEncoding`'s initializer
					// across files (Compile-item order).
					//
					// A get-only property carries no initialization, so declaration order cannot be
					// observed and the JIT folds the literal at every use — the Go semantics
					// exactly. RESIDUE: the two ALLOCATING const forms stay fields, because a
					// property would rebuild their value on every read — `@string` (the u8-literal
					// hoisting the string-literal arc introduced) and `GoBigConst` (a BigInteger
					// parse). Both remain order-sensitive; neither can serve as an array length.
					v.writeOutput("%s static %s %s =>%s %s;", access, csTypeName, csIDName, orgExpr, constValExpr)
				}

				v.writeComment(valueSpec.Comment, tokEnd+typeLenDeviation+1)
			}
		}
	} else {
		println(fmt.Sprintf("Unexpected ValueSpec token type: %s", tok))
	}
}

// convInterfaceDeclValue renders a var-decl initializer. When the declared type is a non-empty
// interface (ifaceDeclType non-nil), the value routes through the interface conversion: a POINTER
// value renders as the box and wraps in the pointer-interface adapter (`var inc Incrementer = c`
// emits `Incrementer inc = new CounterᴵIncrementer(c)`) — Go's interface value holds the *T.
// An EMPTY-interface declared type (emptyIfaceDeclType non-nil) has no adapter, so a POINTER value
// takes the boundary treatment directly: the box, carrying its Go type even when it is nil (see
// typedNilInterfaceBoxing.go). Neither set renders the plain expression.
//
// Otherwise the value renders plainly, except that a deref-aliased pointer PARAMETER copied into the var is its box,
// as the assignment path copies one (appendRhsPtrContext): `var current *Node = node` (typescript-go's checker
// grammarchecks.go) is `ж<Node> current = Ꮡnode;`, where the plain render bound the value alias `node` (CS0029). The
// untyped `var r = node` and each name of `var x, y *T = a, b` take the same route.
func (v *Visitor) convInterfaceDeclValue(value ast.Expr, ifaceDeclType types.Type, emptyIfaceDeclType types.Type, context ExprContext) string {
	if ifaceDeclType == nil {
		contexts := v.emptyInterfacePointerContexts(emptyIfaceDeclType, value, v.appendRhsPtrContext([]ExprContext{context}, value))

		// A `var` declaration initialized from an existing array value takes golib's
		// `.Clone()` for independent backing storage (see cloneValueCopy).
		rendered := v.cloneValueCopy(nil, value, v.convExpr(value, contexts))

		return v.boxPointerIntoEmptyInterface(emptyIfaceDeclType, value, rendered)
	}

	rhsType := v.info.TypeOf(value)
	contexts := []ExprContext{context}

	if _, isPtr := types.Unalias(rhsType).(*types.Pointer); isPtr {
		identContext := DefaultIdentContext()
		identContext.isPointer = true
		contexts = []ExprContext{identContext, context}
	}

	// The interface holds a copy of the value, as the empty-interface arm above takes one.
	contexts = v.erasedPointerCoreInterfaceContexts(ifaceDeclType, value, contexts)

	return v.convertToInterfaceType(ifaceDeclType, rhsType, v.cloneValueCopy(nil, value, v.convExpr(value, contexts)))
}

// visitPackageTupleVarSpec emits a package-level `var a, b = f()` — a single multi-value call
// initializer with no explicit type. C# static field initializers cannot deconstruct a tuple, so
// each non-blank name reads its ValueTuple component. With exactly ONE non-blank name the call
// stays inline on that field and reads its component (`internal static ж<Point> identity =
// @new<Point>().SetBytes(…).Item1;` — blank names keep the plain path's uninitialized `_ᴛNʗ`
// field emission, and the call still runs exactly once). With two or more non-blank names the
// call is evaluated ONCE into a hidden tuple field and each name reads its component from it —
// C# static field initializers run in textual order within a class part, so the reads follow the
// temp. `.ItemN` binds both unnamed and named result tuples. (Comma-ok package vars —
// `var v, ok = m[k]` — are not calls and keep the existing path; no stdlib occurrence.)
//
// A spec collectMovedInitVars flagged for init-order relocation relocates as ONE unit instead —
// see writeMovedPackageTupleVarSpec.
func (v *Visitor) visitPackageTupleVarSpec(valueSpec *ast.ValueSpec, tuple *types.Tuple, tupleContexts []ExprContext) {
	nonBlankCount := 0

	for _, ident := range valueSpec.Names {
		if ident.Name != "_" {
			nonBlankCount++
		}
	}

	// Go's InitOrder yields ONE entry per spec with every name in its Lhs, so
	// collectMovedInitVars flags all of a spec's non-blank names together under one shared
	// ordinal — the first non-blank name answers for the whole spec. Blank names are never
	// flagged (their values are unreadable, so their order is immaterial), which also means an
	// all-blank spec (`var _, _ = f()`) always keeps the inline path below, where the first
	// blank's field initializer carries the call for its side effect.
	ordinal := 0
	moved := false

	for _, ident := range valueSpec.Names {
		if ident.Name == "_" {
			continue
		}

		if def := v.info.Defs[ident]; def != nil {
			ordinal, moved = v.movedInitOrdinal(def)
		}

		break
	}

	context := DefaultBasicLitContext()
	context.u8StringOK = true

	// A multi-value call spread inside the initializer (`var r, n = two(first(three()))`) spills ahead of it: into a
	// hidden tuple field, or into the init method when the spec is relocated (see the single-value path's note in
	// visitValueSpec).
	globalHoist := &strings.Builder{}
	savedGlobalHoist := v.globalDeclHoist
	savedGlobalHoistStatements := v.globalDeclHoistStatements
	v.globalDeclHoist = globalHoist
	v.globalDeclHoistStatements = moved
	savedIndentLevel := v.indentLevel

	if moved && len(v.spreadSources(valueSpec.Values)) > 0 {
		v.indentLevel++ // the spilled statements are lines of the init method's body
	}

	endSpreadOrder := v.beginPackageSpreadOrder(valueSpec.Values[0])
	callExpr := v.convExpr(ast.Unparen(valueSpec.Values[0]), append([]ExprContext{context}, tupleContexts...))
	endSpreadOrder()
	v.indentLevel = savedIndentLevel
	v.globalDeclHoist = savedGlobalHoist
	v.globalDeclHoistStatements = savedGlobalHoistStatements

	if moved {
		v.writeMovedPackageTupleVarSpec(valueSpec, tuple, callExpr, globalHoist.String(), nonBlankCount, ordinal)
		return
	}

	componentSource := callExpr
	firstLine := true

	if globalHoist.Len() > 0 {
		v.outputBuilder.WriteString(globalHoist.String())
	}

	// The call runs on the first emitted line (the hidden holder, else the first field), which gets the
	// spec's position marker (see the single-value path's note in visitValueSpec).
	v.writePositionSentinel(valueSpec.Pos())

	if nonBlankCount > 1 {
		// Hidden once-evaluated tuple holder; the named fields read components from it.
		tempName := getGlobalTempVarName("tuple") + CapturedVarMarker
		componentTypes := make([]string, tuple.Len())

		for i := range tuple.Len() {
			componentTypes[i] = v.getCSharpTypeName(tuple.At(i).Type())
		}

		v.writeOutput("internal static (%s) %s = %s;", strings.Join(componentTypes, ", "), tempName, callExpr)
		componentSource = tempName
		firstLine = false
	}

	for i, ident := range valueSpec.Names {
		goIDName := v.getIdentName(ident)
		csIDName := getSanitizedIdentifier(goIDName)
		isBlank := csIDName == "_"

		if isBlank {
			csIDName = getGlobalTempVarName("_") + CapturedVarMarker

			// An ALL-BLANK spec (`var _, _ = f()`) must still evaluate the call once for its side
			// effect: the first blank carries it as its initializer. Every other blank gets NO
			// field: Go's `_` has no storage, the call already ran via the non-blank field or the
			// holder, and a field nothing assigns is C#'s CS0649. The temp name above is still
			// minted so the names after it do not shift.
			if !(nonBlankCount == 0 && i == 0) {
				continue
			}
		}

		if !firstLine {
			v.outputBuilder.WriteString(v.newline)
		}

		firstLine = false
		nameType := v.packageTupleNameType(valueSpec, tuple, i)
		csTypeName := v.getCSharpTypeName(nameType)
		access := v.testDeclaredValueAccess(getGoAccess(ident.Name), ident.Pos(), nameType)
		component := v.packageTupleComponent(valueSpec, tuple, i, componentSource)

		if v.isAddressedGlobal(ident) {
			v.writeAddressedGlobalDecl(access, csTypeName, csIDName, component, isInherentlyHeapAllocatedType(nameType))
		} else {
			v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, component)
		}
	}

	v.writeComment(valueSpec.Comment, valueSpec.End())
}

// writeMovedPackageTupleVarSpec emits a package-level tuple var spec whose initialization
// collectMovedInitVars flagged for relocation into the ordered static ctor (package_init.cs).
// Every non-blank name becomes a BARE field — a blank name gets no field at all (the call now runs
// in the ctor, so no blank ever carries it), and an addressed global's box is declared
// default-valued with the relocated assignment writing through its ref property into the same
// box, both mirroring the plain moved path — and the call moves into ONE per-file initᴛ method
// registered at the spec's InitOrder ordinal (one method per spec, matching Go's one InitOrder
// entry per spec, so writeOrderedInitCalls needs no new bookkeeping). With a single non-blank
// name the method assigns its component directly (`identity = f(…).Item1;`); with two or more it
// evaluates the call once into a method-local and assigns each non-blank component from it — the
// inline path's hidden static tuple holder is unnecessary here, because the method body itself
// sequences the call before its reads. The local reuses the holder's minted `tupleᴛNʗ` name shape
// so it cannot collide with anything the rendered call expression references.
func (v *Visitor) writeMovedPackageTupleVarSpec(valueSpec *ast.ValueSpec, tuple *types.Tuple, callExpr, hoisted string, nonBlankCount int, ordinal int) {
	componentSource := callExpr

	if nonBlankCount > 1 {
		componentSource = getGlobalTempVarName("tuple") + CapturedVarMarker
	}

	assignments := make([]string, 0, nonBlankCount)
	methodName := ""
	firstLine := true

	for i, ident := range valueSpec.Names {
		goIDName := v.getIdentName(ident)
		csIDName := getSanitizedIdentifier(goIDName)

		if csIDName == "_" {
			// No field for a blank (see the inline path): the name is minted so later names do
			// not shift, and the init method below never assigns a blank component.
			getGlobalTempVarName("_")
			continue
		} else {
			if len(methodName) == 0 {
				methodName = packageInitMethodName(csIDName)
			}

			assignments = append(assignments, fmt.Sprintf("%s = %s;", csIDName, v.packageTupleComponent(valueSpec, tuple, i, componentSource)))
		}

		if !firstLine {
			v.outputBuilder.WriteString(v.newline)
		}

		firstLine = false
		nameType := v.packageTupleNameType(valueSpec, tuple, i)
		csTypeName := v.getCSharpTypeName(nameType)
		access := v.testDeclaredValueAccess(getGoAccess(ident.Name), ident.Pos(), nameType)

		if v.isAddressedGlobal(ident) {
			v.writeAddressedGlobalDecl(access, csTypeName, csIDName, "", isInherentlyHeapAllocatedType(nameType))
		} else {
			v.writeOutput("%s static %s %s;", access, csTypeName, csIDName)
		}
	}

	v.outputBuilder.WriteString(v.newline)

	// The call runs on the init method's line, which gets the spec's position marker (see the
	// single-value path's note in visitValueSpec).
	v.writePositionSentinel(valueSpec.Pos())

	if nonBlankCount > 1 {
		assignments = append([]string{fmt.Sprintf("var %s = %s;", componentSource, callExpr)}, assignments...)
	}

	if hoisted != "" {
		v.writeSpilledInitMethod(methodName, hoisted, assignments...)
	} else {
		v.writeOutput("internal static void %s() { %s }", methodName, strings.Join(assignments, " "))
	}

	recordMovedInitMethod(ordinal, methodName)
	v.writeComment(valueSpec.Comment, valueSpec.End())
}

// claimHoistedConstFieldName claims a package-unique `static readonly GoBigConst` field name for a
// hoisted function-local big constant: the Go const's C# name suffixed with HoistedConstMarker,
// plus an ordinal when the base name is already taken (two functions — or two files — declaring
// `const mask = <big>` both land in the one `<pkg>_package` partial class). Deterministic because
// files convert sequentially in sorted order; a `-tests` internal variant starts from the
// production conversion's claim counts (productionHoistedConstOrdinals) because the production
// fields already exist on disk in the same class.
func claimHoistedConstFieldName(csIDName string) string {
	packageLock.Lock()
	defer packageLock.Unlock()

	if packageHoistedConstOrdinals == nil {
		packageHoistedConstOrdinals = make(map[string]int)

		for name, count := range productionHoistedConstOrdinals {
			packageHoistedConstOrdinals[name] = count
		}
	}

	ordinal := packageHoistedConstOrdinals[csIDName]
	packageHoistedConstOrdinals[csIDName] = ordinal + 1

	if ordinal == 0 {
		return csIDName + HoistedConstMarker
	}

	return fmt.Sprintf("%s%s%d", csIDName, HoistedConstMarker, ordinal)
}

// anyNameHasHeapBox reports whether any of a spec's names gets a `Ꮡname` box (identHasHeapBox), which the
// tuple-deconstruction branches of visitValueSpec do not declare.
func (v *Visitor) anyNameHasHeapBox(names []*ast.Ident) bool {
	for _, ident := range names {
		if obj := v.info.Defs[ident]; obj != nil && v.identHasHeapBox(obj, obj.Type()) {
			return true
		}
	}

	return false
}

// typedTupleElementConversion converts name, a temp holding one result (Go type actual) of a multi-value call,
// to a slot of Go type declared: an interface takes the usual interface conversion (the empty interface its
// pointer-boundary treatment), a func type of another delegate the nil-safe delegate conversion, and anything
// else passes as it is. It is the per-element conversion visitReturnStmt applies to a forwarded multi-value
// return.
func (v *Visitor) typedTupleElementConversion(declared, actual types.Type, name string) string {
	if types.Identical(declared, actual) {
		return name
	}

	if declaredIsIface, declaredIfaceEmpty := isInterface(declared); declaredIsIface {
		if !declaredIfaceEmpty {
			return v.convertToInterfaceType(declared, actual, name)
		}

		if typeParam, ok := actual.(*types.TypeParam); ok && isEmptyInterfaceTarget(declared) {
			return applyTypedNilTypeParamBox(typeParam, name)
		}

		return v.applyTypedNilPointerBoxToType(actual, name)
	}

	if targetName, ok := v.funcConversion(declared, nil, actual); ok {
		return v.nilSafeDelegateCopy(targetName, name)
	}

	if narrowed := v.chanDirNarrowedValue(declared, actual, name); narrowed != "" {
		return narrowed
	}

	if moved, ok := v.foreignStructMoveCall(declared, actual, name); ok {
		return moved
	}

	return name
}

// typedTupleSpecContexts reports whether value, the one initializer of a typed multi-name var spec, is an
// expression Go deconstructs across the names — a call, or one of the comma-ok forms (type assertion, map
// index, channel receive) — and returns the contexts that render it as a C# tuple. The comma-ok map index and
// receive render their two-value forms (`m[key, ꟷ]`, `ᐸꟷ(ch, ꟷ)`) only when told so, as visitAssignStmt
// tells them for `v, ok := m[k]`; a call and a type assertion render a tuple without help.
func (v *Visitor) typedTupleSpecContexts(value ast.Expr) ([]ExprContext, bool) {
	switch expr := ast.Unparen(value).(type) {
	case *ast.CallExpr, *ast.TypeAssertExpr:
		return nil, true
	case *ast.IndexExpr:
		_, isMap := v.info.TypeOf(expr.X).Underlying().(*types.Map)

		// A constrained type parameter with a map core (`M ~map[K]V`) indexes through the same two-value
		// indexer, as convIndexExpr treats it.
		if tp, isTypeParam := types.Unalias(v.info.TypeOf(expr.X)).(*types.TypeParam); !isMap && isTypeParam {
			isMap = typeParamMapCore(tp) != nil
		}

		if isMap {
			indexContext := DefaultIndexExprContext()
			indexContext.isTupleResult = true
			return []ExprContext{indexContext}, true
		}
	case *ast.UnaryExpr:
		if expr.Op == token.ARROW {
			unaryContext := DefaultUnaryExprContext()
			unaryContext.isTupleResult = true
			return []ExprContext{unaryContext}, true
		}
	}

	return nil, false
}

// packageTupleNameType is the Go type of name i of a package-level tuple var spec: the spec's declared type
// when it has one (`var ga, gb any = anys()`), else the call's own result type.
func (v *Visitor) packageTupleNameType(valueSpec *ast.ValueSpec, tuple *types.Tuple, i int) types.Type {
	if valueSpec.Type != nil {
		return v.info.TypeOf(valueSpec.Type)
	}

	return tuple.At(i).Type()
}

// writeSpilledInitMethod emits an init method whose initializer spilled statements ahead of it: hoisted, rendered at the
// body's indentation, then the statements that read what it declares. The hoisted text goes in as rendered, because
// its lines can be those of a multi-line string literal.
func (v *Visitor) writeSpilledInitMethod(methodName, hoisted string, statements ...string) {
	bodyIndent := v.indent(v.indentLevel + 1)
	v.writeOutput("internal static void %s() {", methodName)
	v.outputBuilder.WriteString(v.newline + bodyIndent + strings.Trim(hoisted, v.newline+" "))

	for _, statement := range statements {
		v.outputBuilder.WriteString(v.newline + bodyIndent + statement)
	}

	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("}")
}

// packageTupleComponent renders the read of result i from componentSource (the call itself, or the hidden
// holder it was evaluated into), converted to the spec's declared type when it has one.
func (v *Visitor) packageTupleComponent(valueSpec *ast.ValueSpec, tuple *types.Tuple, i int, componentSource string) string {
	component := fmt.Sprintf("%s.Item%d", componentSource, i+1)

	if valueSpec.Type == nil {
		return component
	}

	return v.typedTupleElementConversion(v.info.TypeOf(valueSpec.Type), tuple.At(i).Type(), component)
}

// multiNameGuardLength is how much of the output ahead of a multi-name spec mergeMultiNameDeclarations compares
// before and after the spec's names are written.
const multiNameGuardLength = 96

// multiNameGuard returns the end of the output written so far, which mergeMultiNameDeclarations checks is still in
// place when the spec's names are done.
func multiNameGuard(text string) string {
	return text[max(0, len(text)-multiNameGuardLength):]
}

// multiNameDeclaration is one name's emitted declaration, split for mergeMultiNameDeclarations: `HEAD NAME INIT;`
// with an optional trailing comment, where INIT is ` = value` or empty.
type multiNameDeclaration struct {
	head    string
	name    string
	init    string
	comment string
	ok      bool
}

// parseMultiNameDeclaration splits one name's emission when it is a single plain declaration on one line: the
// indent, a head, the name, an optional initializer, `;`, and an optional `//` comment. commentAt is where the spec's
// trailing comment begins in segment, -1 when the comment is not in it: the comment is split off there, never found
// by searching, since a string literal in the initializer can hold `; //` too. Anything else (a heap box, a property,
// a relocated initializer, a lifted type, a position sentinel, an attribute on its own line) is not ok, and that
// name stays as it was emitted.
func parseMultiNameDeclaration(segment, indent, name string, commentAt int) multiNameDeclaration {
	if name == "" || !strings.HasPrefix(segment, indent) || commentAt >= 0 && commentAt < len(indent) {
		return multiNameDeclaration{}
	}

	line := segment[len(indent):]
	comment := ""

	if commentAt >= 0 {
		comment = line[commentAt-len(indent):]
		line = line[:commentAt-len(indent)]

		if !strings.HasPrefix(comment, " //") {
			return multiNameDeclaration{}
		}
	}

	if strings.ContainsAny(line+comment, "\r\n"+PositionSentinel) {
		return multiNameDeclaration{}
	}

	body, isStatement := strings.CutSuffix(line, ";")

	if !isStatement {
		return multiNameDeclaration{}
	}

	head, init := "", ""

	if before, after, found := strings.Cut(body, " "+name+" = "); found {
		head, init = before, " = "+after
	} else if before, found := strings.CutSuffix(body, " "+name); found {
		head = before
	} else {
		return multiNameDeclaration{}
	}

	// A head that is not a type with its modifiers cannot take a second declarator: `var` (CS0819), a ref local,
	// or anything that is itself an expression or a body.
	if head == "" || head == "var" || strings.HasSuffix(head, " var") || strings.HasPrefix(head, "ref ") ||
		strings.ContainsAny(head, "={;") || strings.Contains(head, "ref var") {
		return multiNameDeclaration{}
	}

	return multiNameDeclaration{head: head, name: name, init: init, comment: comment, ok: true}
}

// mergeMultiNameDeclarations rewrites the declarations one var spec wrote, one per name, so that each run of
// consecutive names whose heads are identical (the same modifiers, attributes, C# type and storage) is ONE
// declaration with a declarator per name, as Go writes it: `var c, python, java bool` reads
// `internal static bool c, python, java;`. The initializers stay with their names and in their order, so evaluation
// order cannot move, and a trailing comment moves to the end of the merged line (a run takes at most one). A name
// whose emission is anything but one plain declaration line keeps it and starts a new run. If the output ahead of
// the spec changed while the names were written (a splice ahead of the statement), nothing is merged.
func (v *Visitor) mergeMultiNameDeclarations(guard string, starts []int, names []string, commentAt int) {
	text := v.outputBuilder.String()
	first := starts[0]

	if first < len(guard) || first > len(text) || text[first-len(guard):first] != guard {
		return
	}

	indent := ""

	if v.indentLevel > 0 {
		indent = v.indent(v.indentLevel)
	}

	segments := make([]string, len(starts))
	declarations := make([]multiNameDeclaration, len(starts))

	for i, start := range starts {
		end := len(text)

		if i+1 < len(starts) {
			end = starts[i+1]
		}

		if start > end {
			return
		}

		segments[i] = text[start:end]
		segment := segments[i]

		segmentStart := start

		if i > 0 {
			trimmed, found := strings.CutPrefix(segment, v.newline)

			if !found {
				continue
			}

			segment = trimmed
			segmentStart += len(v.newline)
		}

		segmentComment := -1

		if commentAt >= segmentStart && commentAt < end {
			segmentComment = commentAt - segmentStart
		}

		declarations[i] = parseMultiNameDeclaration(segment, indent, names[i], segmentComment)
	}

	merged := &strings.Builder{}
	changed := false

	for i := 0; i < len(segments); {
		run := i + 1
		hasComment := declarations[i].comment != ""

		if declarations[i].ok {
			for run < len(segments) && declarations[run].ok && declarations[run].head == declarations[i].head &&
				!(hasComment && declarations[run].comment != "") && !strings.Contains(declarations[run].init, PositionSentinel) {
				hasComment = hasComment || declarations[run].comment != ""
				run++
			}
		}

		if run-i < 2 {
			merged.WriteString(segments[i])
			i++
			continue
		}

		changed = true

		if i > 0 {
			merged.WriteString(v.newline)
		}

		merged.WriteString(indent)
		merged.WriteString(declarations[i].head)
		comment := ""

		for k := i; k < run; k++ {
			if k == i {
				merged.WriteString(" ")
			} else {
				merged.WriteString(", ")
			}

			merged.WriteString(declarations[k].name)
			merged.WriteString(declarations[k].init)

			if declarations[k].comment != "" {
				comment = declarations[k].comment
			}
		}

		merged.WriteString(";")
		merged.WriteString(comment)
		i = run
	}

	if !changed {
		return
	}

	v.outputBuilder.Reset()
	v.outputBuilder.WriteString(text[:first])
	v.outputBuilder.WriteString(merged.String())
}

// definedUintConstNeedsULongLiteral reports whether a constant of a defined type over Go `uint` or `uintptr` folds
// to a decimal literal C# types `long`: a value past uint32 that fits int64. See its one caller.
func definedUintConstNeedsULongLiteral(c *types.Const, constVal string) bool {
	basic, ok := c.Type().Underlying().(*types.Basic)

	if !ok || basic.Kind() != types.Uint && basic.Kind() != types.Uintptr || c.Val().Kind() != constant.Int {
		return false
	}

	u, exact := constant.Uint64Val(c.Val())

	if !exact || u <= 1<<32-1 || u > 1<<63-1 {
		return false
	}

	return constVal == strconv.FormatUint(u, 10)
}

// castOperand parenthesizes a NEGATIVE folded constant that follows a C# cast. `(nint)-9223372036854775808` is
// CS0075 ("to cast a negative value, you must enclose the value in parentheses"): C# reads `(T)-x` as a subtraction
// from a parenthesized name. json-iterator's `const minInt = -maxInt - 1` (extra/fuzzy_decoder.go) is the shape.
// The literal keeps its spelling inside the parentheses; C# still types `-9223372036854775808` as long.MinValue.
func castOperand(value string) string {
	if strings.HasPrefix(value, "-") {
		return "(" + value + ")"
	}

	return value
}

// localIotaInScope reports whether a function declares its own `iota` in a block around ident. `const (a = iota; iota =
// iota)` reads the predeclared one twice, but a C# local is in scope in its whole block, also before its declaration
// (CS0841), so the value is written out.
func (v *Visitor) localIotaInScope(ident *ast.Ident) bool {
	for scope := v.pkg.Scope().Innermost(ident.Pos()); scope != nil && scope != v.pkg.Scope(); scope = scope.Parent() {
		if scope.Lookup("iota") != nil {
			return true
		}
	}

	return false
}

// liftDeclaredValueType lifts the anonymous structs and interfaces the declared type of a var with a value reaches, under
// the var's name, so the declaration and the value's conversion both name the lifted type.
func (v *Visitor) liftDeclaredValueType(valueSpec *ast.ValueSpec, goIDName string) {
	if valueSpec.Type != nil {
		v.liftWrittenValueType(valueSpec.Type, goIDName, valueSpec.Comment)
	}
}

// liftWrittenValueType lifts the anonymous structs and interfaces a type written for a var's value reaches, under the var's name.
func (v *Visitor) liftWrittenValueType(typeExpr ast.Expr, goIDName string, comment *ast.CommentGroup) {
	if subStructType, exprType := v.extractStructType(typeExpr); subStructType != nil && !v.liftedTypeExists(subStructType) {
		v.visitStructType(subStructType, exprType, goIDName, comment, true, nil)
	}

	v.liftDeclaredAnonStructTypeArgs(typeExpr, goIDName)
	v.liftFuncTypeAnonStructs(typeExpr, goIDName, nil)

	if subInterfaceType, exprType := v.extractInterfaceType(typeExpr); subInterfaceType != nil && !v.liftedTypeExists(subInterfaceType) {
		v.visitInterfaceType(subInterfaceType, exprType, goIDName, comment, true, nil)
	}
}

// funcLitTypesWithin answers the written parameter and result types of the function literals in value that hold an anonymous struct or
// interface which declared, the type of a var that value sets, reaches.
func (v *Visitor) funcLitTypesWithin(value ast.Expr, declared types.Type) []ast.Expr {
	var written []ast.Expr

	ast.Inspect(value, func(node ast.Node) bool {
		funcLit, isFuncLit := node.(*ast.FuncLit)

		if !isFuncLit {
			return true
		}

		fields := funcLit.Type.Params.List

		if funcLit.Type.Results != nil {
			fields = append(slices.Clone(fields), funcLit.Type.Results.List...)
		}

		for _, field := range fields {
			reached := false

			ast.Inspect(field.Type, func(node ast.Node) bool {
				switch literal := node.(type) {
				case *ast.StructType, *ast.InterfaceType:
					reached = reached || typeReaches(declared, v.info.TypeOf(literal.(ast.Expr)))
				}

				return !reached
			})

			if reached {
				written = append(written, field.Type)
			}
		}

		return false
	})

	return written
}

// typeReaches reports whether t is target, or an unnamed type composed of it at any depth.
func typeReaches(t, target types.Type) bool {
	if t == nil || target == nil {
		return false
	}

	if types.Identical(t, target) {
		return true
	}

	tupleReaches := func(tuple *types.Tuple) bool {
		for member := range tuple.Variables() {
			if typeReaches(member.Type(), target) {
				return true
			}
		}

		return false
	}

	switch composed := types.Unalias(t).(type) {
	case *types.Pointer:
		return typeReaches(composed.Elem(), target)
	case *types.Slice:
		return typeReaches(composed.Elem(), target)
	case *types.Array:
		return typeReaches(composed.Elem(), target)
	case *types.Chan:
		return typeReaches(composed.Elem(), target)
	case *types.Map:
		return typeReaches(composed.Key(), target) || typeReaches(composed.Elem(), target)
	case *types.Struct:
		for field := range composed.Fields() {
			if typeReaches(field.Type(), target) {
				return true
			}
		}
	case *types.Signature:
		return tupleReaches(composed.Params()) || tupleReaches(composed.Results())
	}

	return false
}

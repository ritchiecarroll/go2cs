// identifierNaming.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the journey from a GO name to a legal, non-colliding C# name.
//
// Four different problems get solved here, and mixing them up is the usual source of confusion:
//
//  1. LEGALITY — a Go name may be a C# keyword (`string`, `internal`, `event`) or contain runes C#
//     rejects. getSanitizedIdentifier prefixes a keyword with `@`; replaceInvalidIdentifierChars
//     rewrites the rest.
//  2. COLLISION — Go allows a method and a field to share a name, C# does not.
//     getCollisionAvoidanceIdentifier renames the loser.
//  3. VISIBILITY — Go's leading-capital export rule becomes a C# access modifier (getAccess).
//  4. MARKERS — sanitization leaves marker glyphs behind that later passes must strip. Note the
//     deliberate singular/plural pair: removeLeadingSanitizationMarker takes ONE leading marker,
//     stripSanitizationMarkers removes every marker anywhere in the name.
//
// keywords and reserved are the two name sets all of this consults, so they live here with it.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ritchiecarroll/hashset"
)

var keywords = hashset.NewHashSet([]string{
	// The following are all valid C# keywords and types, when encountered in Go code they should be
	// escaped with an `@` prefix which allows them to be used as identifiers in C#:
	"abstract", "as", "base", "catch", "char", "checked", "class", "const", "decimal", "delegate", "do", "double",
	"enum", "event", "explicit", "extern", "finally", "fixed", "foreach", "float", "implicit", "in", "internal",
	"is", "lock", "long", "namespace", "new", "null", "object", "operator", "out", "override", "params", "private",
	"protected", "public", "readonly", "ref", "sbyte", "sealed", "short", "sizeof", "stackalloc", "static", "this",
	"throw", "try", "typeof", "ulong", "unchecked", "unsafe", "ushort", "using", "virtual", "void", "volatile",
	"while", "__arglist", "__makeref", "__reftype", "__refvalue",

	// The following C# types overlap with Go types, however, Go unnamed fields in structs will use type
	// name as the field name, so these should also be escaped with an `@` when encountered:
	"bool", "byte", "int", "string", "uint",

	// `file` is a C# 11 contextual keyword reserved as a TYPE-name modifier: a type declared
	// `partial struct file` is CS9056 ("Types and aliases cannot be named 'file'") — os's
	// `type file struct{…}` cascaded ~30 errors. The '@' escape is valid in every position,
	// so it is escaped like a full keyword.
	"file",

	// `true`/`false` are C# KEYWORDS but Go PREDECLARED IDENTIFIERS (not keywords) — a Go
	// parameter/variable may shadow them (`func (t *Tree) newBool(pos Pos, true bool)`,
	// text/template/parse), so the raw `bool true` is a C# syntax error (CS1001/CS1003). Escape.
	"true", "false",

	// `required` and `scoped` are C# 11 contextual keywords banned as TYPE and ALIAS names (CS9029, CS9062: "Types
	// and aliases cannot be named '...'"). Like `file`, the '@' escape is valid in every position, so they are escaped
	// like full keywords. `extension` (C# 14, CS9306) is banned at the same two positions but is NOT here: escaped
	// everywhere it put '@' on std locals that never change meaning, so it sits in csReservedTypeNames below, which
	// Δ-renames a declared type and '@'-escapes an import alias, and a local stays bare. (`partial` names only warn;
	// `record` only warns as a NAME but breaks at member start, so it sits in csReservedTypeNames too; `nint`/`nuint`
	// need a RENAME, see `reserved`. csBannedTypeAndAliasNames_test.go holds every case.)
	"required", "scoped",

	// `await` is a C# contextual keyword inside an async method, where a name so spelled is refused (CS4003) or read as
	// the operator (CS1525). Go code converts to plain methods, but the twin go2cs-gen writes of a function that waits
	// (GoTwinsFor) is async and copies its names. The '@' escape is valid in every position. Guarded by the behavioral
	// test AwaitName, run with --mn.
	"await",

	// These C# keywords are Go keywords too. A Go identifier can never be a Go keyword, so escaping
	// them changes no identifier's spelling. They still arrive as import-path ELEMENTS, which are
	// directory names: the namespace a package declares and the namespace its consumers import are
	// both built from its path, one element at a time through this set, and golang/protobuf's
	// ptypes/struct emitted `namespace go.github.com.golang.protobuf.ptypes.struct;` bare, a syntax
	// error at both ends (a 36-site cascade). (`select` and `var` are C# CONTEXTUAL keywords and
	// stay bare: both are valid namespace segments.)
	"break", "case", "continue", "default", "else", "for", "goto", "if", "interface", "return", "struct",
	"switch",
})

// csReservedTypeNames are C# contextual keywords that change meaning ONLY where a Go identifier can reach
// as a TYPE: a type/alias NAME, and the START of a member declaration (whose first token is the member's
// type). Statements and expressions are unaffected, so unlike `keywords` above they are NOT '@'-escaped
// everywhere -- that would put '@' on ~230 std fields, locals and selectors that never change meaning. A
// package that DECLARES a type, alias or type parameter so named is instead Δ-renamed package-wide
// (collectCSReservedTypeNameDecls feeds nameCollisions), the `Δfile` / emitterSpelledTypeNames precedent:
// '@' cannot survive go2cs-gen, which spells type names from symbols. (Side seat S2, ruled 2026-09-29;
// Roslyn main 644b6341ab and "Compiler Breaking Changes - DotNet 11".)
//   - closed (C# 15, closed hierarchies): a type or alias named `closed` is CS9380; `closed f;` at member
//     start parses `closed` as a modifier (CS1519).
//   - union (C# 15, unions): `union F;` at member start parses as a union declaration (CS9370); a type
//     named `union` itself only warns (CS8981), but its every member-start use breaks.
//   - safe (PREVIEW only, unsafe evolution -- not LangVersion 15): a member modifier. Included
//     pre-emptively, as ruled; the corpus declares no such type, so it costs nothing today.
//   - record (C# 9): a type or alias named `record` only warns (CS8860), but at member start `record` begins a
//     record declaration, so `static record Get()` and a package qualifier's `static record.Entry Get()` both fail
//     (CS1519/CS1001). A package named record reached it through method forwarders (the alias-keyword seat,
//     COORD ruling 2026-11-24); net/http/fcgi's `type record` takes the Δ rename.
//   - not, from, partial, where: a type so named only warns (CS8981), but not everywhere it is written. `x is not<T> y`,
//     go2cs-gen's equality of the struct, is the negated pattern (controller-runtime's predicate.not); a local function
//     that returns a `from` or a `partial` starts a query or a declaration; `case where t:` has no pattern. Every other
//     contextual keyword was tried as a type name in the same program, and builds.
//
// An import alias and a package qualifier so named take '@' for all of them ON PURPOSE (getSanitizedImport, convIdent):
// `extension` is CS9306, closed/union/safe/record break at member start. As with emitterSpelledTypeNames, a type declared only in a
// `_test.go` file renames the test side's uses of a same-named production field (the B2 coherence class);
// the corpus declares none. C# 15's `with(` collection-element rule is position-scoped, not a rename: since
// parity seat #30 a slice literal is a collection expression (`slice<nint>([…])`), and an element beginning
// with a call to a Go `with` is written `@with(…)` (escapeCollectionWithElement); every other use stays bare.
var csReservedTypeNames = hashset.NewHashSet([]string{"closed", "union", "safe", "extension", "record", "not", "from", "partial", "where"})

// collectCSReservedTypeNameDecls records every name in file that a C# 15 reserved TYPE-position keyword
// (csReservedTypeNames) would break: a type declaration at any level, an alias, and a type parameter of a
// type, a function or a method receiver.
func collectCSReservedTypeNameDecls(file *ast.File, found map[string]bool) {
	record := func(ident *ast.Ident) {
		if ident != nil && csReservedTypeNames.Contains(ident.Name) {
			found[ident.Name] = true
		}
	}

	recordFields := func(list *ast.FieldList) {
		if list == nil {
			return
		}

		for _, field := range list.List {
			for _, name := range field.Names {
				record(name)
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.TypeSpec:
			record(n.Name)
			recordFields(n.TypeParams)
		case *ast.FuncType:
			recordFields(n.TypeParams)
		case *ast.FuncDecl:
			// A generic method's receiver re-declares its type parameters: `func (l *list[closed]) m()`.
			if n.Recv != nil {
				for _, field := range n.Recv.List {
					receiver := field.Type

					if star, ok := receiver.(*ast.StarExpr); ok {
						receiver = star.X
					}

					switch index := receiver.(type) {
					case *ast.IndexExpr:
						if ident, ok := index.Index.(*ast.Ident); ok {
							record(ident)
						}
					case *ast.IndexListExpr:
						for _, expr := range index.Indices {
							if ident, ok := expr.(*ast.Ident); ok {
								record(ident)
							}
						}
					}
				}
			}
		}

		return true
	})
}

// The following names are reserved by go2cs or C#, if encountered in Go code, prefix with `Δ`:
// Note that "_" is used for type assertion functions in go2cs converted C# code, but it is not
// a valid method name in Go, so it is not included in the reserved list.
// `builtin` and `sstring` are golib names the emitted C# references unqualified even when the
// Go source never spells them: `builtin` is the target of qualified `builtin.<name>(...)` calls
// and `sstring` is the zero-copy view type emitted by the string([]byte)
// elision pass. A same-named user identifier (a nested type especially) would shadow the golib
// name inside the package class, so it is renamed. Names the EMITTER itself spells — UNIVERSE
// names (`any`, `rune`, the numeric alias names, ...) and the MAPPED C# spellings (`nint`,
// `nuint`) — must NEVER go in this set: legitimate emissions flow back through the same
// string-based sanitizers (`slice<rune>(...)` corpus-wide would corrupt to `slice<Δrune>`;
// re-fed delegate compositions corrupt `Func<..., nint, nint>` to `Δnint`), so a user TYPE
// named one of those is instead renamed package-scoped via performNameCollisionAnalysis
// (emitterSpelledTypeNames). Guarded by tests/Behavioral/ReservedNameShadows.
var reserved = hashset.NewHashSet([]string{
	"AreEqual", "array", "builtin", "channel", "EmptyStruct", "Equals", "Finalize", "GetGoTypeName",
	"GetHashCode", "GetType", "GoFrame", "GoFuncRoot", "GoImplement", "GoImplementAttribute", "GoImplicitConv",
	"GoImplicitConvAttribute", "GoPackage", "GoPackageAttribute", "GoRecv", "GoRecvAttribute",
	"GoName", "GoNameAttribute", "GoTestMatchingConsoleOutput", "GoTestMatchingConsoleOutputAttribute", "GoTag", "GoTagAttribute",
	"GoTypeAlias", "GoTypeAliasAttribute", "GoType", "GoTypeAttribute", "GoBigConst", "go\u01C3",
	"IArray", "IChannel", "IMap", "ISlice", "ISupportMake", "m_value", "make\u01C3", "ManagedPointerTokens", "MemberwiseClone", "NilType",
	"PanicException", "PrintPointer", "ReferenceEquals", "slice", "sstring", "ToString", "ToUTF8Bytes", "TryCastAsInteger", "type",
	"UntypedInt", "UntypedFloat", "UntypedComplex",
	PointerPrefix, TrueMarker, OverloadDiscriminator, EllipsisOperator,
})

// The members of golib's pointer type are reserved too. A Go method is a C# extension method, and C# takes an instance
// member of the receiver's type first: `p.GoValue()` on a pointer ran ж<T>.GoValue, in silence, and never the Go method.
// The names come from golib's assembly (golibNamespaceNames.go), so a member that golib gains is reserved with it.
//
// golib's own extension methods over a pointer to any type (DerefOrNull) are among them for the opposite reason: a Go
// method on one type's pointer is the better candidate, and would take the calls that converted code makes to golib's.
//
// Value stays a free name here, for it is among the commonest method names there are. It is a property, which C# passes
// over in a call unless its type is a delegate: only a pointer to a func type hides a method Value (getMethodName).
func init() {
	for name := range golibPointerMembers {
		if name != "Value" {
			reserved.Add(name)
		}
	}
}

// replaceInvalidIdentifierChars maps the characters a Go import-path element may contain that are
// invalid in a C# identifier — the hyphen and tilde (Go allows `-._~` in path elements) — to an
// underscore, so a module path such as github.com/mattn/go-isatty or gopkg.in/foo-bar renders a legal
// C# namespace/identifier segment. The dot is a namespace separator that callers split on before this
// runs, and a Go IDENTIFIER (variable/type/func name) can never contain these characters, so this
// only ever touches import-path-derived names — the standard library and behavioral corpora contain
// none, so their emitted C# is unchanged.
func replaceInvalidIdentifierChars(identifier string) string {
	if !strings.ContainsAny(identifier, "-~") {
		return identifier
	}

	return strings.NewReplacer("-", "_", "~", "_").Replace(identifier)
}

// getSanitizedImport renders ONE namespace/class segment of an import path as a legal C#
// identifier.
//
// A path element may itself contain DOTS — a module host (`gopkg.in`, `example.com`) or a
// versioned tail (`yaml.v3`) — and every dot is a NAMESPACE SEPARATOR in the emitted C#, so the
// parts on either side are separate identifiers and each has to be escaped on its own. Measured
// whole, `gopkg.in` is not a keyword and passed straight through; that is issue #33's second
// wall: the dependency's OWN declaration reads `namespace go.gopkg.@in;` (composed through
// getCoreSanitizedIdentifier, which has always split on dots) while every consumer emitted
// `using yaml = gopkg.in.yaml_package;` and `using gopkg.in;`, which do not parse at all
// (CS1001/CS1002/CS1022 at the `in`). Splitting here is what makes the two sides agree — one
// function, both sides.
//
// The recursion is deliberately back into THIS function rather than getCoreSanitizedIdentifier:
// callers append the `_package` class suffix to the final segment before calling, and the core
// sanitizer would Δ-prefix that suffix (`Δyaml_package`), naming a class the producer never
// emitted. Escaping is idempotent (an already-`@`-marked part returns as-is), so a re-sanitized
// namespace string is stable.
func getSanitizedImport(identifier string) string {
	if strings.HasPrefix(identifier, "@") {
		return identifier // Already sanitized
	}

	identifier = joinDigitLeadingParts(identifier)

	if strings.Contains(identifier, ".") {
		parts := strings.Split(identifier, ".")

		for i, part := range parts {
			parts[i] = getSanitizedImport(part)
		}

		return strings.Join(parts, ".")
	}

	identifier = replaceInvalidIdentifierChars(identifier)

	if keywords.Contains(identifier) || csReservedTypeNames.Contains(identifier) { // an alias so named is banned too
		return "@" + identifier
	}

	return identifier
}

// joinDigitLeadingParts keeps a dotted path element whose dot-separated parts would not all be C#
// identifiers from becoming namespace levels: a part that starts with a DIGIT is joined to the part
// before it with an underscore. Go 1.26 added the first such element to the standard library,
// crypto/internal/entropy/v1.0.0, and split on its dots it emitted `namespace
// go.crypto.@internal.entropy.v1.0.0;` -- `0` is not an identifier (13 syntax errors, linux and
// darwin, plus every importer's `using`). It now reads `….entropy.v1_0_0`, the spelling importInitName
// already gives the same path's forcing hook. A part with a letter first (`gopkg.in`, `yaml.v3`) stays
// its own namespace level, as before.
//
// The answer is the same whether the caller passes one path element or a whole dotted namespace, so
// the DECLARATION side (getProjectName, namespaceWithDirectorySegment) and the IMPORT side
// (getSanitizedImport, per element) agree without sharing a split.
//
// A FIRST part that starts with a digit has no part to join and takes the underscore alone: the module
// github.com/42wim/httpsig declares `namespace go.github.com._42wim;` and 9fans.net/go `go._9fans.net`. Left as it was
// written, the element did not parse (CS1514, CS1002).
func joinDigitLeadingParts(identifier string) string {
	if startsWithDigit(identifier) {
		identifier = "_" + identifier
	}

	if !strings.Contains(identifier, ".") {
		return identifier
	}

	parts := strings.Split(identifier, ".")
	joined := make([]string, 0, len(parts))

	for _, part := range parts {
		if len(joined) > 0 && startsWithDigit(part) {
			joined[len(joined)-1] += "_" + part
			continue
		}

		joined = append(joined, part)
	}

	return strings.Join(joined, ".")
}

// startsWithDigit reports whether a path element, or a part of one, starts with an ASCII digit; Go allows no other in an
// import path.
func startsWithDigit(part string) bool {
	return part != "" && part[0] >= '0' && part[0] <= '9'
}

func getSanitizedIdentifier(identifier string) string {
	// A C type or constant cmd/cgo declared is a member of the package's C pseudo-package (cgoPseudoPackage.go).
	if reference, isCgo := cgoPseudoPackageReference(identifier); isCgo {
		return reference
	}

	if nameCollisions[identifier] {
		return getCollisionAvoidanceIdentifier(identifier)
	}

	return getCoreSanitizedIdentifier(identifier)
}

func getCollisionAvoidanceIdentifier(identifier string) string {
	// A renamed declaration (nameCollisions) takes the Δ prefix. When its name is also a golib reserved
	// word, the core-sanitized spelling of that name is ALREADY Δ-prefixed (getCoreSanitizedIdentifier's
	// reserved branch), so the plain prefix would not separate the renamed declaration from another
	// member spelled through that branch: append a type marker (`Δ<name>ᴛ`). The rule was written for a
	// type sharing a METHOD's name (runtime's `type slice` beside `func (*userArena) slice`: TYPE
	// `Δsliceᴛ`, METHOD `Δslice`). Since 2026-11-11 a method stands in its receiver's holder and such a
	// type is not in nameCollisions, so it takes the reserved spelling alone.
	if reserved.Contains(identifier) {
		return ShadowVarMarker + identifier + TempVarMarker
	}

	return ShadowVarMarker + identifier
}

func getCoreSanitizedIdentifier(identifier string) string {
	if strings.Contains(identifier, ".") {
		// Split identifiers based on dot separator and sanitize each part
		parts := strings.Split(identifier, ".")

		if len(parts) > 1 {
			for i, part := range parts {
				if i == len(parts)-1 {
					parts[i] = getCoreSanitizedIdentifier(part)
				} else {
					parts[i] = getSanitizedImport(part)
				}
			}

			return strings.Join(parts, ".")
		}
	}

	if strings.HasPrefix(identifier, "@") || strings.HasPrefix(identifier, ShadowVarMarker) {
		return identifier // Already sanitized
	}

	// Remove pointer dereference operator if present
	identifier = strings.TrimPrefix(identifier, "*")

	identifier = replaceInvalidIdentifierChars(identifier)

	if keywords.Contains(identifier) {
		return "@" + identifier
	}

	if reserved.Contains(identifier) || strings.HasSuffix(identifier, PackageSuffix) {
		return ShadowVarMarker + identifier
	}

	return identifier
}

// importNamespaceElement renders one NAMESPACE element of an import path (any element but the class one)
// on the IMPORT side, spelled as the DECLARING side spells it. The declaring side (getProjectName,
// namespaceWithDirectorySegment) builds each element through getCoreSanitizedIdentifier, which Δ-renames
// a golib-reserved word; getSanitizedImport, which also spells import ALIASES, does not. So a package in
// a directory named `slice` declared `namespace go.<mod>.Δslice;` while its importers wrote
// `<mod>.slice.<pkg>_package`, a namespace that does not exist.
//
// Only an element that IS a reserved word takes the rename. convertImportPathToNamespace also rewrites
// qualified type TEXT, whose `/`-split pieces are not all directory names, so the declaring side's other
// Δ rule, a `_package` suffix, is not applied here: it renamed already-composed class references
// (`go.Δruntime_package.dloggerFake`). A dotted element whose last part is reserved (`x.slice`) is not
// covered.
func importNamespaceElement(element string) string {
	if reserved.Contains(element) || namespaceHidesType.Contains(element) {
		return ShadowVarMarker + element
	}

	return getSanitizedImport(element)
}

// namespaceHidesType holds Go's predeclared names that the converted code writes as C# type names, and which are no C# word
// that golib reserves. A directory of such a name, `error/` with a package below it, would be a namespace that hides the
// type from every package beside it: `error` is a namespace there (CS0118).
var namespaceHidesType = hashset.NewHashSet([]string{
	"any", "bool", "complex64", "complex128", "error", "float32", "float64", "int8", "int16", "int32", "int64", "map", "nil",
	"rune", "string", "uint8", "uint16", "uint32", "uint64", "uintptr",
})

// declaredNamespaceElement renders one namespace element of a package's import path on the declaring side, the twin of
// importNamespaceElement.
func declaredNamespaceElement(element string) string {
	if namespaceHidesType.Contains(element) {
		return ShadowVarMarker + element
	}

	return getCoreSanitizedIdentifier(joinDigitLeadingParts(element))
}

// removeLeadingSanitizationMarker strips ONE leading "@" keyword-escape marker, recovering the
// original Go name from its C#-legal spelling ("@string" -> "string").
//
// Reach for this when a whole identifier is being compared against, or re-derived from, a Go name:
// the marker is a C# artifact with no place in that comparison. Everything else is left as-is.
//
// Contrast stripSanitizationMarkers below, which removes EVERY marker anywhere in the string. The
// singular/plural in these two names is the only thing distinguishing them, so read it carefully —
// this one for a whole identifier, that one for a name being COMPOSED from parts.
func removeLeadingSanitizationMarker(identifier string) string {
	if strings.HasPrefix(identifier, "@") {
		return identifier[1:] // Remove "@" prefix
	}

	return identifier
}

// stripSanitizationMarkers removes every "@" keyword-escape marker from an identifier part
// used to COMPOSE a generated adapter class name ("fixed" + ж + "lock"): "@" is only legal at
// the START of a C# identifier token, so a marker mid-composition lexes as two tokens
// (`@fixedж@lock` → `@fixedж` + `@lock`, CS1526). The composed name always contains a marker
// glyph (ж/ᴠ) or package prefix, so it can never itself be a keyword and needs no marker.
// Keep in sync with the ImplementGenerator, which composes the same class names from
// unescaped simple names.
func stripSanitizationMarkers(identifier string) string {
	return strings.ReplaceAll(identifier, "@", "")
}

func getSanitizedFunctionName(funcName string) string {
	funcName = getCoreSanitizedIdentifier(funcName)

	// Handle special exceptions
	if funcName == "Main" {
		// C# "Main" is the entry point go2cs-gen generates for a program (MainEntryGenerator), so a Go
		// function named "Main" is shadowed rather than allowed to collide with it.
		return ShadowVarMarker + "Main"
	}

	return funcName
}

// delegateMemberNames are the public members every C# delegate has: System.MulticastDelegate's and
// System.Delegate's own, and the three the compiler writes for each delegate type (Invoke, BeginInvoke and
// EndInvoke). The members System.Object declares are in `reserved`, which renames them for every receiver.
// SystemDelegateMemberNamesTests (GenTests) derives this set from the framework and fails when it differs.
var delegateMemberNames = hashset.NewHashSet([]string{
	"BeginInvoke", "Clone", "Combine", "CreateDelegate", "DynamicInvoke", "EndInvoke", "EnumerateInvocationList",
	"GetInvocationList", "GetObjectData", "HasSingleTarget", "Invoke", "Method", "Remove", "RemoveAll", "Target",
})

// getMethodName is getSanitizedFunctionName for a name whose object is known: funcName, the spelling fn is
// being emitted under, takes the Δ marker when fn is a method of a FUNC type and its Go name is a member C#
// gives every delegate. A Go func type is a C# delegate and its methods are extension methods, and C# finds a
// type's own member before any extension method. So `h.Invoke("a")` ran the func itself and never the method
// Go calls, without a diagnostic. The declaration and every use agree on the renamed form, as they do for
// ToString; an interface keeps the Go name for its own method, and go2cs-gen and golib match the two as they
// already match any Δ-renamed implementation.
//
// A pointer to a func type has one more: golib's pointer type has the property Value, of the type pointed to, and C#
// calls a property whose type is a delegate. So `p.Value()` ran the func p points to. The method is renamed where its
// receiver is the pointer; one on the func type itself is called on the func (`(~p).Value()`), which has no such member.
func getMethodName(fn *types.Func, funcName string) string {
	if fn != nil && (delegateMemberNames.Contains(funcName) || funcName == "Value" && hasPointerReceiver(fn)) && isFuncTypeMethod(fn) {
		return ShadowVarMarker + funcName
	}

	return getSanitizedFunctionName(funcName)
}

// isFuncTypeMethod reports whether fn is a method declared on a named func type (`type Handler func(string)`),
// by value or by pointer.
func isFuncTypeMethod(fn *types.Func) bool {
	signature, ok := fn.Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	receiver := types.Unalias(signature.Recv().Type())

	if pointer, isPointer := receiver.(*types.Pointer); isPointer {
		receiver = types.Unalias(pointer.Elem())
	}

	if _, isTypeParam := receiver.(*types.TypeParam); isTypeParam {
		return false
	}

	_, isFunc := receiver.Underlying().(*types.Signature)

	return isFunc
}

// hasPointerReceiver reports whether fn is a method declared with a pointer receiver.
func hasPointerReceiver(fn *types.Func) bool {
	signature, ok := fn.Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	_, isPointer := types.Unalias(signature.Recv().Type()).(*types.Pointer)

	return isPointer
}

func getAccess(name string) string {
	name = strings.TrimPrefix(name, "ref ")

	// Strip a pointer marker so accessibility is judged by the pointed-to type's name, not the '*'
	// (which is neither lowercase nor '_', so an embedded `*unexported` field would wrongly read as
	// exported → a `public` accessor for an internal type, causing CS0053/CS8799).
	name = strings.TrimPrefix(name, "*")

	// Strip the Δ collision/reserved-word rename prefix so accessibility tracks the ORIGINAL Go
	// name's exported-ness. Δ (a Greek capital) is not lowercase, so a Δ-renamed unexported type
	// (e.g. `p_gFree` → `Δp_gFree`) would otherwise read as exported → a `public` promoted method
	// whose unexported parameter types are less accessible (CS0051).
	name = strings.TrimPrefix(name, ShadowVarMarker)

	// Strip the C# keyword escape so accessibility tracks the Go name's case: an @-escaped
	// unexported type (`decimal` -> `@decimal`, strconv) otherwise reads as exported ('@' is
	// neither lowercase nor '_'), defeating the receiver clamp - a public method with an
	// internal receiver parameter type (CS0051 x7). Only C# keywords are escaped and all are
	// lowercase, so the stripped name is always judged internal, never wrongly public.
	name = strings.TrimPrefix(name, "@")

	// Go exports a name that starts with an upper-case letter. Any other letter is "internal", one without case included
	// (`世界`), as go2cs-gen and generatedTypeScope judge the type: a public method on such a type was CS0051.
	ch, _ := utf8.DecodeRuneInString(name)

	if unicode.IsLetter(ch) && !unicode.IsUpper(ch) || ch == '_' {
		return "internal"
	}

	// Otherwise, scope is "public"
	return "public"
}

// getGoAccess is getAccess for a name read from a Go OBJECT. getAccess judges an emitted C# spelling and
// removes the Δ rename marker first, which is right for a renamed name and wrong for a Go name that itself
// starts with Δ: Go exports `Δt` (Δ is an upper-case letter, token.IsExported), so a site holding the
// object asks this function instead. Every other name is judged exactly as getAccess judges it.
func getGoAccess(goName string) string {
	if strings.HasPrefix(goName, ShadowVarMarker) {
		return "public"
	}

	return getAccess(goName)
}

// goNameAttr renders the `[GoName("<name>")] ` stamp for a declaration golib would otherwise misname, or ""
// for any other. Golib projects an emitted name to its Go name by removing one leading Δ (the converter's rename
// marker), and every projection reads the stamp first (golib GoNameAttribute). The stamp carries the Go name
// where that removal does not give it: a Go name that itself starts with Δ, or a rename that adds more than the
// one marker (typeCollidingFieldName's ΔΔfile beside its type, getCollisionAvoidanceIdentifier's Δsliceᴛ).
func goNameAttr(goName, emitted string) string {
	if !strings.HasPrefix(goName, ShadowVarMarker) && !goNameMisprojected(goName, emitted) {
		return ""
	}

	return fmt.Sprintf("[GoName(\"%s\")] ", goName)
}

// fieldGoNameAttr is goNameAttr for a struct field, which also stamps a field Go spells with underscores alone, such
// as `__`: the converter spells a struct's repeated blank fields that way, and the stamp tells the ordinary field from
// a blank one (go2cs-gen's IsGoBlankMemberName).
func fieldGoNameAttr(goName, emitted string) string {
	if len(goName) > 1 && strings.Trim(goName, "_") == "" {
		return fmt.Sprintf("[GoName(\"%s\")] ", goName)
	}

	return goNameAttr(goName, emitted)
}

// declaresFieldNamed reports whether a struct declares a field, not an embedded one, that Go spells name. The blank
// identifier names none.
func declaresFieldNamed(structType *ast.StructType, name string) bool {
	for _, field := range structType.Fields.List {
		for _, ident := range field.Names {
			if ident.Name == name && name != "_" {
				return true
			}
		}
	}

	return false
}

// goNameMisprojected reports whether removing one leading Δ from an emitted name (its C# metadata name, without
// a keyword escape) fails to give the Go name. A name the converter did not rename is not projected at all.
func goNameMisprojected(goName, emitted string) bool {
	trimmed, renamed := strings.CutPrefix(strings.TrimPrefix(emitted, "@"), ShadowVarMarker)

	return renamed && trimmed != goName
}

// isDiscardedVar reports whether a name is Go's blank identifier, i.e. a value the source
// deliberately throws away. An empty name counts too: an unnamed result parameter is discarded in
// exactly the same sense.
func isDiscardedVar(varName string) bool {
	return len(varName) == 0 || varName == "_"
}

// isComparisonOperator reports whether op is one of Go's six relational operators. Callers use it
// to decide whether an expression can become a C# relational PATTERN (`x is > 3`) rather than a
// `when` guard — see visitSwitchStmt's pattern-match eligibility check.
func isComparisonOperator(op token.Token) bool {
	switch op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	default:
		return false
	}
}

// Get the adjusted identifier name, considering captures and shadowing
func (v *Visitor) getIdentName(ident *ast.Ident) string {
	v.markRenderedLocal(ident)

	// Check if we're in a lambda conversion
	if v.lambdaCapture != nil && v.lambdaCapture.conversionInLambda {
		// First check if we already have a mapping for this variable in this lambda
		if captureName, ok := v.lambdaCapture.currentLambdaVars[ident.Name]; ok {
			// The map is keyed by NAME. Apply the capture name only when this ident resolves to the exact
			// captured OUTER variable — a same-named variable declared inside the lambda (an `s := f(s)`
			// self-shadow, where the inner `s` shadows the captured outer `s`) is a distinct binding and
			// must keep its own name (mapping it to the capture name emits `var sʗ3 = …(~sʗ3)…`, the inner
			// decl's RHS binding to itself → CS0841). A nil/untracked captured object keeps prior behavior.
			capturedObj, tracked := v.lambdaCapture.currentLambdaVarObjs[ident.Name]

			if !tracked || capturedObj == nil || v.info.ObjectOf(ident) == capturedObj {
				return captureName
			}
		}

		// Then check if it needs to be captured
		if captureInfo, ok := v.lambdaCapture.capturedVars[ident]; ok {
			captureInfo.used = true

			// Store the mapping for this lambda
			v.lambdaCapture.currentLambdaVars[ident.Name] = captureInfo.copyIdent.Name
			v.lambdaCapture.currentLambdaVarObjs[ident.Name] = v.info.ObjectOf(ident)

			return captureInfo.copyIdent.Name
		}
	}

	// Fall back to existing shadowing logic
	if v.identNames != nil {
		if name, ok := v.identNames[ident]; ok {
			return name
		}
	}

	if v.globalIdentNames != nil {
		if name, ok := v.globalIdentNames[ident]; ok {
			return name
		}
	}

	return ident.Name
}

// Determine if the identifier represents a reassignment
func (v *Visitor) isReassignment(ident *ast.Ident) bool {
	return v.isReassigned[ident]
}

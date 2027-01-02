// nameCollisionAnalysisOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// The `performNameCollisionAnalysis` function analyzes the package for name collisions
// between constants/variables and method names. Resulting collisions are stored in the
// global `nameCollisions` map. This function is called for each package during the
// conversion process to ensure that any potential name collisions are identified and
// handled appropriately. This is important to avoid naming conflicts that could lead
// to runtime errors or unexpected behavior in the generated C# code, which is more
// strict about unique naming of discrete types than Go is in this case.

// emitterSpelledTypeNames are type names the converter's EMITTER spells independent of the Go
// source's own spelling — so a user-declared package-level TYPE of the same name must be
// package-scoped Δ-renamed (nameCollisions), never '@'-escaped or globally `reserved` (both
// would corrupt the emitter's legitimate spellings in every other package). Proven vectors:
// `any` — the `interface{}` rendering (`slice<any>` bound the user struct, CS0029 ×3);
// `rune` — the untyped rune-constant default (`c := 'x'` emits `rune c = 'x';`, CS0030);
// `nint`/`nuint` — the Go int/uint MAPPED spellings and C# native-int contextual keywords
// (`partial struct nint { internal nint d; }` is a CS0523 layout cycle, and '@' cannot fix a
// name-identity problem).
var emitterSpelledTypeNames = map[string]bool{
	"any": true, "rune": true, "nint": true, "nuint": true,
}

// predeclaredTypeNames are the other predeclared types: C# has them under Go's own name, or, `int` and `uint`, as a keyword. A package's
// `type string []byte` or `type error interface{ Fail() string }` is Δ-renamed as those above are: beside it a literal's
// `@string` and the package's own were one spelling (CS0030, CS0539, CS0104). A type becomes C# from its text, where a
// bare `error` is Go's: the package's own is written with its Δ from the start (predeclaredNamedType).
var predeclaredTypeNames = map[string]bool{
	"string": true, "error": true, "bool": true, "byte": true, "uintptr": true, "int": true, "uint": true,
	"int8": true, "int16": true, "int32": true, "int64": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true, "complex64": true, "complex128": true,
}

// foreignPredeclaredTypeName renames the last part of `lib.error` or `lib_package.error`, a type of another package: every
// package that declares one renames it. cgo's C.int is no package's: its class declares it as @int.
func foreignPredeclaredTypeName(typeName string) string {
	dot := strings.LastIndexByte(typeName, '.')

	if dot < 0 || typeName[:dot] == RootNamespace || cgoPseudoPackageQualifies(typeName[:dot]) || !predeclaredTypeNames[strings.TrimPrefix(typeName[dot+1:], "@")] {
		return typeName
	}

	return typeName[:dot+1] + getCollisionAvoidanceIdentifier(strings.TrimPrefix(typeName[dot+1:], "@"))
}

// predeclaredNamedType answers the C# name of a type or alias of pkg that has a predeclared type's name (predeclaredTypeNames).
func predeclaredNamedType(t types.Type, pkg *types.Package) (string, bool) {
	var object *types.TypeName

	switch declared := t.(type) {
	case *types.Named:
		if declared.TypeArgs().Len() == 0 {
			object = declared.Obj()
		}
	case *types.Alias:
		if declared.TypeArgs().Len() == 0 {
			object = declared.Obj()
		}
	}

	if object == nil || pkg == nil || object.Pkg() != pkg || object.Parent() != pkg.Scope() {
		return "", false
	}

	if name := object.Name(); predeclaredTypeNames[name] && nameCollisions[name] {
		return getCollisionAvoidanceIdentifier(name), true
	}

	return "", false
}

func performNameCollisionAnalysis(pkg *packages.Package) {
	// cmd/cgo's C type and constant names are renamed package-wide into the C pseudo-package (cgoPseudoPackage.go).
	collectCgoPseudoPackageNames(pkg.Types)

	for name := range packageNameCollisions(pkg) {
		nameCollisions[name] = true
	}
}

// packageNameCollisions answers the names performNameCollisionAnalysis renames package-wide, reading pkg alone. The
// marker-glyph refusal reads it too, before any file is written (refuseMarkerGlyphIdentifiers), so the two can
// never disagree on which Δ names go2cs generates.
func packageNameCollisions(pkg *packages.Package) map[string]bool {
	collisions := make(map[string]bool)

	// Track names of various declarations
	namedElementNames := make(map[string]bool)

	// Names this package declares in a C# 15 reserved TYPE position (see csReservedTypeNames).
	csReservedTypeNameDecls := make(map[string]bool)

	// Collect all named element names (top-level declarations only)
	for _, file := range pkg.Syntax {
		collectCSReservedTypeNameDecls(file, csReservedTypeNameDecls)

		for _, decl := range file.Decls {
			switch node := decl.(type) {
			case *ast.GenDecl:
				// Handle constants and variables at package level (not inside functions)
				if node.Tok == token.CONST || node.Tok == token.VAR {
					for _, spec := range node.Specs {
						if valueSpec, ok := spec.(*ast.ValueSpec); ok {
							for _, name := range valueSpec.Names {
								// The blank identifier is a discard, never referenced, and the
								// value-spec visitor gives each blank a unique name — so a `_`
								// const/var must not be treated as colliding with a `func _()`
								// (a common stringer compile-time assertion). Otherwise every
								// `_` is Δ-prefixed to the same `Δ_` and they collide (CS0102).
								if name.Name == "_" {
									continue
								}

								namedElementNames[name.Name] = false
							}
						}
					}
				}

				// Handle type declarations (structs, interfaces, type aliases)
				if node.Tok == token.TYPE {
					for _, spec := range node.Specs {
						if typeSpec, ok := spec.(*ast.TypeSpec); ok {
							if !typeSpec.Assign.IsValid() {
								namedElementNames[typeSpec.Name.Name] = true

								if namespaceHidesAlias(typeSpec.Name.Name) && declaresInterfaceAlias(pkg.Types, typeSpec) {
									// `type System interface{}` is a `global using` as well.
									collisions[typeSpec.Name.Name] = true
								}
							} else if predeclaredTypeNames[typeSpec.Name.Name] {
								// The project has a `global using int64 = …;` of its own (CS1537), or golib the type.
								collisions[typeSpec.Name.Name] = true
							} else if namespaceHidesAlias(typeSpec.Name.Name) {
								// An alias is a `global using System = …;`. A defined type is a member of the package's
								// class and keeps its name.
								collisions[typeSpec.Name.Name] = true
							}
						}
					}
				}
			}
		}
	}

	// A package-level TYPE named after a spelling the EMITTER produces on its own (`any`,
	// `rune`, `nint`, `nuint` — see emitterSpelledTypeNames) shadows that spelling inside the
	// package class, breaking the converter's own emissions (`slice<any>` bound the user
	// struct, CS0029 ×3; `internal nint d;` inside `partial struct nint` is a CS0523 cycle).
	// Δ-rename every ident named it in THIS package (nameCollisions is package-scoped),
	// keeping the bare name bound to its emitter meaning. These names must never go in the
	// string-based `reserved` set: that would corrupt the emitter's legitimate spellings in
	// every OTHER package (see the comment on that set).
	for name, isType := range namedElementNames {
		if isType && (emitterSpelledTypeNames[name] || predeclaredTypeNames[name]) {
			collisions[name] = true
		}
	}

	// A type, alias or type parameter named after a C# 15 reserved TYPE-position keyword (`closed`,
	// `union`; preview `safe`) breaks as a type name and at member start, where C# 15 reads it as a
	// keyword: Δ-rename it package-wide the same way (see csReservedTypeNames for the positions).
	for name := range csReservedTypeNameDecls {
		collisions[name] = true
	}

	// Package main's class holds the C# entry point go2cs-gen generates, `Main` (MainEntryGenerator), so a package-level
	// type, constant or variable of package main named Main would be a second member of that name (CS0102): rename it
	// package-wide, at its declaration and every use, as a function named Main is (getSanitizedFunctionName). No other
	// package's class holds the entry point, so a constant named Main elsewhere keeps its name.
	if pkg.Types != nil && pkg.Types.Name() == "main" {
		if _, declared := namedElementNames["Main"]; declared {
			collisions["Main"] = true
		}
	}

	// A package-level type, constant or variable named like a METHOD of the package is no collision: a
	// method is a member of its receiver type's holder, beside the package class, and never of the class
	// that declares the element (methodHolder.go). Until 2026-11-11 both were members of the package
	// class, and the element took the rename here. Nor does a method hide a Go built-in or an import's
	// alias: its body is `<Name>⁔` in the package class, and only its forwarder is named like it.

	return collisions
}

// goRootNamespaces are the namespaces that the converted standard library has directly under `go`, for a package path like math/bits.
var goRootNamespaces = hashset.NewHashSet([]string{
	"archive", "compress", "container", "crypto", "database", "debug", "encoding", "go", "hash", "html", "image", "index", "internal", "io",
	"log", "math", "mime", "net", "os", "path", "regexp", "runtime", "sync", "testing", "text", "time", "unicode",
})

// namespaceHidesAlias reports whether a `global using` of this name cannot be used: C# refuses one that is named like a namespace at the
// root (CS0576), and inside the namespace `go` it finds go.math before an alias math (CS0118).
func namespaceHidesAlias(name string) bool {
	return frameworkRootNamespaces.Contains(name) || goRootNamespaces.Contains(name)
}

// declaresInterfaceAlias reports whether the package-level defined type of typeSpec is written as an alias of an interface.
func declaresInterfaceAlias(pkg *types.Package, typeSpec *ast.TypeSpec) bool {
	declared := pkg.Scope().Lookup(typeSpec.Name.Name)

	return declared != nil && interfaceAliasRHS(typeSpec.Type, declared.Type())
}

// foreignNameCollisions holds packageNameCollisions of the packages that the one under conversion imports, by path, as far as
// they were asked for. Guarded by packageLock, and empty again for each package.
var foreignNameCollisions = make(map[string]map[string]bool)

// foreignNameCollides reports whether pkg, another package, renames its own name package-wide.
func foreignNameCollides(pkg *packages.Package, name string) bool {
	packageLock.Lock()
	defer packageLock.Unlock()

	collisions, known := foreignNameCollisions[pkg.PkgPath]

	if !known {
		collisions = packageNameCollisions(pkg)
		foreignNameCollisions[pkg.PkgPath] = collisions
	}

	return collisions[name]
}

// heapIntrinsicIdent is the Go identifier that shadows golib's heap-boxing intrinsic. Unlike the
// name collisions above — which are Go declarations colliding with each OTHER through the emitter's
// naming rules — this one is a collision go2cs INVENTS: `heap` is an ordinary, legal Go identifier
// that no Go program is constrained by, and it only becomes a hazard because the converter emits
// address-taken locals through golib's `heap(value, out var Ꮡname)` helper, imported by every
// converted file via `using static go.builtin`.
const heapIntrinsicIdent = "heap"

// heapIntrinsicName is the spelling a heap-box emission must use for golib's boxing intrinsic in
// the CURRENT function. Bare `heap` normally — that is what the whole corpus reads — and the
// fully-qualified `builtin.heap` where a Go declaration of that name is in scope.
//
// A C# local, parameter or containing-class member wins simple-name lookup outright over a member
// imported by `using static`, so a Go body that both declares `heap` and needs a heap box emits
// `ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);` with `heap` bound to the DECLARATION
// — `CS0149: Method name expected`, which reads as an emitter defect at the box site rather than as
// a name collision (internal/trace's `heapDebugString(heap []*batchCursor)`, the whole of that
// package's 92-verdict build wall). Qualifying is the minimal remedy: it renames nothing the Go
// source chose, and it is conditional so the corpus stays byte-identical everywhere the collision
// does not exist.
//
// An IMPORT alias named `heap` (`import "container/heap"`, which the converter renders as
// `using heap = go.container.heap_package;`) is deliberately NOT treated as shadowing: a using-alias
// does not displace a `using static` method group in an invocation, proven by container/heap's own
// banked example_pq_test.cs, which carries both the alias and two heap-box emissions and compiles.
func (v *Visitor) heapIntrinsicName() string {
	return v.golibCall(heapIntrinsicIdent)
}

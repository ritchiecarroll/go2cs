// cgoDeclarations.go - Gbtc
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
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

// Phase 1 of docs/PLAN-cgo-interop.md (§6, read through §11): recognition and file mapping for a cgo package,
// with no C# emitted. The driver still refuses every cgo source (S3 and visitImportSpec's gate); under -cgo its
// refusal says what this recognized first (cgoRecognitionSummary).
//
// When a C toolchain is present, cmd/cgo rewrites each `import "C"` source before go/types runs: every C.x
// reference becomes a typed synthetic Go declaration whose NAME encodes what it is (⟨OQ-1⟩, answered by lane P1,
// §11.7). So no C parser is needed: recognition is reading those names off the type-checked package scope.

// cgoDeclKind classifies one cgo declaration by the prefix cmd/cgo gives its name.
type cgoDeclKind int

const (
	cgoFunc        cgoDeclKind = iota // _Cfunc_x: a C function (C.free), or cgo's helpers C.CString, C.GoString, …
	cgoStruct                         // _Ctype_struct_x: C.struct_x
	cgoUnion                          // _Ctype_union_x: C.union_x
	cgoEnum                           // _Ctype_enum_x: C.enum_x (its enumerators arrive as cgoIntConst)
	cgoType                           // _Ctype_x: a C base type (C.int) or a typedef (C.xptr)
	cgoIntConst                       // _Ciconst_x: an integer #define or an enumerator
	cgoFloatConst                     // _Cfconst_x: a floating-point #define
	cgoStringConst                    // _Csconst_x: a string #define
	cgoVar                            // _Cvar_x: a C global variable (C.x)
	cgoErrnoFunc                      // _C2func_x: C.x called in Go's two-result form, r, err := C.x(…), which reads errno
	cgoFuncValue                      // _Cfpvar_fp_x: C.x used as a value rather than called, its address
	cgoMacro                          // _Cmacro_x: a #define that is not a constant, evaluated in C on each use
)

// cgoKindPrefixes maps each synthetic-name prefix to its kind. _Ctype_ is split further by cgoTypeKind. cmd/cgo
// mangles a name as _C<kind>_<Go name> (cmd/cgo/gcc.go, mangleName), and a function used as a value has the Go name
// fp_<C name>, so its prefix carries the fp_ and what is left is the C name. The two-result form is mangled apart
// (_C2func_, gcc.go's ctxCall2). cmd/cgo's "not-type" kind never reaches Go code.
var cgoKindPrefixes = []struct {
	prefix string
	kind   cgoDeclKind
}{
	{"_Cfunc_", cgoFunc},
	{"_Ctype_", cgoType},
	{"_Ciconst_", cgoIntConst},
	{"_Cfconst_", cgoFloatConst},
	{"_Csconst_", cgoStringConst},
	{"_Cvar_", cgoVar},
	{"_C2func_", cgoErrnoFunc},
	{"_Cfpvar_fp_", cgoFuncValue},
	{"_Cmacro_", cgoMacro},
}

// cgoDeclaration is one recognized cgo declaration: the name a Go source writes after `C.`, its kind, and the
// typed synthetic object cmd/cgo declared for it.
type cgoDeclaration struct {
	cName  string
	kind   cgoDeclKind
	object types.Object
}

// cgoDeclarations returns every cgo declaration in pkg's scope, classified and sorted by C name. It FILTERS cgo's
// plumbing rather than reporting it (P1's list, §11.7): `_cgo_<hash>_Cfunc_*`, `__cgofn_*`, `_Cgo_use`/`_ptr`/
// `_keepalive`/`_no_callback`/`_always_false`, `_cgoCheckPointer`, `_cgo_runtime_cgocall` and `runtime_throw` carry
// none of the recognized prefixes, and what cgo declares for its own use under a recognized prefix (the `_GoString_`
// type) has a C name C reserves for the implementation. One reserved name is a Go source's own: C.malloc, which
// cmd/cgo declares as `_Cfunc__CMalloc` (cgoMallocWrapper).
//
// The C types cmd/cgo declares on the way to the ones a source names (a struct field's `uchar`, `intgo`'s chain to
// `long`) are reported too: a converted struct needs its fields' types.
func cgoDeclarations(pkg *types.Package) []cgoDeclaration {
	var declarations []cgoDeclaration

	scope := pkg.Scope()

	for _, name := range scope.Names() {
		declaration, ok := classifyCgoName(name)

		if !ok {
			continue
		}

		declaration.object = scope.Lookup(name)
		declarations = append(declarations, declaration)
	}

	sort.SliceStable(declarations, func(i, j int) bool {
		return declarations[i].cName < declarations[j].cName
	})

	return declarations
}

// cgoMallocWrapper is what cmd/cgo declares for C.malloc (out.go, builtinDefs' _CMalloc): a wrapper of its own, which
// allocates through the stub C.CString uses and ends the program on a nil result. cmd/cgo declares it only for a
// package that names C.malloc, and declares no `_Cfunc_malloc` beside it.
const cgoMallocWrapper = "_Cfunc__CMalloc"

// classifyCgoName reads one scope name. ok is false for any name that is not a recognized cgo declaration.
func classifyCgoName(name string) (declaration cgoDeclaration, ok bool) {
	if name == cgoMallocWrapper {
		return cgoDeclaration{cName: cgoAllocator, kind: cgoFunc}, true
	}

	for _, entry := range cgoKindPrefixes {
		cName, found := strings.CutPrefix(name, entry.prefix)

		if !found || cName == "" || reservedCName(cName) {
			continue
		}

		kind := entry.kind

		if kind == cgoType {
			kind = cgoTypeKind(cName)
		}

		return cgoDeclaration{cName: cName, kind: kind}, true
	}

	return cgoDeclaration{}, false
}

// reservedCName reports whether cName is reserved for the C implementation: an underscore and a capital letter.
func reservedCName(cName string) bool {
	return len(cName) > 1 && cName[0] == '_' && cName[1] >= 'A' && cName[1] <= 'Z'
}

// cgoTypeKind splits a _Ctype_ name by the C tag Go spells into it: C.struct_x, C.union_x and C.enum_x.
func cgoTypeKind(cName string) cgoDeclKind {
	switch {
	case strings.HasPrefix(cName, "struct_"):
		return cgoStruct
	case strings.HasPrefix(cName, "union_"):
		return cgoUnion
	case strings.HasPrefix(cName, "enum_"):
		return cgoEnum
	default:
		return cgoType
	}
}

// cgoSourceFile maps one syntax tree of a cgo package to the source it came from. generated is the path the parser
// was handed; source is the `import "C"` file the tree was rewritten from, or "" for a tree cmd/cgo wrote from
// nothing (_cgo_gotypes.go, _cgo_import.go).
type cgoSourceFile struct {
	file      *ast.File
	generated string
	source    string
}

// cgoSourceFiles maps each of files to its source by the //line-ADJUSTED position of its package clause: cmd/cgo
// opens every <name>.cgo1.go it writes with a //line directive naming the original, and writes its own files with
// none. It is the inverse of syntaxSourceFiles, which pairs on the UNADJUSTED path on purpose so that it never
// mistakes an intermediate for the source; here the intermediate's pointer back is exactly what is wanted.
//
// go list writes that //line path absolute; `go tool cgo -trimpath` writes it relative, and go/scanner resolves a
// relative one against the directory of the file that carries it. Either way the adjusted path names the source.
func cgoSourceFiles(fset *token.FileSet, files []*ast.File) []cgoSourceFile {
	mapped := make([]cgoSourceFile, 0, len(files))

	for _, file := range files {
		generated := fset.PositionFor(file.Package, false).Filename
		named := fset.PositionFor(file.Package, true).Filename

		entry := cgoSourceFile{file: file, generated: generated}

		if named != generated {
			entry.source = filepath.Clean(named)
		}

		mapped = append(mapped, entry)
	}

	return mapped
}

// cgoKindLabels orders and names the kinds cgoRecognitionSummary counts.
var cgoKindLabels = []struct {
	kind  cgoDeclKind
	label string
}{
	{cgoFunc, "func"},
	{cgoType, "type"},
	{cgoStruct, "struct"},
	{cgoUnion, "union"},
	{cgoEnum, "enum"},
	{cgoIntConst, "int const"},
	{cgoFloatConst, "float const"},
	{cgoStringConst, "string const"},
	{cgoVar, "var"},
	{cgoErrnoFunc, "errno func"},
	{cgoFuncValue, "func value"},
	{cgoMacro, "macro"},
}

// cgoRecognitionSummary says what a -cgo load recognized, for the refusal that still follows it: the declarations
// counted by kind, then each syntax tree by ROLE, sorted by source: how many generated files map to each source,
// which trees are plain Go source (they sit at one of goFiles, the package's own source paths, and cmd/cgo leaves
// them alone), and how many are cmd/cgo's own. It never names a generated file, because on a real host go list
// hands every one of them back under a build-cache name (the first hosted run, 2026-11-10, read nothing else), and
// it names sources by base name only, so no absolute path reaches a log. A load in which no tree maps to a source
// is one cmd/cgo never rewrote: go list runs cgo only where it finds a C compiler, and otherwise hands the raw
// `import "C"` file to the parser as itself (§11.1, arm P3).
func cgoRecognitionSummary(pkg *types.Package, fset *token.FileSet, files []*ast.File, goFiles []string) string {
	sourcePaths := map[string]bool{}

	for _, path := range goFiles {
		sourcePaths[filepath.Clean(path)] = true
	}

	generatedPerSource := map[string]int{}
	var plain []string
	cgoOwn := 0

	for _, entry := range cgoSourceFiles(fset, files) {
		switch {
		case entry.source != "":
			generatedPerSource[filepath.Base(entry.source)]++
		case sourcePaths[filepath.Clean(entry.generated)]:
			plain = append(plain, filepath.Base(entry.generated))
		default:
			cgoOwn++
		}
	}

	if len(generatedPerSource) == 0 || pkg == nil {
		return "cmd/cgo did not run for this load (no C compiler), so nothing was recognized"
	}

	declarations := cgoDeclarations(pkg)
	counts := map[cgoDeclKind]int{}

	for _, declaration := range declarations {
		counts[declaration.kind]++
	}

	var kinds []string

	for _, entry := range cgoKindLabels {
		if count := counts[entry.kind]; count > 0 {
			kinds = append(kinds, fmt.Sprintf("%d %s", count, entry.label))
		}
	}

	sources := make([]string, 0, len(generatedPerSource))

	for source := range generatedPerSource {
		sources = append(sources, source)
	}

	sort.Strings(sources)
	sort.Strings(plain)

	roles := make([]string, 0, len(sources)+2)

	for _, source := range sources {
		count, noun := generatedPerSource[source], "files"

		if count == 1 {
			noun = "file"
		}

		roles = append(roles, fmt.Sprintf("%d generated %s -> %s", count, noun, source))
	}

	if len(plain) > 0 {
		roles = append(roles, strings.Join(plain, ", ")+": plain Go source")
	}

	if cgoOwn > 0 {
		roles = append(roles, fmt.Sprintf("%d generated by cmd/cgo with no source", cgoOwn))
	}

	return fmt.Sprintf("recognized %d C declarations (%s); %s", len(declarations), strings.Join(kinds, ", "), strings.Join(roles, "; "))
}

// cgoStructMarker is the `[GoCgoStruct] ` stamp (docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9, item 1) for a struct
// cmd/cgo declared for a C struct that has a pointer or unsafe.Pointer field, and "" for any other type. go2cs-gen reads
// the marker, never the name, and gives each such field a GET/SET property that reads and writes the C word at the
// field's Go offset (ж<T>.cgoPointerField, ж<T>.cgoWordField).
//
// Only a package converting on the -cgo route is stamped (cgoRouteActive). The KIND is decided from the name
// (classifyCgoName), so off the route a hand-written type named _Ctype_struct_x would otherwise be stamped; on the route
// cmd/cgo reserves the prefix, and the name is its own declaration. The corpus converts off the route and is unstamped.
//
// A field counts when its type, after aliases, is a pointer or unsafe.Pointer. A DEFINED pointer typedef
// (`type _Ctype_xptr *_Ctype_struct_x`) is a named type, not a pointer, and does not count: its C# type is a pointer
// wrapper, which 1a leaves out by name, with a nested struct value's field and an array of pointers.
func cgoStructMarker(declared types.Type) string {
	if !cgoRouteActive || declared == nil {
		return ""
	}

	named, ok := types.Unalias(declared).(*types.Named)

	if !ok {
		return ""
	}

	if declaration, ok := classifyCgoName(named.Obj().Name()); !ok || declaration.kind != cgoStruct {
		return ""
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok {
		return ""
	}

	for i := 0; i < structType.NumFields(); i++ {
		switch fieldType := types.Unalias(structType.Field(i).Type()).(type) {
		case *types.Pointer:
			return cgoStructMarkerAttr
		case *types.Basic:
			// PROBE HACK (wall 3 sizing): an unsafe.Pointer field is emitted as a word, so it no longer marks the struct.
			_ = fieldType
		}
	}

	return ""
}

// cgoIsCStructType reports whether a type is a struct cmd/cgo declared for a C struct, on the -cgo route (PROBE HACK).
func cgoIsCStructType(declared types.Type) bool {
	if !cgoRouteActive || declared == nil {
		return false
	}

	named, ok := types.Unalias(declared).(*types.Named)

	if !ok {
		return false
	}

	declaration, ok := classifyCgoName(named.Obj().Name())

	return ok && declaration.kind == cgoStruct
}

// cgoStructMarkerAttr is the marker's spelling, golib's GoCgoStructAttribute. It is qualified because the stamp
// rides package_info.cs's accessibility record, which takes no `using go.golib;`, and golib's PublicSurface keeps a
// new type that is not a Go name out of namespace go.
const cgoStructMarkerAttr = "[global::go.golib.GoCgoStruct] "

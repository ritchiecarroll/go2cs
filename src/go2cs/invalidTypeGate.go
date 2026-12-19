// invalidTypeGate.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// The invalid-type gate. A package that did not type-check converts best-effort (issue #33), and every declaration
// spelled with a type go/types could not resolve -- most often one from an import that did not load, such as a
// go.mod `replace` naming an absent directory -- reaches the renderer as types.Typ[types.Invalid], whose String() is
// go/types' placeholder `invalid type`. The converter wrote that placeholder into its C# (`partial struct Meter
// /*invalid type*/;`, `public invalid type Field;`, `global using Alias = go.invalid type;`) and exited 0.
//
// The placeholder is the converter's own text, never the Go source's, and it cannot compile; the build's errors then
// name it rather than the import that caused it. Under the ruling that no run exits 0 after writing text that cannot
// compile (unresolvedDynamicTypeError, dynamicTypeOperations.go), the run fails at its end naming each package, the
// declarations whose type did not resolve and the load errors behind them. The files are still written.
//
// Detection is at the one renderer every type name passes through (renderCSFullTypeNameAs), so it holds for every
// emission path -- field, variable, parameter, result, alias, defined type, element type -- rather than a list of
// them. A render is not always WRITTEN: a func literal's signature renders its result type and the text that reaches
// the file does not carry it. Such a package is still refused, since its emission names what did not load, and the
// one source writer (writeSourceIfChanged) records which files do carry the placeholder so the refusal says which
// happened. The NAMING comes from the package itself, recorded when it loads with errors (recordInvalidTypeContext),
// or, for a package that loaded cleanly over an import that did not, from that import (importedLoadErrors).

// invalidTypePlaceholder is go/types' spelling of types.Typ[types.Invalid]. No valid Go type string contains it:
// `type` is a keyword and cannot name a type or follow a field name.
var invalidTypePlaceholder = types.Typ[types.Invalid].String()

type invalidTypeContext struct {
	loadErrors   []string
	declarations []string

	// importErrors are the load errors of the imported packages that did not load, for a package with none of its
	// own: the cause of an invalid type there is an import (importedLoadErrors).
	importErrors []string
}

var (
	invalidTypeLock sync.Mutex

	// invalidTypePackages is every package that rendered the placeholder, distinct, in first-render order.
	invalidTypePackages []string

	// invalidTypeContexts is the naming for every package that loaded with errors, keyed by package path.
	invalidTypeContexts = map[string]invalidTypeContext{}

	// invalidTypeWritten is, per package path, every emitted file (base name) whose text carries the placeholder.
	invalidTypeWritten = map[string][]string{}

	// invalidTypeCurrentPackage is the package being converted (resetPackageState), whose imports a render walks
	// when the package recorded no load error of its own.
	invalidTypeCurrentPackage *packages.Package
)

// recordInvalidTypeRender records that the package being converted rendered the placeholder.
func recordInvalidTypeRender() {
	invalidTypeLock.Lock()
	defer invalidTypeLock.Unlock()

	for _, recorded := range invalidTypePackages {
		if recorded == currentPackagePath {
			return
		}
	}

	invalidTypePackages = append(invalidTypePackages, currentPackagePath)

	if _, recorded := invalidTypeContexts[currentPackagePath]; !recorded && invalidTypeCurrentPackage != nil && invalidTypeCurrentPackage.PkgPath == currentPackagePath {
		invalidTypeContexts[currentPackagePath] = invalidTypeContext{
			declarations: invalidDeclarations(invalidTypeCurrentPackage),
			importErrors: importedLoadErrors(invalidTypeCurrentPackage),
		}
	}
}

// recordInvalidTypeWrite records that fileName, written for the package being converted, carries the placeholder.
func recordInvalidTypeWrite(fileName string) {
	invalidTypeLock.Lock()
	defer invalidTypeLock.Unlock()

	name := filepath.Base(fileName)

	for _, recorded := range invalidTypeWritten[currentPackagePath] {
		if recorded == name {
			return
		}
	}

	invalidTypeWritten[currentPackagePath] = append(invalidTypeWritten[currentPackagePath], name)
}

// importedLoadErrors walks pkg's imports breadth first, in sorted order, and returns the load errors of each imported
// package that did not load, each prefixed with that package's path. It does not walk past such a package: its own
// errors are the cause.
func importedLoadErrors(pkg *packages.Package) []string {
	var causes []string

	seen := map[string]bool{pkg.PkgPath: true}
	queue := []*packages.Package{pkg}

	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]

		paths := make([]string, 0, len(next.Imports))

		for path := range next.Imports {
			paths = append(paths, path)
		}

		sort.Strings(paths)

		for _, path := range paths {
			imported := next.Imports[path]

			if imported == nil || seen[imported.PkgPath] {
				continue
			}

			seen[imported.PkgPath] = true

			if len(imported.Errors) == 0 {
				queue = append(queue, imported)
				continue
			}

			for _, loadError := range imported.Errors {
				causes = append(causes, fmt.Sprintf("package %s: %s", imported.PkgPath, remapCopiedPaths(loadError.Error())))
			}
		}
	}

	return causes
}

// isImportLoadError reports whether a load error is an import that did not resolve, the one cause the closing advice
// (make the import resolvable) fits; an undefined name or a type error says its own remedy.
func isImportLoadError(loadError string) bool {
	for _, marker := range []string{"could not import", "cannot find package", "no required module provides", "is not in std", "does not contain package", "cannot find module"} {
		if strings.Contains(loadError, marker) {
			return true
		}
	}

	return false
}

// recordInvalidTypeContext records, for a package that loaded with errors, its load errors and every declaration
// whose type contains an invalid type, in source order, for the gate to name.
func recordInvalidTypeContext(pkg *packages.Package) {
	var context invalidTypeContext

	for _, loadError := range pkg.Errors {
		context.loadErrors = append(context.loadErrors, remapCopiedPaths(loadError.Error()))
	}

	context.declarations = invalidDeclarations(pkg)

	invalidTypeLock.Lock()
	invalidTypeContexts[pkg.PkgPath] = context
	invalidTypeLock.Unlock()
}

// invalidDeclarations returns, in source order, every declaration in pkg whose type contains an invalid type, as
// "position: kind name".
func invalidDeclarations(pkg *packages.Package) []string {
	if pkg.TypesInfo == nil || pkg.Fset == nil {
		return nil
	}

	var declared []types.Object

	for _, obj := range pkg.TypesInfo.Defs {
		if obj != nil && invalidDeclarationKind(obj) != "" {
			declared = append(declared, obj)
		}
	}

	sort.Slice(declared, func(i, j int) bool { return declared[i].Pos() < declared[j].Pos() })

	declarations := make([]string, 0, len(declared))

	for _, obj := range declared {
		position := remapCopiedPaths(pkg.Fset.Position(obj.Pos()).String())
		declarations = append(declarations, fmt.Sprintf("%s: %s %s", position, invalidDeclarationKind(obj), obj.Name()))
	}

	return declarations
}

// invalidDeclarationKind names what obj declares when its type contains an invalid type, or returns "".
func invalidDeclarationKind(obj types.Object) string {
	switch obj := obj.(type) {
	case *types.TypeName:
		if obj.IsAlias() {
			if containsInvalidType(types.Unalias(obj.Type())) {
				return "alias"
			}
		} else if containsInvalidType(obj.Type().Underlying()) {
			return "type"
		}
	case *types.Var:
		if !containsInvalidType(obj.Type()) {
			return ""
		}

		switch obj.Kind() {
		case types.FieldVar:
			return "field"
		case types.PackageVar:
			return "var"
		case types.ParamVar:
			return "parameter"
		case types.ResultVar:
			return "result"
		case types.RecvVar:
			return "receiver"
		default:
			return "local"
		}
	case *types.Func:
		if containsInvalidType(obj.Type()) {
			return "func"
		}
	case *types.Const:
		if containsInvalidType(obj.Type()) {
			return "const"
		}
	}

	return ""
}

// containsInvalidType reports whether t is, or is composed from, an invalid type. A named type is not entered: its
// own declaration is named where it is declared.
func containsInvalidType(t types.Type) bool {
	switch t := t.(type) {
	case *types.Basic:
		return t.Kind() == types.Invalid
	case *types.Alias:
		return containsInvalidType(types.Unalias(t))
	case *types.Pointer:
		return containsInvalidType(t.Elem())
	case *types.Slice:
		return containsInvalidType(t.Elem())
	case *types.Array:
		return containsInvalidType(t.Elem())
	case *types.Chan:
		return containsInvalidType(t.Elem())
	case *types.Map:
		return containsInvalidType(t.Key()) || containsInvalidType(t.Elem())
	case *types.Signature:
		return containsInvalidType(t.Params()) || containsInvalidType(t.Results())
	case *types.Tuple:
		for i := range t.Len() {
			if containsInvalidType(t.At(i).Type()) {
				return true
			}
		}
	case *types.Struct:
		for i := range t.NumFields() {
			if containsInvalidType(t.Field(i).Type()) {
				return true
			}
		}
	}

	return false
}

// invalidTypeError is the gate: it fails naming every package that rendered the placeholder, and clears every record
// either way.
func invalidTypeError() error {
	invalidTypeLock.Lock()
	rendered, contexts, written := invalidTypePackages, invalidTypeContexts, invalidTypeWritten
	invalidTypePackages, invalidTypeContexts, invalidTypeWritten = nil, map[string]invalidTypeContext{}, map[string][]string{}
	invalidTypeLock.Unlock()

	if len(rendered) == 0 {
		return nil
	}

	var summary strings.Builder

	summary.WriteString(fmt.Sprintf("%d %s refused: go/types resolved a type to its %q placeholder, and the C# emitted for %s cannot compile:", len(rendered), plural(len(rendered), "package", "packages"), invalidTypePlaceholder, plural(len(rendered), "it", "them")))

	anyWritten, importCause := false, false

	for _, path := range rendered {
		summary.WriteString(fmt.Sprintf("\n  package %s", path))

		if files := written[path]; len(files) > 0 {
			anyWritten = true
			summary.WriteString("\n    the placeholder is written into: " + strings.Join(files, ", "))
		} else {
			summary.WriteString("\n    the placeholder was rendered but not written into its files; the emission still names what did not load")
		}

		context := contexts[path]

		if len(context.declarations) > 0 {
			summary.WriteString("\n    declarations whose type did not resolve:")

			for _, declaration := range context.declarations {
				summary.WriteString("\n      " + declaration)
			}
		}

		switch {
		case len(context.loadErrors) > 0:
			summary.WriteString("\n    because it did not type-check:")

			for _, loadError := range context.loadErrors {
				summary.WriteString("\n      " + loadError)
				importCause = importCause || isImportLoadError(loadError)
			}
		case len(context.importErrors) > 0:
			summary.WriteString("\n    it loaded without errors of its own, but an import did not:")

			for _, loadError := range context.importErrors {
				summary.WriteString("\n      " + loadError)
				importCause = importCause || isImportLoadError(loadError)
			}
		default:
			summary.WriteString("\n    no load error was recorded for it or its imports; report it with the package")
		}
	}

	if anyWritten {
		summary.WriteString("\n  The build's errors will name the placeholder rather than the cause.")
	}

	if importCause {
		summary.WriteString("\n  Make every import resolvable (a go.mod replace directive's target must exist) and convert again.")
	}

	return fmt.Errorf("%s", summary.String())
}

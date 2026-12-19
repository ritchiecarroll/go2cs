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
// them. The NAMING comes from the package itself, recorded when it loads with errors (recordInvalidTypeContext).

// invalidTypePlaceholder is go/types' spelling of types.Typ[types.Invalid]. No valid Go type string contains it:
// `type` is a keyword and cannot name a type or follow a field name.
var invalidTypePlaceholder = types.Typ[types.Invalid].String()

type invalidTypeContext struct {
	loadErrors   []string
	declarations []string
}

var (
	invalidTypeLock sync.Mutex

	// invalidTypePackages is every package that rendered the placeholder, distinct, in first-render order.
	invalidTypePackages []string

	// invalidTypeContexts is the naming for every package that loaded with errors, keyed by package path.
	invalidTypeContexts = map[string]invalidTypeContext{}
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
}

// recordInvalidTypeContext records, for a package that loaded with errors, its load errors and every declaration
// whose type contains an invalid type, in source order, for the gate to name.
func recordInvalidTypeContext(pkg *packages.Package) {
	var context invalidTypeContext

	for _, loadError := range pkg.Errors {
		context.loadErrors = append(context.loadErrors, remapCopiedPaths(loadError.Error()))
	}

	if pkg.TypesInfo != nil && pkg.Fset != nil {
		var declared []types.Object

		for _, obj := range pkg.TypesInfo.Defs {
			if obj != nil && invalidDeclarationKind(obj) != "" {
				declared = append(declared, obj)
			}
		}

		sort.Slice(declared, func(i, j int) bool { return declared[i].Pos() < declared[j].Pos() })

		for _, obj := range declared {
			position := remapCopiedPaths(pkg.Fset.Position(obj.Pos()).String())
			context.declarations = append(context.declarations, fmt.Sprintf("%s: %s %s", position, invalidDeclarationKind(obj), obj.Name()))
		}
	}

	invalidTypeLock.Lock()
	invalidTypeContexts[pkg.PkgPath] = context
	invalidTypeLock.Unlock()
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

// invalidTypeError is the gate: it fails naming every package that rendered the placeholder, and clears both records
// either way.
func invalidTypeError() error {
	invalidTypeLock.Lock()
	rendered, contexts := invalidTypePackages, invalidTypeContexts
	invalidTypePackages, invalidTypeContexts = nil, map[string]invalidTypeContext{}
	invalidTypeLock.Unlock()

	if len(rendered) == 0 {
		return nil
	}

	var summary strings.Builder

	summary.WriteString(fmt.Sprintf("%d %s wrote go/types' %q placeholder into the emitted C#, which cannot compile:", len(rendered), plural(len(rendered), "package", "packages"), invalidTypePlaceholder))

	for _, path := range rendered {
		summary.WriteString(fmt.Sprintf("\n  package %s", path))

		context, recorded := contexts[path]

		if !recorded {
			summary.WriteString("\n    no load error was recorded for it; report it with the package")
			continue
		}

		if len(context.declarations) > 0 {
			summary.WriteString("\n    declarations whose type did not resolve:")

			for _, declaration := range context.declarations {
				summary.WriteString("\n      " + declaration)
			}
		}

		if len(context.loadErrors) > 0 {
			summary.WriteString("\n    because it did not type-check:")

			for _, loadError := range context.loadErrors {
				summary.WriteString("\n      " + loadError)
			}
		}
	}

	summary.WriteString("\n  The emitted C# will not build, and its errors will name the placeholder rather than the cause.")
	summary.WriteString("\n  Make every import resolvable (a go.mod replace directive's target must exist) and convert again.")

	return fmt.Errorf("%s", summary.String())
}

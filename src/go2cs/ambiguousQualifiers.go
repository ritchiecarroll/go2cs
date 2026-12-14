// ambiguousQualifiers.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// package_info.cs serves the whole converted package, while Go binds an import qualifier per FILE: one file may import
// "m/a/util" and another "m/b/util", both as `util`. The records package_info.cs carries (GoImplicitConv attributes,
// method forwarders) spell other packages' types through their qualifier, resolved by one `using util = …;` there, so
// such a pair bound `util` to whichever file wrote last and the other file's records named the wrong package (CS1503,
// or the wrong type if both declare it), and two records that differ only in which `util` they meant deduplicated into
// one. A qualifier two files bind to different packages is AMBIGUOUS: the records spell it through its own namespace
// (`global::go.m.a.util_package.Kind`) and package_info.cs declares no using for it. Every other qualifier is unchanged.

// ambiguousPackageQualifiers holds the converted package's ambiguous qualifiers (ambiguousImportQualifiers), set by
// resetPackageState.
var ambiguousPackageQualifiers map[string]bool

// ambiguousImportQualifiers answers the import qualifiers the package's files bind to more than one package path.
func ambiguousImportQualifiers(pkg *packages.Package) map[string]bool {
	if pkg == nil || pkg.TypesInfo == nil {
		return nil
	}

	paths := map[string]map[string]bool{}

	for _, file := range pkg.Syntax {
		for _, spec := range file.Imports {
			pkgName := pkg.TypesInfo.PkgNameOf(spec)

			if pkgName == nil {
				continue
			}

			qualifier := importSpecQualifier(spec, pkgName.Imported())

			if qualifier == "" {
				continue
			}

			if paths[qualifier] == nil {
				paths[qualifier] = map[string]bool{}
			}

			paths[qualifier][pkgName.Imported().Path()] = true
		}
	}

	var ambiguous map[string]bool

	for qualifier, set := range paths {
		if len(set) > 1 {
			if ambiguous == nil {
				ambiguous = map[string]bool{}
			}

			ambiguous[qualifier] = true
		}
	}

	return ambiguous
}

// importSpecQualifier answers the qualifier an import spec binds in its file: the spec's own name when it has one, else
// the package name, sanitized. A blank or dot import binds no qualifier and answers "". ambiguousImportQualifiers and
// ambiguousReferentsOf both key through it, so the set and the lookup cannot disagree.
func importSpecQualifier(spec *ast.ImportSpec, imported *types.Package) string {
	qualifier := importQualifier(imported.Name())

	if spec.Name != nil {
		qualifier = spec.Name.Name
	}

	if qualifier == "_" || qualifier == "." {
		return ""
	}

	return getSanitizedImport(qualifier)
}

// ambiguousReferentsOf answers, for each ambiguous qualifier file imports, the namespace its records spell it
// through.
func (v *Visitor) ambiguousReferentsOf(file *ast.File) map[string]string {
	if len(ambiguousPackageQualifiers) == 0 || file == nil {
		return nil
	}

	referents := map[string]string{}

	for _, spec := range file.Imports {
		pkgName := v.info.PkgNameOf(spec)

		if pkgName == nil {
			continue
		}

		// Keyed by the qualifier the spec itself binds, never through packageInfoQualifier: this runs before the file's
		// imports are visited, so importPathAliases does not hold the file's explicit aliases yet, and an aliased import
		// would key as its package NAME and overwrite the real binding of that name. client-go's tools/cache imports
		// k8s.io/apimachinery/pkg/runtime as `runtime` and .../pkg/util/runtime as `utilruntime`, and its records
		// spelled runtime.Object through util/runtime's namespace (CS0426 x16).
		if qualifier := importSpecQualifier(spec, pkgName.Imported()); ambiguousPackageQualifiers[qualifier] {
			referents[qualifier] = "global::" + RootNamespace + "." + convertImportPathToNamespace(pkgName.Imported().Path(), PackageSuffix)
		}
	}

	return referents
}

// packageInfoQualifier answers the qualifier a record in package_info.cs spells pkg's types through, as this file
// renders them: the file's explicit alias for the import, else the package name (Δ-renamed where an import is).
func (v *Visitor) packageInfoQualifier(pkg *types.Package) string {
	qualifier := importQualifier(pkg.Name())

	if fileAlias, ok := v.importPathAliases[pkg.Path()]; ok && fileAlias != "" {
		qualifier = fileAlias
	}

	return getSanitizedImport(qualifier)
}

// spellAmbiguousQualifiers spells, in text bound for package_info.cs, each ambiguous qualifier of the named types the
// given types name (through every wrapper, signature and type argument) through that type's own namespace, as this
// file binds it. Text naming no such type is returned unchanged.
func (v *Visitor) spellAmbiguousQualifiers(text string, ts ...types.Type) string {
	if len(ambiguousPackageQualifiers) == 0 {
		return text
	}

	// The text spells a qualifier as THIS file binds it, so the file's own import of it decides first: a type of the
	// other package reached through an alias declared in a sibling file (`type A2 = util.Kind` there) is spelled A2,
	// and walking to it must not rebind `util`. A qualifier the file does not import falls back to the walk.
	referents := map[string]string{}
	fileBound := map[string]bool{}

	for qualifier, referent := range v.fileAmbiguousReferents {
		referents[qualifier] = referent
		fileBound[qualifier] = true
	}

	visited := map[types.Type]bool{}
	var walk func(t types.Type)

	walk = func(t types.Type) {
		if t == nil || visited[t] {
			return
		}

		visited[t] = true

		switch t := t.(type) {
		case *types.Alias:
			walk(types.Unalias(t))
		case *types.Pointer:
			walk(t.Elem())
		case *types.Slice:
			walk(t.Elem())
		case *types.Array:
			walk(t.Elem())
		case *types.Map:
			walk(t.Key())
			walk(t.Elem())
		case *types.Chan:
			walk(t.Elem())
		case *types.Signature:
			if recv := t.Recv(); recv != nil {
				walk(recv.Type())
			}

			walkTuple(t.Params(), walk)
			walkTuple(t.Results(), walk)
		case *types.Named:
			if pkg := t.Obj().Pkg(); pkg != nil && pkg != v.pkg {
				if qualifier := v.packageInfoQualifier(pkg); ambiguousPackageQualifiers[qualifier] && !fileBound[qualifier] {
					referents[qualifier] = "global::" + RootNamespace + "." + convertImportPathToNamespace(pkg.Path(), PackageSuffix)
				}
			}

			if typeArgs := t.TypeArgs(); typeArgs != nil {
				for i := 0; i < typeArgs.Len(); i++ {
					walk(typeArgs.At(i))
				}
			}
		}
	}

	for _, t := range ts {
		walk(t)
	}

	if len(referents) == 0 {
		return text
	}

	return packageQualifiedNameRegex.ReplaceAllStringFunc(text, func(token string) string {
		if head, rest, found := strings.Cut(token, "."); found {
			if referent, ok := referents[head]; ok {
				return referent + "." + rest
			}
		}

		return token
	})
}

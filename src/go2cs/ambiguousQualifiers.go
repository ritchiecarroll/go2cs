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

// importQualifierPaths holds, for each qualifier the converted package's files bind as Go spells it, the package paths
// they bind it to (importQualifierPathsOf), set by resetPackageState. ambiguousPackageQualifiers holds the qualifiers
// among them, as the emitted C# spells them, that name more than one package (spellAmbiguousPackageQualifiers).
//
// The two are kept apart because the emitted spelling is not known when the set is read: a qualifier the package
// Δ-renames (packageImportAliasRenames, against a child namespace of its own name) is renamed by
// computeImportAliasRenames, which runs after resetPackageState, and importQualifier read before it answers the
// previous package's renames. So the set is read in Go's spelling and respelled once the renames are known.
var importQualifierPaths map[string]map[string]bool

var ambiguousPackageQualifiers map[string]bool

// closurePackagePaths holds, for each package name, the paths of the packages of that name which the converted package
// imports, directly or through others (closurePackagePathsOf), set by resetPackageState.
var closurePackagePaths map[string]map[string]bool

// importQualifierPathsOf answers, for each qualifier the package's files bind, as Go spells it, the package paths
// they bind it to.
func importQualifierPathsOf(pkg *packages.Package) map[string]map[string]bool {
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

			name := importSpecName(spec, pkgName.Imported())

			if name == "" {
				continue
			}

			if paths[name] == nil {
				paths[name] = map[string]bool{}
			}

			paths[name][pkgName.Imported().Path()] = true
		}
	}

	return paths
}

// closurePackagePathsOf answers, for each package name, the paths of the packages of that name in pkg's import closure.
func closurePackagePathsOf(pkg *packages.Package) map[string]map[string]bool {
	if pkg == nil || pkg.Types == nil {
		return nil
	}

	paths, seen := map[string]map[string]bool{}, map[*types.Package]bool{pkg.Types: true}

	var walk func(imports []*types.Package)

	walk = func(imports []*types.Package) {
		for _, imported := range imports {
			if seen[imported] {
				continue
			}

			seen[imported] = true

			if paths[imported.Name()] == nil {
				paths[imported.Name()] = map[string]bool{}
			}

			paths[imported.Name()][imported.Path()] = true

			walk(imported.Imports())
		}
	}

	walk(pkg.Types.Imports())

	return paths
}

// ambiguousImportQualifiers answers the qualifiers, as the emitted C# spells them (emittedImportQualifier), that
// paths binds to more than one package path. Two Go names that the emission spells alike are one qualifier.
func ambiguousImportQualifiers(paths map[string]map[string]bool) map[string]bool {
	emitted := map[string]map[string]bool{}

	for name, set := range paths {
		qualifier := emittedImportQualifier(name)

		if emitted[qualifier] == nil {
			emitted[qualifier] = map[string]bool{}
		}

		for path := range set {
			emitted[qualifier][path] = true
		}
	}

	var ambiguous map[string]bool

	for qualifier, set := range emitted {
		if len(set) > 1 {
			if ambiguous == nil {
				ambiguous = map[string]bool{}
			}

			ambiguous[qualifier] = true
		}
	}

	return ambiguous
}

// spellAmbiguousPackageQualifiers sets ambiguousPackageQualifiers from importQualifierPaths under the package's
// current renames. resetPackageState calls it once the renames are cleared, and computeImportAliasRenames once it has
// computed them.
func spellAmbiguousPackageQualifiers() {
	ambiguousPackageQualifiers = ambiguousImportQualifiers(importQualifierPaths)
}

// emittedImportQualifier answers the identifier the emitted C# binds for a Go import qualifier: the name Δ-renamed
// where the package renames it, sanitized. visitImportSpec spells an explicit alias's using this way, and an
// unaliased import's types are qualified this way, so every key of ambiguousPackageQualifiers goes through it.
func emittedImportQualifier(name string) string {
	return getSanitizedImport(importQualifier(name))
}

// importSpecName answers the qualifier an import spec binds in its file, as Go spells it: the spec's own name when it
// has one, else the package name. A blank or dot import binds no qualifier and answers "".
func importSpecName(spec *ast.ImportSpec, imported *types.Package) string {
	name := imported.Name()

	if spec.Name != nil {
		name = spec.Name.Name
	}

	if name == "_" || name == "." {
		return ""
	}

	return name
}

// importSpecQualifier answers the qualifier an import spec binds in its file as the emitted C# spells it, or "" for a
// blank or dot import. ambiguousReferentsOf keys through it, and the set it is looked up in was spelled through the
// same emittedImportQualifier, so the set and the lookup cannot disagree.
func importSpecQualifier(spec *ast.ImportSpec, imported *types.Package) string {
	name := importSpecName(spec, imported)

	if name == "" {
		return ""
	}

	return emittedImportQualifier(name)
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

// qualifierPathsOf answers, for each qualifier file imports as the emitted C# spells it, the package path it binds.
func (v *Visitor) qualifierPathsOf(file *ast.File) map[string]string {
	if file == nil {
		return nil
	}

	paths := map[string]string{}

	for _, spec := range file.Imports {
		pkgName := v.info.PkgNameOf(spec)

		if pkgName == nil {
			continue
		}

		if qualifier := importSpecQualifier(spec, pkgName.Imported()); qualifier != "" {
			paths[qualifier] = pkgName.Imported().Path()
		}
	}

	return paths
}

// fileBindsQualifierElsewhere reports whether this file imports a package other than pkg as qualifier. A record of this
// file then never means pkg by it: pkg's type was reached through an alias, which the record spells by the alias's own
// name. html/template declares `type FuncMap = template.FuncMap` over text/template, and gin's
// `func (engine *Engine) SetFuncMap(funcMap template.FuncMap)` spells `templateꓸFuncMap`, while the walk to its target
// bound `template` to text/template for every forwarder of the package (CS1503 at SetHTMLTemplate).
func (v *Visitor) fileBindsQualifierElsewhere(qualifier string, pkg *types.Package) bool {
	path, bound := v.fileQualifierPaths[qualifier]

	return bound && path != pkg.Path()
}

// qualifierNamesOtherPackage reports whether qualifier, the name this file's records would spell pkg's types through,
// is bound to a different package: by an import of another file of the converted package, while no file binds pkg to
// that name (importQualifierPaths), or by a second package this file reaches without importing (claimSuppliedAlias), or can
// be, by a second package of pkg's name that any file reaches (closurePackagePaths).
// package_info.cs binds the name to that other package. grpc's test/balancer_test.go embeds balancer.ClientConn, whose
// MetricsRecorder method returns a type of experimental/stats, which no file of the suite imports, while four files
// import google.golang.org/grpc/stats: the forwarder's `stats.MetricsRecorder` named the wrong class (CS0426).
//
// A file that imports pkg under ANOTHER name does not bind this one: with `import st2 "m/two/stats"` in one file, a
// conversion to a type of two/stats in a file that imports neither, and `import "m/one/stats"` in a third whose method
// signature a forwarder spells, the conversion's `stats.Fixed` took the using from the forwarder's `stats.Handler`
// (CS0426).
func (v *Visitor) qualifierNamesOtherPackage(qualifier string, pkg *types.Package) bool {
	if v.fileBindsQualifierElsewhere(qualifier, pkg) {
		return false
	}

	if _, bound := v.fileQualifierPaths[qualifier]; bound {
		return false
	}

	if holder, claimed := v.suppliedAliasTargets[qualifier]; claimed &&
		holder != rootQualifyIfAmbiguous(convertImportPathToNamespace(pkg.Path(), PackageSuffix)) {
		return true
	}

	// A package some file binds to this name keeps it: where another file binds the name to another package the
	// qualifier is ambiguous, and spelled through its namespace as such.
	otherwise := false

	for name, paths := range importQualifierPaths {
		if emittedImportQualifier(name) != qualifier {
			continue
		}

		if paths[pkg.Path()] {
			return false
		}

		otherwise = otherwise || len(paths) > 0
	}

	// No file does: the package is imported under another name or by a dot, or its types come through another package.
	// Any second package of its name in the closure can come the same way, in a file that does not know of this one
	// (issue 135): `type A2 = two.Fixed` in one file, a conversion of a one/stats type in a second, and a method that
	// takes an A2 in a third, where each of the last two said `stats`.
	return otherwise || len(closurePackagePaths[pkg.Name()]) > 1
}

// packageInfoQualifier answers the qualifier a record in package_info.cs spells pkg's types through, as this file
// renders them: the file's explicit alias for the import, else the package name (Δ-renamed where an import is).
func (v *Visitor) packageInfoQualifier(pkg *types.Package) string {
	// importPathAliases holds the alias as visitImportSpec emitted it, already through emittedImportQualifier.
	if fileAlias, ok := v.importPathAliases[pkg.Path()]; ok && fileAlias != "" {
		return getSanitizedImport(fileAlias)
	}

	return emittedImportQualifier(pkg.Name())
}

// spellAmbiguousQualifiers spells, in text bound for package_info.cs, each ambiguous qualifier of the named types the
// given types name (through every wrapper, signature and type argument) through that type's own namespace, as this
// file binds it. Text naming no such type is returned unchanged.
func (v *Visitor) spellAmbiguousQualifiers(text string, ts ...types.Type) string {
	if len(importQualifierPaths) == 0 && len(closurePackagePaths) == 0 {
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
				if qualifier := v.packageInfoQualifier(pkg); (ambiguousPackageQualifiers[qualifier] || v.qualifierNamesOtherPackage(qualifier, pkg)) && !fileBound[qualifier] {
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

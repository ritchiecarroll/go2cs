// unnamedTypeHomes.go - Gbtc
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
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Go takes `struct{ X int }` written in two packages for one type. Each package used to declare a C# type for it, so a
// `*struct{ X int }` that `lib` made was not the one `main` asked for: the assertion read false with no message, reflect
// saw two types, and a method that names the struct did not implement the interface of `lib` (CS0029).
//
// The first package that writes such a type is its HOME. It declares the C# type public and publishes it in
// package_info.cs, and a package that imports it, directly or not, takes that type at every use and declares none. Two
// packages that do not import each other each declare one; a package that imports both takes the one whose import path
// sorts first.
//
// Only a type that another package can write has a home: every field and method name is exported, and so is every named
// type in it (unnamedTypeKey). A type over type parameters has none.

// unnamedTypeKey is the key of a type's home: one text for one Go type, whichever package writes it and however. Aliases are
// resolved, parameter names left out, and an interface is its method set. It has the form of Go's own text of the type, so
// that the record a package publishes for its lift usually holds the key already. False where another package cannot write
// the type.
func unnamedTypeKey(t types.Type) (string, bool) {
	var key strings.Builder

	if !writeUnnamedTypeKey(&key, t) {
		return "", false
	}

	return key.String(), true
}

func hasUnnamedTypeKey(t types.Type) bool {
	_, ok := unnamedTypeKey(t)
	return ok
}

func writeUnnamedTypeKey(key *strings.Builder, t types.Type) bool {
	element := func(prefix string, t types.Type) bool {
		key.WriteString(prefix)
		return writeUnnamedTypeKey(key, t)
	}

	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		if t.Info()&types.IsUntyped != 0 || t.Kind() == types.Invalid {
			return false
		}

		// types.Typ has uint8 and int32 where the type may be written byte and rune.
		key.WriteString(types.Typ[t.Kind()].String())
		return true
	case *types.Named:
		obj := t.Origin().Obj()

		if pkg := obj.Pkg(); pkg != nil {
			if !obj.Exported() || obj.Parent() != pkg.Scope() {
				return false
			}

			key.WriteString(pkg.Path() + ".")
		}

		key.WriteString(obj.Name())

		for i := range t.TypeArgs().Len() {
			if !element(map[bool]string{true: "[", false: ","}[i == 0], t.TypeArgs().At(i)) {
				return false
			}
		}

		if t.TypeArgs().Len() > 0 {
			key.WriteString("]")
		}

		return true
	case *types.Pointer:
		return element("*", t.Elem())
	case *types.Slice:
		return element("[]", t.Elem())
	case *types.Array:
		return element(fmt.Sprintf("[%d]", t.Len()), t.Elem())
	case *types.Map:
		return element("map[", t.Key()) && element("]", t.Elem())
	case *types.Chan:
		switch t.Dir() {
		case types.SendOnly:
			return element("chan<- ", t.Elem())
		case types.RecvOnly:
			return element("<-chan ", t.Elem())
		}

		if elem, ok := types.Unalias(t.Elem()).(*types.Chan); ok && elem.Dir() == types.RecvOnly {
			return element("chan (", elem) && element(")", nil)
		}

		return element("chan ", t.Elem())
	case *types.Signature:
		key.WriteString("func")
		return writeSignatureKey(key, t)
	case *types.Struct:
		key.WriteString("struct{")

		for i := range t.NumFields() {
			field := t.Field(i)

			if !field.Exported() {
				return false
			}

			if i > 0 {
				key.WriteString("; ")
			}

			// An embedded field has the name of its type, unless an alias gives it another.
			if !field.Embedded() {
				key.WriteString(field.Name() + " ")
			} else if field.Name() != embeddedTypeName(field.Type()) {
				key.WriteString(field.Name() + " = ")
			}

			if !writeUnnamedTypeKey(key, field.Type()) {
				return false
			}

			if tag := t.Tag(i); tag != "" {
				key.WriteString(" " + strconv.Quote(tag))
			}
		}

		key.WriteString("}")
		return true
	case *types.Interface:
		if t.Empty() {
			key.WriteString("any")
			return true
		}

		if !t.IsMethodSet() {
			return false
		}

		key.WriteString("interface{")

		for i := range t.NumMethods() {
			method := t.Method(i)

			if !method.Exported() {
				return false
			}

			if i > 0 {
				key.WriteString("; ")
			}

			key.WriteString(method.Name())

			if !writeSignatureKey(key, method.Signature()) {
				return false
			}
		}

		key.WriteString("}")
		return true
	case nil:
		return true
	}

	return false
}

// writeSignatureKey writes a func type's parameters and results, without their names.
func writeSignatureKey(key *strings.Builder, signature *types.Signature) bool {
	if signature.TypeParams().Len() > 0 {
		return false
	}

	writeTuple := func(tuple *types.Tuple, variadic bool) bool {
		for i := range tuple.Len() {
			if i > 0 {
				key.WriteString(", ")
			}

			t := tuple.At(i).Type()

			if variadic && i == tuple.Len()-1 {
				slice, ok := t.(*types.Slice)

				if !ok {
					return false
				}

				key.WriteString("...")
				t = slice.Elem()
			}

			if !writeUnnamedTypeKey(key, t) {
				return false
			}
		}

		return true
	}

	key.WriteString("(")

	if !writeTuple(signature.Params(), signature.Variadic()) {
		return false
	}

	key.WriteString(")")

	switch results := signature.Results(); results.Len() {
	case 0:
		return true
	case 1:
		key.WriteString(" ")
		return writeTuple(results, false)
	default:
		key.WriteString(" (")

		if !writeTuple(results, false) {
			return false
		}

		key.WriteString(")")
		return true
	}
}

// embeddedTypeName is the name an embedded field of type t has when it is not embedded through an alias.
func embeddedTypeName(t types.Type) string {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}

	switch t := types.Unalias(t).(type) {
	case *types.Named:
		return t.Obj().Name()
	case *types.Basic:
		return t.Name()
	}

	return ""
}

// collectHomedAnonTypes records, before any file of this conversion is visited, every unnamed struct and interface that the
// package writes and that has a home (unnamedTypeKey). Like the types collectSharedAnonTypes records, each has one lift in
// the package, and that one is public. No package imports a program, so `package main` publishes none.
//
// An interface that is written only as what a value is asked for, `x.(interface{ Flush() error })`, a case or a conversion,
// is left out: no value holds that type, and each such literal would add a public C# type.
func collectHomedAnonTypes(files []FileEntry, info *types.Info, pkg *types.Package) {
	if pkg.Name() == "main" {
		return
	}

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		asked := map[ast.Expr]bool{}

		ast.Inspect(entry.file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.TypeAssertExpr:
				if node.Type != nil {
					asked[ast.Unparen(node.Type)] = true
				}
			case *ast.TypeSwitchStmt:
				for _, stmt := range node.Body.List {
					if clause, ok := stmt.(*ast.CaseClause); ok {
						for _, caseType := range clause.List {
							asked[ast.Unparen(caseType)] = true
						}
					}
				}
			case *ast.CallExpr:
				asked[ast.Unparen(node.Fun)] = true
			case *ast.TypeSpec:
				// The type of a declaration has the declared name, unless it is an alias.
				if !node.Assign.IsValid() {
					asked[ast.Unparen(node.Type)] = true
				}

				// A constraint is no type of a value.
				return node.TypeParams == nil
			case *ast.StructType:
				if !isEmptyStruct(node) && !asked[node] {
					homeAnonType(info.TypeOf(node))
				}
			case *ast.InterfaceType:
				if !isEmptyInterface(node) && !asked[node] {
					homeAnonType(info.TypeOf(node))
				}
			}

			return true
		})
	}
}

// homeAnonType records t as a type this package shares and declares public, when it has a home.
func homeAnonType(t types.Type) {
	if t == nil {
		return
	}

	key, ok := unnamedTypeKey(t)

	if !ok {
		return
	}

	signature := liftSignature(t) // takes packageLock itself

	packageLock.Lock()
	packageHomedAnonTypes[signature] = key
	packageLock.Unlock()
}

// importedHome is one unnamed type's C# type in a package this one imports, directly or not.
type importedHome struct {
	pkg   *types.Package
	name  string
	texts map[string]bool // every text its package writes the type with
}

// importedUnnamedTypeHomes returns the homes this package can take: by key, those of every package it imports, directly
// or not, in the order of the import paths. It is read once, when the first unnamed type asks.
func (v *Visitor) importedUnnamedTypeHomes() map[string][]importedHome {
	packageHomesLock.Lock()
	defer packageHomesLock.Unlock()

	if packageImportedHomes != nil {
		return packageImportedHomes
	}

	packageImportedHomes = map[string][]importedHome{}

	for _, pkg := range importClosure(v.pkg) {
		meta, ok := importPackageDirs[pkg.Path()]

		if !ok {
			continue
		}

		for key, lift := range publishedHomes(pkg, meta, v.options) {
			packageImportedHomes[key] = append(packageImportedHomes[key], importedHome{pkg, lift.name, lift.texts})
		}
	}

	return packageImportedHomes
}

// publishedUnnamedTypeHome returns the package and the C# name of the lift that the code of pkg uses for t: pkg's own public
// one, or that of the first package it imports, directly or not, that publishes one. nil where t has no key or no record tells.
func (v *Visitor) publishedUnnamedTypeHome(pkg *types.Package, t types.Type) (*types.Package, string) {
	key, ok := unnamedTypeKey(t)

	if !ok {
		return nil, ""
	}

	closure := importClosure(pkg)

	if pkg != v.pkg {
		closure = append([]*types.Package{pkg}, closure...)
	}

	packageHomesLock.Lock()
	defer packageHomesLock.Unlock()

	for _, declarer := range closure {
		if meta, ok := importPackageDirs[declarer.Path()]; ok {
			if lift, published := publishedHomes(declarer, meta, v.options)[key]; published {
				return declarer, lift.name
			}
		}
	}

	return nil, ""
}

// importClosure returns every package pkg imports, directly or not, by import path.
func importClosure(pkg *types.Package) []*types.Package {
	var closure []*types.Package
	seen := map[*types.Package]bool{pkg: true}

	var visit func(pkg *types.Package)

	visit = func(pkg *types.Package) {
		for _, imported := range pkg.Imports() {
			if !seen[imported] {
				seen[imported] = true
				closure = append(closure, imported)
				visit(imported)
			}
		}
	}

	visit(pkg)
	slices.SortFunc(closure, func(a, b *types.Package) int { return strings.Compare(a.Path(), b.Path()) })

	return closure
}

// publishedHome is one public lift of a package's records: its C# name and every text the package writes the type with.
type publishedHome struct {
	name  string
	texts map[string]bool
}

var (
	packageHomesLock sync.Mutex

	// packageImportedHomes is importedUnnamedTypeHomes' answer for the package being converted; resetPackageState clears it.
	packageImportedHomes map[string][]importedHome

	// readHomes keeps publishedHomes' answers for the life of the process: a run over many packages asks for the same
	// imports again and again. The key holds the record file's time, since a run can convert a package again.
	readHomes = map[string]map[string]publishedHome{}
)

// publishedHomes returns the public lifts pkg's records publish, by the texts they are published under. The caller holds
// packageHomesLock.
func publishedHomes(pkg *types.Package, meta importedPackageMeta, options Options) map[string]publishedHome {
	info, ok := getImportPackageInfo([]string{pkg.Path()}, options)[pkg.Path()]

	if !ok || info.Err != nil {
		return nil
	}

	cacheKey := filepath.Clean(meta.Dir) + "\x00" + info.TargetDir

	if stat, err := os.Stat(platformPackageInfoPath(info.TargetDir, options.targetPlatform)); err == nil {
		cacheKey += "\x00" + stat.ModTime().String()
	}

	if homes, read := readHomes[cacheKey]; read {
		return homes
	}

	homes := map[string]publishedHome{}
	readHomes[cacheKey] = homes

	lines, ok := importPackageInfoLines(info, options)

	if !ok {
		return homes
	}

	lifts, _ := parseDynamicTypeLiftLines(lines)

	if len(lifts) == 0 {
		return homes
	}

	texts := map[string]map[string]bool{}

	for _, line := range lines {
		if match := publicLiftRecordPattern.FindStringSubmatch(line); match != nil {
			texts[match[1]] = map[string]bool{}
		}
	}

	for _, lift := range lifts {
		if public := texts[lift[1]]; public != nil {
			public[lift[0]] = true
			homes[lift[0]] = publishedHome{lift[1], public}
		}
	}

	return homes
}

// unnamedTypeHome returns the package and the C# name of t's home among this package's imports, or nil. The home is not taken where
// its C# type would differ from what this package's code expects of t: one that holds another unnamed type which this
// package takes from elsewhere or declares itself, as it does with a struct whose arrays it holds inline and the home does
// not, or an interface whose embedded interfaces the home's lift does not have as bases.
func (v *Visitor) unnamedTypeHome(t types.Type) (*types.Package, string) {
	if t == nil || v.pkg == nil {
		return nil, ""
	}

	key, ok := unnamedTypeKey(t)

	if !ok {
		return nil, ""
	}

	homes := v.importedUnnamedTypeHomes()
	found := homes[key]

	if len(found) == 0 {
		return nil, ""
	}

	home := found[0]

	if iface, ok := types.Unalias(t).(*types.Interface); ok && spellsNamedEmbeds(iface) && !home.texts[iface.String()] {
		return nil, ""
	}

	var closure map[*types.Package]bool
	agrees := true

	visitTypesIn(t, func(held types.Type) {
		switch held.(type) {
		case *types.Struct, *types.Interface:
		default:
			return
		}

		heldKey, ok := unnamedTypeKey(held)

		if !ok || heldKey == key || heldKey == "any" || heldKey == "struct{}" {
			return
		}

		if closure == nil {
			closure = map[*types.Package]bool{home.pkg: true}

			for _, pkg := range importClosure(home.pkg) {
				closure[pkg] = true
			}
		}

		// What the home's lift holds is the first home the home's own package sees, or its own lift.
		of := homes[heldKey]

		if len(of) == 0 || !closure[of[0].pkg] {
			agrees = false
			return
		}

		if st, ok := held.(*types.Struct); ok {
			if source, _ := v.importedStructLiftSource(st); source != of[0].pkg {
				agrees = false
			}
		}
	})

	if !agrees {
		return nil, ""
	}

	return home.pkg, home.name
}

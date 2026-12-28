// methodLiftMismatch.go - Gbtc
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
	"slices"
	"strings"
)

// ONE GO TYPE, TWO C# TYPES, IN A METHOD (J521). `A3(fn func(interface{ Close() error }) error) error` is a method of an interface
// in one package and of a type in another. Go calls the two signatures identical. In C# the unnamed interface is the lift
// one of the two packages declares, which the other uses when it imports the first. When neither imports the other, each
// declares its own, and a third package that makes the type a value of the interface would write an adapter whose method
// takes one delegate type and calls a method that takes another (CS1503). So the conversion stops there and names both
// (GO2CS2020).

// usedCompositeLift returns the lift that pkg's code uses for t, an unnamed struct or interface: the package that declares it and its
// name. That is pkg's own public lift, or its home (unnamedTypeHomes.go), or the lift of its import with the smallest path
// that publishes one (importedStructLift, importedIdenticalInterfaceLift). nil when no record tells.
func (v *Visitor) usedCompositeLift(pkg *types.Package, t types.Type) (*types.Package, string) {
	if home, name := v.publishedUnnamedTypeHome(pkg, t); home != nil {
		return home, name
	}

	imports := slices.Clone(pkg.Imports())
	slices.SortFunc(imports, func(a, b *types.Package) int { return strings.Compare(a.Path(), b.Path()) })

	if pkg != v.pkg {
		imports = append([]*types.Package{pkg}, imports...)
	}

	for _, p := range imports {
		meta, ok := importPackageDirs[p.Path()]

		if !ok || !v.loadImportLiftRecords(p, meta) {
			continue
		}

		if name := declaredPublicCompositeLift(p, filepath.Clean(meta.Dir), t); name != "" {
			return p, name
		}
	}

	return nil, ""
}

// refuseMethodLiftMismatch stops the conversion of a value of type target to interfaceType when a method that both have names an
// unnamed struct or interface by two C# types.
func (v *Visitor) refuseMethodLiftMismatch(interfaceType, target types.Type) {
	iface, ok := interfaceType.Underlying().(*types.Interface)

	if !ok || v.pkg == nil {
		return
	}

	for i := range iface.NumMethods() {
		wanted := iface.Method(i)
		unnamed := unnamedTypesOf(wanted.Signature())

		if len(unnamed) == 0 {
			continue
		}

		object, _, _ := types.LookupFieldOrMethod(target, true, wanted.Pkg(), wanted.Name())
		has, ok := object.(*types.Func)

		if !ok || has.Pkg() == nil || wanted.Pkg() == nil || has.Pkg() == wanted.Pkg() {
			continue
		}

		for _, t := range unnamed {
			wantedPkg, wantedName := v.usedCompositeLift(wanted.Pkg(), t)
			hasPkg, hasName := v.usedCompositeLift(has.Pkg(), t)

			if wantedPkg == nil || hasPkg == nil || wantedPkg == hasPkg && wantedName == hasName {
				continue
			}

			keepAmbiguousImportedLift(ambiguousImportedLift{
				pkgPath:    v.pkg.Path(),
				signature:  t.String(),
				declarer:   has.Pkg().Path(),
				candidates: []string{wantedPkg.Path() + "." + wantedName, hasPkg.Path() + "." + hasName},
				position:   v.fset.Position(has.Pos()).String(),
				reason: fmt.Sprintf("package %s converts %s to %s, and their method %s names the unnamed type %s. Go calls it one type in both, "+
					"but %s and %s each declare a C# type of their own for it, so the method of one cannot stand for the method of the other. "+
					"Use a named type of a package that both import instead, as io.Closer for interface{Close() error}",
					v.pkg.Path(), types.TypeString(target, nil), types.TypeString(interfaceType, nil), wanted.Name(), t, wantedPkg.Path(), hasPkg.Path()),
			})

			return
		}
	}
}

// unnamedTypesOf lists the unnamed structs and interfaces, none of them empty, that signature spells.
func unnamedTypesOf(signature *types.Signature) (unnamed []types.Type) {
	var walk func(t types.Type, depth int)

	walk = func(t types.Type, depth int) {
		if t == nil || depth > 8 {
			return
		}

		switch x := types.Unalias(t).(type) {
		case *types.Struct:
			if !isEmptyStructType(x) {
				unnamed = append(unnamed, x)
			}
		case *types.Interface:
			if !x.Empty() {
				unnamed = append(unnamed, x)
			}
		case *types.Named:
			for i := range x.TypeArgs().Len() {
				walk(x.TypeArgs().At(i), depth+1)
			}
		case *types.Pointer:
			walk(x.Elem(), depth+1)
		case *types.Slice:
			walk(x.Elem(), depth+1)
		case *types.Array:
			walk(x.Elem(), depth+1)
		case *types.Map:
			walk(x.Key(), depth+1)
			walk(x.Elem(), depth+1)
		case *types.Chan:
			walk(x.Elem(), depth+1)
		case *types.Signature:
			for i := range x.Params().Len() {
				walk(x.Params().At(i).Type(), depth+1)
			}

			for i := range x.Results().Len() {
				walk(x.Results().At(i).Type(), depth+1)
			}
		}
	}

	walk(signature, 0)

	return unnamed
}

// proxyNameCollisions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The class that carries a pointer into a generic function under a constraint that does not mention its parameter
// (nonSelfConstraintProxy.go) is named from the element's name and the interface's, `itemжObjectᴾ`. `one[T api.Object]` and
// `two[T meta.Object]`, called with one *item, were two classes of one name (CS0102), and so were the pointers to two
// packages' Node under one Object. Where two such pairs of a package would meet, each name takes its package,
// `itemжapiꓸObjectᴾ`, and the record tells go2cs-gen the name; everywhere else it stays as it is.

package main

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// proxyPair is an element and a constraint that pointers to the element are passed under.
type proxyPair struct {
	elem  *types.TypeName
	iface *types.TypeName
}

// packageProxyPairs holds the pairs of the package being converted by the name their proxy has; set by resetPackageState.
var packageProxyPairs map[string]map[proxyPair]bool

func (pair proxyPair) name() string {
	elem := pair.elem.Name()

	// A local type is lifted under a name of its own.
	if pair.elem.Pkg() != nil && pair.elem.Parent() != pair.elem.Pkg().Scope() {
		elem = fmt.Sprintf("%s@%d", elem, pair.elem.Pos())
	}

	return elem + PointerPrefix + pair.iface.Name()
}

// collectProxyPairs reads the pairs off every instantiation in pkg. A pair whose constraint takes another route counts too:
// a name is longer then than it had to be.
func collectProxyPairs(pkg *packages.Package) map[string]map[proxyPair]bool {
	pairs := map[string]map[proxyPair]bool{}

	if pkg.TypesInfo == nil {
		return pairs
	}

	for ident, instance := range pkg.TypesInfo.Instances {
		function, isFunc := pkg.TypesInfo.Uses[ident].(*types.Func)

		if !isFunc {
			continue
		}

		typeParams := function.Origin().Signature().TypeParams()

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			pointer, isPointer := types.Unalias(instance.TypeArgs.At(i)).(*types.Pointer)

			if !isPointer {
				continue
			}

			elem, isNamed := types.Unalias(pointer.Elem()).(*types.Named)
			constraint, isNamedConstraint := types.Unalias(typeParams.At(i).Constraint()).(*types.Named)

			if !isNamed || !isNamedConstraint || constraint.Obj().Pkg() == nil {
				continue
			}

			if iface, isInterface := constraint.Underlying().(*types.Interface); !isInterface || iface.NumMethods() == 0 {
				continue
			}

			pair := proxyPair{elem.Origin().Obj(), constraint.Origin().Obj()}

			if pairs[pair.name()] == nil {
				pairs[pair.name()] = map[proxyPair]bool{}
			}

			pairs[pair.name()][pair] = true
		}
	}

	return pairs
}

// collidingProxyName answers the name, without its suffix, of the proxy for elem under iface where another pair of the package
// has the same, with elemName the C# name of elem; false where the plain name is the pair's alone.
func collidingProxyName(elem *types.TypeName, iface *types.TypeName, elemName string, pkg *types.Package) (string, bool) {
	pair := proxyPair{elem, iface}
	rivals := packageProxyPairs[pair.name()]

	if len(rivals) < 2 || !rivals[pair] {
		return "", false
	}

	// The package's name tells two packages apart, and its import path two of one name.
	qualified := func(object *types.TypeName, name string, of func(proxyPair) *types.TypeName) string {
		if object.Pkg() == nil || object.Pkg() == pkg {
			return name
		}

		for rival := range rivals {
			if other := of(rival).Pkg(); other != nil && other.Path() != object.Pkg().Path() && other.Name() == object.Pkg().Name() {
				return pathIdentifier(object.Pkg().Path()) + TypeAliasDot + name
			}
		}

		return getSanitizedIdentifier(object.Pkg().Name()) + TypeAliasDot + name
	}

	return qualified(elem, elemName, func(rival proxyPair) *types.TypeName { return rival.elem }) + PointerPrefix +
		qualified(iface, iface.Name(), func(rival proxyPair) *types.TypeName { return rival.iface }), true
}

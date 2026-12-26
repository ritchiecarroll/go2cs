// unitedInterfaceLifts.go - Gbtc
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
	"strings"
)

// One unnamed interface type can embed a named interface in one place and write its methods out in another:
// `[]interface{ mover }` and `[]interface{ M(any) }` are one type in Go. An embedded interface is a base of the C# lift,
// and a value goes to that base without a conversion, so the two spellings each had a lift, and a slice, a map or a func
// of one was never the other's: an assertion read false with no message, an assignment did not build (CS0266).
//
// A package that spells one interface with different embeds declares one lift with every spelling's embeds as its bases.

// unitedInterface is one such interface: the named interfaces its spellings embed, in the order they are met.
type unitedInterface struct {
	embeds []types.Type
}

// collectUnitedInterfaces records, before any file of this conversion is visited, every unnamed interface type its files spell
// with different embeds. It runs before collectPublicizedTypes, whose lifts take the bases recorded here.
//
// A spelling that embeds an interface declared in a function keeps the lift of its own: only that function's code has a
// name for the base. So does an interface production has lifted, in a conversion of the package's tests: its declaration
// is compiled, and has the bases of production's spelling alone.
func collectUnitedInterfaces(files []FileEntry, info *types.Info, pkg *types.Package) {
	declared := map[ast.Expr]bool{}

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		ast.Inspect(entry.file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.TypeSpec:
				if !node.Assign.IsValid() {
					declared[ast.Unparen(node.Type)] = true
				}
			case *ast.InterfaceType:
				iface, ok := info.TypeOf(node).(*types.Interface)

				if !ok || declared[node] || iface.Empty() || !iface.IsMethodSet() || mentionsTypeParam(iface, map[types.Type]bool{}) || productionLiftedInterface(iface) {
					return true
				}

				embeds, named := namedEmbedsOf(iface)

				if !named {
					return true
				}

				if spelled, seen := packageInterfaceSpellings.At(iface).(*unitedInterface); !seen {
					packageInterfaceSpellings.Set(iface, &unitedInterface{embeds})
				} else if !sameTypeSet(spelled.embeds, embeds) {
					for _, embed := range embeds {
						if !holdsType(spelled.embeds, embed) {
							spelled.embeds = append(spelled.embeds, embed)
						}
					}

					packageUnitedInterfaces.Set(iface, spelled)
				}
			}

			return true
		})
	}

	// The lift may be public, by its name or by a declaration that shows it, and C# has a public interface's bases public.
	packageUnitedInterfaces.Iterate(func(_ types.Type, value any) {
		for _, embed := range value.(*unitedInterface).embeds {
			collectSignatureTypes(embed, pkg)
		}
	})
}

// unitedInterfaceOf returns the record of an interface type its package spells with different embeds, or nil.
func unitedInterfaceOf(t types.Type) *unitedInterface {
	if t == nil {
		return nil
	}

	united, _ := packageUnitedInterfaces.At(t).(*unitedInterface)

	return united
}

// namedEmbedsOf returns the named interfaces iface embeds, through the unnamed ones it embeds, and whether a base clause at
// package level can name them all.
func namedEmbedsOf(iface *types.Interface) (embeds []types.Type, named bool) {
	for i := range iface.NumEmbeddeds() {
		switch embed := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Interface:
			inner, ok := namedEmbedsOf(embed)

			if !ok {
				return nil, false
			}

			embeds = append(embeds, inner...)
		case *types.Named:
			if mentionsLocalType(embed) {
				return nil, false
			}

			if methods, ok := embed.Underlying().(*types.Interface); ok && !methods.Empty() {
				embeds = append(embeds, embed)
			}
		default:
			return nil, false
		}
	}

	return embeds, true
}

// spellsNamedEmbeds reports whether a base clause at package level can name every interface this spelling embeds.
func spellsNamedEmbeds(iface *types.Interface) bool {
	_, named := namedEmbedsOf(iface)
	return named
}

// productionLiftedInterface reports whether the production conversion of the package whose tests are converted lifted iface.
func productionLiftedInterface(iface *types.Interface) bool {
	return lookupProductionDynamicTypeName(liftText(iface)) != ""
}

func holdsType(set []types.Type, t types.Type) bool {
	for _, known := range set {
		if types.Identical(known, t) {
			return true
		}
	}

	return false
}

func sameTypeSet(a, b []types.Type) bool {
	for _, t := range a {
		if !holdsType(b, t) {
			return false
		}
	}

	for _, t := range b {
		if !holdsType(a, t) {
			return false
		}
	}

	return true
}

// supplies reports whether a base of the united lift has the method.
func (united *unitedInterface) supplies(method string) bool {
	for _, embed := range united.embeds {
		if obj, _, _ := types.LookupFieldOrMethod(embed, false, nil, method); obj != nil {
			return true
		}

		// An unexported method is found by its package alone.
		if iface := embed.Underlying().(*types.Interface); !token.IsExported(method) {
			for i := range iface.NumMethods() {
				if iface.Method(i).Name() == method {
					return true
				}
			}
		}
	}

	return false
}

// writeUnitedMethods redeclares, as writeMergedEmbeddedMethods does for the embeds of one spelling, each method two bases of the
// united lift declare and the spelling being written neither declares nor redeclares: every lookup would be ambiguous.
func (v *Visitor) writeUnitedMethods(result *strings.Builder, iface *types.Interface, united *unitedInterface, indent string) {
	bases := types.NewInterfaceType(nil, united.embeds).Complete()

	for i := range iface.NumMethods() {
		method := iface.Method(i)
		own := interfaceMethodDeclarers(iface, iface, method.Name())

		if len(own) > 1 || len(own) == 1 && types.Identical(own[0], iface) || len(interfaceMethodDeclarers(bases, bases, method.Name())) < 2 {
			continue
		}

		signature := method.Signature()
		parameters, _ := v.generateParametersSignature(signature, false)

		result.WriteString(fmt.Sprintf("%s%s%snew %s %s(%s);%s", indent, goNameAttr(method.Name(), getSanitizedFunctionName(method.Name())), returnSigDimsAttribute(signature), v.generateResultSignature(signature), getSanitizedFunctionName(method.Name()), parameters, v.newline))
	}
}

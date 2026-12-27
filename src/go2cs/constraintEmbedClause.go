// constraintEmbedClause.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"strings"
)

// constraintEmbeds returns the interfaces that supply every method of an INLINE constraint that writes none of its own
// beside its type terms, in Go's order: `dec.Num[T]` for `[T interface{ dec.Types; dec.Num[T] }]`. The constraint's
// where clause then names those interfaces themselves (constraintEmbedClause), and the constraint is not lifted.
//
// The lift (liftTypeParamConstraints) is an interface of this package, and only the assembly that declares a type can
// implement an interface on it. A type set naming another package's types (`dec.D32`) had no type argument at all that
// met `where T : base_T<T>` (CS0315), while `dec.D32 : dec.Num<dec.D32>` is recorded where both are declared. The lift
// of a constraint that names its own parameter was also wrong in one package: `base_T<T> : Num<T>` leaves out what Num
// asks of its T (CS0314), and two declarations that write the same constraint lifted to two interfaces, so neither
// could be given the other's T.
//
// ok is false, and the lift stays, where the constraint writes a method itself (nothing else declares it), where two
// embeds supply one method (the lift re-declares it, and a bare call on T would be ambiguous, CS0121), where a term is a
// pointer (its clause is another arm's), and where the constraint neither names a type parameter nor has a type of
// another package as a term: that lift is shared by signature, and every type argument can implement it.
func constraintEmbeds(constraint types.Type, pkg *types.Package) (embeds []types.Type, ok bool) {
	iface, isInterface := types.Unalias(constraint).(*types.Interface)

	if !isInterface || iface.NumMethods() == 0 || interfaceHasPointerTerm(iface, 0) {
		return nil, false
	}

	terms := constraintTermTypes(iface)
	foreign := false

	for _, term := range terms {
		if named, isNamed := types.Unalias(term).(*types.Named); isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg() != pkg {
			foreign = true
		}
	}

	if len(terms) == 0 || !foreign && len(liftCapturedTypeParams(iface)) == 0 {
		return nil, false
	}

	supplied := map[string]bool{}
	var collect func(iface *types.Interface, depth int) bool

	collect = func(iface *types.Interface, depth int) bool {
		if iface.NumExplicitMethods() > 0 || depth > 16 {
			return false
		}

		for i := range iface.NumEmbeddeds() {
			embedded := iface.EmbeddedType(i)
			inner, isInterface := embedded.Underlying().(*types.Interface)

			if !isInterface || inner.NumMethods() == 0 {
				continue
			}

			if _, isLiteral := types.Unalias(embedded).(*types.Interface); isLiteral {
				if !collect(inner, depth+1) {
					return false
				}

				continue
			}

			for m := range inner.NumMethods() {
				if name := inner.Method(m).Id(); supplied[name] {
					return false
				} else {
					supplied[name] = true
				}
			}

			embeds = append(embeds, embedded)
		}

		return true
	}

	if !collect(iface, 0) {
		return nil, false
	}

	return embeds, len(embeds) > 0
}

// typeParamConstraintEmbeds is constraintEmbeds for a type parameter's constraint. A declaration of ANOTHER package that
// published a lift for the parameter was converted with the lift in its clause, and keeps it.
func (v *Visitor) typeParamConstraintEmbeds(typeParam *types.TypeParam) ([]types.Type, bool) {
	embeds, ok := constraintEmbeds(typeParam.Constraint(), typeParam.Obj().Pkg())

	if ok && typeParam.Obj().Pkg() != v.pkg && v.importedInlineConstraintLift(typeParam) != "" {
		return nil, false
	}

	return embeds, ok
}

// constraintEmbedClause spells the interfaces of constraintEmbeds for the where clause of the type parameter named name:
// `dec.Num<T>`, and `Shower<T>` for one that takes its implementer (constraintInterfaceTakesImplementer).
func (v *Visitor) constraintEmbedClause(embeds []types.Type, name string) string {
	names := make([]string, len(embeds))

	for i, embed := range embeds {
		names[i] = convertToCSTypeName(v.getAliasQualifiedTypeName(embed, false))

		if constraintInterfaceTakesImplementer(embed) {
			names[i] += "<" + name + ">"
		}
	}

	return strings.Join(names, ", ")
}

// constraintTermsNeedWitness reports whether the type set of tp's constraint, methods beside type terms, names a value type
// that no assembly can make implement the interface the methods are declared in: one of a package other than that
// interface's (arrow's `decimal.Num[T]` over decimal128.Num, or `arrow.Date32 | arrow.Date64` beside methods written in
// place). Such a parameter keeps no interface in its clause and calls its methods through a shape witness.
func constraintTermsNeedWitness(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || interfaceHasPointerTerm(iface, 0) {
		return false
	}

	for _, term := range constraintTermTypes(iface) {
		if named, ok := types.Unalias(term).(*types.Named); ok && valueNeedsWitness(named, tp) {
			return true
		}
	}

	return false
}

// constraintTermsAlone is a constraint's type set without its methods, `interface{ num.Day | ~int64 }`.
func constraintTermsAlone(constraint types.Type) types.Type {
	var terms []*types.Term

	for _, term := range constraintTerms(constraint.Underlying().(*types.Interface), 0) {
		terms = append(terms, types.NewTerm(term.tilde, term.typ))
	}

	return types.NewInterfaceType(nil, []types.Type{types.NewUnion(terms)}).Complete()
}

// valueNeedsWitness reports whether the value type named is declared in another package than an interface that supplies
// methods of tp's constraint, which its C# type then cannot implement.
func valueNeedsWitness(named *types.Named, tp *types.TypeParam) bool {
	if named.Obj().Pkg() == nil {
		return false
	}

	if constraint, ok := types.Unalias(tp.Constraint()).(*types.Named); ok {
		return constraint.Obj().Pkg() != named.Obj().Pkg()
	}

	embeds, ok := constraintEmbeds(tp.Constraint(), tp.Obj().Pkg())

	if !ok {
		return tp.Obj().Pkg() != named.Obj().Pkg()
	}

	for _, embed := range embeds {
		if embedded, ok := types.Unalias(embed).(*types.Named); ok && embedded.Obj().Pkg() != named.Obj().Pkg() {
			return true
		}
	}

	return false
}

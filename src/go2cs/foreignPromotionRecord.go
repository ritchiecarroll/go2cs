// foreignPromotionRecord.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The record of an UNEXPORTED method a type meets an interface with only by promotion from another package.
//
// Go qualifies an unexported method name by its package. grpc's `CallOption` declares `before` and `after`, and a client
// library supplies both by embedding grpc's own `EmptyCallOption`:
//
//	type retryOption struct {
//		grpc.EmptyCallOption
//		max int
//	}
//
// The converted method is internal to grpc's assembly, so go2cs-gen, writing retryOption's CallOption implementation in
// the client's assembly, neither sees it nor can name it. The converter knows the method and the embeds that lead to it,
// and writes one record for each beside the pair's own:
//
//	[assembly: GoForeignPromotion(typeof(retryOption), "before", "EmptyCallOption")]
//	[assembly: GoImplement<retryOption, grpc_package.CallOption>]
//
// go2cs-gen implements the member from that record: it follows the embeds to the value, or to the box for a method with a
// pointer receiver, and calls the method through .NET's UnsafeAccessor. The record names the type and the method alone,
// because Go selects one method for the name whatever the interface. Only a type converted to an interface with a method
// the names alone would get wrong is recorded (foreignUnexportedPromotions), so a package without one is written as
// before.

package main

import (
	"fmt"
	"go/types"
	"slices"
	"strings"
)

// foreignPromotionRecord is one such method: its Go name, the C# names of the embedded fields that lead to the type
// whose method it is, and whether its receiver is a pointer.
type foreignPromotionRecord struct {
	method          string
	path            string // joined by dots
	pointerReceiver bool
}

// recordForeignPromotions keeps the promotions of source, the type an implementation record names implementation. Called
// under packageLock.
func recordForeignPromotions(implementation string, source types.Type, promotions []foreignUnexportedPromotion) {
	key := foreignPromotionSource(implementation)

	for _, promotion := range promotions {
		if promotion.unreachable != nil || promotion.namesTypeParameter {
			continue
		}

		_, pointerReceiver := types.Unalias(promotion.promoted.Signature().Recv().Type()).(*types.Pointer)

		record := foreignPromotionRecord{
			method:          promotion.promoted.Name(),
			path:            strings.Join(embedPathNames(source, promotion.path), "."),
			pointerReceiver: pointerReceiver,
		}

		if !slices.Contains(foreignPromotionRecords[key], record) {
			foreignPromotionRecords[key] = append(foreignPromotionRecords[key], record)
		}
	}
}

// recordProxyPromotions keeps the promotions a pointer to element meets constraint with, for the constraint proxy whose
// record names element. Called under packageLock.
func (v *Visitor) recordProxyPromotions(element string, elemNamed, constraint *types.Named) {
	recordForeignPromotions(element, types.NewPointer(elemNamed), proxyUnexportedMethods(elemNamed, constraint, v.pkg))
}

// proxyUnexportedMethods is each unexported method of constraint that a pointer to elemNamed meets with a method of a
// package other than current, which writes the constraint proxy.
func proxyUnexportedMethods(elemNamed *types.Named, constraint types.Type, current *types.Package) []foreignUnexportedPromotion {
	source := types.NewPointer(elemNamed)
	promotions, _ := promotedForeignUnexportedMethods(source, constraint, current)

	// An element of another package has unexported methods of its own too (`*ast.Ident` under ast.Expr): the proxy is
	// written in this package's assembly, and reaches them the same way, along no embed.
	if iface, ok := constraint.Underlying().(*types.Interface); ok && elemNamed.Obj().Pkg() != current {
		for method := range iface.Methods() {
			object, index, _ := types.LookupFieldOrMethod(source, false, method.Pkg(), method.Name())

			if own, ok := object.(*types.Func); ok && !method.Exported() && len(index) == 1 {
				promotions = append(promotions, foreignUnexportedPromotion{
					promoted:           own,
					namesTypeParameter: mentionsTypeParam(own.Origin().Type(), map[types.Type]bool{}),
				})
			}
		}
	}

	return promotions
}

// foreignPromotionSource is the implementing type an implementation record names, without the pointer, and by its
// definition when it is generic: every instantiation reaches a promoted method along the same embeds.
func foreignPromotionSource(implementation string) string {
	if inner, ok := strings.CutPrefix(implementation, PointerPrefix+"<"); ok {
		implementation = strings.TrimSuffix(inner, ">")
	}

	base, arguments, generic := strings.Cut(implementation, "<")

	if !generic || strings.HasPrefix(implementation, openGenericImplementRecordPrefix) {
		return implementation
	}

	depth, commas := 0, 0

	for _, r := range strings.TrimSuffix(arguments, ">") {
		switch r {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--
		case ',':
			if depth == 0 {
				commas++
			}
		}
	}

	return openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", commas) + ">)"
}

// embedPathNames is the C# name of each embedded field path crosses from source, as its struct declares it.
func embedPathNames(source types.Type, path []int) []string {
	names := make([]string, 0, len(path))
	owner := source

	for _, index := range path {
		structType, ok := derefStructUnderlying(owner)

		if !ok || index >= structType.NumFields() {
			break
		}

		field := structType.Field(index)
		name := getCoreSanitizedIdentifier(field.Name())

		if fieldCollidesWithOwnerType(field.Name(), owner) {
			name = typeCollidingFieldName(name)
		}

		names = append(names, removeLeadingSanitizationMarker(name))
		owner = field.Type()
	}

	return names
}

// line is the record's assembly attribute, for the type the typeof argument implementation names.
func (record foreignPromotionRecord) line(implementation string) string {
	pointerReceiver := ""

	if record.pointerReceiver {
		pointerReceiver = ", PointerReceiver = true"
	}

	return fmt.Sprintf("[assembly: GoForeignPromotion(%s, \"%s\", \"%s\"%s)]", implementation, record.method, record.path, pointerReceiver)
}

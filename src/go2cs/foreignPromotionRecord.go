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
	"maps"
	"slices"
	"strings"
)

// foreignPromotionRecord is one such method: its Go name, the C# names of the embedded fields that lead to the type
// whose method it is, and whether its receiver is a pointer.
type foreignPromotionRecord struct {
	method          string
	path            string // joined by dots, and empty for a method of the type's own
	pointerReceiver bool
	forwarded       bool   // whether that type has the method by promotion itself, so its package's forwarder is called
	signature       string // the C# types of a signature that names that type's own parameters, each quoted; else empty
}

// recordForeignPromotions keeps the promotions of source, the type an implementation record names implementation. Called
// under packageLock.
//
// One it cannot write is reported as a warning: the adapter's method is a stub there. A conversion the source of the
// package itself makes that way is refused before any file is written, except of a type of the other package's own, whose
// pair that package can implement; only here is it known that it does not.
func (v *Visitor) recordForeignPromotions(implementation string, source types.Type, promotions []foreignUnexportedPromotion) {
	key := foreignPromotionSource(implementation)

	for _, promotion := range promotions {
		if promotion.unreachable != nil {
			v.warnForeignPromotionStub(key, source, promotion)
			continue
		}

		_, pointerReceiver := types.Unalias(promotion.promoted.Signature().Recv().Type()).(*types.Pointer)

		record := foreignPromotionRecord{
			method:          promotion.promoted.Name(),
			path:            strings.Join(embedPathNames(source, promotion.path), "."),
			pointerReceiver: pointerReceiver && !promotion.forwarded,
			forwarded:       promotion.forwarded,
			signature:       promotion.signature,
		}

		if !slices.Contains(foreignPromotionRecords[key], record) {
			foreignPromotionRecords[key] = append(foreignPromotionRecords[key], record)
		}
	}
}

// recordPromotedInterfaceMethods keeps the unexported methods declared, the struct the record of an embedded interface
// names implementation, has from that interface beside another package's of the same name.
func (v *Visitor) recordPromotedInterfaceMethods(implementation string, declared, embedded types.Type) {
	promotions := v.spellOpenSignatures(foreignUnexportedPromotions(selfInstantiatedType(declared), embedded, v.pkg))

	packageLock.Lock()
	defer packageLock.Unlock()

	v.recordForeignPromotions(implementation, declared, promotions)
}

// recordProxyPromotions keeps the unexported methods a pointer to element meets constraint with, for the constraint proxy
// whose record names element.
func (v *Visitor) recordProxyPromotions(element string, elemNamed, constraint *types.Named) {
	promotions := v.spellOpenSignatures(proxyUnexportedMethods(elemNamed, constraint, v.pkg))

	packageLock.Lock()
	defer packageLock.Unlock()

	v.recordForeignPromotions(element, types.NewPointer(elemNamed), promotions)
}

// proxyUnexportedMethods is each unexported method of constraint that a pointer to elemNamed meets with a method of a
// package other than current, which writes the constraint proxy. A proxy takes them all: it has no adapter's no-op for
// one whose body is empty.
func proxyUnexportedMethods(elemNamed *types.Named, constraint types.Type, current *types.Package) []foreignUnexportedPromotion {
	methods, _ := unexportedMethodsOfOthers(types.NewPointer(elemNamed), constraint, current)

	return methods
}

// foreignPromotionWarning is a method the adapter cannot call: the first of the files, by name, that needs it, or "" when
// no file was being converted, and the warning's text.
type foreignPromotionWarning struct {
	file, text string
	reported   bool
}

// warnForeignPromotionStub keeps, once for each type and method, a method of source's the adapter cannot call. Called
// under packageLock.
func (v *Visitor) warnForeignPromotionStub(key string, source types.Type, promotion foreignUnexportedPromotion) {
	fileName := ""

	if v.file != nil {
		fileName = v.file.Name()
	}

	key += "|" + promotion.promoted.Name()

	if warning, kept := foreignPromotionWarnings[key]; kept {
		if warning.file == "" || fileName != "" && fileName < warning.file {
			warning.file = fileName
		}

		return
	}

	foreignPromotionWarnings[key] = &foreignPromotionWarning{
		file: fileName,
		text: fmt.Sprintf("%s is converted to an interface whose unexported method %s is package %s's, and the adapter for it cannot call that method: a call through this conversion does nothing and answers a zero value. %s. Convert the value inside package %s instead",
			types.TypeString(source, types.RelativeTo(v.pkg)), promotion.promoted.Name(), promotion.promoted.Pkg().Path(), promotion.reason(v.pkg), promotion.promoted.Pkg().Path()),
	}
}

// reportForeignPromotionStubs writes each warning warnForeignPromotionStub kept, once, when the package's records are
// written.
func reportForeignPromotionStubs() {
	packageLock.Lock()
	defer packageLock.Unlock()

	for _, key := range slices.Sorted(maps.Keys(foreignPromotionWarnings)) {
		if warning := foreignPromotionWarnings[key]; !warning.reported {
			warning.reported = true
			reportWarningDiagnostic(warning.file, diagnosticForeignPromotionStub, warning.text)
		}
	}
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

	for i, r := range strings.TrimSuffix(arguments, ">") {
		if opensChannelArrow(arguments, i) {
			continue
		}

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

// spellOpenSignatures gives each promotion whose signature is open its C# text. It takes packageLock, as the naming of a type does, so
// it runs ahead of recordForeignPromotions.
func (v *Visitor) spellOpenSignatures(promotions []foreignUnexportedPromotion) []foreignUnexportedPromotion {
	for i := range promotions {
		promotions[i].signature = v.openSignatureText(promotions[i].open)
	}

	return promotions
}

// openSignatureText is the C# type of the result of an open signature and of each parameter, quoted and joined by commas; "" for nil.
func (v *Visitor) openSignatureText(open *types.Signature) string {
	if open == nil {
		return ""
	}

	spell := func(t types.Type) string {
		return convertToCSTypeName(v.getFullyQualifiedTypeName(t, false))
	}

	var results []string

	for result := range open.Results().Variables() {
		results = append(results, spell(result.Type()))
	}

	texts := []string{"void"}

	if len(results) == 1 {
		texts[0] = results[0]
	} else if len(results) > 1 {
		texts[0] = "(" + strings.Join(results, ", ") + ")"
	}

	for i := range open.Params().Len() {
		param := open.Params().At(i).Type()

		if tail, isSlice := param.(*types.Slice); isSlice && open.Variadic() && i == open.Params().Len()-1 {
			texts = append(texts, fmt.Sprintf("%s.variadic<%s>", RootNamespace, spell(tail.Elem())))
		} else {
			texts = append(texts, spell(param))
		}
	}

	return `"` + strings.Join(texts, `", "`) + `"`
}

// line is the record's assembly attribute, for the type the typeof argument implementation names.
func (record foreignPromotionRecord) line(implementation string) string {
	line := fmt.Sprintf("[assembly: GoForeignPromotion(%s, \"%s\"", implementation, record.method)

	if record.path != "" {
		line += fmt.Sprintf(", \"%s\"", record.path)
	}

	if record.pointerReceiver {
		line += ", PointerReceiver = true"
	}

	if record.forwarded {
		line += ", Forwarded = true"
	}

	if record.signature != "" {
		line += fmt.Sprintf(", Signature = new[] { %s }", record.signature)
	}

	return line + ")]"
}

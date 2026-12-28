// foreignUnnamedStruct.go - Gbtc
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
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// foreignUnnamedStructOwner returns the package whose assembly declares the C# type of targetType, an unnamed
// struct or a pointer to one, with that C# type's qualified name; nil where that is the assembly this conversion writes. The type
// is an import's lift, or, in a test project that references the package under test, the lift that package published. An internal
// test names the latter bare, and its record needs the class: the metadata file it lands in may be the external suite's.
func (v *Visitor) foreignUnnamedStructOwner(targetType types.Type, targetTypeName string) (owner *types.Package, typeName string) {
	elem := types.Unalias(targetType)

	if pointer, ok := elem.(*types.Pointer); ok {
		elem = types.Unalias(pointer.Elem())
	}

	st, ok := elem.(*types.Struct)

	if !ok || isEmptyStructType(st) {
		return nil, ""
	}

	if v.options.testWhiteboxReference && !v.options.testExternalVariant {
		if name := lookupProductionDynamicTypeName(liftSignature(st)); name != "" && name == targetTypeName {
			return v.pkg, "global::" + packageNamespace + "." + getSanitizedImport(v.options.testProductionName+PackageSuffix) + "." + name
		}
	}

	pkg, lift := v.importedStructLiftSource(st)

	if pkg == nil || v.isSameAssemblyPkg(pkg) {
		return nil, ""
	}

	// Where this package spells the type itself, `func(p *struct{ lib.Common; Year int })`, the type is among its lifts, under
	// the import's name if it took the import's. Under any other name it is this package's own.
	if v.isLocalImplType(elem) && v.liftedTypeMap[elem] != importedLiftCodeName(pkg, lift) {
		return nil, ""
	}

	return pkg, targetTypeName
}

// unnamedStructImplementsAtHome reports whether the package that declares the C# type of an unnamed struct made that type
// implement the interface itself, as it does for `var Shown = struct{ Namer }{…}`: a value then converts as it is.
func unnamedStructImplementsAtHome(owner *types.Package, interfaceType types.Type, targetTypeName, recordKeyInterfaceName string) bool {
	interfacePackage := owner.Name()

	if named, ok := types.Unalias(interfaceType).(*types.Named); ok && named.Obj().Pkg() != nil {
		interfacePackage = named.Obj().Pkg().Name()
	}

	key := implementRecordKey(owner.Name(), targetTypeName, recordKeyInterfaceName, interfacePackage)

	packageLock.Lock()
	defer packageLock.Unlock()

	return importedValueImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(owner, interfaceType, key)
}

// convertForeignUnnamedStruct converts a value of another assembly's unnamed struct, or a pointer to one, to an interface it
// implements through what it embeds:
//
//	type Doc struct{ Part *struct{ Common; Year string } } // package cl
//	var k Kinder = d.Part                                   // another package
//
// Neither assembly can make the C# type implement the interface, so the pair is recorded here and go2cs-gen writes an
// adapter in this assembly, `cl_Doc_PartжKinder`, as it does for a named type of another package.
func (v *Visitor) convertForeignUnnamedStruct(owner string, targetType types.Type, pointerTarget bool, interfaceTypeName, targetTypeName, exprResult string, promotions []foreignUnexportedPromotion) string {
	recordName, adapterRef := targetTypeName, valueAdapterTypeRef

	if pointerTarget {
		recordName, adapterRef = PointerPrefix+"<"+targetTypeName+">", adapterTypeRef
	}

	packageLock.Lock()

	if implementations, exists := interfaceImplementations[interfaceTypeName]; exists {
		implementations.Add(recordName)
	} else {
		interfaceImplementations[interfaceTypeName] = hashset.NewHashSet([]string{recordName})
	}

	v.recordForeignPromotions(recordName, targetType, promotions)

	if !pointerTarget {
		adapterClassImplementations.Add(interfaceTypeName + "|" + recordName)
	}

	packageLock.Unlock()

	// A call that has no expression asks for the record alone.
	if exprResult == "" {
		return ""
	}

	ordinal := v.closedAdapterOrdinalMarker(interfaceTypeName, recordName)
	reference := adapterRef(owner+"_"+targetTypeName[strings.LastIndex(targetTypeName, ".")+1:], interfaceTypeName, targetTypeName)

	if !pointerTarget {
		reference = v.testOwnedAdapterRef(reference, targetTypeName, interfaceTypeName)
	}

	return fmt.Sprintf("new %s%s(%s)", reference, ordinal, exprResult)
}

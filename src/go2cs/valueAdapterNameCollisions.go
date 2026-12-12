// valueAdapterNameCollisions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// The VALUE-adapter twin of adapterNameCollisions.go. A foreign value type converted to an interface takes the value
// adapter `<pkg>_<structSimple>ᴠ<ifaceSimple>`, and like the pointer form its INTERFACE side composes from the bare
// simple name. k8s.io/client-go's util/flowcontrol breaks it: it converts k8s.io/utils/clock's RealClock both to its
// own `Clock` (which embeds clock.PassiveClock) and to clock.Clock, recording both pairs locally because utils/clock's
// own records carry RealClock against WithTicker only, and both adapters composed `clock_RealClockᴠClock` (CS0102,
// CS0579, CS0111, CS8646).
//
// The rule is the pointer form's, COLLISION-CONDITIONAL: within a group of FOREIGN-struct value records that compose
// one name, a FOREIGN interface takes its package qualifier (`clock_RealClockᴠclock_Clock`) and a LOCAL one stays bare.
// A group with one member composes exactly what it did before, so a package with no collision cannot move. The
// authority is the same FINAL GoImplement line set go2cs-gen reads (captured beside the pointer pairs), and the
// generator computes the same groups over the same records (ImplementGenerator's valueAdapterNameGroups).
//
// Scope, stated: the foreign-STRUCT value arm only. A local named FUNC type's value adapter and an INTERFACE-sourced
// `<src>ᴠ<iface>` adapter compose bare on both sides as before; the struct-side collision of two same-named FOREIGN
// types (docs/KnownIssues.md, "Two packages' same-named types") is a different axis and is not changed here.
const (
	valueAdapterNameMarkerPrefix = "«VADAPTER:"
	valueAdapterNameMarkerSuffix = ":VADAPTER»"

	// valueRecordSuffix ends a plain value-form GoImplement record: no Pointer, Promoted or other argument.
	valueRecordSuffix = ">]"
)

// emittedForeignValueAdapterPairs holds the (structRef, interfaceRef) pairs of the plain value-form records whose
// struct is spelled through a FOREIGN package class — the records go2cs-gen realizes as `ᴠ` adapter classes. Captured
// with emittedPointerAdapterPairs from the same final lines; guarded by packageLock.
var emittedForeignValueAdapterPairs [][2]string

// foreignValueAdapterPairFromRecord returns the pair of a plain value-form record line whose struct is foreign, or
// ok=false for any other line. The struct must be spelled through a package class (`clock_package.RealClock`) that is
// not the local one: a local struct's value record realizes as a partial struct, never as an adapter class.
func foreignValueAdapterPairFromRecord(line string) ([2]string, bool) {
	inner, ok := strings.CutPrefix(strings.TrimSpace(line), "[assembly: GoImplement<")

	if !ok || !strings.HasSuffix(inner, valueRecordSuffix) {
		return [2]string{}, false
	}

	inner = strings.TrimSuffix(inner, valueRecordSuffix)

	// A generic struct or interface reference carries commas of its own; the foreign-struct arm this file serves
	// keeps generics out (the generator's generic value adapters are named from the definition), so leave them be.
	if strings.ContainsAny(inner, "<>") {
		return [2]string{}, false
	}

	structRef, interfaceRef, ok := strings.Cut(inner, ",")

	if !ok {
		return [2]string{}, false
	}

	structRef, interfaceRef = strings.TrimSpace(structRef), strings.TrimSpace(interfaceRef)
	qualifier, _ := splitAdapterStructReference(structRef)

	if !strings.HasSuffix(qualifier, PackageSuffix) || adapterStructQualifierIsLocal(qualifier) {
		return [2]string{}, false
	}

	return [2]string{structRef, interfaceRef}, true
}

// foreignValueAdapterGroupKey is the collision-grouping key of a value pair: the composed adapter name without any
// interface qualifier, `<pkg>_<Simple>ᴠ<ifaceSimple>` — the same composition valueAdapterTypeRef makes at a cast site
// and go2cs-gen makes from the symbols.
func foreignValueAdapterGroupKey(structRef, interfaceRef string) string {
	return adapterStructKey(structRef) + ValueAdapterInfix + adapterInterfaceSimpleName(interfaceRef)
}

// foreignValueAdapterCollisionSet returns the group keys MORE THAN ONE distinct interface maps to.
func foreignValueAdapterCollisionSet(pairs [][2]string) map[string]bool {
	groups := map[string]map[string]bool{}

	for _, pair := range pairs {
		key := foreignValueAdapterGroupKey(pair[0], pair[1])

		if groups[key] == nil {
			groups[key] = map[string]bool{}
		}

		groups[key][pair[1]] = true
	}

	colliding := map[string]bool{}

	for key, interfaces := range groups {
		if len(interfaces) > 1 {
			colliding[key] = true
		}
	}

	return colliding
}

// valueAdapterInterfacePrefix is the qualifier a colliding group's foreign interface takes: the interface package's
// CLASS name less its suffix, which is what go2cs-gen reads off the symbol (AdapterInterfacePrefix). The class is named
// through getSanitizedImport, so a package named for a C# keyword (`event`) is `event_package` and prefixes `event_`;
// getSanitizedIdentifier's `@event` would put an `@` inside the identifier (P3's read of ADAPTER-NAME-ROOTS).
func valueAdapterInterfacePrefix(packageName string) string {
	className := strings.TrimPrefix(getSanitizedImport(packageName+PackageSuffix), "@")
	return strings.TrimSuffix(className, PackageSuffix) + "_"
}

// valueAdapterNameMarker defers a foreign-struct value-adapter reference until the records are final. The payload
// carries the composed bare name and the qualifier the interface takes if its group collides — computed at the cast
// site from go/types, because the cast site's interface SPELLING is an import alias (`clk.Clock`) that names no
// package class. Hex-encoded for the reason adapterNameMarker gives.
func valueAdapterNameMarker(composedName, interfacePrefix string) string {
	payload := hex.EncodeToString([]byte(composedName + adapterNameMarkerSep + interfacePrefix))
	return valueAdapterNameMarkerPrefix + payload + valueAdapterNameMarkerSuffix
}

// resolveValueAdapterNameMarkers rewrites the deferred value-adapter markers once the records are final. A marker
// whose group does not collide — every package the corpus holds today — resolves to the composed name unchanged.
func resolveValueAdapterNameMarkers(outputFileNames []string) {
	packageLock.Lock()
	colliding := foreignValueAdapterCollisionSet(emittedForeignValueAdapterPairs)
	packageLock.Unlock()

	rewriteDeferredMarkers(outputFileNames, "value-adapter-name", valueAdapterNameMarkerPrefix, valueAdapterNameMarkerSuffix,
		func(fileName string, line int, payload string) (string, bool) {
			decoded, err := hex.DecodeString(payload)
			composedName, interfacePrefix, ok := strings.Cut(string(decoded), adapterNameMarkerSep)

			if err != nil || !ok {
				refuseMarkerPass(fmt.Sprintf("%s:%d", fileName, line), "a value-adapter-name marker's payload does not decode, so the cast it stands for names no adapter")
				return "", false
			}

			// The cast site composes the struct side through getSanitizedIdentifier, so a keyword-named package leads
			// with a verbatim `@` the record-derived group key does not carry; the identifier is the same either way.
			if !colliding[strings.TrimPrefix(composedName, "@")] || interfacePrefix == "" {
				return composedName, true
			}

			structPart, ifaceSimple, _ := strings.Cut(composedName, ValueAdapterInfix)
			return structPart + ValueAdapterInfix + interfacePrefix + ifaceSimple, true
		})
}

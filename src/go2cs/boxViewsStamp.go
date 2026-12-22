// boxViewsStamp.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// [GoBoxViews] on the package's own types whose boxes its compiled emission takes field views of.
//
// golib gives a box of T the per-box field-view slot from its first mint when T carries [GoBoxViews]
// (BoxShape<T>.Slotted); without it T flips at the first of() on any box of it, and the boxes minted before that
// keep the weak-table fallback for their lifetime. The rule (COORD, 2026-12-14): T declared in package P is stamped
// iff P's production emission calls of() on a box of T. A type only another package views stays on the lazy flip,
// since no conversion of P can see that use.
//
// A field view is spelled two ways. A generated ADDRESS property, `p.Ꮡf`, is `p.of(T.Ꮡf‿)` inside go2cs-gen's
// extension block, and its site records T with the type in hand (recordBoxViewType); so does a promoted read, whose
// property may walk the embeds' accessors, `ʗp.of(T.ᏑE)…`. A [GoFieldAccess] record alone is not a view: the field
// property a plain read or write binds is `ref ʗp.Value.f` on a managed box (P3's seat read, COORD 2026-12-14). A
// box-form site, `p.of(T.Ꮡf)`, is read from the emitted text after each file's visit: it
// is spelled by more than a dozen emitters, and several rewrite a site after building it (a promoted hop's owner, a
// chain's last hop), so the final text is the one place every such spelling meets. A site's type is OWN when it is unqualified or qualified by this
// package's own class (internal/trace spells `trace_package.gState`); a name that no stub declares - a `global using`
// alias of an imported type (runtime's `arraytype`), a type a hand-owned file declares - stamps nothing here.
//
// The stamp rides the type's existing <TypeAccessibility> stub in package_info.cs, beside its [GoValueClone] and
// [GoLocalName] stamps, so no line is added and no position moves. A type a hand-owned file declares has no stub,
// and its stamp is that file's own; GoBoxViewsAttribute allows multiple, so a hand stamp and a stub stamp on one
// type are harmless (the corpus guard asserts every viewed type carries one, and no stamp sits on a type nothing
// views). Test files and the never-compiled `.cs.auto` review siblings are not read: their of() calls never reach
// a production box.

import (
	"go/types"
	"regexp"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// GoBoxViewsStamp is the movable attribute prefix a stamped <TypeAccessibility> entry carries.
const GoBoxViewsStamp = "[GoBoxViews] "

// packageBoxViewTypes holds the emitted C# names of the types the package's compiled emission takes field views of,
// own-class qualified or bare. A lifted anonymous struct a file names before the file that declares it is visited
// is held as its deferred dynamic-type marker, and named by the stamp pass (boxViewTypeNames). Reset per package
// with the rest of the package state.
var packageBoxViewTypes = map[string]bool{}

// boxViewSite matches a box-form field-view site, `.of(<qualifier.>T.ᏑF)` or `.of(T<args>.ᏑF)`, or an element of an
// array or slice field, `.at(T.ᏑF, i)` (golib's `of(T.ᏑF).at(i)`), and captures the qualifier (with its trailing
// dot) and T, which may still be a dynamic-type marker: the scan reads a file's text before the post-barrier pass
// rewrites its markers (os/user's `Ꮡcache.of(cacheᴛ1.ᏑOnce)`, runtime's `.of(mheap_central.Ꮡmcentral)`).
var boxViewSite = regexp.MustCompile(`\.(?:of|at)\(\s*(?:global::)?((?:[\p{L}_@][\p{L}\p{N}_]*\.)*)([\p{L}_@][\p{L}\p{N}_]*|` +
	regexp.QuoteMeta(dynamicTypeMarkerPrefix) + `[0-9A-Fa-f]+` + regexp.QuoteMeta(dynamicTypeMarkerSuffix) + `)(?:<[^()]*?>)?\.Ꮡ`)

// boxViewComment strips a line comment, so a Go comment that quotes a site is not read as one.
var boxViewComment = regexp.MustCompile(`//[^\n]*`)

// recordBoxViewSites adds the own types whose boxes text takes field views of to packageBoxViewTypes. localClass
// is this package's class name, the one bare qualifier that still names an own type; a dotted qualifier is own only
// when it is the whole path to that class in namespace: crypto/ecdsa's class and crypto/internal/fips140/ecdsa's are
// both ecdsa_package, so the class name alone cannot tell them apart.
func recordBoxViewSites(text string, namespace string, localClass string) {
	ownPath := strings.ReplaceAll(namespace+"."+localClass, "@", "")

	for _, match := range boxViewSite.FindAllStringSubmatch(boxViewComment.ReplaceAllString(text, ""), -1) {
		if qualifier := strings.TrimSuffix(match[1], "."); qualifier != "" {
			if strings.Contains(qualifier, ".") {
				if strings.ReplaceAll(qualifier, "@", "") != ownPath {
					continue
				}
			} else if qualifier != localClass {
				continue
			}
		}

		packageLock.Lock()
		packageBoxViewTypes[match[2]] = true
		packageLock.Unlock()
	}
}

// recordBoxViewType adds T to packageBoxViewTypes when it is a struct type this package declares, for a field view
// the text scan cannot see: a generated address property (`p.Ꮡf`, fieldAddressProperty) is `p.of(T.Ꮡf‿)` inside
// go2cs-gen's extension block, and a promoted read's property may walk the embeds' accessors
// (recordPromotedFieldView). An alias is read through to the type it names, so runtime's `_type` (abi.Type) is
// foreign. A site a `.cs.auto` review sibling's visit records is stamped too (a slot nothing fills, at worst). A test
// file's visit records nothing; its views belong to the test assembly.
func (v *Visitor) recordBoxViewType(t types.Type) {
	if v.file == nil || strings.HasSuffix(v.file.Name(), "_test.go") {
		return
	}

	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.Obj().Pkg() != v.pkg {
		return
	}

	name := convertToCSTypeName(v.getFullyQualifiedTypeName(named, false))

	if end := strings.IndexByte(name, '<'); end >= 0 {
		name = name[:end]
	}

	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		name = name[dot+1:]
	}

	packageLock.Lock()
	packageBoxViewTypes[name] = true
	packageLock.Unlock()
}

// stubTypeName returns the type name a <TypeAccessibility> declaration (attribute prefix already stripped by
// typeAccessibilityKey) declares when it is a struct or class, without its type parameters; "" otherwise.
func stubTypeName(declaration string) string {
	for _, kind := range []string{"partial struct ", "partial class "} {
		if index := strings.Index(declaration, kind); index >= 0 {
			name := declaration[index+len(kind):]

			if end := strings.IndexAny(name, "< {"); end >= 0 {
				name = name[:end]
			}

			return name
		}
	}

	return ""
}

// stampBoxViews prefixes [GoBoxViews] to each struct or class entry whose type packageBoxViewTypes names. It only
// adds: an entry merged from an existing file (a -tests variant over the production package_info.cs) keeps the
// stamp it was written with, and an unstamped twin of a stamped entry is dropped so the section never declares a
// type twice.
func stampBoxViews(lines hashset.HashSet[string]) hashset.HashSet[string] {
	if len(packageBoxViewTypes) == 0 && !hasStampedLine(lines) {
		return lines
	}

	viewed := boxViewTypeNames()
	stamped := hashset.HashSet[string]{}

	for _, line := range lines.Keys() {
		if !strings.Contains(line, GoBoxViewsStamp) && viewed[stubTypeName(typeAccessibilityKey(line))] {
			line = GoBoxViewsStamp + line
		}

		stamped.Add(line)
	}

	for _, line := range stamped.Keys() {
		if strings.HasPrefix(line, GoBoxViewsStamp) {
			stamped.Remove(strings.TrimPrefix(line, GoBoxViewsStamp))
		}
	}

	return stamped
}

// boxViewTypeNames answers packageBoxViewTypes with each dynamic-type marker named by the lift registries, which are
// complete by the time package_info.cs is written. A marker no registry names is left out: the marker pass has
// already reported it, and the file that holds it does not compile.
func boxViewTypeNames() map[string]bool {
	names := make(map[string]bool, len(packageBoxViewTypes))

	for name := range packageBoxViewTypes {
		if strings.HasPrefix(name, dynamicTypeMarkerPrefix) {
			resolved, unresolved := resolvedDynamicTypeText(name)

			if len(unresolved) > 0 {
				continue
			}

			name = resolved
		}

		names[name] = true
	}

	return names
}

func hasStampedLine(lines hashset.HashSet[string]) bool {
	for _, line := range lines.Keys() {
		if strings.Contains(line, GoBoxViewsStamp) {
			return true
		}
	}

	return false
}

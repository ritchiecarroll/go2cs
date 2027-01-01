// typeParamNamedLikeMethod.go - Gbtc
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
	"unicode"
	"unicode/utf8"
)

// Go keeps the methods of an interface and its type parameters apart: `type I[T any] interface{ T() T }` is valid. C#
// declares a type parameter among the members of the type, so `interface I<T> { T T(); }` is CS0102 ("already contains a
// definition for 'T'"). A parameter is spelled only inside the declaration that binds it, and a method at every call, so
// the PARAMETER takes the Δ marker, `interface I<ΔT> { ΔT T(); }`. A struct's field named like a parameter takes the marker
// itself (fieldCollidesWithTypeParam).
//
// An inherited method counts as well: go2cs-gen declares every method of the interface again in the shells it writes, over
// the parameters this declaration has. So do the shape witnesses, each of which declares them as static members.

// typeParamsNamedLikeMethods is the C# names in list, a declaration's `<K, V>`, that are also methods of the interface type.
func typeParamsNamedLikeMethods(list string, interfaceType types.Type) map[string]bool {
	if list == "" || interfaceType == nil {
		return nil
	}

	iface, ok := interfaceType.Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	var shadowed map[string]bool

	for name := range strings.SplitSeq(strings.Trim(list, "<>"), ",") {
		name = strings.TrimSpace(name)

		for method := range iface.Methods() {
			if getSanitizedFunctionName(method.Name()) == name {
				if shadowed == nil {
					shadowed = map[string]bool{}
				}

				shadowed[name] = true
			}
		}
	}

	return shadowed
}

// renameTypeParams gives each type parameter in names the Δ marker wherever the C# declaration spells it. The same word is a
// method before `(`, a type before `<`, and a member or a package beside a `.`. Comments and strings hold Go's names.
func renameTypeParams(declaration string, names map[string]bool) string {
	if len(names) == 0 {
		return declaration
	}

	isNameRune := func(r rune) bool { return r == '_' || r == '@' || unicode.IsLetter(r) || unicode.IsDigit(r) }

	// The length of the comment or the string that starts here, or 0.
	skipped := func(text string) int {
		end, from := "", 0

		switch {
		case strings.HasPrefix(text, "//"):
			end, from = "\n", 2
		case strings.HasPrefix(text, "/*"):
			end, from = "*/", 2
		case text[0] == '"':
			for i := 1; i < len(text); i++ {
				if text[i] == '\\' {
					i++
				} else if text[i] == '"' {
					return i + 1
				}
			}

			return len(text)
		default:
			return 0
		}

		if i := strings.Index(text[from:], end); i >= 0 {
			return from + i + len(end)
		}

		return len(text)
	}

	result := strings.Builder{}

	for i := 0; i < len(declaration); {
		if n := skipped(declaration[i:]); n > 0 {
			result.WriteString(declaration[i : i+n])
			i += n
			continue
		}

		start := i

		for i < len(declaration) {
			r, size := utf8.DecodeRuneInString(declaration[i:])

			if !isNameRune(r) {
				break
			}

			i += size
		}

		if i == start {
			_, size := utf8.DecodeRuneInString(declaration[i:])
			result.WriteString(declaration[i : i+size])
			i += size
			continue
		}

		name := declaration[start:i]

		if names[name] && (start == 0 || !strings.ContainsRune(".:", rune(declaration[start-1]))) && (i == len(declaration) || !strings.ContainsRune("(<.", rune(declaration[i]))) {
			name = ShadowVarMarker + strings.TrimPrefix(name, "@")
		}

		result.WriteString(name)
	}

	return result.String()
}

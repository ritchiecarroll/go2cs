// productionPublicLifts.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

// productionPublicLiftSignatures holds the signatures of the unnamed types whose lift the production conversion
// published and declared public. A -tests conversion may then take that lift where a public type is asked for, as
// liftDeclaredPublic lets one pass take its own. Without it, the literal in a package variable of a test file,
//
//	var req = Request{Acting: struct{ Token string }{"a"}}
//
// made a type of its own, which Request.Acting does not accept (CS1503; golang.org/x/oauth2's stsexchange). Guarded by
// packageLock; reset per variant by resetPackageState.
var productionPublicLiftSignatures map[string]bool

// seedProductionPublicLifts reads productionPublicLiftSignatures from the production package_info.cs, the file
// seedProductionDynamicTypeLifts takes the names from.
func seedProductionPublicLifts(productionInfoPath string) {
	published, err := parseDynamicTypeLifts(productionInfoPath)

	if err != nil || len(published) == 0 {
		return
	}

	content, err := os.ReadFile(productionInfoPath)

	if err != nil {
		return
	}

	public := map[string]bool{}

	for line := range strings.Lines(string(content)) {
		if match := publicLiftRecordPattern.FindStringSubmatch(line); match != nil {
			public[match[1]] = true
		}
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	productionPublicLiftSignatures = map[string]bool{}

	for _, entry := range published {
		if public[entry[1]] {
			productionPublicLiftSignatures[entry[0]] = true
		}
	}
}

// productionLiftFitsLiteral reports whether production's lift of the unnamed type t, whose signature is given, may stand at a
// package-level site of a test file: it is declared public, or no exported declaration of the test files names t, so that
// nothing public is declared over an internal type (CS0052).
func (v *Visitor) productionLiftFitsLiteral(name, signature string, t types.Type) bool {
	packageLock.Lock()
	public := slices.ContainsFunc(liftTexts(signature), func(text string) bool { return productionPublicLiftSignatures[text] })
	packageLock.Unlock()

	return public || v.liftMayBeInternal(name, t)
}

// liftMayBeInternal reports whether the member that a lift's name stands for (`<container>_<member>`) may be of an internal
// type: no public declaration of the package, or of its test files, names the unnamed type t. The exported field of an unnamed
// struct in a package variable's literal is the exception,
//
//	var entries = []entry{{"nested", struct{ A struct{ X int } }{}}}
//
// since the literal's own type is public whoever names it (generatedTypeScope), and so its field must be (CS0052).
func (v *Visitor) liftMayBeInternal(name string, t types.Type) bool {
	return !memberOfPublicLiteralType(name) && (noPublicMemberNames(t) || v.noTestDeclarationNames(t))
}

// memberOfPublicLiteralType reports whether name is a member's lift in the type of an unnamed literal that is declared public.
func memberOfPublicLiteralType(name string) bool {
	if _, isLiteral := anonymousLiftResidue(strings.TrimPrefix(name, ShadowVarMarker)); !isLiteral {
		return false
	}

	container := strings.LastIndexByte(name, '_')

	return container > 0 && generatedTypeScope(name[:container]) == "public"
}

// testMemberAnonTypes holds publicMemberAnonTypes over the test files of the last package asked for.
var testMemberAnonTypes struct {
	pkg   *types.Package
	types *typeutil.Map
}

// noTestDeclarationNames reports, in a -tests conversion, that no exported declaration of the test files names the unnamed type
// t, so a lift of t may be internal wherever it is used. noPublicMemberNames answers the same for a package's own conversion
// and knows nothing here: without this, a struct first written as a call's argument in one test file and then as an exported
// field of an unexported struct in another was two C# types (CS1503, github.com/rs/zerolog's fixtures_test.go).
func (v *Visitor) noTestDeclarationNames(t types.Type) bool {
	if v.pkg == nil || !v.options.convertsTests() || mentionsTypeParam(t, map[types.Type]bool{}) || mentionsLocalType(t) {
		return false
	}

	packageLock.Lock()
	named, known := testMemberAnonTypes.types, packagePublicMemberAnonTypes != nil

	if testMemberAnonTypes.pkg != v.pkg {
		named = nil
	}

	packageLock.Unlock()

	if known {
		return false // the package's own conversion: noPublicMemberNames has answered
	}

	if named == nil {
		named, _ = publicMemberAnonTypes(v.pkg, func(obj types.Object) bool { return isTestFileObject(v.fset, obj) })

		packageLock.Lock()
		testMemberAnonTypes.pkg, testMemberAnonTypes.types = v.pkg, named
		packageLock.Unlock()
	}

	return named.At(t) == nil
}

// convertsTests reports whether this is a -tests conversion's pass over test files, of either variant and under any model.
func (o Options) convertsTests() bool {
	return o.testExternalVariant || o.testPackagePath != "" || o.testPackageName != "" || o.testProductionPath != "" || o.testProductionName != ""
}

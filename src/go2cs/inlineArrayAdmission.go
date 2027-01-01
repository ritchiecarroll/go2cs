// inlineArrayAdmission.go - Gbtc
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
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// INLINE-ARRAY ADMISSION (I0; docs/phase4/DESIGN-array-value-storage.md, 7.7 and 7.7.6)
//
// Which struct types of a package hold their Go arrays INLINE (the go.arrays family) rather than as golib's array<T>
// reference, so a struct read from native memory, or reinterpreted through unsafe.Pointer, is Go's bytes. Ruled by COORD
// on 2026-11-13 (04:00Z, on C1's census in 7.7.6), on four conditions:
//
//  1. CLOSURE. A struct is admitted when its declaring package's NON-TEST files convert it whole through unsafe.Pointer
//     ((*X)(p) with p an unsafe.Pointer, or unsafe.Pointer(e) with e a *X), together with every struct type it holds BY
//     VALUE (fields and array elements, at any depth), plain nested structs included: the layout gate needs a managed
//     layout table at every level (C1's review, N4). Every type in the closure must pass 7.7's declaration-local rules:
//     unmanaged once its arrays are inline, no array over 4096 bytes or 4096 elements, no struct over 4096 bytes.
//  2. PAIR RULE. A reinterpret chain (*T)(unsafe.Pointer(e)), e a *X, whose two sides both hold arrays must agree on
//     admission. FORCED, a disagreement is a convert-time ERROR naming both types (GO2CS2010). Under the AUTOMATIC rule
//     the admitted side is kept out with its partner instead, warning GO2CS2009 (COORD 2026-11-14 13:56Z: x/sys's
//     sockaddr decode); only a pair whose admitted side another package lays out is still refused.
//  3. STAMP. The decision is recorded in package_info.cs, and a -tests conversion reads it (inlineArrayStamp.go).
//  4. OVERRIDE. -inline-arrays=<patterns> forces a package ON with the declaration-local population (every struct the
//     package declares or spells that holds an array), and "-<pattern>" turns auto OFF. std stays out either way.
//     "<import path>#<TypeName>" SEEDS one type instead (COORD ruling C, 2026-11-17 12:14Z): the package selects that
//     type as if it converted it whole through unsafe.Pointer, under the automatic rule, so its closure, the caps, the
//     faces check and GO2CS2009 apply exactly as to any other seed. It exists for a type an IMPORTER converts whole
//     and passes back by value: modernc.org/libc's largeInteger, which sqlite/lib admits and libc never converts.
//
// A type the rule SELECTS (converted whole, or forced) that a cap keeps out stays exactly as today and is reported by a
// WARNING naming the type, the field and the cap (GO2CS2009; COORD 2026-11-13 05:20Z). So is a type whose closure
// reaches a struct declared in another package, which this package's emission cannot lay out, and, under the automatic
// rule, one whose array fields the package uses through a face an inline array cannot spell (inlineArrayFaces.go;
// COORD 2026-11-13 06:50Z).

const (
	inlineArrayMaxBytes    = 4096 // per array (7.7.1, ruling 3)
	inlineArrayMaxElements = 4096 // the family's longest member
	inlineStructMaxBytes   = 4096 // per struct, at every level
)

// inlineArrayAdmission is one package's decision. A nil *inlineArrayAdmission admits nothing.
type inlineArrayAdmission struct {
	pkgPath  string
	forced   bool
	seeded   []string              // the -inline-arrays seeds this package declares, sorted (its GoInlineArraySeed records)
	admitted map[string]bool       // inlineTypeKey -> admitted
	keyOrder []string              // admitted keys, sorted
	holding  int                   // admitted types that hold an array at any depth
	holds    map[string]bool       // admitted key -> holds an array at any depth
	types    map[string]types.Type // admitted key -> its type
	blocked  map[string]string     // a selected seed kept out -> why
	foreign  int                   // reinterpret pairs reaching a struct of another package whose record cannot be read: counted, not judged
	pkg      *types.Package
	spelled  map[string]bool
	members  map[string][]string // a selected seed -> its closure's keys
	asked    []types.Type        // the array-holding structs of other packages this one converts whole (inlineArrayImporterSeed.go)
	mixed    []inlineReinterpretPair
	warnings []inlineAdmissionDiagnostic
	refusals []inlineAdmissionDiagnostic

	options        Options                      // where an imported package's record is read from
	foreignStamps  map[string]*inlineArrayStamp // import path -> its record (nil: unreadable)
	foreignUnnamed map[string]foreignAnswer     // a struct's type string -> what its package's record says
}

// inlineAdmissionDiagnostic is one GO2CS2009 warning or GO2CS2010 refusal, at its source position.
type inlineAdmissionDiagnostic struct {
	position token.Position
	text     string
}

// packageInlineAdmission is the package being converted's decision; resetPackageState clears it.
var packageInlineAdmission *inlineArrayAdmission

// admits reports whether t's struct type is held with inline arrays.
func (a *inlineArrayAdmission) admits(t types.Type) bool {
	if a == nil || len(a.admitted) == 0 {
		return false
	}

	key, ok := inlineTypeKey(t)
	return ok && a.admitted[key]
}

// typeOf returns the struct type an admitted key names.
func (a *inlineArrayAdmission) typeOf(key string) (*types.Struct, bool) {
	if a == nil || !a.admitted[key] {
		return nil, false
	}

	st, ok := a.types[key].Underlying().(*types.Struct)
	return st, ok
}

// inlineTypeKey keys a struct type: a named type by its package path and name (and type arguments), an anonymous struct
// type by its type string, which is how go2cs lifts it into the package that spells it.
func inlineTypeKey(t types.Type) (string, bool) {
	t = types.Unalias(t)

	if named, ok := t.(*types.Named); ok {
		if _, isStruct := named.Underlying().(*types.Struct); !isStruct || named.Obj().Pkg() == nil {
			return "", false
		}

		if named.TypeArgs().Len() > 0 {
			return types.TypeString(named, nil), true
		}

		return named.Obj().Pkg().Path() + "." + named.Obj().Name(), true
	}

	if _, ok := t.(*types.Struct); ok {
		return "anon:" + types.TypeString(t, nil), true
	}

	return "", false
}

// inlineArrayOverride is the parsed -inline-arrays value.
type inlineArrayOverride struct {
	force []string            // patterns forced ON
	wide  []string            // patterns whose automatic rule is the wide one ("+<pattern>")
	off   []string            // patterns with auto OFF ("-<pattern>")
	seeds map[string][]string // import path -> the type names seeded in it ("<path>#<TypeName>")
}

// seedsFor returns the type names seeded in the package pkgPath.
func (o inlineArrayOverride) seedsFor(pkgPath string) []string {
	return o.seeds[pkgPath]
}

// parseInlineArrayOverride parses -inline-arrays: a comma-separated list of import-path patterns, each an exact path or
// a "/..." prefix or "..." for every package, a leading "-" turning auto off for the pattern and a leading "+" selecting the wide
// automatic rule instead of forcing it on, or a "<path>#<TypeName>"
// seed of one type in one package (an exact path; a seed admits, so it takes no "-").
func parseInlineArrayOverride(value string) (inlineArrayOverride, error) {
	var override inlineArrayOverride

	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)

		if entry == "" {
			continue
		}

		if path, name, isSeed := strings.Cut(entry, "#"); isSeed {
			if path == "" || strings.HasPrefix(path, "-") || strings.HasPrefix(path, "+") || strings.HasSuffix(path, "/...") || strings.ContainsAny(path, " \t") || !token.IsIdentifier(name) {
				return inlineArrayOverride{}, fmt.Errorf("-inline-arrays: %q is not a <import path>#<TypeName> seed", entry)
			}

			if override.seeds == nil {
				override.seeds = map[string][]string{}
			}

			if !slices.Contains(override.seeds[path], name) {
				override.seeds[path] = append(override.seeds[path], name)
				slices.Sort(override.seeds[path])
			}

			continue
		}

		off := strings.HasPrefix(entry, "-")
		wide := strings.HasPrefix(entry, "+")
		pattern := entry

		if off || wide {
			pattern = entry[1:]
		}

		if pattern == "" || strings.ContainsAny(pattern, " \t") {
			return inlineArrayOverride{}, fmt.Errorf("-inline-arrays: %q is not an import-path pattern", entry)
		}

		switch {
		case off:
			override.off = append(override.off, pattern)
		case wide:
			override.wide = append(override.wide, pattern)
		default:
			override.force = append(override.force, pattern)
		}
	}

	return override, nil
}

// matchesImportPattern reports whether importPath matches pattern: equal, under it for a "/..." pattern, or any for "...".
func matchesImportPattern(pattern, importPath string) bool {
	if prefix, ok := strings.CutSuffix(pattern, "/..."); ok {
		return importPath == prefix || strings.HasPrefix(importPath, prefix+"/")
	}

	return pattern == importPath || pattern == "..."
}

func (o inlineArrayOverride) matches(patterns []string, importPath string) bool {
	for _, pattern := range patterns {
		if matchesImportPattern(pattern, importPath) {
			return true
		}
	}

	return false
}

// inlineArraysExcluded reports the packages I0 never admits: std (a -stdlib run, or a package under GOROOT/src).
func inlineArraysExcluded(pkgDir string, options Options) bool {
	if options.convertStdLib {
		return true
	}

	return pkgDir != "" && options.goRoot != "" && isPathUnder(pkgDir, filepath.Join(options.goRoot, "src"))
}

// computeInlineArrayAdmission decides the package's admitted set from its NON-TEST files. It reports nothing; the caller
// reports the warnings and refuses on a mixed pair (reportInlineArrayAdmission).
func computeInlineArrayAdmission(files []*ast.File, fset *token.FileSet, pkg *types.Package, info *types.Info, pkgDir string, options Options) *inlineArrayAdmission {
	if pkg == nil || info == nil || inlineArraysExcluded(pkgDir, options) || options.inlineArrays.matches(options.inlineArrays.off, pkg.Path()) {
		return nil
	}

	a := &inlineArrayAdmission{pkgPath: pkg.Path(), forced: options.inlineArrays.matches(options.inlineArrays.force, pkg.Path()), admitted: map[string]bool{}, holds: map[string]bool{}, blocked: map[string]string{}, members: map[string][]string{}, options: options}
	sizes := types.SizesFor("gc", "amd64")

	if parts := strings.Split(options.targetPlatform, "/"); len(parts) == 2 {
		if s := types.SizesFor("gc", parts[1]); s != nil {
			sizes = s
		}
	}

	// The -inline-arrays seeds this package declares (a name the package does not declare selects nothing: libc declares
	// largeInteger only on windows, and one flag serves every target).
	seedNames := options.inlineArrays.seedsFor(pkg.Path())

	// The SELECTED types: each a seed whose by-value closure must be inline, with the position that selected it.
	type selection struct {
		t      types.Type
		pos    token.Pos
		seeded bool // an -inline-arrays or importer seed (OVERRIDE): admitted even when its closure holds no array
	}

	var seeds []selection
	var pairs []inlineReinterpretPair

	// Every anonymous struct type the package's own non-test files spell, by type string.
	spelled := map[string]bool{}

	// The first use of each struct's array fields that an inline array cannot spell (inlineArrayFaces.go).
	faces := map[string]string{}
	wide := options.inlineArrays.matches(options.inlineArrays.wide, pkg.Path())

	for _, file := range files {
		if strings.HasSuffix(strings.ToLower(fset.Position(file.Pos()).Filename), "_test.go") {
			continue
		}

		collectUnspelledFaces(file, fset, info, wide, faces)

		// A struct type expression that is a type spec's own body is the named type, counted once by its name.
		specBodies := map[ast.Expr]bool{}

		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				specBodies[spec.Type] = true
			}

			if structType, ok := n.(*ast.StructType); ok {
				if st, ok := info.TypeOf(structType).(*types.Struct); ok {
					spelled[types.TypeString(st, nil)] = true
				}
			}

			return true
		})

		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.StructType:
				if a.forced && !specBodies[node] {
					if st, ok := info.TypeOf(node).(*types.Struct); ok && structHoldsArray(st, 0) {
						seeds = append(seeds, selection{st, node.Pos(), false})
					}
				}
			case *ast.TypeSpec:
				if a.forced {
					if obj, ok := info.Defs[node.Name].(*types.TypeName); ok && obj.Pkg() == pkg {
						if st, ok := obj.Type().Underlying().(*types.Struct); ok && structHoldsArray(st, 0) && node.TypeParams == nil {
							seeds = append(seeds, selection{obj.Type(), node.Pos(), false})
						}
					}
				} else if slices.Contains(seedNames, node.Name.Name) {
					// A -inline-arrays seed: selected as a whole-struct conversion would select it (OVERRIDE, above).
					if obj, ok := info.Defs[node.Name].(*types.TypeName); ok && obj.Pkg() == pkg && obj.Parent() == pkg.Scope() && node.TypeParams == nil {
						if _, ok := obj.Type().Underlying().(*types.Struct); ok {
							seeds = append(seeds, selection{obj.Type(), node.Pos(), true})

							if !slices.Contains(a.seeded, obj.Name()) {
								a.seeded = append(a.seeded, obj.Name())
							}
						}
					}
				}
			case *ast.CallExpr:
				target, pair, ok := unsafePointerConversion(node, info)

				if ok && !holdsTypeParameter(target, 0) {
					seeds = append(seeds, selection{target, node.Pos(), false})
				}

				if pair != nil {
					pairs = append(pairs, *pair)
				}
			}

			return true
		})
	}

	// A defined type over a named struct (`type GUID windows.GUID`) is laid out by go2cs-gen as a wrapper of its base,
	// forwarding the base's fields, so its layout IS the base's: it is held inline exactly when its base is, and never on
	// its own (go-winio's pkg/guid, COORD 2026-11-15 01:19Z). A face its uses spell against it is a face on the base's
	// layout, so a local base answers for it; a foreign base is that package's decision, read from its record.
	definedOver := definedOverNamedStructs(files, fset, pkg, info)

	for changed := true; changed; {
		changed = false

		for key, over := range definedOver {
			baseKey, _ := inlineTypeKey(over.base)

			if face, found := faces[key]; found && over.base.Obj().Pkg() == pkg {
				if _, has := faces[baseKey]; !has {
					faces[baseKey] = face
					changed = true
				}
			}
		}
	}

	// A reinterpret of a defined type reinterprets its base's layout: the seed is the base.
	for i, seed := range seeds {
		seedKey, _ := inlineTypeKey(seed.t)

		for over, seen := definedOver[seedKey], 0; over != nil && seen < len(definedOver); over, seen = definedOver[mustTypeKey(over.base)], seen+1 {
			seeds[i].t = over.base
		}
	}

	// Every struct type in each seed's closure, and whether the closure is admissible as a whole.
	candidates := map[string]types.Type{}
	blockedBy := map[string]string{} // key -> why it stays out

	for _, seed := range seeds {
		var closure []types.Type
		byValueStructs(seed.t, 0, map[string]bool{}, func(t types.Type) { closure = append(closure, t) })

		// A seed may be an array of structs (unsafe.Pointer(&a), a [N]S): its closure is its elements' structs.
		seedKey, ok := inlineTypeKey(seed.t)

		if !ok {
			seedKey = "value:" + types.TypeString(seed.t, nil)
		}

		if len(closure) == 0 {
			continue
		}

		// A seed declared in another package is that package's decision: its own conversion of it admits it there, or, in a
		// -recurse run, this one's asking for it.
		if !inlineTypeIsLocal(closure[0], pkg, spelled) {
			if st, isStruct := closure[0].Underlying().(*types.Struct); isStruct && structHoldsArray(st, 0) && inlineUnmanaged(st, 0) {
				a.asked = append(a.asked, closure[0])
			}

			continue
		}

		// A closure holding no array needs no inline storage: the struct is laid out as Go's already. A SEED is admitted
		// all the same: it exists so that this package's lift of the type agrees with an importer that admits it (an
		// array-free struct held by an admitted one is admitted with it there), and an array-free struct's admitted
		// layout is Go's, so admitting it changes no field.
		holdsAny := seed.seeded

		for _, member := range closure {
			if st, isStruct := member.Underlying().(*types.Struct); isStruct && structHoldsArray(st, 0) {
				holdsAny = true
				break
			}
		}

		if !holdsAny {
			continue
		}

		reason := ""

		for _, member := range closure {
			key, _ := inlineTypeKey(member)
			candidates[key] = member
			a.members[seedKey] = append(a.members[seedKey], key)

			if why := inlineDeclarationRule(member, pkg, spelled, sizes); why != "" && reason == "" {
				reason = why
			}

			if why := inlineArrayEmbedded(member); why != "" && reason == "" && !a.forced {
				reason = why
			}

			// Under the automatic rule a face an inline array cannot spell keeps the seed out (forced: a compile error).
			if face, found := faces[key]; found && reason == "" && !a.forced {
				reason = face
			}
		}

		if reason != "" {
			if _, seen := blockedBy[seedKey]; !seen {
				blockedBy[seedKey] = reason
				a.blocked[seedKey] = reason

				// GO2CS2009 is reserved for a CAP (or a foreign closure); a managed type is simply not a candidate.
				if !strings.HasPrefix(reason, "managed") {
					a.warnings = append(a.warnings, inlineAdmissionDiagnostic{fset.Position(seed.pos),
						fmt.Sprintf("%s is converted whole through unsafe.Pointer but keeps array<T> storage: %s", types.TypeString(seed.t, packageQualifier(pkg)), reason)})
				}
			}

			continue
		}

		for _, member := range closure {
			key, _ := inlineTypeKey(member)
			a.admitted[key] = true
		}
	}

	// A type admitted through one seed but blocked as another's root stays admitted only if its own closure is clean,
	// which inlineDeclarationRule already proved for every member above; nothing more to reconcile.
	a.types = candidates
	a.pkg, a.spelled = pkg, spelled

	// The pair rule, AUTOMATIC trigger (COORD 2026-11-14 13:56Z): a reinterpret chain whose two sides hold arrays and
	// disagree is made to agree by keeping the admitted side out with its partner, never by refusing the package. Its
	// root struct leaves the admitted set, and so does every admitted struct that holds it by value (a struct cannot hold
	// a managed one inline), until no pair disagrees; each type kept out this way is a GO2CS2009 warning naming why.
	// golang.org/x/sys's sockaddr decode is the population: RawSockaddrAny reinterpreted as each family's sockaddr,
	// every one of which a face keeps out. Both sides then hold array<T>, which is the standard library's own state.
	if !a.forced {
		for a.keepMixedPairsOut(pairs, fset) {
		}
	}

	a.reconcileDefinedTypes(definedOver, candidates, fset)

	for key, in := range a.admitted {
		if !in {
			continue
		}

		a.keyOrder = append(a.keyOrder, key)

		if st, ok := candidates[key].Underlying().(*types.Struct); ok && structHoldsArray(st, 0) {
			a.holding++
			a.holds[key] = true
		}
	}

	sort.Strings(a.keyOrder)
	sort.Strings(a.seeded)

	// The pair rule (GO2CS2010): both sides hold arrays and disagree. A struct another package lays out is that package's
	// decision, read from its record (inlineArrayStamp.go); a pair reaching one whose record cannot be read, or an
	// anonymous struct another package spells, is counted, not judged. Under the automatic trigger only a pair whose
	// admitted side another package lays out can still disagree here.
	for _, pair := range pairs {
		dstHolds, dstIn, dstForeign := a.closureAdmitted(pair.dst)
		srcHolds, srcIn, srcForeign := a.closureAdmitted(pair.src)

		if dstForeign || srcForeign {
			if dstHolds && srcHolds {
				a.foreign++
			}

			continue
		}

		if dstHolds && srcHolds && dstIn != srcIn {
			admittedSide, otherSide := pair.dst, pair.src

			if srcIn {
				admittedSide, otherSide = pair.src, pair.dst
			}

			a.mixed = append(a.mixed, pair)
			a.refusals = append(a.refusals, inlineAdmissionDiagnostic{fset.Position(pair.pos),
				fmt.Sprintf("(*%s)(unsafe.Pointer(*%s)) reinterprets %s, whose arrays are held inline, as %s, whose arrays are not; the two layouts differ",
					types.TypeString(pair.dst, packageQualifier(pkg)), types.TypeString(pair.src, packageQualifier(pkg)),
					types.TypeString(admittedSide, packageQualifier(pkg)), types.TypeString(otherSide, packageQualifier(pkg)))})
		}
	}

	return a
}

// keepMixedPairsOut takes one pass over the reinterpret pairs and keeps out the admitted side of each local pair that
// disagrees (with every admitted struct that holds it by value). It reports whether anything was kept out, so the
// caller repeats it until the pairs agree; the admitted set only shrinks, so the repetition ends.
func (a *inlineArrayAdmission) keepMixedPairsOut(pairs []inlineReinterpretPair, fset *token.FileSet) bool {
	changed := false

	for _, pair := range pairs {
		dstHolds, dstIn, dstForeign := a.closureAdmitted(pair.dst)
		srcHolds, srcIn, srcForeign := a.closureAdmitted(pair.src)

		if dstForeign || srcForeign || !dstHolds || !srcHolds || dstIn == srcIn {
			continue
		}

		side, partner := pair.dst, pair.src
		why := fmt.Sprintf("%s is reinterpreted as it", types.TypeString(partner, packageQualifier(a.pkg)))

		if srcIn {
			side, partner = pair.src, pair.dst
			why = fmt.Sprintf("it is reinterpreted as %s", types.TypeString(partner, packageQualifier(a.pkg)))
		}

		// The admitted side another package lays out is that package's decision: the refusal pass reports it.
		if !inlineTypeIsLocal(side, a.pkg, a.spelled) {
			continue
		}

		position := fset.Position(pair.pos)
		why = fmt.Sprintf("%s at %s:%d:%d, whose arrays are not held inline", why, filepath.Base(position.Filename), position.Line, position.Column)

		if partnerKey, ok := inlineTypeKey(partner); ok {
			if reason, blocked := a.blocked[partnerKey]; blocked {
				why = fmt.Sprintf("%s (%s)", why, reason)
			}
		}

		if key, ok := inlineTypeKey(side); ok && a.admitted[key] {
			a.keepOut(key, why, position)
			changed = true
		}
	}

	return changed
}

// definedOverType is a local defined type declared over a named struct, and where.
type definedOverType struct {
	t    types.Type
	base *types.Named
	pos  token.Pos
}

// definedOverNamedStructs maps each local defined type declared over a named struct (`type T U`, U a non-generic named
// struct, local or foreign) to that base, by the defined type's key. An alias is the same type and needs no entry.
func definedOverNamedStructs(files []*ast.File, fset *token.FileSet, pkg *types.Package, info *types.Info) map[string]*definedOverType {
	definedOver := map[string]*definedOverType{}

	for _, file := range files {
		if strings.HasSuffix(strings.ToLower(fset.Position(file.Pos()).Filename), "_test.go") {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)

			if !ok || spec.Assign.IsValid() || spec.TypeParams != nil {
				return true
			}

			obj, ok := info.Defs[spec.Name].(*types.TypeName)

			if !ok || obj.Pkg() != pkg {
				return true
			}

			base, ok := types.Unalias(info.TypeOf(spec.Type)).(*types.Named)

			if !ok || base.TypeArgs().Len() > 0 || base.Obj().Pkg() == nil {
				return true
			}

			if _, isStruct := base.Underlying().(*types.Struct); !isStruct {
				return true
			}

			if key, ok := inlineTypeKey(obj.Type()); ok {
				definedOver[key] = &definedOverType{obj.Type(), base, spec.Pos()}
			}

			return true
		})
	}

	return definedOver
}

// mustTypeKey is inlineTypeKey for a type known to be a keyed named struct.
func mustTypeKey(t types.Type) string {
	key, _ := inlineTypeKey(t)
	return key
}

// reconcileDefinedTypes gives each local defined type over a named struct its base's answer: held inline when the base
// is (admitted here, or by its own package's record), kept out with its holders when the base is not. Repeated until
// stable, since a defined type may be declared over another one.
func (a *inlineArrayAdmission) reconcileDefinedTypes(definedOver map[string]*definedOverType, candidates map[string]types.Type, fset *token.FileSet) {
	for pass := 0; pass <= len(definedOver); pass++ {
		changed := false

		for key, over := range definedOver {
			baseKey := mustTypeKey(over.base)
			held := a.admitted[baseKey]

			if over.base.Obj().Pkg() != a.pkg {
				in, known := a.foreignAdmits(over.base)
				held = known && in
			}

			switch {
			case held && !a.admitted[key]:
				a.admitted[key] = true
				candidates[key] = over.t
				changed = true
			case !held && a.admitted[key]:
				a.keepOut(key, fmt.Sprintf("its layout is %s's, whose arrays are not held inline", types.TypeString(over.base, packageQualifier(a.pkg))), fset.Position(over.pos))
				changed = true
			}
		}

		if !changed {
			return
		}
	}
}

// keepOut removes an admitted struct from the admitted set with its GO2CS2009 warning, and with it every admitted
// struct that holds it by value.
func (a *inlineArrayAdmission) keepOut(key string, why string, position token.Position) {
	if !a.admitted[key] {
		return
	}

	a.admitted[key] = false
	a.blocked[key] = why
	a.warnings = append(a.warnings, inlineAdmissionDiagnostic{position,
		fmt.Sprintf("%s is converted whole through unsafe.Pointer but keeps array<T> storage: %s", types.TypeString(a.types[key], packageQualifier(a.pkg)), why)})

	for holder, in := range a.admitted {
		if !in || holder == key {
			continue
		}

		holds := false

		byValueStructs(a.types[holder], 0, map[string]bool{}, func(member types.Type) {
			if memberKey, ok := inlineTypeKey(member); ok && memberKey == key {
				holds = true
			}
		})

		if holds {
			a.keepOut(holder, fmt.Sprintf("it holds %s by value, whose arrays are not held inline", types.TypeString(a.types[key], packageQualifier(a.pkg))), position)
		}
	}
}

// closureAdmitted reports whether t's by-value closure holds an array, whether every array-holding struct in it is
// admitted (the census's admittedSet), and whether it reaches a struct of another package whose admission is unknown.
func (a *inlineArrayAdmission) closureAdmitted(t types.Type) (holds, admitted, foreign bool) {
	admitted = true

	byValueStructs(t, 0, map[string]bool{}, func(member types.Type) {
		if st, ok := member.Underlying().(*types.Struct); ok && structHoldsArray(st, 0) {
			holds = true

			if !inlineTypeIsLocal(member, a.pkg, a.spelled) {
				if in, known := a.foreignAdmits(member); !known {
					foreign = true
				} else if !in {
					admitted = false
				}

				return
			}

			if !a.admits(member) {
				admitted = false
			}
		}
	})

	return holds, admitted, foreign
}

// inlineReinterpretPair is a chain (*T)(unsafe.Pointer(e)), e a *X: T and X must agree on layout.
type inlineReinterpretPair struct {
	dst, src types.Type
	pos      token.Pos
}

// unsafePointerConversion recognises a whole-struct conversion through unsafe.Pointer and returns its struct target, and
// the reinterpret pair when the call is (*T)(unsafe.Pointer(e)).
func unsafePointerConversion(call *ast.CallExpr, info *types.Info) (types.Type, *inlineReinterpretPair, bool) {
	if len(call.Args) != 1 {
		return nil, nil, false
	}

	funTV, ok := info.Types[call.Fun]

	if !ok || !funTV.IsType() {
		return nil, nil, false
	}

	argType := info.TypeOf(ast.Unparen(call.Args[0]))

	if argType == nil {
		return nil, nil, false
	}

	if isUnsafePointerType(funTV.Type) {
		// unsafe.Pointer(e), e a *X.
		if pointer, ok := argType.Underlying().(*types.Pointer); ok {
			return pointer.Elem(), nil, true
		}

		return nil, nil, false
	}

	if !isUnsafePointerType(argType) {
		return nil, nil, false
	}

	pointer, ok := funTV.Type.Underlying().(*types.Pointer)

	if !ok {
		return nil, nil, false
	}

	// (*T)(p): and when p is itself unsafe.Pointer(e), e a *X, the pair (T, X).
	var pair *inlineReinterpretPair

	if inner, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr); ok && len(inner.Args) == 1 {
		if innerTV, ok := info.Types[inner.Fun]; ok && innerTV.IsType() && isUnsafePointerType(innerTV.Type) {
			if source := info.TypeOf(ast.Unparen(inner.Args[0])); source != nil {
				if sourcePointer, ok := source.Underlying().(*types.Pointer); ok {
					pair = &inlineReinterpretPair{dst: pointer.Elem(), src: sourcePointer.Elem(), pos: call.Pos()}
				}
			}
		}
	}

	return pointer.Elem(), pair, true
}

func isUnsafePointerType(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)
	return ok && basic.Kind() == types.UnsafePointer
}

// holdsTypeParameter: a conversion whose target holds a type parameter is chosen by the instantiation, out of sight.
func holdsTypeParameter(t types.Type, depth int) bool {
	if depth > 10 {
		return false
	}

	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return holdsTypeParameter(u.Elem(), depth+1)
	case *types.Array:
		return holdsTypeParameter(u.Elem(), depth+1)
	case *types.Named:
		for i := range u.TypeArgs().Len() {
			if holdsTypeParameter(u.TypeArgs().At(i), depth+1) {
				return true
			}
		}

		return holdsTypeParameter(u.Underlying(), depth+1)
	case *types.Struct:
		for i := range u.NumFields() {
			if holdsTypeParameter(u.Field(i).Type(), depth+1) {
				return true
			}
		}
	}

	return false
}

// structHoldsArray reports whether a struct holds an array at any depth by value.
func structHoldsArray(st *types.Struct, depth int) bool {
	if depth > 10 {
		return false
	}

	for i := range st.NumFields() {
		switch u := st.Field(i).Type().Underlying().(type) {
		case *types.Array:
			return true
		case *types.Struct:
			if structHoldsArray(u, depth+1) {
				return true
			}
		}
	}

	return false
}

// byValueStructs calls visit once for each struct type reachable from t BY VALUE (t itself, struct fields, array
// elements, at any depth). A type that holds no array and no struct still counts: the gate needs its table too.
func byValueStructs(t types.Type, depth int, seen map[string]bool, visit func(types.Type)) {
	if depth > 10 {
		return
	}

	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		byValueStructs(u.Elem(), depth+1, seen, visit)
	case *types.Struct:
		key, ok := inlineTypeKey(t)

		if !ok || seen[key] {
			return
		}

		seen[key] = true
		visit(types.Unalias(t))

		for i := range u.NumFields() {
			byValueStructs(u.Field(i).Type(), depth+1, seen, visit)
		}
	}
}

// inlineTypeIsLocal reports whether this package's emission lays the struct type out: a named type it declares, or an
// anonymous struct type its own files spell (go2cs lifts it there). An anonymous struct reached through an alias another
// package declares (ccgo writes its types as `type T = struct{...}`) is that package's.
func inlineTypeIsLocal(t types.Type, pkg *types.Package, spelled map[string]bool) bool {
	t = types.Unalias(t)

	if named, ok := t.(*types.Named); ok {
		return named.Obj().Pkg() == pkg
	}

	return spelled[types.TypeString(t, nil)]
}

// inlineDeclarationRule is 7.7's declaration-local rule for one struct type of a closure, or "" when it passes: declared
// in this package (or spelled anonymously, which go2cs lifts into it), unmanaged once its arrays are inline, and within
// the caps. The reason names the field and the cap.
func inlineDeclarationRule(t types.Type, pkg *types.Package, spelled map[string]bool, sizes types.Sizes) string {
	t = types.Unalias(t)

	if !inlineTypeIsLocal(t, pkg, spelled) {
		return fmt.Sprintf("its by-value closure holds %s, declared in another package", types.TypeString(t, nil))
	}

	// go2cs declares ONE C# struct for a generic Go struct, shared by every instantiation and never inline, so an
	// instantiation cannot be admitted alone (C1's review, m2): its copies would lose their ΔClone over array<T> storage.
	if named, isNamed := t.(*types.Named); isNamed && named.TypeArgs().Len() > 0 {
		return fmt.Sprintf("%s is an instantiation of a generic struct, which go2cs declares once for every instantiation", types.TypeString(t, packageQualifier(pkg)))
	}

	st, ok := t.Underlying().(*types.Struct)

	if !ok {
		return "managed: not a struct"
	}

	for i := range st.NumFields() {
		field := st.Field(i)

		if !inlineUnmanaged(field.Type(), 0) {
			return fmt.Sprintf("managed: field %s is %s", field.Name(), types.TypeString(field.Type(), packageQualifier(pkg)))
		}

		if why := inlineArrayCaps(field.Type(), sizes, 0); why != "" {
			return fmt.Sprintf("field %s: %s", field.Name(), why)
		}
	}

	// The struct cap last, so an over-cap array is named by its field.
	if size := sizes.Sizeof(t); size > inlineStructMaxBytes {
		return fmt.Sprintf("%s is %d bytes, over the %d-byte struct cap", types.TypeString(t, packageQualifier(pkg)), size, inlineStructMaxBytes)
	}

	return ""
}

// inlineUnmanaged reports whether a Go type is unmanaged once its arrays are inline: numbers and bools, and arrays and
// structs of them. A string, pointer, unsafe.Pointer, slice, map, chan, func or interface is managed.
func inlineUnmanaged(t types.Type, depth int) bool {
	if depth > 10 {
		return false
	}

	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.String && u.Kind() != types.UnsafePointer && u.Kind() != types.UntypedNil
	case *types.Array:
		return inlineUnmanaged(u.Elem(), depth+1)
	case *types.Struct:
		for i := range u.NumFields() {
			if !inlineUnmanaged(u.Field(i).Type(), depth+1) {
				return false
			}
		}

		return true
	}

	return false
}

// inlineArrayCaps names the first array, at any depth of a field's type, over a cap.
func inlineArrayCaps(t types.Type, sizes types.Sizes, depth int) string {
	return inlineArrayCapsOf(t, sizes, depth, true)
}

// inlineArrayCapsOf is inlineArrayCaps, with the byte caps applied only while countBytes holds. A zero-length array
// occupies no bytes, so below one nothing is laid out and no byte cap applies: [0][1042]uint32 is 0 bytes, not the
// 4168 of its element (W14, sqlite's TBF_ctx). Its element still meets the ELEMENT-count cap, because the [0][N]T
// alignment carrier names the element as a go.arrays family member (W15), and that family stops at 4096.
func inlineArrayCapsOf(t types.Type, sizes types.Sizes, depth int, countBytes bool) string {
	if depth > 10 {
		return ""
	}

	if array, ok := t.Underlying().(*types.Array); ok {
		if array.Len() > inlineArrayMaxElements {
			return fmt.Sprintf("%s has %d elements, over the %d-element cap", types.TypeString(t, nil), array.Len(), inlineArrayMaxElements)
		}

		if size := sizes.Sizeof(array); countBytes && size > inlineArrayMaxBytes {
			return fmt.Sprintf("%s is %d bytes, over the %d-byte array cap", types.TypeString(t, nil), size, inlineArrayMaxBytes)
		}

		return inlineArrayCapsOf(array.Elem(), sizes, depth+1, countBytes && array.Len() > 0)
	}

	return ""
}

// packageQualifier writes this package's names bare and others' by package name.
func packageQualifier(pkg *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == pkg {
			return ""
		}

		return other.Name()
	}
}

// reportInlineArrayAdmission prints the census line, each GO2CS2009 warning, and each GO2CS2010 refusal; it returns the
// refusal error when a mixed pair was found (the package is refused, as every pre-emission gate refuses).
func reportInlineArrayAdmission(a *inlineArrayAdmission) error {
	if a == nil {
		return nil
	}

	for _, warning := range a.warnings {
		reportWarningDiagnostic(warning.position.String(), diagnosticInlineArrayCapped, warning.text)
	}

	if len(a.keyOrder) > 0 || len(a.warnings) > 0 || len(a.refusals) > 0 {
		trigger := "auto"

		if a.forced {
			trigger = "forced"
		}

		fmt.Printf("Inline arrays (%s): %s admits %d struct %s (%d holding arrays), %d kept out (GO2CS2009), %d mixed %s (GO2CS2010)\n",
			trigger, a.pkgPath, len(a.keyOrder), plural(len(a.keyOrder), "type", "types"), a.holding, len(a.warnings), len(a.refusals), plural(len(a.refusals), "pair", "pairs"))
	}

	if len(a.refusals) == 0 {
		return nil
	}

	for _, refusal := range a.refusals {
		reportDiagnostic(refusal.position.String(), diagnosticInlineArrayMixedPair, refusal.text)
	}

	return fmt.Errorf("package %s: %d reinterpret %s between a struct whose arrays are held inline and one whose arrays are not (%s)",
		a.pkgPath, len(a.refusals), plural(len(a.refusals), "chain", "chains"), diagnosticInlineArrayMixedPair)
}

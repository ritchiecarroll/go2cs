// boxViewsStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Every own type a package's COMPILED code takes a field view of carries [GoBoxViews], and no type nothing views does.
//
// golib mints a [GoBoxViews] type's boxes with the field-view slot from the first mint (BoxShape<T>.Slotted); an
// unstamped type flips at its first of(), and the boxes minted before that keep the weak-table fallback for life
// (COORD ruling 2026-12-14, A1). Two writers stamp: the converter, on the TypeAccessibility stub of every own type the
// package's emission views (src/go2cs/boxViewsStamp.go), and the hand-owned files, on the types they declare (which
// have no stub) and, by a caller partial, on the stubbed types only they view. Either can fall behind: a hand file that
// starts viewing a type, an emission spelling the converter's scan does not read. A stamp on a type nothing views costs
// every one of its boxes the slot for nothing.
//
// A field view is spelled three ways, all of() at run time: box form `p.of(T.Ꮡf)`, an array or slice field element
// `p.at(T.Ꮡf, i)`, and the generated ADDRESS property `p.Ꮡf`, whose go2cs-gen body is `p.of(T.Ꮡf‿)` and whose type
// is listed by the package's `[assembly: GoFieldAccess(typeof(T))]` record. A record alone is no view: it also lists
// the types a plain `p.f` read binds a field property for, and that property is `ref ʗp.Value.f` on a managed box (P3's
// seat read, COORD 2026-12-14). So the text bounds the stamps from both sides:
//   - MUST: a box-form site names T, or an address site `.Ꮡf` names a field f that T has and no other type the
//     package records has. Such a T must be stamped.
//   - MAY: T is recorded and either an address site names one of its fields, or a `.f` site names a field promoted into
//     it (the promoted property may walk its embeds' accessors, `ʗp.of(T.ᏑE)…`). A stamp outside MAY views nothing.
// A field name two recorded types share leaves its site in MAY only; the converter, which has the types, decides it.
// What compiles is read: a `.cs.auto` review sibling never does, and a test file's views never reach a production box.
// A `global using` alias resolves to its target, so a view of runtime's `itab` is a view of internal/abi's. A view of
// another package's type is that package's business and is not counted here: those types stay on the lazy flip.
//
// Known, accepted gap: go2cs-gen spells a few views only in Generated/, which is not tracked (ImplementGenerator's embed
// hops, StructTypeTemplate's promoted pointer-method shims and reflect field-box table); those types flip lazily.

const boxViewsIdent = `[\p{L}_@][\p{L}\p{N}_]*`

var (
	boxViewsSite       = regexp.MustCompile(`\.(?:of|at)\(\s*(?:global::)?((?:` + boxViewsIdent + `\.)*)(` + boxViewsIdent + `)(?:<[^()]*?>)?\.Ꮡ`)
	boxViewsAlias      = regexp.MustCompile(`(?m)^\s*(?:global\s+)?using\s+(` + boxViewsIdent + `)\s*=\s*(?:global::)?([\p{L}\p{N}_.@]+?)(?:<[^;]*>)?\s*;`)
	boxViewsHandMark   = regexp.MustCompile(`(?m)^\s*\[module:\s*(?:go\.)?GoManualConversion\]`)
	boxViewsComment    = regexp.MustCompile(`//[^\n]*`)
	boxViewsNamespace  = regexp.MustCompile(`(?m)^\s*namespace\s+([\p{L}\p{N}_.@]+)\s*[;{]`)
	boxViewsPkgClass   = regexp.MustCompile(`(?m)^\s*(?:public\s+)?(?:static\s+)?(?:unsafe\s+)?partial\s+class\s+(` + boxViewsIdent + `_package)\b`)
	boxViewsRecord     = regexp.MustCompile(`(?m)^\[assembly:\s*(?:global::go\.|go\.)?GoFieldAccess\(typeof\(([^)]*)\)\)\]`)
	boxViewsStampDecl  = regexp.MustCompile(`^(?:\s*\[(?:[^\]"]|"[^"]*")*\])*\s*(?:(?:public|internal|private|protected|readonly|unsafe|partial|ref|static|sealed|abstract)\s+)*(?:struct|class)\s+@?(` + boxViewsIdent + `)`)
	boxViewsKeyFolders = map[string]bool{"windows": true, "linux": true, "darwin": true, "amd64": true, "arm64": true,
		"windows-amd64": true, "linux-amd64": true, "darwin-amd64": true, "linux-arm64": true, "darwin-arm64": true}
	boxViewsStructHead = regexp.MustCompile(`(?m)^[ \t]*(?:\[(?:[^\]"\n]|"[^"\n]*")*\][ \t]*)*(?:(?:public|internal|private|protected|readonly|unsafe|partial|ref)[ \t]+)*struct[ \t]+@?(` + boxViewsIdent + `)(?:<[^{\n]*>)?[^{;\n]*\{`)
	boxViewsAddrSite   = regexp.MustCompile(`\.Ꮡ@?(` + boxViewsIdent + `)`)
	boxViewsDotName    = regexp.MustCompile(`\.@?(` + boxViewsIdent + `)`)
	boxViewsInArg      = regexp.MustCompile(`\.(?:of|at|field)\(\s*(?:global::)?(?:` + boxViewsIdent + `\.)*` + boxViewsIdent + `(?:<[^()]*?>)?\.Ꮡ` + boxViewsIdent)
	boxViewsBlock      = regexp.MustCompile(`(?s)/\*.*?\*/`)
	boxViewsNotField   = regexp.MustCompile(`\b(?:const|static|operator|event|using|return)\b`)
)

// boxViewsStruct is one struct declaration's fields: its field names, and the type names its embeds spell.
type boxViewsStruct struct {
	fields map[string]bool
	embeds []string
}

// boxViewsStructs parses the field declarations of every struct text declares, by brace depth: a line at the struct's
// own depth that ends in `;` and declares no member with a body or parameters is a field, `/*embed*/` marks an embed,
// and `nint r, w;` declares two.
func boxViewsStructs(text string) map[string]*boxViewsStruct {
	structs := map[string]*boxViewsStruct{}

	for _, head := range boxViewsStructHead.FindAllStringSubmatchIndex(text, -1) {
		name := text[head[2]:head[3]]
		s := structs[name]

		if s == nil {
			s = &boxViewsStruct{fields: map[string]bool{}}
			structs[name] = s
		}

		depth, start := 1, head[1]
		end := start

		for ; end < len(text) && depth > 0; end++ {
			switch text[end] {
			case '{':
				depth++
			case '}':
				depth--
			}
		}

		body, level := []byte{}, 0

		// Keep only the struct's own depth: a nested member's body is dropped.
		for i := start; i < end-1; i++ {
			switch c := text[i]; {
			case c == '{':
				level++
			case c == '}':
				level--
				body = append(body, ';')
			case level == 0:
				body = append(body, c)
			}
		}

		for _, decl := range strings.Split(string(body), ";") {
			embed := strings.Contains(decl, "/*embed*/")
			decl = strings.TrimSpace(boxViewsBlock.ReplaceAllString(decl, ""))

			for strings.HasPrefix(decl, "[") {
				if close := strings.Index(decl, "]"); close > 0 {
					decl = strings.TrimSpace(decl[close+1:])
				} else {
					break
				}
			}

			if strings.Contains(decl, "=>") {
				continue
			}

			// The initializer goes first: `array<byte> iv = new(BlockSize)` is a field.
			if eq := strings.Index(decl, "="); eq >= 0 {
				decl = strings.TrimSpace(decl[:eq])
			}

			if decl == "" || strings.ContainsAny(decl, "()") || boxViewsNotField.MatchString(decl) {
				continue
			}

			// Split at the top-level commas: `map<K, V> m` is one declarator, `nint r, w` two.
			parts, angle, from := []string{}, 0, 0

			for i, c := range decl {
				switch c {
				case '<':
					angle++
				case '>':
					angle--
				case ',':
					if angle == 0 {
						parts = append(parts, decl[from:i])
						from = i + 1
					}
				}
			}

			parts = append(parts, decl[from:])

			for i, part := range parts {
				words := strings.Fields(part)

				if len(words) == 0 || i == 0 && len(words) < 2 {
					continue
				}

				fieldName := strings.TrimPrefix(words[len(words)-1], "@")
				s.fields[fieldName] = true

				if embed && i == 0 {
					s.embeds = append(s.embeds, words[len(words)-2])
				}
			}
		}
	}

	return structs
}

// boxViewsSimpleName reduces an embed's spelled type, `ж<io_package.Reader>` or `go.x_package.T<int>`, to its name.
func boxViewsSimpleName(spelled string) string {
	spelled = strings.TrimPrefix(spelled, "ж<")
	spelled = strings.TrimSuffix(spelled, ">")

	if open := strings.Index(spelled, "<"); open >= 0 {
		spelled = spelled[:open]
	}

	if dot := strings.LastIndex(spelled, "."); dot >= 0 {
		spelled = spelled[dot+1:]
	}

	return strings.TrimPrefix(spelled, "@")
}

// boxViewsClean spells a C# path without its verbatim marks, so `go.@internal` and `go.internal` compare equal.
func boxViewsClean(p string) string {
	return strings.ReplaceAll(strings.TrimPrefix(p, "global::"), "@", "")
}

// boxViewsClassPath returns the namespace-qualified package class a file declares, or "" when it declares none: two
// packages can share a class name (crypto/ecdsa and crypto/internal/fips140/ecdsa are both ecdsa_package), so only
// the whole path says whose a type is.
func boxViewsClassPath(text string) string {
	c := boxViewsPkgClass.FindStringSubmatch(text)
	n := boxViewsNamespace.FindStringSubmatch(text)

	if c == nil || n == nil {
		return ""
	}

	return boxViewsClean(n[1] + "." + c[1])
}

// boxViewsPackage folds a layout key folder (a GOOS, GOARCH or pair) into the package directory above it, stopping
// at a directory that holds a project file: internal/syscall/windows is a package named windows, with a windows key
// folder of its own.
func boxViewsPackage(file string, projects map[string]bool) string {
	dir := path.Dir(file)

	for boxViewsKeyFolders[path.Base(dir)] && !projects[dir] {
		dir = path.Dir(dir)
	}

	return dir
}

// boxViewsTargets are the flavours a converted package builds for, each a GOOS-GOARCH key.
var boxViewsTargets = []string{"windows-amd64", "linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64"}

// boxViewsFileTargets answers the flavours that compile file, a file of package directory pkg: every one for a file
// at the package root, and for a file under key folders only the flavours every folder on the way names (a GOOS, a
// GOARCH or the pair). The package folds its flavours into one for the struct and record lookups; a MUST is met per
// flavour, since a stamp only one flavour compiles leaves the others' boxes without the view slot.
func boxViewsFileTargets(file, pkg string) map[string]bool {
	targets := map[string]bool{}

	for _, t := range boxViewsTargets {
		targets[t] = true
	}

	rel := strings.TrimPrefix(path.Dir(file), pkg)

	for _, folder := range strings.Split(strings.Trim(rel, "/"), "/") {
		if folder == "" {
			continue
		}

		for t := range targets {
			goos, goarch, _ := strings.Cut(t, "-")

			if folder != t && folder != goos && folder != goarch {
				delete(targets, t)
			}
		}
	}

	return targets
}

// boxViewsFile reports whether a tracked path is compiled production code of a converted package.
func boxViewsFile(p string) bool {
	return strings.HasPrefix(p, "src/core/") && !strings.HasPrefix(p, "src/core/golib/") &&
		!strings.Contains(p, "/Generated/") && strings.HasSuffix(p, ".cs") &&
		!strings.HasSuffix(p, "_test.cs") && path.Base(p) != "package_test_info.cs"
}

// scanBoxViewStamps returns one finding per MUST type with no stamp, per stamp outside MAY, and per stamp that names
// no declaration, over files (tracked path to content), with the MUST, MAY and stamped counts. projects holds the
// directories with a project file.
func scanBoxViewStamps(files map[string]string, projects map[string]bool) (findings []string, must, may, stamped int) {
	type key struct{ pkg, typ string }

	byPkg := map[string][]string{}

	for p := range files {
		pkg := boxViewsPackage(p, projects)
		byPkg[pkg] = append(byPkg[pkg], p)
	}

	// Every struct's fields, by package and by name: an embed or a foreign record is looked up by its name, across
	// namesakes, which can only widen MAY and narrow MUST.
	pkgStructs := map[string]map[string]*boxViewsStruct{}
	byName := map[string][]*boxViewsStruct{}

	for pkg, paths := range byPkg {
		pkgStructs[pkg] = map[string]*boxViewsStruct{}

		for _, p := range paths {
			for name, s := range boxViewsStructs(boxViewsComment.ReplaceAllString(files[p], "")) {
				if have := pkgStructs[pkg][name]; have != nil {
					for f := range s.fields {
						have.fields[f] = true
					}

					have.embeds = append(have.embeds, s.embeds...)
				} else {
					pkgStructs[pkg][name] = s
				}
			}
		}

		for name, s := range pkgStructs[pkg] {
			byName[name] = append(byName[name], s)
		}
	}

	// promoted answers the field names Go promotes into a struct of pkg: its embeds' fields, theirs, and so on.
	promoted := func(pkg string, s *boxViewsStruct) map[string]bool {
		names, seen := map[string]bool{}, map[*boxViewsStruct]bool{s: true}
		level := []*boxViewsStruct{s}

		for depth := 0; depth < 6 && len(level) > 0; depth++ {
			var next []*boxViewsStruct

			for _, owner := range level {
				for _, spelled := range owner.embeds {
					name := boxViewsSimpleName(spelled)
					found := byName[name]

					if own := pkgStructs[pkg][name]; own != nil {
						found = []*boxViewsStruct{own}
					}

					for _, e := range found {
						if !seen[e] {
							seen[e] = true
							next = append(next, e)

							// A name the struct also declares stays: the layout folders fold into one package, and
							// one flavour's struct can declare what another's embed promotes (runtime's siginfo).
							for f := range e.fields {
								names[f] = true
							}
						}
					}
				}
			}

			level = next
		}

		return names
	}

	musts := map[key]string{}              // a type that must be stamped -> one file whose site says so
	mustSites := map[key]map[string]bool{} // ...and every file whose site says so, for the per-flavour check
	mays := map[key]bool{}                 // a type a stamp may sit on
	stamps := map[key]string{}             // stamped type -> one file that stamps it
	stampFiles := map[key][]string{}       // ...and every file that stamps it

	addMust := func(k key, site string) {
		if musts[k] == "" {
			musts[k] = site
		}

		if mustSites[k] == nil {
			mustSites[k] = map[string]bool{}
		}

		mustSites[k][site] = true
	}

	for pkg, paths := range byPkg {
		sort.Strings(paths)

		aliases := map[string]string{}
		ownPath := ""
		addrNames := map[string][]string{} // a `.Ꮡf` address site's f -> every file that spells it
		dotNames := map[string]bool{}      // every `.f` the package spells

		for _, p := range paths {
			text := boxViewsComment.ReplaceAllString(files[p], "")
			sites := boxViewsInArg.ReplaceAllString(text, "")

			// The rune ahead of the dot is checked by hand, not matched: matches do not overlap, so a chain,
			// `Ꮡc.Ꮡsendq.Ꮡfirst`, would lose every second hop to the one before it.
			for _, m := range boxViewsAddrSite.FindAllStringSubmatchIndex(sites, -1) {
				if before, _ := utf8.DecodeLastRuneInString(sites[:m[0]]); !unicode.IsLetter(before) && !unicode.IsDigit(before) &&
					!strings.ContainsRune("_@])>", before) {
					continue
				}

				if name := sites[m[2]:m[3]]; len(addrNames[name]) == 0 || addrNames[name][len(addrNames[name])-1] != p {
					addrNames[name] = append(addrNames[name], p)
				}
			}

			for _, m := range boxViewsDotName.FindAllStringSubmatch(sites, -1) {
				dotNames[m[1]] = true
			}

			for _, m := range boxViewsAlias.FindAllStringSubmatch(text, -1) {
				aliases[m[1]] = m[2]
			}

			if ownPath == "" {
				ownPath = boxViewsClassPath(text)
			}
		}

		// resolve returns the path of the class that declares the type a spelled (qualifier, name) denotes, and the
		// type: a bare name is fileClass's unless it is an alias, a dotted qualifier is its own path, a one-segment
		// qualifier is an alias's target or, spelled as a class, the file's own class only when it is that class.
		resolve := func(fileClass, qualifier, name string) (string, string) {
			if qualifier == "" {
				if target, ok := aliases[name]; ok {
					if i := strings.LastIndex(target, "."); i >= 0 {
						return boxViewsClean(target[:i]), target[i+1:]
					}

					return fileClass, target
				}

				return fileClass, name
			}

			if strings.Contains(qualifier, ".") {
				return boxViewsClean(qualifier), name
			}

			if target, ok := aliases[qualifier]; ok {
				return boxViewsClean(target), name
			}

			if strings.HasSuffix(fileClass, "."+qualifier) {
				return fileClass, name
			}

			return "?" + qualifier, name
		}

		// The records: the own types (by name) and every recorded type's fields, own or foreign, for the shared-name rule.
		ownRecords := map[string]*boxViewsStruct{}
		var recordFields []map[string]bool

		for _, p := range paths {
			if path.Base(p) != "package_info.cs" {
				continue
			}

			for _, m := range boxViewsRecord.FindAllStringSubmatch(boxViewsComment.ReplaceAllString(files[p], ""), -1) {
				name := strings.TrimSpace(strings.SplitN(m[1], "<", 2)[0])
				qualifier := ""

				if i := strings.LastIndex(name, "."); i >= 0 {
					qualifier, name = name[:i], name[i+1:]
				}

				home, typ := resolve(ownPath, qualifier, strings.TrimPrefix(name, "@"))
				typ = strings.TrimPrefix(typ, "@")

				if home == ownPath && ownPath != "" {
					s := pkgStructs[pkg][typ]

					if s == nil {
						s = &boxViewsStruct{fields: map[string]bool{}}
					}

					ownRecords[typ] = s
					recordFields = append(recordFields, s.fields)
				} else {
					for _, s := range byName[typ] {
						recordFields = append(recordFields, s.fields)
					}
				}
			}
		}

		for typ, s := range ownRecords {
			k := key{pkg, typ}

			for f := range s.fields {
				sites, ok := addrNames[f]

				if !ok {
					continue
				}

				mays[k] = true
				holders := 0

				for _, fields := range recordFields {
					if fields[f] {
						holders++
					}
				}

				if holders == 1 {
					for _, site := range sites {
						addMust(k, site)
					}
				}
			}

			if !mays[k] {
				for f := range promoted(pkg, s) {
					if dotNames[f] {
						mays[k] = true
						break
					}
				}
			}
		}

		for _, p := range paths {
			text := boxViewsComment.ReplaceAllString(files[p], "")

			if path.Base(p) == "package_info.cs" {
				// Records are read above.
			} else if sites := boxViewsSite.FindAllStringSubmatch(text, -1); len(sites) > 0 {
				fileClass := boxViewsClassPath(text)

				if fileClass == "" {
					findings = append(findings, p+": takes field views but declares no package class, so whose types they are is unknown")
					continue
				}

				for _, m := range sites {
					if home, typ := resolve(fileClass, strings.TrimSuffix(m[1], "."), m[2]); home == fileClass {
						addMust(key{pkg, strings.TrimPrefix(typ, "@")}, p)
					}
				}
			}

			for rest := text; ; {
				i := strings.Index(rest, "[GoBoxViews]")

				if i < 0 {
					break
				}

				rest = rest[i+len("[GoBoxViews]"):]

				if d := boxViewsStampDecl.FindStringSubmatch(rest); d != nil {
					k := key{pkg, strings.TrimPrefix(d[1], "@")}
					stamps[k] = p
					stampFiles[k] = append(stampFiles[k], p)
				} else {
					findings = append(findings, p+": a [GoBoxViews] that stamps no struct or class declaration")
				}
			}
		}
	}

	for k := range musts {
		mays[k] = true
	}

	for k, p := range musts {
		if _, ok := stamps[k]; !ok {
			findings = append(findings, k.pkg+": "+k.typ+" is field-viewed by its own package ("+p+") and carries no [GoBoxViews]; "+
				"its boxes minted before the first of() miss the view slot (a stub's stamp is the converter's, a hand-declared type's is its file's)")

			continue
		}

		// Stamped somewhere: every flavour that compiles a viewing site must also compile a stamp.
		missing := map[string]string{} // flavour -> one viewing file it compiles

		for site := range mustSites[k] {
			for t := range boxViewsFileTargets(site, k.pkg) {
				covered := false

				for _, q := range stampFiles[k] {
					if boxViewsFileTargets(q, k.pkg)[t] {
						covered = true
						break
					}
				}

				if !covered && (missing[t] == "" || site < missing[t]) {
					missing[t] = site
				}
			}
		}

		for t, site := range missing {
			findings = append(findings, k.pkg+": "+k.typ+" is field-viewed in "+t+" ("+site+") and no file "+t+" compiles stamps it "+
				"[GoBoxViews]; a stamp only another flavour compiles leaves this flavour's boxes without the view slot")
		}
	}

	for k, p := range stamps {
		if !mays[k] {
			findings = append(findings, k.pkg+": "+k.typ+" carries [GoBoxViews] ("+p+") but nothing its package compiles takes a field view of it "+
				"(a [GoFieldAccess] record alone is a field read); every box of it pays the view slot for nothing")
		}
	}

	sort.Strings(findings)
	return findings, len(musts), len(mays), len(stamps)
}

// TestBoxViewsStampEveryOwnViewedType is the guard, over the committed tree.
func TestBoxViewsStampEveryOwnViewedType(t *testing.T) {
	root := repoRootFromPackageDir(t)
	files := map[string]string{}
	projects := map[string]bool{}

	for _, p := range gitTrackedFiles(t, root) {
		if strings.HasPrefix(p, "src/core/") && strings.HasSuffix(p, ".csproj") {
			projects[path.Dir(p)] = true
		}

		if !boxViewsFile(p) {
			continue
		}

		// Every compiled file is read, not only those that view or stamp: a `global using` alias a view resolves
		// through, and the package class and namespace, can live in any of them.
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))

		if err != nil {
			t.Fatalf("reading %s: %v", p, err)
		}

		files[p] = string(content)
	}

	findings, must, may, stamped := scanBoxViewStamps(files, projects)

	if must == 0 || may <= must || stamped == 0 {
		t.Fatalf("%d MUST, %d MAY, %d stamps under src/core: wrong root or a broken predicate", must, may, stamped)
	}

	for _, finding := range findings {
		t.Error(finding)
	}

	t.Logf("%d stamped own types, between %d that must be and %d that may be", stamped, must, may)
}

// TestBoxViewsStampScannerFires plants each case against one package: a stub stamp, a hand declaration's stamp and a
// caller partial's satisfy their views; a missing stamp, a stamp on an unviewed type and a dangling stamp are named;
// a foreign view, an alias of a foreign type, a same-named class in another namespace, a commented site and a
// `.cs.auto`-only view count for nothing, and the whole path to the own class counts.
func TestBoxViewsStampScannerFires(t *testing.T) {
	const cls = "namespace go;\npartial class p_package {\n"

	base := map[string]string{
		"src/core/p/package_info.cs": "[assembly: GoFieldAccess(typeof(Prop))]\n" +
			"[assembly: GoFieldAccess(typeof(q_package.Far))]\n" +
			"[assembly: GoFieldAccess(typeof(go.x.p_package.Namesake))]\n" +
			"[assembly: GoFieldAccess(typeof(go.p_package.Full))]\n" +
			"[assembly: GoFieldAccess(typeof(Read))]\n" +
			"[assembly: GoFieldAccess(typeof(Twin1))]\n" +
			"[assembly: GoFieldAccess(typeof(Twin2))]\n" +
			"[assembly: GoFieldAccess(typeof(Outer))]\n" +
			"namespace go;\n" +
			"[GoBoxViews] public partial struct Prop {}\n" +
			"[GoBoxViews] [GoValueClone(\"V\")] public partial struct Boxed {}\n" +
			"public partial struct Far2 {}\n" +
			"public partial struct Namesake {}\n" +
			"[GoBoxViews] public partial struct Full {}\n" +
			"public partial struct Read {}\n" +
			"[GoBoxViews] public partial struct Twin1 {}\n" +
			"public partial struct Twin2 {}\n" +
			"[GoBoxViews] public partial struct Outer {}\n",
		"src/core/p/p.cs": cls + "  x = a.of(Boxed.ᏑV); y = b.of(q_package.Other.ᏑW); z = c.of(Alias.ᏑZ);\n" +
			"  // w = d.of(Commented.ᏑQ);\n" +
			"  pp = Ꮡp.ᏑP; ff = f.ᏑF; rr = r.R; tt = t.ᏑS; nn = o.N;\n" +
			"partial struct Prop {\n    public nint P; // a field\n}\n" +
			"partial struct Full {\n    internal nint F, G;\n}\n" +
			"partial struct Read {\n    public nint R;\n}\n" +
			"partial struct Twin1 {\n    public nint S;\n}\n" +
			"partial struct Twin2 {\n    public map<@string, nint> M;\n    public nint S;\n}\n" +
			"partial struct Inner {\n    public nint N;\n}\n" +
			"partial struct Outer {\n    /*embed*/ public Inner Inner;\n}\n}\n" +
			"global using Alias = go.q_package.Aliased;\n",
		"src/core/p/windows/h.cs": "[module: GoManualConversion]\n" + cls + "  v = e.at(Hand.ᏑA, 1); u = f.of(Caller.ᏑB);\n" +
			"[GoBoxViews]\n[GoType(\"[]byte\")] internal partial struct Hand { }\n}\n",
		"src/core/p/p_impl.cs": cls + "[GoBoxViews] partial struct Caller {}\n}\n",
	}

	cases := []struct {
		name   string
		change func(map[string]string)
		want   []string
	}{
		{"all stamped", func(map[string]string) {}, nil},
		{"a stub stamp dropped", func(f map[string]string) {
			f["src/core/p/package_info.cs"] = strings.Replace(f["src/core/p/package_info.cs"], "[GoBoxViews] public partial struct Prop", "public partial struct Prop", 1)
		}, []string{"Prop is field-viewed"}},
		{"a hand declaration's stamp dropped", func(f map[string]string) {
			f["src/core/p/windows/h.cs"] = strings.Replace(f["src/core/p/windows/h.cs"], "[GoBoxViews]\n", "", 1)
		}, []string{"Hand is field-viewed"}},
		{"a caller partial dropped", func(f map[string]string) { delete(f, "src/core/p/p_impl.cs") }, []string{"Caller is field-viewed"}},
		{"a stamp on an unviewed type", func(f map[string]string) {
			f["src/core/p/package_info.cs"] = strings.Replace(f["src/core/p/package_info.cs"], "public partial struct Far2", "[GoBoxViews] public partial struct Far2", 1)
		}, []string{"Far2 carries [GoBoxViews]"}},
		{"a dangling stamp", func(f map[string]string) {
			f["src/core/p/p_impl.cs"] += "[GoBoxViews]\nstatic void M() {}\n"
		}, []string{"stamps no struct or class"}},
		{"a view only in a review sibling", func(f map[string]string) {
			f["src/core/p/p.cs.auto"] = cls + "  k = g.of(Prop2.ᏑK);\n}\n"
		}, nil},
		{"a stamp on a type its package only reads", func(f map[string]string) {
			f["src/core/p/package_info.cs"] = strings.Replace(f["src/core/p/package_info.cs"], "public partial struct Read", "[GoBoxViews] public partial struct Read", 1)
		}, []string{"Read carries [GoBoxViews]"}},
		{"an address site of a shared field name decides neither type", func(f map[string]string) {
			f["src/core/p/package_info.cs"] = strings.Replace(f["src/core/p/package_info.cs"], "[GoBoxViews] public partial struct Twin1", "public partial struct Twin1", 1)
		}, nil},
		{"an address site that is a chain's second hop", func(f map[string]string) {
			f["src/core/p/p.cs"] = strings.Replace(f["src/core/p/p.cs"], "Ꮡp.ᏑP", "Ꮡc.Ꮡq.ᏑP", 1)
		}, nil},
		{"the address site gone", func(f map[string]string) {
			f["src/core/p/p.cs"] = strings.Replace(f["src/core/p/p.cs"], "Ꮡp.ᏑP", "Ꮡp.P", 1)
		}, []string{"Prop carries [GoBoxViews]"}},
		{"the promoted read gone", func(f map[string]string) {
			f["src/core/p/p.cs"] = strings.Replace(f["src/core/p/p.cs"], "o.N;", "o;", 1)
		}, []string{"Outer carries [GoBoxViews]"}},
		{"a caller partial only the viewing flavour compiles", func(f map[string]string) {
			delete(f, "src/core/p/p_impl.cs")
			f["src/core/p/windows/h.cs"] = strings.Replace(f["src/core/p/windows/h.cs"], "\n}\n", "\n[GoBoxViews] partial struct Caller {}\n}\n", 1)
		}, nil},
		{"a flavour that views with only another flavour's stamp", func(f map[string]string) {
			delete(f, "src/core/p/p_impl.cs")
			f["src/core/p/windows/h.cs"] = strings.Replace(f["src/core/p/windows/h.cs"], "\n}\n", "\n[GoBoxViews] partial struct Caller {}\n}\n", 1)
			f["src/core/p/linux/l.cs"] = "[module: GoManualConversion]\n" + cls + "  w = f.of(Caller.ᏑB);\n}\n"
		}, []string{"Caller is field-viewed in linux-amd64", "Caller is field-viewed in linux-arm64"}},
		{"each viewing flavour with its own stamp", func(f map[string]string) {
			delete(f, "src/core/p/p_impl.cs")
			f["src/core/p/windows/h.cs"] = strings.Replace(f["src/core/p/windows/h.cs"], "\n}\n", "\n[GoBoxViews] partial struct Caller {}\n}\n", 1)
			f["src/core/p/linux/l.cs"] = "[module: GoManualConversion]\n" + cls + "  w = f.of(Caller.ᏑB);\n[GoBoxViews] partial struct Caller {}\n}\n"
		}, nil},
	}

	for _, c := range cases {
		files := map[string]string{}

		for k, v := range base {
			files[k] = v
		}

		c.change(files)

		for p := range files {
			if !boxViewsFile(p) {
				delete(files, p)
			}
		}

		findings, _, _, _ := scanBoxViewStamps(files, nil)

		if len(findings) != len(c.want) {
			t.Errorf("%s: %d findings, want %d: %v", c.name, len(findings), len(c.want), findings)
			continue
		}

		for i, want := range c.want {
			if !strings.Contains(findings[i], want) {
				t.Errorf("%s: finding %d does not read %q: %s", c.name, i, want, findings[i])
			}
		}
	}
}

// [GoBoxViews] on the -tests emission's metadata. A -tests convert stamps the TypeAccessibility stubs of
// package_test_info.cs from the view set of the PRODUCTION files it visits, since a test file records nothing
// (src/go2cs/boxViewsStamp.go). So a stub there carries the stamp exactly when the production stub of the same type
// does, in the flavour the row's -tests emission is converted at: windows/amd64 for every committed row
// (check-tests-no-regression.ps1). A type only test files declare has no production stub and carries none, and so
// does every stub in package_info_external_test.cs, whose package's types are all declared by test files.
// boxViewsFile leaves both files out of the production guard above, so without this a stale test-info stamp is seen
// only by the hosted tests-cnr leg (P3's GBV close, 2026-12-15: crypto/sha3 and net/netip).

// boxViewsTestFlavour is the flavour of the committed -tests emission.
const boxViewsTestFlavour = "windows-amd64"

// boxViewsTestInfoFile reports whether a tracked path is a -tests metadata file of a converted package.
func boxViewsTestInfoFile(p string) bool {
	base := path.Base(p)

	return strings.HasPrefix(p, "src/core/") && !strings.HasPrefix(p, "src/core/golib/") &&
		(base == "package_test_info.cs" || base == "package_info_external_test.cs")
}

// boxViewsStubs returns the struct and class stubs a metadata file declares (`... partial struct T {}`), each with
// whether it carries [GoBoxViews].
func boxViewsStubs(text string) map[string]bool {
	stubs := map[string]bool{}

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if !strings.HasSuffix(line, "{}") {
			continue
		}

		if m := boxViewsStampDecl.FindStringSubmatch(line); m != nil {
			stubs[m[1]] = stubs[m[1]] || strings.Contains(line, "[GoBoxViews]")
		}
	}

	return stubs
}

// scanBoxViewsTestInfo returns one finding per test-info stub whose stamp differs from the rule, with the number of
// stubs compared and of stamps read. files holds the package_info.cs and test metadata files (tracked path to
// content); projects holds the directories with a project file.
func scanBoxViewsTestInfo(files map[string]string, projects map[string]bool) (findings []string, compared, stamped int) {
	production := map[string]map[string]bool{}

	for p, text := range files {
		if path.Base(p) != "package_info.cs" {
			continue
		}

		pkg := boxViewsPackage(p, projects)

		if !boxViewsFileTargets(p, pkg)[boxViewsTestFlavour] {
			continue
		}

		if production[pkg] == nil {
			production[pkg] = map[string]bool{}
		}

		for name, has := range boxViewsStubs(text) {
			production[pkg][name] = production[pkg][name] || has
		}
	}

	for p, text := range files {
		if !boxViewsTestInfoFile(p) {
			continue
		}

		pkg := boxViewsPackage(p, projects)
		external := path.Base(p) == "package_info_external_test.cs"

		for name, has := range boxViewsStubs(text) {
			want := !external && production[pkg][name]
			compared++

			if has {
				stamped++
			}

			switch {
			case want && !has:
				findings = append(findings, p+": "+name+" is stamped [GoBoxViews] on its "+boxViewsTestFlavour+" production stub and not here; "+
					"the -tests convert stamps it from the same view set, so this file is stale")
			case has && !want:
				findings = append(findings, p+": "+name+" carries [GoBoxViews] here but not on a "+boxViewsTestFlavour+" production stub; "+
					"a test file's views never reach a production box")
			}
		}
	}

	sort.Strings(findings)
	return findings, compared, stamped
}

// TestBoxViewsStampTestInfoFollowsProduction is the test-info guard, over the committed tree.
func TestBoxViewsStampTestInfoFollowsProduction(t *testing.T) {
	root := repoRootFromPackageDir(t)
	files := map[string]string{}
	projects := map[string]bool{}

	for _, p := range gitTrackedFiles(t, root) {
		if strings.HasPrefix(p, "src/core/") && strings.HasSuffix(p, ".csproj") {
			projects[path.Dir(p)] = true
		}

		if !boxViewsTestInfoFile(p) && !(boxViewsFile(p) && path.Base(p) == "package_info.cs") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))

		if err != nil {
			t.Fatalf("reading %s: %v", p, err)
		}

		files[p] = string(content)
	}

	findings, compared, stamped := scanBoxViewsTestInfo(files, projects)

	if compared == 0 {
		t.Fatalf("no test-info stub under src/core: wrong root or a broken predicate")
	}

	for _, finding := range findings {
		t.Error(finding)
	}

	t.Logf("%d test-info stubs compared with their production stubs, %d stamped", compared, stamped)
}

// TestBoxViewsStampTestInfoScannerFires plants each case against one package: a stamp the production stub carries
// must be in the test info, and a stamp on a stub production leaves bare, on a test-only type, on a stub only another
// flavour stamps, or in the external test package's info is named.
func TestBoxViewsStampTestInfoScannerFires(t *testing.T) {
	base := map[string]string{
		"src/core/p/package_info.cs": "namespace go;\n[GoBoxViews] [GoValueClone(\"s\")] public partial struct Viewed {}\n" +
			"public partial struct Plain {}\n[GoBoxViews] public partial struct Box<T> {}\n",
		"src/core/p/linux/package_info.cs": "namespace go;\n[GoBoxViews] internal partial struct linuxOnly {}\n",
		"src/core/p/package_test_info.cs": "namespace go;\n[GoBoxViews] [GoValueClone(\"s\")] public partial struct Viewed {}\n" +
			"public partial struct Plain {}\n[GoBoxViews] public partial struct Box<T> {}\n" +
			"internal partial struct linuxOnly {}\ninternal partial struct testOnly {}\n",
		"src/core/p/package_info_external_test.cs": "namespace go;\npublic partial struct Viewed {}\n",
	}

	stamp := func(file, decl string) func(map[string]string) {
		return func(f map[string]string) { f[file] = strings.Replace(f[file], decl, "[GoBoxViews] "+decl, 1) }
	}

	cases := []struct {
		name   string
		change func(map[string]string)
		want   []string
	}{
		{"every stub follows production", func(map[string]string) {}, nil},
		{"a production stamp missing from the test info", func(f map[string]string) {
			f["src/core/p/package_test_info.cs"] = strings.Replace(f["src/core/p/package_test_info.cs"], "[GoBoxViews] [GoValueClone", "[GoValueClone", 1)
		}, []string{"Viewed is stamped [GoBoxViews] on its windows-amd64 production stub"}},
		{"a stamp production leaves bare", stamp("src/core/p/package_test_info.cs", "public partial struct Plain"), []string{"Plain carries [GoBoxViews] here"}},
		{"a stamp on a test-only type", stamp("src/core/p/package_test_info.cs", "internal partial struct testOnly"), []string{"testOnly carries [GoBoxViews] here"}},
		{"a stamp only another flavour's production carries", stamp("src/core/p/package_test_info.cs", "internal partial struct linuxOnly"), []string{"linuxOnly carries [GoBoxViews] here"}},
		{"a stamp in the external test package's info", stamp("src/core/p/package_info_external_test.cs", "public partial struct Viewed"), []string{"package_info_external_test.cs: Viewed carries"}},
	}

	for _, c := range cases {
		files := map[string]string{}

		for k, v := range base {
			files[k] = v
		}

		c.change(files)
		findings, _, _ := scanBoxViewsTestInfo(files, map[string]bool{"src/core/p": true})

		if len(findings) != len(c.want) {
			t.Errorf("%s: %d findings, want %d: %v", c.name, len(findings), len(c.want), findings)
			continue
		}

		for i, want := range c.want {
			if !strings.Contains(findings[i], want) {
				t.Errorf("%s: finding %d does not read %q: %s", c.name, i, want, findings[i])
			}
		}
	}
}

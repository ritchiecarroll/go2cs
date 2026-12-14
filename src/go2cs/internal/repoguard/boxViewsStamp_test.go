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
// `p.at(T.Ꮡf, i)`, and the generated field property `p.Ꮡf`, whose go2cs-gen body is `p.of(T.Ꮡf)` and whose type is
// listed by the package's `[assembly: GoFieldAccess(typeof(T))]` record. What compiles is read: a `.cs.auto` review
// sibling never does, and a test file's views never reach a production box. A `global using` alias resolves to its
// target, so a view of runtime's `itab` is a view of internal/abi's. A view of another package's type is that
// package's business and is not counted here: those types stay on the lazy flip.
//
// Known, accepted gap: go2cs-gen's ImplementGenerator spells embed hops `.of(T.ᏑE)` in Generated/ only, which is not
// tracked; those types flip lazily.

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
)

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

// boxViewsFile reports whether a tracked path is compiled production code of a converted package.
func boxViewsFile(p string) bool {
	return strings.HasPrefix(p, "src/core/") && !strings.HasPrefix(p, "src/core/golib/") &&
		!strings.Contains(p, "/Generated/") && strings.HasSuffix(p, ".cs") &&
		!strings.HasSuffix(p, "_test.cs") && path.Base(p) != "package_test_info.cs"
}

// scanBoxViewStamps returns one finding per own viewed type with no stamp, per stamp on a type its package does not
// view, and per stamp that names no declaration, over files (tracked path to content). projects holds the
// directories with a project file.
func scanBoxViewStamps(files map[string]string, projects map[string]bool) (findings []string, viewed, stamped int) {
	type key struct{ pkg, typ string }

	byPkg := map[string][]string{}

	for p := range files {
		pkg := boxViewsPackage(p, projects)
		byPkg[pkg] = append(byPkg[pkg], p)
	}

	views := map[key]string{}  // own viewed type -> one file that views it
	stamps := map[key]string{} // stamped type -> one file that stamps it

	for pkg, paths := range byPkg {
		sort.Strings(paths)

		aliases := map[string]string{}
		ownPath := ""

		for _, p := range paths {
			text := boxViewsComment.ReplaceAllString(files[p], "")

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

		for _, p := range paths {
			text := boxViewsComment.ReplaceAllString(files[p], "")

			if path.Base(p) == "package_info.cs" {
				for _, m := range boxViewsRecord.FindAllStringSubmatch(text, -1) {
					name := strings.TrimSpace(strings.SplitN(m[1], "<", 2)[0])
					qualifier := ""

					if i := strings.LastIndex(name, "."); i >= 0 {
						qualifier, name = name[:i], name[i+1:]
					}

					if home, typ := resolve(ownPath, qualifier, strings.TrimPrefix(name, "@")); home == ownPath && ownPath != "" {
						views[key{pkg, strings.TrimPrefix(typ, "@")}] = p
					}
				}
			} else if sites := boxViewsSite.FindAllStringSubmatch(text, -1); len(sites) > 0 {
				fileClass := boxViewsClassPath(text)

				if fileClass == "" {
					findings = append(findings, p+": takes field views but declares no package class, so whose types they are is unknown")
					continue
				}

				for _, m := range sites {
					if home, typ := resolve(fileClass, strings.TrimSuffix(m[1], "."), m[2]); home == fileClass {
						views[key{pkg, strings.TrimPrefix(typ, "@")}] = p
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
					stamps[key{pkg, strings.TrimPrefix(d[1], "@")}] = p
				} else {
					findings = append(findings, p+": a [GoBoxViews] that stamps no struct or class declaration")
				}
			}
		}
	}

	for k, p := range views {
		if _, ok := stamps[k]; !ok {
			findings = append(findings, k.pkg+": "+k.typ+" is field-viewed by its own package ("+p+") and carries no [GoBoxViews]; "+
				"its boxes minted before the first of() miss the view slot (a stub's stamp is the converter's, a hand-declared type's is its file's)")
		}
	}

	for k, p := range stamps {
		if _, ok := views[k]; !ok {
			findings = append(findings, k.pkg+": "+k.typ+" carries [GoBoxViews] ("+p+") but nothing its package compiles takes a field view of it; "+
				"every box of it pays the view slot for nothing")
		}
	}

	sort.Strings(findings)
	return findings, len(views), len(stamps)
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

	findings, viewed, stamped := scanBoxViewStamps(files, projects)

	if viewed == 0 || stamped == 0 {
		t.Fatalf("%d viewed own types, %d stamps under src/core: wrong root or a broken predicate", viewed, stamped)
	}

	for _, finding := range findings {
		t.Error(finding)
	}

	t.Logf("%d own field-viewed types, %d stamped", viewed, stamped)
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
			"namespace go;\n" +
			"[GoBoxViews] public partial struct Prop {}\n" +
			"[GoBoxViews] [GoValueClone(\"V\")] public partial struct Boxed {}\n" +
			"public partial struct Far2 {}\n" +
			"public partial struct Namesake {}\n" +
			"[GoBoxViews] public partial struct Full {}\n",
		"src/core/p/p.cs": cls + "  x = a.of(Boxed.ᏑV); y = b.of(q_package.Other.ᏑW); z = c.of(Alias.ᏑZ);\n" +
			"  // w = d.of(Commented.ᏑQ);\n}\n" +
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

		findings, _, _ := scanBoxViewStamps(files, nil)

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

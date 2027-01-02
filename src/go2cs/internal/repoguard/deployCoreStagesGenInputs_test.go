// deployCoreStagesGenInputs_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// deploy-core.ps1 stages a runtime root that a converted program builds against: src/core at <root>/core,
// every analyzer project a core project references at <root>/gen/<name>, and version.props at <root>. An
// analyzer project also reaches files OUTSIDE its own folder by relative path (`..\..\X`), and each of those
// resolves against the deployed layout too. A file it reaches that deploy-core does not stage breaks every
// deployed build: go2cs-gen has embedded ..\..\go2cs\fieldAccessCollisions.txt since 810b9bb208 (2026-10-17),
// deploy-core never staged src/go2cs, and the deployed go2cs-gen failed CS1566, so nothing built in a deployed
// root for five weeks (measured 2026-11-25, R, while measuring the twin opt-in; COORD 20261125T191726Z). No CI
// step runs deploy-core.
//
// The guard: every `..\..\` path in each core-referenced analyzer project is either under core/ (deploy-core
// copies src/core whole) or named in deploy-core.ps1 itself. A path the script does not name, outside core/,
// fails by name.
var genOutsideInclude = regexp.MustCompile(`(?:Include|Project)="\.\.[\\/]\.\.[\\/]([^"]+)"`)

func TestDeployCoreStagesEveryGenInput(t *testing.T) {
	script := strings.ReplaceAll(readRepoFile(t, "src/deploy-core.ps1"), `\`, "/")
	sawCore, sawOther := false, false

	for _, name := range coreAnalyzerProjects(t) {
		relProject := "src/gen/" + name + "/" + name + ".csproj"
		csproj := readRepoFile(t, relProject)

		for _, m := range genOutsideInclude.FindAllStringSubmatch(csproj, -1) {
			rel := path.Clean(strings.ReplaceAll(m[1], `\`, "/"))

			if strings.HasPrefix(rel, "core/") {
				sawCore = true
				continue
			}

			sawOther = true

			if !strings.Contains(script, "'"+rel+"'") {
				t.Errorf("%s reaches ..\\..\\%s, which deploy-core.ps1 does not stage: a deployed %s cannot build (stage it at <root>/%s, as version.props is)", relProject, rel, name, rel)
			}
		}
	}

	// The two shapes the guard distinguishes must both be live, or one arm is reading nothing.
	if !sawCore || !sawOther {
		t.Fatalf("expected both a core/ path and a non-core path among the analyzer projects' ..\\..\\ includes (core=%v other=%v)", sawCore, sawOther)
	}
}

// The standard library's projects take their settings from src/core/Directory.Build.props and from the files of
// golib's that src/Directory.Build.targets imports. Until 2027-01-01 deploy-core.ps1 left the first behind and wrote
// nothing for the second, so a deployed library built without twins, without the trim mark and with GO2CS0022 about its
// own files (J595). The guard: the props is staged, and each golib file the repository's targets imports is imported
// by the Directory.Build.targets the script writes into core/.
var golibTargetsImport = regexp.MustCompile(`<Import Project="\$\(MSBuildThisFileDirectory\)(?:core/)?golib/buildTransitive/(go\.lib\.[a-z]+\.targets)"`)

func TestDeployCoreGivesTheLibraryItsBuildFiles(t *testing.T) {
	script := readRepoFile(t, "src/deploy-core.ps1")
	start := strings.Index(script, "$targetsContent = @'")

	if start < 0 {
		t.Fatal("deploy-core.ps1 writes no Directory.Build.targets into core/: the deployed library has no twins")
	}

	content := script[start:]
	content = content[:strings.Index(content, "</Project>")]

	written := map[string]bool{}

	for _, m := range golibTargetsImport.FindAllStringSubmatch(content, -1) {
		written[m[1]] = true
	}

	repository := golibTargetsImport.FindAllStringSubmatch(readRepoFile(t, "src/Directory.Build.targets"), -1)

	if len(repository) < 5 {
		t.Fatalf("read %d imports of golib's targets in src/Directory.Build.targets, expected at least 5", len(repository))
	}

	for _, m := range repository {
		if !written[m[1]] {
			t.Errorf("src/Directory.Build.targets imports golib's %s and the file deploy-core.ps1 writes into core/ does not: a deployed library builds without it", m[1])
		}
	}

	for _, m := range regexp.MustCompile(`-ExcludeFiles @\(([^)]*)\)`).FindAllStringSubmatch(script, -1) {
		if strings.Contains(m[1], "Directory.Build.props") {
			t.Error("deploy-core.ps1 leaves src/core/Directory.Build.props behind: the deployed library has no twins and no trim mark")
		}
	}
}

// deploy-core.ps1 stages the analyzer projects by DERIVING them from the core projects' Analyzer references.
// Until 2026-11-29 it copied gen/go2cs-gen by name, so go2cs-arrays-gen (bee5b04281, 2026-11-13), which
// core/go.arrays references, never reached a deploy root: MSBuild skipped the missing project with only warning
// MSB9008, go.arrays built with no array family, deploy-core's own verify build stayed green because no
// standard-library package uses one, and golang.org/x/sys/windows, the first consumer with an inline array, failed
// with 73 CS0246 'arrayN<>' errors (R's Windows visitor walkthrough, ConvertingAModule's local-standard-library
// path at f015f9e960).
//
// The guard: the core projects reference at least the two analyzers by both spellings, and the script derives
// its staged set from those references rather than naming an analyzer to copy.
//
// A reference is read element by element and then attribute by attribute, so the order of its attributes does not
// matter, and a csproj carrying more ReferenceOutputAssembly="false" than the analyzer elements read (an element the
// pattern cannot delimit, such as one with a '>' inside a Condition) fails by name rather than reading green over a
// skipped reference (P3's review of 650024abd5, 2026-11-29). deploy-core.ps1 applies the same two rules.
var (
	coreProjectReference = regexp.MustCompile(`<ProjectReference\b[^>]*>`)
	coreIncludeAttribute = regexp.MustCompile(`\bInclude="([^"]+)"`)
)

// The attribute is the one of every reference to a build project, loaded as an Analyzer or not: golib builds
// go2cs-consumer-analyzers for its package alone, and its absence printed MSB9008 in a deployed root (J595).
const coreAnalyzerAttribute = `ReferenceOutputAssembly="false"`

func TestDeployCoreStagesEveryCoreAnalyzer(t *testing.T) {
	names := coreAnalyzerProjects(t)

	for _, want := range []string{"go2cs-gen", "go2cs-arrays-gen", "go2cs-consumer-analyzers"} {
		if sort.SearchStrings(names, want) == len(names) || names[sort.SearchStrings(names, want)] != want {
			t.Fatalf("no core project references gen/%s as an Analyzer (read %v): the guard's pattern no longer matches the projects, so it reads nothing", want, names)
		}
	}

	script := strings.ReplaceAll(readRepoFile(t, "src/deploy-core.ps1"), `\`, "/")

	if !strings.Contains(script, "$analyzerAttribute = '"+coreAnalyzerAttribute+"'") {
		t.Errorf("deploy-core.ps1 does not derive its analyzer set from the core projects' Analyzer references, so an analyzer a core project gains is never staged (the core projects reference %v)", names)
	}

	for _, name := range names {
		if strings.Contains(script, "'gen/"+name+"')") {
			t.Errorf("deploy-core.ps1 copies gen/%s by name: stage the analyzers from the derived set, so none can be left behind", name)
		}
	}
}

// coreAnalyzerProjects returns the src/gen project folders that src/core's deployable projects (every .csproj
// but *.tests.csproj, which deploy-core does not stage) reference as an Analyzer, in either spelling:
// $(go2csPath)gen/<name>/... (converted packages) or a relative ../../gen/<name>/... (hand-owned ones). An
// analyzer reference that resolves anywhere but a project under src/gen fails, since nothing else is staged.
func coreAnalyzerProjects(t *testing.T) []string {
	t.Helper()

	root := repoRootFromPackageDir(t)
	srcDir := filepath.Join(root, "src")
	genDir := filepath.Join(srcDir, "gen") + string(filepath.Separator)
	seen := map[string]bool{}
	spellings := map[bool]bool{}

	err := filepath.WalkDir(filepath.Join(srcDir, "core"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			switch d.Name() {
			case "bin", "obj", "Generated", ".vs":
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(d.Name(), ".csproj") || strings.HasSuffix(d.Name(), ".tests.csproj") {
			return nil
		}

		data, err := os.ReadFile(p)

		if err != nil {
			return err
		}

		text := string(data)
		var analyzerElements []string

		for _, element := range coreProjectReference.FindAllString(text, -1) {
			if strings.Contains(element, coreAnalyzerAttribute) {
				analyzerElements = append(analyzerElements, element)
			}
		}

		if mentions := strings.Count(text, coreAnalyzerAttribute); mentions != len(analyzerElements) {
			t.Errorf("%s carries %d %s but %d analyzer ProjectReference element(s) could be read: a reference the pattern cannot delimit would be skipped by deploy-core.ps1 and by this guard", p, mentions, coreAnalyzerAttribute, len(analyzerElements))
		}

		for _, element := range analyzerElements {
			m := coreIncludeAttribute.FindStringSubmatch(element)

			if m == nil {
				t.Errorf("%s has an analyzer ProjectReference with no Include: %s", p, element)
				continue
			}

			include := strings.ReplaceAll(m[1], `\`, "/")
			viaGo2csPath := strings.HasPrefix(include, "$(go2csPath)")

			var resolved string

			if viaGo2csPath {
				resolved = filepath.Join(srcDir, filepath.FromSlash(strings.TrimPrefix(include, "$(go2csPath)")))
			} else {
				resolved = filepath.Join(filepath.Dir(p), filepath.FromSlash(include))
			}

			if !strings.HasPrefix(resolved, genDir) {
				t.Errorf("%s references the analyzer %s, which is not under src/gen: deploy-core stages only src/gen", p, m[1])
				continue
			}

			if _, err := os.Stat(resolved); err != nil {
				t.Errorf("%s references the analyzer %s, which does not exist", p, m[1])
				continue
			}

			seen[strings.SplitN(filepath.ToSlash(strings.TrimPrefix(resolved, genDir)), "/", 2)[0]] = true
			spellings[viaGo2csPath] = true
		}

		return nil
	})

	if err != nil {
		t.Fatalf("walking src/core: %v", err)
	}

	if !spellings[true] || !spellings[false] {
		t.Fatalf("expected both analyzer reference spellings in src/core ($(go2csPath)gen/... and ../../gen/...), read go2csPath=%v relative=%v", spellings[true], spellings[false])
	}

	names := make([]string, 0, len(seen))

	for name := range seen {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

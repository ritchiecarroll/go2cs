// newcomerHour_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go2cs/internal/sourcemeta"
)

// What a person met in the first hour with a program of their own (2026-12-28, lane C5).

// TestAddedReferenceStaysInItsProject: dotnet add package and dotnet add reference write into the converted project, and the next
// conversion wrote the project anew without them.
func TestAddedReferenceStaysInItsProject(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go":   "package main\n\nimport \"example.com/prog/b\"\n\nfunc main() { b.B() }\n",
		"b/b.go":    "package b\n\nfunc B() {}\n",
		"b/more.go": "package b\n\nfunc More() {}\n",
	}), t.TempDir()

	project := filepath.Join(out, "src", "example.com", "prog", "example.com.prog.csproj")
	outputsRun(t, dir, out)
	first := readText(t, project)

	// dotnet writes into an ItemGroup that is there, and writes the elements of the file anew.
	edit := func(old, new string) {
		t.Helper()

		text := readText(t, project)

		if strings.Count(text, old) != 1 {
			t.Fatalf("the project holds %q %d times:\n%s", old, strings.Count(text, old), text)
		}

		if err := os.WriteFile(project, []byte(strings.Replace(text, old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	added := []string{
		`<PackageReference Include="Newtonsoft.Json" Version="13.0.4" />`,
		`<PackageReference Include="My.Tool" Version="1.0.0"><PrivateAssets>all</PrivateAssets></PackageReference>`,
		`<ProjectReference Include="..\..\..\..\mine\mine.csproj" />`,
	}

	edit("</Project>", "  <ItemGroup>\n    "+strings.Join(added, "\n    ")+"\n  </ItemGroup>\n</Project>")
	writeModuleFiles(t, dir, map[string]string{"main.go": "package main\n\nimport \"example.com/prog/b\"\n\nfunc main() { b.B(); b.More() }\n"})

	output := outputsRun(t, dir, out)
	second := readText(t, project)

	for _, reference := range added {
		if strings.Count(second, reference) != 1 {
			t.Errorf("%s is not in the new project once:\n%s", reference, second)
		}
	}

	if want := "What you added to a project stays in it:\n  " + project + ": Newtonsoft.Json, My.Tool, ..\\..\\..\\..\\mine\\mine.csproj\n"; !strings.Contains(output, want) ||
		strings.Contains(output, "by hand") || fileExists(project+".edited") {
		t.Errorf("the run must say\n%s\nand nothing of a project changed by hand:\n%s", want, output)
	}

	// It stays from then on, with no word and the same bytes, and so does another version of it.
	if output := outputsRun(t, dir, out); readText(t, project) != second || strings.Contains(output, "you added") {
		t.Errorf("the third conversion:\n%s", output)
	}

	edit("13.0.4", "13.0.5")

	if output := outputsRun(t, dir, out); !strings.Contains(readText(t, project), `"13.0.5"`) || strings.Contains(output, "by hand") {
		t.Errorf("another version of the package:\n%s", output)
	}

	// Taken out by its owner, it stays out.
	edit(strings.Replace(added[0], "13.0.4", "13.0.5", 1), "")

	if output := outputsRun(t, dir, out); strings.Contains(readText(t, project), "Newtonsoft") || strings.Contains(output, "by hand") {
		t.Errorf("a package its owner took out:\n%s", output)
	}

	// Another change beside it: the reference is carried over, and the changed project is kept, since it holds more than that.
	edit("</Project>", "  <ItemGroup Condition=\"'$(OS)' == 'Unix'\">\n    <PackageReference Include=\"Only.Unix\" Version=\"2.0.0\" />\n  </ItemGroup>\n"+
		"  <PropertyGroup>\n    <Company>mine</Company>\n  </PropertyGroup>\n</Project>")

	if output := outputsRun(t, dir, out); !strings.Contains(readText(t, project), `<PackageReference Condition="'$(OS)' == 'Unix'" Include="Only.Unix" Version="2.0.0" />`) ||
		!strings.Contains(readText(t, project+".edited"), "<Company>mine</Company>") || !strings.Contains(output, project+".edited\n") {
		t.Errorf("a reference and another change:\n%s\n%s", output, readText(t, project))
	}

	if strings.Contains(first, "GoHandOwnReferences\">") {
		t.Error("a project nobody changed has the group")
	}
}

// TestReferenceThatMayBeGo2cssOwnIsNotCarried: the exact version of a mapped package, or a project of this output, may be what the
// conversion before wrote for an import that is gone. Carried over, it would bring a package in twice. The changed project is kept.
func TestReferenceThatMayBeGo2cssOwnIsNotCarried(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go": "package main\n\nimport \"example.com/prog/b\"\n\nfunc main() { b.B() }\n",
		"b/b.go":  "package b\n\nfunc B() {}\n",
	}), t.TempDir()

	project := filepath.Join(out, "src", "example.com", "prog", "example.com.prog.csproj")
	outputsRun(t, dir, out)

	if !strings.Contains(readText(t, project), "example.com.prog.b.csproj") {
		t.Fatalf("the fixture's project names no project of the output:\n%s", readText(t, project))
	}

	mapped := `<PackageReference Include="nugetgo.example.com.gone" Version="[1.0.0]" />`
	changed := strings.Replace(readText(t, project), "</Project>", "  <ItemGroup>\n    "+mapped+"\n  </ItemGroup>\n</Project>", 1)

	if err := os.WriteFile(project, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}

	writeModuleFiles(t, dir, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	output := outputsRun(t, dir, out)

	if text := readText(t, project); strings.Contains(text, "nugetgo.example.com.gone") || strings.Contains(text, "example.com.prog.b.csproj") {
		t.Errorf("a reference of go2cs's own was carried over:\n%s", text)
	}

	if !strings.Contains(readText(t, project+".edited"), mapped) || !strings.Contains(output, project+".edited\n") || strings.Contains(output, "you added") {
		t.Errorf("the changed project must be kept and named:\n%s", output)
	}
}

// TestOutputHasAGitIgnore: the page says to commit the C#, and git took the build output of .artifacts along, 336 files of 357.
func TestOutputHasAGitIgnore(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n"}), t.TempDir()
	outputsRun(t, dir, out)

	if ignore := readText(t, out, ".gitignore"); !strings.Contains(ignore, "\n/.artifacts/\n") || strings.Contains(readText(t, out, outputsLockFileName), "gitignore") {
		t.Errorf("the .gitignore:\n%s", ignore)
	}

	if err := os.WriteFile(filepath.Join(out, ".gitignore"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if outputsRun(t, dir, out); readText(t, out, ".gitignore") != "mine\n" {
		t.Error("a person's .gitignore was written over")
	}

	// A folder whose Directory.Build.props is somebody else's builds elsewhere, and gets none.
	other := t.TempDir()
	writeModuleFiles(t, other, map[string]string{"Directory.Build.props": "<Project />\n"})

	if outputsRun(t, dir, other); fileExists(filepath.Join(other, ".gitignore")) {
		t.Error("a folder with a Directory.Build.props of its own got a .gitignore")
	}
}

// TestGoCommandForAUserWithoutGo: "Run go mod tidy" was said to people who have no Go, as the first page promises they need none.
func TestGoCommandForAUserWithoutGo(t *testing.T) {
	saved := goBesidePath
	t.Cleanup(func() { goBesidePath = saved })

	quoted := `"/a b/bin/go"`

	if runtime.GOOS == "windows" {
		quoted = "& " + quoted
	}

	for path, want := range map[string]string{"": "go", "/cache/bin/go": "/cache/bin/go", "/a b/bin/go": quoted} {
		if goBesidePath = path; goCommandForUser() != want {
			t.Errorf("for %q: %s, want %s", path, goCommandForUser(), want)
		}
	}

	// It is read from the user's PATH, before go2cs puts its own Go there.
	goBesidePath = ""
	root := t.TempDir()
	environment := map[string]string{"PATH": "/usr/bin"}
	provisioner := &toolchainProvisioner{goos: runtime.GOOS, getenv: func(name string) string { return environment[name] },
		setenv: func(name, value string) error { environment[name] = value; return nil }}

	if err := provisioner.export(root); err != nil || goBesidePath != "" {
		t.Errorf("with a go on PATH: %q, %v", goBesidePath, err)
	}

	t.Setenv("PATH", t.TempDir())

	if err := provisioner.export(root); err != nil || goBesidePath != filepath.Join(root, "bin", "go"+exeSuffix(runtime.GOOS)) {
		t.Errorf("with none: %q, %v", goBesidePath, err)
	}

	folder := t.TempDir()
	writeModuleFiles(t, folder, map[string]string{"main.go": "package main\n"})

	if text := refuseFolderWithoutGoMod(folder, t.TempDir()).Error(); !strings.Contains(text, "\n  "+goCommandForUser()+" mod init ") || !strings.HasSuffix(text, "\n  "+goCommandForUser()+" mod tidy") {
		t.Errorf("the commands do not run without Go:\n%s", text)
	}
}

// TestModuleWhosePackageIsForAnotherReleaseTakesOneLine: on the day of a release every module's package is for the one before, and
// the run listed each version of each with its reason, twice.
func TestModuleWhosePackageIsForAnotherReleaseTakesOneLine(t *testing.T) {
	const id = "nugetgo.example.test.shape"

	mod := thirdPartyModule{path: modShape.path, version: "v1.300.0"}
	fixture := newNuGetMapFixture(t)
	older := func(release string) []byte {
		return buildNupkg(t, map[string]string{sourcemeta.EntryPath: selfDescription(t, mod.path, mod.version, release, nil)})
	}

	fixture.publish(id, map[string][]byte{"1.300.0": older("1.24.13.5"), "1.300.0.1": older("1.24.13.7")})

	report := func(debug bool) string {
		t.Helper()

		decisions := []nugetMapDecision{{module: mod.path, version: mod.version, mapped: true, nugetID: id, status: "community", layer: nugetMapRegistryURL}}
		applied, warnings, err := substituteNuGetMappings(decisions, map[string]thirdPartyModule{mod.path: mod}, t.TempDir(), false, debug, nil)

		if err != nil || len(applied) != 0 {
			t.Fatalf("applied %v, %v", applied, err)
		}

		return formatNuGetMapReport(decisions, warnings, nugetMapSourceList(nugetMapOptions{}))
	}

	want := "  " + mod.path + "@" + mod.version + "  ->  converted from its source: its newest package is for go2cs 1.24.13.7, not for this one\n"

	if text := report(false); !strings.HasSuffix(text, want) || strings.Count(text, mod.path) != 1 || strings.Contains(text, "WARNING") {
		t.Errorf("one line, and no warning:\n%s", text)
	}

	if text := report(true); !strings.Contains(text, id+"@1.300.0.1 was built for go2cs 1.24.13.7") || !strings.Contains(text, id+"@1.300.0 was built for go2cs 1.24.13.5") {
		t.Errorf("-debug says all:\n%s", text)
	}

	// Another reason among them is said in full, as a warning.
	another := newNuGetMapFixture(t)
	another.publish(id, map[string][]byte{"1.300.0": older("1.24.13.5"), "1.300.0.1": buildNupkg(t, map[string]string{"lib/net10.0/x.dll": "MZ"})})

	if text := report(false); !strings.Contains(text, "WARNING") || !strings.Contains(text, sourcemeta.EntryPath) {
		t.Errorf("a package that does not describe itself:\n%s", text)
	}
}

// TestProgramIsNotWarnedOfItsPackagesLicense: it matters to somebody who packs, and the build says it there.
func TestProgramIsNotWarnedOfItsPackagesLicense(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go": "package main\n\nimport \"example.com/prog/b\"\n\nfunc main() { b.B() }\n",
		"b/b.go":  "package b\n\nfunc B() {}\n",
	}), t.TempDir()

	if output := outputsRun(t, dir, out); strings.Contains(output, "license") || !strings.Contains(output, "Converting 2 packages in") {
		t.Errorf("the run:\n%s", output)
	}

	if targets := readText(t, out, "Directory.Build.targets"); !strings.Contains(targets, `BeforeTargets="GenerateNuspec"`) || !strings.Contains(targets, "names no license") {
		t.Errorf("the build says nothing when a package is made:\n%s", targets)
	}

	if output := outputsRun(t, newcomerModule(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n"}), t.TempDir()); !strings.Contains(output, "Converting 1 package in") {
		t.Errorf("one package:\n%s", output)
	}
}

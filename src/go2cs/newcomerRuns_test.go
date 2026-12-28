// newcomerRuns_test.go - Gbtc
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
)

// What somebody meets who uses go2cs for the first time, each done on purpose (C5, 2026-12-28). Every case goes through the
// command line, since what is read there is the point.

// newcomerRun converts dir into out with -recurse, from an empty runtime root, and returns the output with \n line ends.
func newcomerRun(t *testing.T, dir, out string, more ...string) (string, int) {
	t.Helper()
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")

	output, code := runCLIExit(t, filepath.Dir(dir), append(append([]string{"-recurse", "-go2cspath", t.TempDir()}, more...), dir, out)...)

	return strings.ReplaceAll(output, "\r\n", "\n"), code
}

// newcomerModule writes a module of the given files below a new folder and returns its directory.
func newcomerModule(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), "prog")
	files["go.mod"] = "module example.com/prog\n\ngo 1.23\n"
	writeModuleFiles(t, dir, files)

	return dir
}

const newcomerMain = "package main\n\nimport \"fmt\"\n\ntype money int\n\nfunc main() { fmt.Println(money(5)) }\n"

// TestCSharpOfARemovedGoFileIsSetAside: a Go file deleted from the program left its C# in the output, and every later build took
// it: a String method that was gone still wrote "five euros" where Go wrote 5, with no word from any step, and a renamed file
// stopped the build with CS0111. The file is kept beside the others under a name that is not built, and the run names it.
func TestCSharpOfARemovedGoFileIsSetAside(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go": newcomerMain,
		"text.go": "package main\n\nfunc (m money) String() string { return \"five euros\" }\n",
		"vars.go": "package main\n\nvar unused = 7\n",
	}), t.TempDir()

	project := filepath.Join(out, "src", "example.com", "prog")
	exists := func(name string) bool { _, err := os.Stat(filepath.Join(project, name)); return err == nil }

	if output, code := newcomerRun(t, dir, out); code != 0 || !exists("text.cs") || !exists("vars.cs") || strings.Contains(output, "set aside") {
		t.Fatalf("the first conversion (exit %d):\n%s", code, output)
	}

	// What is not go2cs's own stays: a file somebody wrote beside the converted ones, one in the converted package's class
	// too, and a hand-owned one. So does the converted test of a -tests run into the same folder, which the program's project
	// leaves out of its build.
	kept := map[string]string{
		"Mine.cs":      "namespace Mine;\n\nstatic class Hello { }\n",
		"Partial.cs":   "namespace go.example.com;\n\npartial class main_package {\n    static int mine;\n}\n",
		"main_test.cs": "namespace go.example.com;\n\npartial class main_package {\n} // end main_package\n",
		"owned.cs":     "using go;\n\n[module: GoManualConversion]\n\nnamespace go.example.com;\n\npartial class main_package {\n} // end main_package\n",
	}

	writeModuleFiles(t, project, kept)

	for _, name := range []string{"text.go", "vars.go"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Rename(filepath.Join(dir, "main.go"), filepath.Join(dir, "app.go")); err != nil {
		t.Fatal(err)
	}

	output, code := newcomerRun(t, dir, out)

	if code != 0 {
		t.Fatalf("the second conversion ended with %d:\n%s", code, output)
	}

	for _, name := range []string{"main", "text", "vars"} {
		if exists(name+".cs") || !exists(name+".cs.old") {
			t.Errorf("%s.cs is still built, or not kept as %s.cs.old", name, name)
		}

		if !strings.Contains(output, "  "+filepath.Join(project, name+".cs")+" -> "+name+".cs.old ("+name+".go is gone)\n") {
			t.Errorf("the run does not name %s.cs:\n%s", name, output)
		}
	}

	for name := range kept {
		if !exists(name) {
			t.Errorf("%s is not go2cs's own, and is gone", name)
		}
	}

	if !exists("app.cs") || !exists("package_info.cs") {
		t.Error("a file of this conversion is gone")
	}

	if again, _ := newcomerRun(t, dir, out); strings.Contains(again, "set aside") || !exists("text.cs.old") {
		t.Errorf("a further conversion has nothing to set aside:\n%s", again)
	}
}

// TestCgoProgramWithoutTheOptionNamesIt: go2cs reads a module without cgo, so a program that imports "C" was "no packages found",
// and one with a second file was reported as converted, with an undefined name, and could not build.
func TestCgoProgramWithoutTheOptionNamesIt(t *testing.T) {
	const twice = "package main\n\n// static int twice(int x) { return 2 * x; }\nimport \"C\"\n\n"

	for name, files := range map[string]map[string]string{
		"alone":            {"c.go": twice + "func main() { println(int(C.twice(21))) }\n"},
		"beside a Go file": {"c.go": twice + "func double(x int) int { return int(C.twice(C.int(x))) }\n", "main.go": "package main\n\nfunc main() { println(double(21)) }\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := newcomerModule(t, files)
			output, code := newcomerRun(t, dir, t.TempDir())

			if code != 1 || !strings.Contains(output, filepath.Join(dir, "c.go")+"\n") || !strings.Contains(output, "with the option -cgo") || strings.Contains(output, "no packages found") {
				t.Errorf("exit %d, want 1 and a text that names c.go and -cgo:\n%s", code, output)
			}
		})
	}

	// A package that has a way without cgo converts as before.
	dir := newcomerModule(t, map[string]string{"c.go": twice + "func double(x int) int { return int(C.twice(C.int(x))) }\n",
		"nocgo.go": "//go:build !cgo\n\npackage main\n\nfunc double(x int) int { return 2 * x }\n", "main.go": "package main\n\nfunc main() { println(double(21)) }\n"})

	if output, code := newcomerRun(t, dir, t.TempDir()); code != 0 || strings.Contains(output, "-cgo") {
		t.Errorf("a program with a file for !cgo (exit %d):\n%s", code, output)
	}
}

// TestConversionWithoutAStandardLibraryNamesRecurseNuget: `go2cs prog out` wrote C# that cannot build, behind a warning on
// "ImportedTypeAliases blocks" and "deploy-core".
func TestConversionWithoutAStandardLibraryNamesRecurseNuget(t *testing.T) {
	dir := newcomerModule(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	root := t.TempDir()
	output, _ := runCLIExit(t, dir, "-go2cspath", root, dir, t.TempDir())

	if !strings.Contains(output, "cannot build") || !strings.Contains(output, "go2cs -recurse=nuget <input> <output>") || !strings.Contains(output, root) ||
		strings.Contains(output, "ImportedTypeAliases") || strings.Contains(output, "deploy-core") {
		t.Errorf("the warning must name -recurse=nuget, in words of its reader:\n%s", output)
	}
}

// TestFolderWithoutGoModSaysWhatItSees: go mod init is the cure where a program is; an empty folder has none, and a folder above
// modules is only one folder too high.
func TestFolderWithoutGoModSaysWhatItSees(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty")
	writeModuleFiles(t, empty, map[string]string{"notes.txt": "x"})

	if output, code := newcomerRun(t, empty, t.TempDir()); code != 1 || !strings.Contains(output, empty+" has no Go files and no go.mod file") || strings.Contains(output, "go mod init") {
		t.Errorf("an empty folder (exit %d):\n%s", code, output)
	}

	above := filepath.Join(t.TempDir(), "work")
	writeModuleFiles(t, above, map[string]string{"one/go.mod": "module example.com/one\n", "tools/two/go.mod": "module example.com/two\n", ".git/three/go.mod": "module x\n"})

	output, code := newcomerRun(t, above, t.TempDir())
	want := "\n  " + filepath.Join(above, "one") + "\n  " + filepath.Join(above, "tools", "two") + "\n"

	if code != 1 || !strings.Contains(output, want) || strings.Contains(output, "go mod init") || strings.Contains(output, "three") {
		t.Errorf("a folder above two modules (exit %d), want%s:\n%s", code, want, output)
	}
}

// TestCSharpOfAnotherTargetIsSetAsideByItsName: a second conversion into the same folder, for another system, leaves out files the
// first one had. They are set aside too, since the two never build together, and the run says for which target.
func TestCSharpOfAnotherTargetIsSetAsideByItsName(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go":      "package main\n\nfunc main() { println(name()) }\n",
		"n_windows.go": "package main\n\nfunc name() string { return \"windows\" }\n",
		"n_linux.go":   "package main\n\nfunc name() string { return \"linux\" }\n",
	}), t.TempDir()

	newcomerRun(t, dir, out, "-platforms", "windows/amd64")
	output, code := newcomerRun(t, dir, out, "-platforms", "linux/amd64")

	if want := " -> n_windows.cs.old (n_windows.go is not built for linux/amd64)\n"; code != 0 || !strings.Contains(output, want) || strings.Contains(output, "is gone") {
		t.Errorf("exit %d, want 0 and a line that ends with %q:\n%s", code, want, output)
	}
}

// TestRunEndsWithTheCommandThatStartsTheProgram: the last line of a run is the next step. A folder of its own in the output, four
// levels deep, was named nowhere, and dotnet run in any folder above it finds no project.
func TestRunEndsWithTheCommandThatStartsTheProgram(t *testing.T) {
	const program, library = "package main\n\nfunc main() {}\n", "package lib\n\nfunc One() int { return 1 }\n"
	host := runtime.GOOS + "/" + runtime.GOARCH
	other := "windows/amd64"

	if host == other {
		other = "linux/amd64"
	}

	for _, row := range []struct {
		name, out string
		files     map[string]string
		platform  string
		want      func(src string) string
	}{
		{"a program", "csharp", map[string]string{"main.go": program}, host,
			func(src string) string { return "\nRun it: dotnet run --project " + src + "\n" }},
		{"a folder with a space", "my programs", map[string]string{"main.go": program}, host,
			func(src string) string { return "\nRun it: dotnet run --project \"" + src + "\"\n" }},
		{"a library", "csharp", map[string]string{"lib.go": library}, host,
			func(src string) string {
				return "\nReference it: " + filepath.Join(src, "example.com.prog.csproj") + "\n"
			}},
		{"a library with two programs", "csharp", map[string]string{"lib.go": library, "cmd/one/main.go": program, "cmd/two/main.go": program}, host,
			func(src string) string {
				return "\nReference it: " + filepath.Join(src, "example.com.prog.csproj") + "\nRun one of the programs:\n  dotnet run --project " +
					filepath.Join(src, "cmd", "one") + "\n  dotnet run --project " + filepath.Join(src, "cmd", "two") + "\n"
			}},
		{"packages with no root", "csharp", map[string]string{"a/lib.go": library, "b/lib.go": library}, host,
			func(src string) string { return "\nReference its packages: 2 projects under " + src + "\n" }},
		{"another system", "csharp", map[string]string{"main.go": program}, other,
			func(src string) string { return "\nRun it on " + other + ": dotnet run --project " + src + "\n" }},
	} {
		t.Run(row.name, func(t *testing.T) {
			dir, out := newcomerModule(t, row.files), filepath.Join(t.TempDir(), row.out)
			t.Setenv("GoStdLibVersion", "1.26.12.2")
			output, code := runCLIExit(t, dir, "-recurse=nuget", "-nuget-map", "off", "-platforms", row.platform, dir, out)
			output = strings.ReplaceAll(output, "\r\n", "\n")

			if want := row.want(filepath.Join(out, "src", "example.com", "prog")); code != 0 || !strings.HasSuffix(output, want) {
				t.Errorf("exit %d, want 0 and at the end%s:\n%s", code, want, output)
			}
		})
	}

	// Where the C# cannot build there is nothing to run: no standard library at hand, or an import go.mod does not list.
	dir := newcomerModule(t, map[string]string{"main.go": program})

	if output, _ := newcomerRun(t, dir, t.TempDir()); strings.Contains(output, "Run it") {
		t.Errorf("a program that cannot build here:\n%s", output)
	}
}

// TestDownloadFailureAsksForGoModDownload: a private repository, or no network. The first line is go2cs's own, with the module.
func TestDownloadFailureAsksForGoModDownload(t *testing.T) {
	const git = "go: github.com/acme/secret@v1.0.0: reading github.com/acme/secret/go.mod at revision v1.0.0: exit status 128:\n" +
		"\tfatal: could not read Username for 'https://github.com': terminal prompts disabled"

	got := goModDownloadFailure("/work/prog", git).Error()
	want := "go2cs could not download github.com/acme/secret@v1.0.0, so nothing was converted.\n" +
		"Does \"go mod download\" work in this folder? /work/prog\nThe go command says:\n" + git

	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	if got := goModDownloadFailure("/work/prog", "something else").Error(); !strings.HasPrefix(got, "go2cs could not download what the program needs, so nothing was converted.\n") {
		t.Errorf("with no module named:\n%s", got)
	}
}

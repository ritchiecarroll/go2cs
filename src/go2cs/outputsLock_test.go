// outputsLock_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// outputsRun is a -recurse run of dir into out, which must succeed, and returns its output.
func outputsRun(t *testing.T, dir, out string) string {
	t.Helper()

	output, code := newcomerRun(t, dir, out)

	if code != 0 {
		t.Fatalf("the conversion ended with %d:\n%s", code, output)
	}

	return output
}

func readText(t *testing.T, elements ...string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(elements...))

	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func appendText(t *testing.T, text string, elements ...string) {
	t.Helper()

	path := filepath.Join(elements...)

	if err := os.WriteFile(path, []byte(readText(t, path)+text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestFileChangedByHandIsKept: a converted file somebody changed was written over at the next conversion, with no word, and so was
// a project that got a package by `dotnet add package`. The changed text is kept beside the new file, every one of them, and named.
func TestFileChangedByHandIsKept(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{
		"main.go": "package main\n\nfunc main() { println(\"one\") }\n",
		"text.go": "package main\n\nfunc text() string { return \"x\" }\n",
		"rest.go": "package main\n\nfunc rest() {}\n",
	}), t.TempDir()

	project := filepath.Join(out, "src", "example.com", "prog")
	exists := func(name string) bool { return fileExists(filepath.Join(project, name)) }
	edited := func(output, name string) bool {
		return strings.Contains(output, "  "+filepath.Join(project, name)+"\n")
	}

	outputsRun(t, dir, out)

	// Nothing changed, or only the line ends, as a checkout by git changes them: no word, and the same record.
	record := readText(t, out, outputsLockFileName)
	lf := strings.ReplaceAll(readText(t, project, "main.cs"), "\r\n", "\n")

	if err := os.WriteFile(filepath.Join(project, "main.cs"), []byte(lf), 0o644); err != nil {
		t.Fatal(err)
	}

	if output := outputsRun(t, dir, out); strings.Contains(output, "by hand") || exists("main.cs.edited") || readText(t, out, outputsLockFileName) != record {
		t.Fatalf("a run over unchanged files:\n%s", output)
	}

	// Changed by hand, and the Go changed too: one file, the project, and one whose Go file is gone.
	appendText(t, "// my work\n", project, "main.cs")
	appendText(t, "// my text\n", project, "text.cs")
	appendText(t, "<!-- my package -->\n", project, "example.com.prog.csproj")
	writeModuleFiles(t, dir, map[string]string{"main.go": "package main\n\nfunc main() { println(\"two\") }\n"})

	if err := os.Remove(filepath.Join(dir, "text.go")); err != nil {
		t.Fatal(err)
	}

	output := outputsRun(t, dir, out)

	for name, mine := range map[string]string{"main.cs": "// my work", "text.cs": "// my text", "example.com.prog.csproj": "<!-- my package -->"} {
		if !strings.Contains(readText(t, project, name+".edited"), mine) || !edited(output, name+".edited") {
			t.Errorf("%s.edited does not hold the changed text, or is not named:\n%s", name, output)
		}
	}

	if main := readText(t, project, "main.cs"); !strings.Contains(main, "two") || strings.Contains(main, "my work") {
		t.Errorf("main.cs is not the new conversion:\n%s", main)
	}

	if strings.Contains(readText(t, project, "example.com.prog.csproj"), "my package") || exists("text.cs") || exists("text.cs.old") || edited(output, "rest.cs.edited") {
		t.Errorf("the project is not the new one, text.cs is still built or set aside twice, or rest.cs was taken for changed:\n%s", output)
	}

	// A second change keeps the first.
	appendText(t, "// my second work\n", project, "main.cs")
	output = outputsRun(t, dir, out)

	if !strings.Contains(readText(t, project, "main.cs.edited"), "// my work") || !strings.Contains(readText(t, project, "main.cs.edited.2"), "// my second work") ||
		!edited(output, "main.cs.edited.2") || edited(output, "main.cs.edited") {
		t.Errorf("the second change:\n%s", output)
	}

	// A file marked as hand-owned is its owner's: it stays, and is no change by hand.
	marked := "[module: go.GoManualConversion]\r\n" + readText(t, project, "rest.cs")

	if err := os.WriteFile(filepath.Join(project, "rest.cs"), []byte(marked), 0o644); err != nil {
		t.Fatal(err)
	}

	if output := outputsRun(t, dir, out); strings.Contains(output, "by hand") || readText(t, project, "rest.cs") != marked {
		t.Errorf("a hand-owned file:\n%s", output)
	}

	// Without the record go2cs cannot tell, and writes over a file as it did before there was one.
	appendText(t, "// lost\n", project, "main.cs")

	if err := os.Remove(filepath.Join(out, outputsLockFileName)); err != nil {
		t.Fatal(err)
	}

	if output := outputsRun(t, dir, out); strings.Contains(output, "by hand") || exists("main.cs.edited.3") {
		t.Errorf("an output with no record:\n%s", output)
	}
}

// TestOutputsLockKnowsWhatIsGo2cssOwn: with the record a file that only looks converted, a copy somebody goes on from, stays.
func TestOutputsLockKnowsWhatIsGo2cssOwn(t *testing.T) {
	dir, out := newcomerModule(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n", "old.go": "package main\n\nfunc old() {}\n"}), t.TempDir()
	project := filepath.Join(out, "src", "example.com", "prog")

	outputsRun(t, dir, out)
	writeModuleFiles(t, project, map[string]string{"Copy.cs": "namespace go.example.com;\n\npartial class main_package {\n} // end main_package\n"})

	if err := os.Remove(filepath.Join(dir, "old.go")); err != nil {
		t.Fatal(err)
	}

	if output := outputsRun(t, dir, out); !fileExists(filepath.Join(project, "Copy.cs")) || !fileExists(filepath.Join(project, "old.cs.old")) {
		t.Errorf("Copy.cs must stay, and old.cs be set aside:\n%s", output)
	}
}

// TestOutputsLockIsTheSameEverywhere: it is committed with the C#, so it holds nothing of the machine, the folder or the time.
func TestOutputsLockIsTheSameEverywhere(t *testing.T) {
	files := func() map[string]string {
		return map[string]string{"main.go": "package main\n\nimport \"example.com/prog/b/c\"\n\nfunc main() { c.C() }\n", "b/c/c.go": "package c\n\nfunc C() {}\n"}
	}

	first, second := t.TempDir(), filepath.Join(t.TempDir(), "other place")
	outputsRun(t, newcomerModule(t, files()), first)
	outputsRun(t, newcomerModule(t, files()), second)

	one, two := readText(t, first, outputsLockFileName), readText(t, second, outputsLockFileName)

	if one != two {
		t.Errorf("two outputs of one program differ:\n%s\n%s", one, two)
	}

	var paths []string

	for _, line := range strings.Split(strings.TrimSuffix(one, "\n"), "\n") {
		if !strings.HasPrefix(line, "#") {
			paths = append(paths, strings.SplitN(line, " ", 2)[1])
		}
	}

	want := "src/example.com/prog/b/c/c.cs src/example.com/prog/b/c/example.com.prog.b.c.csproj src/example.com/prog/example.com.prog.csproj src/example.com/prog/main.cs"

	if got := strings.Join(paths, " "); got != want || strings.Contains(one, "\r") {
		t.Errorf("the paths:\n got %s\nwant %s", got, want)
	}
}

// TestOutputsLockOfARunThatStops: a package's lines leave the record before its files are written, and come back when it is done.
// So a run stopped between the two, and a -tests run, which keeps no record, raise no false alarm the next time.
func TestOutputsLockOfARunThatStops(t *testing.T) {
	root := t.TempDir()
	one, two := filepath.Join(root, "src", "one"), filepath.Join(root, "src", "two")
	writeModuleFiles(t, root, map[string]string{"src/one/a.cs": "a", "src/two/b.cs": "b"})

	lock, err := openOutputsLock(root, true)

	if err != nil {
		t.Fatal(err)
	}

	for dir, name := range map[string]string{one: "a.cs", two: "b.cs"} {
		if err := lock.record(dir, []string{filepath.Join(dir, name)}); err != nil {
			t.Fatal(err)
		}
	}

	whole := readText(t, root, outputsLockFileName)

	for _, recording := range []bool{true, false} {
		if err := os.WriteFile(filepath.Join(root, outputsLockFileName), []byte(whole), 0o644); err != nil {
			t.Fatal(err)
		}

		stopped, err := openOutputsLock(root, recording)

		if err != nil {
			t.Fatal(err)
		}

		if err := stopped.begin(one); err != nil {
			t.Fatal(err)
		}

		if left := readText(t, root, outputsLockFileName); strings.Contains(left, "src/one/") || !strings.Contains(left, "src/two/b.cs") {
			t.Errorf("recording %v: the record while package one is written:\n%s", recording, left)
		}

		if err := stopped.record(one, []string{filepath.Join(one, "a.cs")}); err != nil {
			t.Fatal(err)
		}

		if after := readText(t, root, outputsLockFileName); (after == whole) != recording {
			t.Errorf("recording %v: the record after package one:\n%s", recording, after)
		}
	}

	// A root with no record gets none from a -tests run.
	if other, err := openOutputsLock(t.TempDir(), false); err != nil || other != nil {
		t.Errorf("a -tests run in a root with no record: %v, %v", other, err)
	}

	if !bytes.Equal([]byte(outputTextHash([]byte("a\r\nb\n"))), []byte(outputTextHash([]byte("a\nb\r\n")))) {
		t.Error("line ends must not count")
	}
}

// TestSecondConversionWritesTheSameBytes: a dependency's LICENSE is copied beside its project, and the next conversion took that
// copy for a file of the user's and wrote the project in another form, once: a change in git, and in the record, with no cause.
func TestSecondConversionWritesTheSameBytes(t *testing.T) {
	isolateConverterPathGlobals(t)
	fixture := newModuleProxyFixture(t)
	appDir := filepath.Join(fixture.root, "licensed")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.test/licensed\n\ngo 1.23\n\nrequire example.test/dep v1.0.0\n\nreplace example.test/dep => ./dep\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport \"example.test/dep\"\n\nfunc main() { dep.D() }\n")
	writeModuleFile(t, filepath.Join(appDir, "dep", "go.mod"), "module example.test/dep\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "dep", "dep.go"), "package dep\n\nfunc D() {}\n")
	writeModuleFile(t, filepath.Join(appDir, "dep", "LICENSE"), "the license of dep\n")

	project := filepath.Join(fixture.options.recurseOutputRoot, "pkg", "example.test", "dep", "example.test.dep.csproj")
	var projects, records []string

	for range 3 {
		if err := NewModuleConverter(fixture.options).ConvertModule(appDir); err != nil {
			t.Fatal(err)
		}

		projects, records = append(projects, readText(t, project)), append(records, readText(t, fixture.options.recurseOutputRoot, outputsLockFileName))
	}

	if projects[0] != projects[1] || projects[1] != projects[2] || records[0] != records[1] || records[1] != records[2] {
		t.Errorf("the project after the first and the second conversion:\n%s\n%s", projects[0], projects[1])
	}

	if !strings.Contains(projects[1], "<PackageLicenseFile>LICENSE</PackageLicenseFile>") {
		t.Errorf("the fixture's project names no copied license, so it measures nothing:\n%s", projects[1])
	}

	// A LICENSE of the user's own, with another text, is taken as theirs.
	writeModuleFile(t, filepath.Join(filepath.Dir(project), "LICENSE"), "my own\n")

	if err := NewModuleConverter(fixture.options).ConvertModule(appDir); err != nil {
		t.Fatal(err)
	}

	if own := readText(t, filepath.Dir(project), "LICENSE"); own != "my own\n" || readText(t, project) == projects[0] {
		t.Errorf("the user's own license was not kept as theirs: %q", own)
	}
}

// TestFileTheConverterFailsOnKeepsItsCSharp: a Go file that the converter fails on (GO2CS2008) is still in the program, so its C#
// of the run before stays, with a change made by hand in it, and stays in the record. Before, it was set aside as a file whose Go
// is gone. The control is gone.go, which is.
func TestFileTheConverterFailsOnKeepsItsCSharp(t *testing.T) {
	isolateConverterPathGlobals(t)
	fixture := newModuleProxyFixture(t)
	dir := newcomerModule(t, map[string]string{
		"main.go": "package main\n\nfunc main() { println(money(1).String()) }\n",
		"text.go": "package main\n\ntype money int\n\nfunc (m money) String() string { return \"x\" }\n",
		"gone.go": "package main\n\nfunc gone() {}\n",
	})

	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles(); visitFileFaultHook = nil })

	convert := func(failing string) string {
		t.Helper()

		visitFileFaultHook = func(path string) {
			if filepath.Base(path) == failing {
				panic("planted visitor fault")
			}
		}

		output := captureRecurseTagStdout(t, func() {
			if err := NewModuleConverter(fixture.options).ConvertModule(dir); err != nil {
				t.Fatal(err)
			}
		})

		if dropped := len(takeDroppedFiles()); (dropped == 1) != (failing != "") {
			t.Fatalf("%d files dropped, with %q to fail", dropped, failing)
		}

		return output
	}

	project := filepath.Join(fixture.options.recurseOutputRoot, "src", "example.com", "prog")
	record := func() string { return readText(t, fixture.options.recurseOutputRoot, outputsLockFileName) }
	textLine := func() string {
		for _, line := range strings.Split(record(), "\n") {
			if strings.HasSuffix(line, "/text.cs") {
				return line
			}
		}

		return ""
	}

	convert("")
	first := textLine()

	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}

	output := convert("text.go")

	if !fileExists(filepath.Join(project, "text.cs")) || !fileExists(filepath.Join(project, "gone.cs.old")) || fileExists(filepath.Join(project, "gone.cs")) {
		t.Errorf("text.cs must stay, and gone.cs be set aside:\n%s", output)
	}

	if first == "" || textLine() != first {
		t.Errorf("the record of text.cs: %q, then %q", first, textLine())
	}

	// Changed by hand, and the converter fails on it: the change is in place, not beside.
	appendText(t, "// my work\n", project, "text.cs")

	if output := convert("text.go"); !strings.Contains(readText(t, project, "text.cs"), "my work") || fileExists(filepath.Join(project, "text.cs.edited")) ||
		strings.Contains(output, "by hand") || textLine() != first {
		t.Errorf("a changed file the converter fails on:\n%s", output)
	}

	// The next conversion that writes it keeps the change.
	if output := convert(""); !strings.Contains(readText(t, project, "text.cs.edited"), "my work") || !strings.Contains(output, "by hand") {
		t.Errorf("the conversion after it:\n%s", output)
	}

	// The same with no record, as an output of 1.26.12.2 has none.
	if err := os.Remove(filepath.Join(fixture.options.recurseOutputRoot, outputsLockFileName)); err != nil {
		t.Fatal(err)
	}

	if output := convert("text.go"); !fileExists(filepath.Join(project, "text.cs")) {
		t.Errorf("with no record text.cs must stay:\n%s", output)
	}
}

// TestRunThatEndsWithAnErrorNamesWhatItMoved: a run moved files and then ended with an error, a go2cs.modules.lock it could not
// write, and said nothing of them. A folder in the lock's place stands for a read-only file, which does not stop root.
func TestRunThatEndsWithAnErrorNamesWhatItMoved(t *testing.T) {
	isolateConverterPathGlobals(t)
	fixture := newModuleProxyFixture(t)
	dir := fixture.app(t, "app", "v1.0.0")
	writeModuleFile(t, filepath.Join(dir, "gone.go"), "package main\n\nfunc gone() {}\n")

	if err := NewModuleConverter(fixture.options).ConvertModule(dir); err != nil {
		t.Fatal(err)
	}

	project := filepath.Join(fixture.options.recurseOutputRoot, "src", "example.test", "app")
	appendText(t, "// my work\n", project, "main.cs")

	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}

	// The lock is read when the run starts, so it becomes unwritable while a file is visited.
	lock := modulesLockPath(fixture.options.recurseOutputRoot)
	t.Cleanup(func() { visitFileFaultHook = nil })

	visitFileFaultHook = func(string) {
		visitFileFaultHook = nil

		if err := os.Remove(lock); err != nil {
			t.Error(err)
		}

		if err := os.Mkdir(lock, 0o755); err != nil {
			t.Error(err)
		}
	}

	var failure error

	output := captureRecurseTagStdout(t, func() { failure = NewModuleConverter(fixture.options).ConvertModule(dir) })

	if failure == nil || !strings.Contains(failure.Error(), modulesLockFileName) {
		t.Fatalf("the run must end with the lock's error, not %v", failure)
	}

	for _, moved := range []string{"gone.cs.old", "main.cs.edited"} {
		if !fileExists(filepath.Join(project, moved)) || strings.Count(output, moved) != 1 {
			t.Errorf("%s must be there, and be named once:\n%s", moved, output)
		}
	}
}

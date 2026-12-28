// moduleInputRefusal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestModuleInputRefusalsStandAlone: a -recurse run that cannot start from the folder it was given ends with exit code 1 and a
// text that is an instruction: no date and no "Recursive module conversion failed:" before it.
func TestModuleInputRefusalsStandAlone(t *testing.T) {
	const program = "package main\n\nfunc main() {}\n"

	for _, row := range []struct {
		name  string
		files map[string]string
		start string
		want  []string
	}{
		{"no go.mod", map[string]string{"main.go": program}, "{dir} has no go.mod file, and neither has a folder above it.\n",
			[]string{"\n  go mod init example.com/hello\n  go mod tidy\n", `"go2cs toolchain env"`}},
		{"no Go file", map[string]string{"go.mod": "module example.com/hello\n\ngo 1.23\n"}, "no packages found in module at ", nil},
		{"a newer Go", map[string]string{"go.mod": "module example.com/hello\n\ngo 1.99\n", "main.go": program}, "{dir} needs a newer Go than this go2cs converts with",
			[]string{"go.mod requires go >= 1.99"}},
		{"a go.mod that does not parse", map[string]string{"go.mod": "modul x\n", "main.go": program}, "the go command cannot read {dir}",
			[]string{"unknown directive: modul"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "hello")
			writeModuleFiles(t, dir, row.files)

			output, code := runCLIExit(t, filepath.Dir(dir), "-recurse", "-go2cspath", t.TempDir(), dir, t.TempDir())
			output = strings.ReplaceAll(output, "\r\n", "\n")

			if code != 1 {
				t.Errorf("exit code %d, want 1:\n%s", code, output)
			}

			if start := "\n" + strings.ReplaceAll(row.start, "{dir}", dir); !strings.Contains(output, start) {
				t.Errorf("no line begins with %q:\n%s", start[1:], output)
			}

			for _, want := range row.want {
				if !strings.Contains(output, want) {
					t.Errorf("the text lacks %q:\n%s", want, output)
				}
			}

			for _, not := range []string{"Recursive module conversion failed", "module cache", "synthesized"} {
				if strings.Contains(output, not) {
					t.Errorf("the text has %q:\n%s", not, output)
				}
			}
		})
	}
}

// TestFolderWithoutGoModInTheModuleCache: only there does the text speak of the cache, and it asks for a copy, since the cache
// is read-only.
func TestFolderWithoutGoModInTheModuleCache(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "mod")

	// A folder with a program in it: one with nothing of Go is told so instead (TestFolderWithoutGoModSaysWhatItSees).
	folder := func(elements ...string) string {
		dir := filepath.Join(elements...)
		writeModuleFiles(t, dir, map[string]string{"main.go": "package main\n"})

		return dir
	}

	inside := refuseFolderWithoutGoMod(folder(cache, "example.com", "gone@v1.0.0"), cache).Error()
	if !strings.Contains(inside, "lies in Go's module cache") || !strings.Contains(inside, filepath.Join(cache, "cache", "download")) || !strings.Contains(inside, "run in the copy:") {
		t.Errorf("a folder in the cache:\n%s", inside)
	}

	for _, dir := range []string{folder(filepath.Dir(cache), "modern", "hello"), folder(cache+"s", "hello")} {
		if outside := refuseFolderWithoutGoMod(dir, cache).Error(); strings.Contains(outside, "cache") || !strings.Contains(outside, "run in that folder:") {
			t.Errorf("a folder outside the cache:\n%s", outside)
		}
	}

	if unknown := refuseFolderWithoutGoMod(folder(cache, "hello [1]"), "").Error(); strings.Contains(unknown, "cache,") {
		t.Errorf("a host with no known cache:\n%s", unknown)
	}
}

// TestSuggestedModulePath: the command in the text must be one go mod init accepts.
func TestSuggestedModulePath(t *testing.T) {
	for folder, want := range map[string]string{
		"hello": "example.com/hello", "my-tool_2": "example.com/my-tool_2", "My Program": "example.com/myprogram", "für": "example.com/myprogram",
		"gone@v1.0.0": "example.com/myprogram", "v2": "example.com/v2", "v1": "example.com/myprogram", ".hidden": "example.com/myprogram",
	} {
		if got := suggestedModulePath(filepath.Join(t.TempDir(), folder)); got != want {
			t.Errorf("%q: got %s, want %s", folder, got, want)
		}
	}
}

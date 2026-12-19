// importResolutionCwd_test.go - Gbtc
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
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestConversionIgnoresWorkingDirectory converts one behavioral project from three working directories and requires
// byte-equal output, equal to the committed golden.
//
// getImportPackageInfo resolves an import with go/build, which runs `go list` in its context's Dir, the process's
// working directory when that is empty, and that directory decides the main module. Run from inside the importing
// module, a sub-package import resolved there; run from anywhere else, the lookup failed and fell through to the
// go/packages directory map. The two disagreed on ForeignCarrierVersionedPath, whose sub-package sits in the
// directory inf.v0: from the project the carrier got its rounder adapter and GoImplement record, from src/go2cs (where
// check-no-regression.ps1 runs) neither, so the corpus gate and the behavioral Target gate could not both pass.
//
// The working directories: the project itself (the behavioral runner's), this package's directory (the corpus
// gate's, another module), and a temporary directory that is in no module at all.
func TestConversionIgnoresWorkingDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the converter")
	}

	project, err := filepath.Abs(filepath.Join("..", "tests", "Behavioral", "ForeignCarrierVersionedPath"))

	if err != nil {
		t.Fatal(err)
	}

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	here, err := os.Getwd()

	if err != nil {
		t.Fatal(err)
	}

	cwds := []struct{ name, dir string }{
		{"the project", project},
		{"src/go2cs", here},
		{"outside any module", t.TempDir()},
	}

	outputs := make([]map[string][]byte, len(cwds))

	for i, cwd := range cwds {
		output := t.TempDir()
		var stderr bytes.Buffer
		cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, project, output)
		cmd.Dir = cwd.dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
		cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

		if err := cmd.Run(); err != nil {
			t.Fatalf("converting from %s: %v\n%s", cwd.name, err, stderr.String())
		}

		outputs[i] = readTree(t, output)
	}

	for i := 1; i < len(cwds); i++ {
		for _, name := range unionKeys(outputs[0], outputs[i]) {
			if !bytes.Equal(outputs[0][name], outputs[i][name]) {
				t.Errorf("%s differs between a conversion run from %s and one run from %s", name, cwds[0].name, cwds[i].name)
			}
		}
	}

	golden, err := os.ReadFile(filepath.Join(project, "main.cs"))

	if err != nil {
		t.Fatal(err)
	}

	normalize := func(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }

	if normalize(outputs[0]["main.cs"]) != normalize(golden) {
		t.Errorf("main.cs converted from %s is not the committed golden", cwds[0].name)
	}
}

// readTree reads every file under root, keyed by its slash-separated path relative to root.
func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()

	files := make(map[string][]byte)

	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		rel, err := filepath.Rel(root, path)

		if err != nil {
			return err
		}

		content, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = content

		return err
	})

	if err != nil {
		t.Fatal(err)
	}

	return files
}

// unionKeys returns the keys of a and b, sorted.
func unionKeys(a, b map[string][]byte) []string {
	seen := make(map[string]bool, len(a)+len(b))

	for key := range a {
		seen[key] = true
	}

	for key := range b {
		seen[key] = true
	}

	keys := make([]string, 0, len(seen))

	for key := range seen {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

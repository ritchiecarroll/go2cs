// unsupportedModule_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestGoJsonIsRefusedByName: go-json's encoder is refused at the conversion with the way out, and a module that takes
// go-json's path through a replace directive, one package over encoding/json, converts.
func TestGoJsonIsRefusedByName(t *testing.T) {
	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module github.com/goccy/go-json/internal/encoder\n\ngo 1.24\n",
		"encoder.go": "package encoder\n\nfunc Encode() {}\n",
	})

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("go-json's encoder converts, and the program then panics where it starts\nstderr:\n%s", stderr)
	}

	if want := "(1,9): error GO2CS2031: github.com/goccy/go-json cannot run as C#"; !strings.Contains(stderr, want) {
		t.Errorf("stderr lacks %q\nstderr:\n%s", want, stderr)
	}

	dir = t.TempDir()
	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module github.com/goccy/go-json\n\ngo 1.24\n",
		"json.go": "package json\n\nimport \"encoding/json\"\n\nfunc Marshal(v any) ([]byte, error) { return json.Marshal(v) }\n",
	})

	if stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0"); err != nil {
		t.Errorf("the module that stands in for go-json is refused: %v\nstderr:\n%s", err, stderr)
	}
}

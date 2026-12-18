// nonSelfConstraintProxyFuncValue_test.go - Gbtc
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
	"regexp"
	"testing"
)

// Two functions each declare a type `item` and take `one[*item]` as a value. Go spells both instantiations
// `example/repro.one[*example/repro.item]` and they are different functions, so the key golib's GoFuncValue shares a
// delegate under must tell them apart; it appends the C# rendering, which is unique to each declaration.
const funcValueLocalTypeRepro = `package repro

type Namer interface{ Name() string }

type base struct{ n string }

func (b *base) Name() string { return b.n }

func one[T Namer](x T) string { return x.Name() }

func first() func(*base) string {
	type item struct{ *base }
	f := one[*item]
	_ = f
	return nil
}

func second() func(*base) string {
	type item struct{ *base }
	f := one[*item]
	_ = f
	return nil
}
`

func TestFuncValueKeySpellsFunctionLocalTypes(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": funcValueLocalTypeRepro,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	out := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, out)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	emitted, err := os.ReadFile(filepath.Join(out, "repro.cs"))

	if err != nil {
		t.Fatal(err)
	}

	keys := regexp.MustCompile(`GoFuncValue\.Of<[^(]*>\("([^"]*)"`).FindAllSubmatch(emitted, -1)

	if len(keys) != 2 {
		t.Fatalf("want 2 shared func values, got %d in\n%s", len(keys), emitted)
	}

	if bytes.Equal(keys[0][1], keys[1][1]) {
		t.Errorf("two instantiations at different local types share the key %q:\n%s", keys[0][1], emitted)
	}

	for _, key := range keys {
		if !bytes.HasPrefix(key[1], []byte("example/repro.one[*example/repro.item] ")) {
			t.Errorf("key %q does not spell the Go instantiation then the local type's C# name", key[1])
		}
	}
}

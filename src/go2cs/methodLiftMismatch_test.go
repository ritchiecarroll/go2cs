// methodLiftMismatch_test.go - Gbtc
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
	"strings"
	"testing"
)

// TestAMethodTakesAnUnnamedInterfaceOfAnotherPackage (J521): store.Wide's method takes `func(interface{ Close() error }) error`, and
// impl.Imp has that method and hands the function an io.ReadCloser. When impl imports store, both use store's lift, and the
// adapter's class is named by the last part of the lift's name. When neither imports the other, each has a lift of its own, and
// the package that makes the one a value of the other stops the conversion, naming both.
func TestAMethodTakesAnUnnamedInterfaceOfAnotherPackage(t *testing.T) {
	files := func(imports, use string) map[string]string {
		return map[string]string{
			"go.mod": "module example.com/app\n\ngo 1.24\n",
			"store/store.go": `package store

type Wide interface {
	A3(fn func(interface{ Close() error }) error) error
}
`,
			"impl/impl.go": `package impl

import (
	"io"
	"strings"
` + imports + `)
` + use + `
type Imp struct{ N int }

func (m *Imp) A3(fn func(interface{ Close() error }) error) error {
	return fn(io.NopCloser(strings.NewReader("")))
}
`,
			"main.go": `package main

import (
	"example.com/app/impl"
	"example.com/app/store"
)

func main() {
	var w store.Wide = &impl.Imp{}
	println(w.A3(nil) == nil)
}
`,
		}
	}

	t.Run("one imports the other", func(t *testing.T) {
		module, out := t.TempDir(), t.TempDir()
		writeModuleFiles(t, module, files("\n\t\"example.com/app/store\"\n", "\nvar _ store.Wide = (*Imp)(nil)\n"))
		output, exit := runCLIExit(t, module, "-recurse=module", "-go2cspath", t.TempDir(), ".", out)

		if exit != 0 {
			t.Fatalf("exit %d:\n%s", exit, output)
		}

		text, err := os.ReadFile(filepath.Join(out, "src", "example.com", "app", "impl", "impl.cs"))

		if err != nil {
			t.Fatal(err)
		}

		if want := "return fn(io_ReadCloserᴠWide_A3_fn.ᐧFrom("; !strings.Contains(string(text), want) {
			t.Errorf("impl.cs lacks %q:\n%s", want, text)
		}
	})

	t.Run("neither imports the other", func(t *testing.T) {
		module := t.TempDir()
		writeModuleFiles(t, module, files("", ""))
		output, exit := runCLIExit(t, module, "-recurse=module", "-go2cspath", t.TempDir(), ".", t.TempDir())

		if exit == 0 {
			t.Errorf("exit 0; want a refusal\n%s", output)
		}

		for _, want := range []string{"error GO2CS2020: package example.com/app converts *example.com/app/impl.Imp to example.com/app/store.Wide",
			"their method A3 names the unnamed type interface{Close() error}", "example.com/app/store and example.com/app/impl each declare"} {
			if !strings.Contains(output, want) {
				t.Errorf("the output lacks %q:\n%s", want, output)
			}
		}
	})
}

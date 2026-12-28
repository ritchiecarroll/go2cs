// operandOrderChain_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestAChainOfCallsConvertsInTimeThatGrowsWithItsLength is mongo-driver's bsoncodec, whose default codecs are registered in one
// statement of forty links, `b.Set(d.A).Set(d.B)…`. Each link's argument is a method value over a copy, so every link moves ahead
// of the statement and holds all those below it: the order of what each one holds was worked out anew for every link that holds
// it, twice the work for one link more, and the conversion never came to its end (J529).
func TestAChainOfCallsConvertsInTimeThatGrowsWithItsLength(t *testing.T) {
	isolateConverterPathGlobals(t)

	const links = 40

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	var chain strings.Builder

	for i := range links {
		fmt.Fprintf(&chain, ".\n\t\tset(%d, value(d.name))", i)
	}

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/chain\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type value func() string

type codecs struct{ prefix string }

func (c codecs) name() string { return c.prefix }

type registry struct{ names map[int]value }

func (r *registry) set(key int, v value) *registry { r.names[key] = v; return r }

func main() {
	d := codecs{"c"}
	r := &registry{names: map[int]value{}}
	r`+chain.String()+`
	fmt.Println(len(r.names), r.names[7]())
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	done := make(chan error, 1)

	go func() { done <- NewModuleConverter(options).ConvertModule(appDir) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Minute):
		t.Fatalf("a chain of %d calls did not convert in two minutes", links)
	}

	emitted := readGenerated(t, filepath.Join(root, "out", "src", "example.com", "chain", "main.cs"))

	for _, key := range []int{0, links - 1} {
		if want := fmt.Sprintf("set(%d, ", key); strings.Count(emitted, want) != 1 {
			t.Errorf("%s written %d times, want once:\n%s", want, strings.Count(emitted, want), emitted)
		}
	}
}

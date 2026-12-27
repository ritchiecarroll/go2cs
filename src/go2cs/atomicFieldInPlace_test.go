// atomicFieldInPlace_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the in-place call of a hand-owned `ref` method on a field (atomicFieldInPlace in refVerdictPublication.go).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestAtomicFieldCallTakesTheFieldInPlace requires a call of an atomic's method on a field to read as Go spells it, for
// every base atomicFieldInPlace admits, and every other form to keep the field's object: a local struct, an element, a
// promoted field, a path through a struct value with a managed field, atomic.Pointer, a method value and defer. A Mutex keeps it behind a pointer that is no receiver or
// parameter, since its Lock can park (calleeIsSyncAtomic). A package of the module named atomic, with a Bool whose
// Load keeps its receiver, must not be taken for sync/atomic.
func TestAtomicFieldCallTakesTheFieldInPlace(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/inplace\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "atomic", "atomic.go"), `package atomic

type Bool struct{ on bool }

var Last *Bool

func (b *Bool) Load() bool { Last = b; return b.on }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"sync"
	"sync/atomic"

	mine "example.com/inplace/atomic"
)

type stats struct {
	hits atomic.Int64
	on   atomic.Bool
}

type named struct {
	uses atomic.Int64
	text string
}

type numbers struct {
	busy int
	n    atomic.Int32
}

type mixed struct {
	name string
	uses atomic.Int64
}

type server struct {
	stats stats
	mixed mixed
	next  *server
	mu    sync.Mutex
	cur   atomic.Pointer[stats]
	own   mine.Bool
}

type embeds struct{ stats }

type serverPointer *server

var global server
var defined serverPointer = &server{}

func (s *server) receiver()    { s.stats.hits.Add(1); s.mu.Lock(); s.mu.Unlock() }
func (s *server) mixedField()  { s.mixed.uses.Add(20) }
func (n *numbers) onlyNumbers() { n.busy++; n.n.Add(21) }
func parameter(s *server)      { s.stats.hits.Add(2) }
func call(s *server) *server   { return s }
func sameName(uses *named)     { uses.uses.Add(23) }

func inPlace(p *server) {
	s := call(p)
	s.stats.hits.Add(3)
	s.next.stats.hits.Add(4)
	call(s).stats.on.Store(true)
	global.stats.hits.Add(5)
	func() { s.stats.hits.Add(6) }()
}

func kept(p *server) {
	s := call(p)
	var value server
	value.stats.hits.Add(10)
	all := []server{{}, {}}
	all[1].stats.hits.Add(11)
	e := &embeds{}
	e.hits.Add(12)
	s.cur.Store(nil)
	s.mu.Lock()
	s.mu.Unlock()
	fmt.Println(s.own.Load())
	s.mixed.uses.Add(22)
	defined.stats.hits.Add(24)
	add := s.stats.hits.Add
	add(13)
}

func deferred(p *server) {
	s := call(p)
	defer s.stats.hits.Add(14)
	s = nil
}

func main() {
	s := &server{next: &server{}}
	s.receiver()
	s.mixedField()
	(&numbers{}).onlyNumbers()
	parameter(s)
	sameName(&named{})
	inPlace(s)
	kept(s)
	deferred(s)
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	// The records of sync and sync/atomic reach a user's conversion through the embedded stdlib-metadata.txt.
	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "out"), recurse: true, nugetRefs: true,
		targetPlatform: runtime.GOOS + "/" + runtime.GOARCH, indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "inplace", "main.cs"))

	for function, wants := range map[string][]string{
		"void receiver(":    {AddressPrefix + "s.stats.hits.Add(1);", "s.mu.Lock();", "s.mu.Unlock();"},
		"void onlyNumbers(": {" n.n.Add(21);"},
		"void parameter(":   {"s.stats.hits.Add(2);"},
		"void inPlace(": {"s.stats.hits.Add(3);", "s.next.stats.hits.Add(4);", "call(s).stats.on.Store(true);", "global.stats.hits.Add(5);",
			"stats.hits.Add(6);"},
	} {
		body := funcBody(t, cs, function)

		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("a call on a field does not take the field in place (want %q):\n%s", want, body)
			}
		}

		if strings.Contains(body, AddressPrefix+"hits") || strings.Contains(body, AddressPrefix+"on)") || strings.Contains(body, AddressPrefix+"mu") {
			t.Errorf("a call on a field still makes an object for the field's address:\n%s", body)
		}
	}

	body := funcBody(t, cs, "void kept(")

	for _, want := range []string{AddressPrefix + "hits.Add(10);", AddressPrefix + "hits.Add(11);", AddressPrefix + "hits).Add(12);",
		AddressPrefix + "cur.Store(", AddressPrefix + "mu.Lock()", AddressPrefix + "mu.Unlock()", AddressPrefix + "own.Load()", AddressPrefix + "hits.Add;", AddressPrefix + "uses.Add(22);", AddressPrefix + "hits.Add(24);"} {
		if !strings.Contains(body, want) {
			t.Errorf("this form must keep the field's object (want %q):\n%s", want, body)
		}
	}

	if body := funcBody(t, cs, "void sameName("); !strings.Contains(body, "uses."+AddressPrefix+"uses.Add(23);") || strings.Contains(body, "DerefOrNull") {
		t.Errorf("a field named like its parameter must keep its object, and the function must take no alias:\n%s", body)
	}

	if body := funcBody(t, cs, "void mixedField("); !strings.Contains(body, AddressPrefix+"mixed."+AddressPrefix+"uses.Add(20);") {
		t.Errorf("a path through a struct value with a string must keep the field's object:\n%s", body)
	}

	if body := funcBody(t, cs, "void deferred("); !strings.Contains(body, AddressPrefix+"hits.Add, (int64)14") {
		t.Errorf("a deferred call must take the field's address when defer runs:\n%s", body)
	}
}

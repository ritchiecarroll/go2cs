// dynamicCallerClosure_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards two arms of computeNoInliningClosure (callerInliningAnalysis.go) on the MARKED SET it computes, not on
// rendered text, for paths to runtime.Caller/Callers that the per-package direct-call walk cannot see.
//
// THE DYNAMIC-CALL FORWARDER: logr's Logger.Info guards, then forwards through an interface (l.sink.Info) to a
// LogSink in a package logr never imports, which skips Logger.Info's frame by a fixed count. The Release
// TieredCompilation=0 JIT inlined it and the reported caller landed one frame too far out (klog TestCallDepthLogr*).
//
// THE CROSS-PACKAGE SKIP CARRIER: zap's Logger.Info -> check calls internal/stacktrace.Capture(skip), which calls
// runtime.Callers(skip+2); zap has no Caller user of its own, so nothing was marked, Info was inlined into the test,
// and AddCaller named testing.tRunner (zaptest TestTestLoggerSupportsWrappedZapOptions).
//
// Each arm is SELECTED in a module and selects nothing in the standard library (the scope arm).

package main

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

const dynamicCallFixture = `package sinkshape

type Sink interface {
	Enabled() bool
	Info(depth int, msg string) string
}

type helper interface{ Helper() }

type Logger struct {
	sink  Sink
	depth int
}

// LOGR -- guards, an assertion, then one interface call: 7 statements and no barrier.
func (l Logger) Info(msg string) string {
	if l.sink == nil {
		return ""
	}
	if l.sink.Enabled() {
		if h, ok := l.sink.(helper); ok {
			h.Helper()
		}
		return l.sink.Info(l.depth, msg)
	}
	return ""
}

// FUNC VALUE -- a parameter, a field, and a map element.
func Emit(f func(string) string, msg string) string { return f(msg) }

type holder struct{ f func() string }

func (h holder) Call() string { return h.f() }

var table = map[string]func() string{}

func Lookup(name string) string { return table[name]() }

// GENERIC INSTANTIATION -- a declared function, not a value.
func identity[T any](v T) T { return v }

func Instantiated(msg string) string { return identity[string](msg) }

// DISPATCHER -- a loop over sinks: a barrier, not a forwarder.
func Broadcast(sinks []Sink, msg string) {
	for _, s := range sinks {
		s.Info(0, msg)
	}
}

// DEFERRED -- a defer is a barrier.
func Guarded(s Sink, msg string) string {
	defer func() {}()
	return s.Info(0, msg)
}

// STATIC -- calls a declared function and a concrete method only.
func Static(l Logger, msg string) string { return Emit(nil, msg) + l.Info(msg) }

// CONVERSION and BUILTIN -- neither is a call of a function value.
func Convert(v any) Sink { s := v.(Sink); _ = len(msg2); return Sink(s) }

var msg2 = "x"

// INIT -- never selected.
func init() { _ = Emit(func(s string) string { return s }, "") }
`

// markedDynamicFixture loads a one-package fixture at dir and returns the marked declarations by name, scope
// decided by callerPathClosureApplies against goRoot.
func markedDynamicFixture(t *testing.T, dir, goRoot string) map[string]bool {
	t.Helper()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":       "module example.com/sinkshape\n\ngo 1.23\n",
		"sinkshape.go": dynamicCallFixture,
	})

	return markedPackage(t, dir, ".", goRoot)
}

// markedPackage loads pattern in dir and returns the marked declarations of that one package by name.
func markedPackage(t *testing.T, dir, pattern, goRoot string) map[string]bool {
	t.Helper()

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, pattern)

	if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
		t.Fatalf("fixture load: err=%v packages=%d errors=%v", err, len(loaded), loaded[0].Errors)
	}

	pkg := loaded[0]

	var files []FileEntry

	for i, file := range pkg.Syntax {
		files = append(files, newFileEntry(file, pkg.CompiledGoFiles[i], false))
	}

	marked := computeNoInliningClosure(files, pkg.Types, pkg.TypesInfo, callerPathClosureApplies(pkg.Dir, goRoot), pkg)

	names := map[string]bool{}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && marked[pkg.TypesInfo.Defs[fn.Name]] {
				names[fn.Name.Name] = true
			}
		}
	}

	return names
}

func TestDynamicCallForwarderSelectsModuleForwarders(t *testing.T) {
	root := t.TempDir()

	marked := markedDynamicFixture(t, filepath.Join(root, "module"), filepath.Join(root, "goroot"))

	assertMarked(t, marked, map[string]bool{
		"Info":         true,  // logr's shape: an interface call behind guards
		"Emit":         true,  // a func-valued parameter
		"Call":         true,  // a func-valued field
		"Lookup":       true,  // a map element's function value
		"Instantiated": false, // an instantiation names a declared function
		"Broadcast":    false, // a loop: a dispatcher, not a forwarder
		"Guarded":      false, // a defer
		"Static":       false, // declared functions and concrete methods only
		"Convert":      false, // a conversion, an assertion and a builtin
		"init":         false, // never an init
	})
}

func TestDynamicCallForwarderExcludesStandardLibrary(t *testing.T) {
	root := t.TempDir()
	goRoot := filepath.Join(root, "goroot")

	marked := markedDynamicFixture(t, filepath.Join(goRoot, "src", "sinkshape"), goRoot)

	assertMarked(t, marked, map[string]bool{
		"Info": false,
		"Emit": false,
		"Call": false,
	})
}

// zapShapedModule is a module of two packages: stack holds the skip carrier, zapshape the logger that calls it.
// captureSkip is Capture's runtime.Callers skip argument.
func zapShapedModule(captureSkip string) map[string]string {
	return map[string]string{
		"go.mod": "module example.com/zapshape\n\ngo 1.23\n",
		"stack/stack.go": `package stack

import "runtime"

var depth = 3

// Capture is the CARRIER when its skip mentions its parameter.
func Capture(skip int) int {
	pcs := make([]uintptr, 1)
	return runtime.Callers(` + captureSkip + `, pcs)
}

// Plain takes a parameter but never hands it to runtime.Callers.
func Plain(skip int) int { return skip + 1 }

// Take hands its skip on to Capture, as zap's does; Label hands Capture another value.
func Take(skip int, name string) string {
	if Capture(skip+1) == 0 {
		return ""
	}
	return name
}

func Label(size int) int { return Capture(1) + size }

// Loop hands its skip to itself only.
func Loop(skip int) int {
	if skip > 9 {
		return skip
	}
	return Loop(skip + 1)
}
`,
		"zapshape/logger.go": `package zapshape

import (
	"strings"

	"example.com/zapshape/stack"
)

type Logger struct {
	skip int
	out  string
}

// LARGE -- the carrier's caller: a user of runtime.Caller in its own package.
func (l *Logger) check(msg string) int {
	for i := 0; i < 2; i++ {
		msg = strings.TrimSpace(msg)
	}
	l.out = msg
	return stack.Capture(l.skip + 2)
}

// SMALL -- zap's Info: on the path up to check.
func (l *Logger) Info(msg string) {
	if n := l.check(msg); n > 0 {
		l.out += "!"
	}
}

// SMALL -- off the path: calls a parameter-taking function that is no carrier.
func (l *Logger) Count() int { return stack.Plain(l.skip) }

// zap's Stack and StackSkip: the carrier two calls down is stack.Take. StackSkip is no thin forwarder.
func StackSkip(key string, skip int) string {
	key += "="
	return key + stack.Take(skip+1, key)
}

func Stack(key string) string {
	key += ":"
	return StackSkip(key, 1)
}

func Sized(key string) int {
	key += ":"
	return stack.Label(len(key)) + stack.Loop(len(key))
}
`,
	}
}

func TestCrossPackageSkipCarrierSelectsZapShape(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "module")

	writeModuleFiles(t, dir, zapShapedModule("skip+2"))

	marked := markedPackage(t, dir, "./zapshape", filepath.Join(root, "goroot"))

	assertMarked(t, marked, map[string]bool{
		"check":     true,  // calls the imported carrier
		"Info":      true,  // small, on the path up to check
		"Count":     false, // Plain is no carrier
		"StackSkip": true,  // calls Take, which hands its skip to the carrier
		"Stack":     true,  // small, on the path up to StackSkip
		"Sized":     false, // neither Label nor Loop hands a parameter to runtime.Callers
	})

	marked = markedPackage(t, dir, "./stack", filepath.Join(root, "goroot"))

	assertMarked(t, marked, map[string]bool{
		"Capture": true, // calls runtime.Callers
		"Take":    true, // hands its skip on, so its own frame is counted
		"Plain":   false,
		"Loop":    false,
	})
}

// The CONTROL: a Capture whose skip does not come from its parameter is no carrier; zapshape marks nothing.
func TestCrossPackageSkipCarrierIgnoresNonParameterSkip(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "module")

	writeModuleFiles(t, dir, zapShapedModule("depth"))

	marked := markedPackage(t, dir, "./zapshape", filepath.Join(root, "goroot"))

	assertMarked(t, marked, map[string]bool{
		"check":     false,
		"Info":      false,
		"Count":     false,
		"StackSkip": false,
		"Stack":     false,
	})
}

// The SCOPE arm: the same module under GOROOT's src tree is the standard library and selects nothing.
func TestCrossPackageSkipCarrierExcludesStandardLibrary(t *testing.T) {
	root := t.TempDir()
	goRoot := filepath.Join(root, "goroot")
	dir := filepath.Join(goRoot, "src", "zapmodule")

	writeModuleFiles(t, dir, zapShapedModule("skip+2"))

	marked := markedPackage(t, dir, "./zapshape", goRoot)

	assertMarked(t, marked, map[string]bool{
		"check":     false,
		"Info":      false,
		"StackSkip": false,
		"Stack":     false,
	})
}

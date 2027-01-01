// paramSkipWindowFrames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the PARAMETER-CARRIED WINDOW of computeNoInliningClosure (callerInliningAnalysis.go): a
// runtime.Caller/Callers skip that is the function's own PARAMETER is sized at each same-package call site
// that passes it a constant. log is the measured case: output calls runtime.Caller(calldepth), Fatalf
// passes 2, and the linux Release TieredCompilation=0 JIT inlined Fatalf into TestCallDepth's one-line
// closure, so the reported line moved to the closure's caller (FAIL untiered, PASS tiered, PASS untiered
// with DOTNET_JitNoInline=1).
//
// In a module the caller path closure marks every function on a path to runtime.Caller (callerPathClosure_test.go), so
// the emission is tested there for the positives and the window itself as the standard library's, where it alone
// decides. Each positive is LARGE (a loop), which keeps the thin-forwarder rule out.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"testing"
)

const paramSkipWindowFixture = `package main

import "runtime"

var sink string

// SITE 1 -- runtime.Caller(calldepth): the skip is a PARAMETER, sized at each call site.
func output(calldepth int, s string) {
	_, file, _, _ := runtime.Caller(calldepth)
	sink = file + s
}

// POSITIVE 1 -- passes 2: output (0) and fatalf (1) are skipped, depth 2 reports. log.Fatalf's shape,
// made large so only the window marks it.
func fatalf(s string) {
	for i := 0; i < 1; i++ {
		s += "!"
	}
	output(2, s)
}

// POSITIVE 2 -- passes 3: logDeep (1) and its caller (2) are skipped.
func logDeep(s string) {
	for i := 0; i < 1; i++ {
		s += "?"
	}
	output(3, s)
}

// POSITIVE 3 -- depth 2 of POSITIVE 2's call, large.
func deepCaller(s string) {
	for i := 0; i < 1; i++ {
		s += "."
	}
	logDeep(s)
}

// CONTROL 1 -- depth 2 of POSITIVE 1 is the REPORTED frame: the caller's code, never marked.
func useFatalf() {
	for i := 0; i < 1; i++ {
		fatalf("x")
	}
}

// POSITIVE 4 -- hands its own skip on (log.Output's calldepth+1): its frame is one the skip counts.
func outputAt(d int, s string) {
	for i := 0; i < 1; i++ {
		s += ","
	}
	output(d+1, s)
}

// POSITIVE 5 -- passes 2 to outputAt, so outputAt and this frame are skipped.
func viaOutputAt(s string) {
	for i := 0; i < 1; i++ {
		s += ":"
	}
	outputAt(2, s)
}

// CONTROL 2 -- depth 2 of POSITIVE 5 is the reported frame.
func useOutputAt() {
	for i := 0; i < 1; i++ {
		viaOutputAt("v")
	}
}

// SITE 3 -- the callee counts itself with a sum: skip 1 is its caller's caller.
func where(skip int) string {
	_, file, _, _ := runtime.Caller(skip + 1)
	return file
}

// POSITIVE 6 -- passes 1 to SITE 3, so this frame is skipped.
func logWhere(s string) string {
	for i := 0; i < 1; i++ {
		s += "+"
	}
	return where(1) + s
}

// CONTROL 3 -- passes 0 to SITE 3, which names this frame.
func whereItself(s string) string {
	for i := 0; i < 1; i++ {
		s += "-"
	}
	return where(0) + s
}

// SITE 2 -- the callee REASSIGNS its skip parameter, so no call site can size it.
func shifted(calldepth int) {
	calldepth++
	_, file, _, _ := runtime.Caller(calldepth)
	sink = file
}

// NEGATIVE 1 -- passes a constant to SITE 2's reassigned parameter: not marked.
func viaShifted() {
	for i := 0; i < 1; i++ {
		shifted(2)
	}
}

// NEGATIVE 2 -- passes 1: runtime.Caller(1) reports depth 1, this frame, so nothing above output is skipped.
func reportsItself(s string) {
	for i := 0; i < 1; i++ {
		s += ";"
	}
	output(1, s)
}

func main() {
	useFatalf()
	deepCaller("y")
	outputAt(1, "z")
	viaShifted()
	reportsItself("w")
	useOutputAt()
	_ = logWhere("a") + whereItself("b")
}
`

func convertParamSkipWindowFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/paramskip\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), paramSkipWindowFixture)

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

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "paramskip", "main.cs"))
}

func TestParamSkipWindowFramesAreNotInlined(t *testing.T) {
	isolateConverterPathGlobals(t)

	mainCs := convertParamSkipWindowFixture(t)

	for _, name := range []string{"output", "shifted", "fatalf", "logDeep", "deepCaller", "outputAt", "viaOutputAt", "where", "logWhere"} {
		if line := declarationLine(t, mainCs, name); !keepsOwnFrame(line) {
			t.Errorf("%s is a frame the skip counts, but it is not marked: %s", name, line)
		}
	}
}

// The standard library's case, where the window alone decides.
func TestParamSkipWindowStopsAtTheReportedFrame(t *testing.T) {
	assertMarked(t, markedStandardLibraryFixture(t, paramSkipWindowFixture), map[string]bool{
		"output":        true,
		"shifted":       true,
		"fatalf":        true,
		"logDeep":       true,
		"deepCaller":    true,
		"outputAt":      true,
		"viaOutputAt":   true,
		"where":         true,
		"logWhere":      true,
		"useFatalf":     false,
		"viaShifted":    false,
		"reportsItself": false,
		"useOutputAt":   false,
		"whereItself":   false,
	})
}

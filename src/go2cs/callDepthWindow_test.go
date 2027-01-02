// callDepthWindow_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards THE CALL-DEPTH WINDOW of computeNoInliningClosure (callerInliningAnalysis.go, callDepthAnalysis) on the
// MARKED SET it computes: a frame count that reaches its sink through logr's (Logger).WithCallDepth. klog's
// Verbose.InfoS hands infoS a 0 and infoS passes depth+2 to WithCallDepth, so InfoS's frame is counted though no
// function on the path calls runtime.Caller; the Release TieredCompilation=0 JIT inlined InfoS and the reported
// line moved one frame out (klog textlogger/klogr TestTextloggerOutput, TestKlogrOutput). The behavioral row
// CallerViaCallDepth runs the same shapes.
//
// The window is SELECTED in a module, selects nothing in the standard library, is keyed on logr's import path
// (a same-named method elsewhere selects nothing), and terminates on a carrier chain that cycles.

package main

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

const callDepthLogrFixture = `package logr

type LogSink interface{ Info(depth int, msg string) string }

type Logger struct {
	sink  LogSink
	depth int
}

func (l Logger) WithCallDepth(depth int) Logger {
	l.depth += depth
	return l
}

func (l Logger) Info(msg string) string {
	if l.sink == nil {
		return ""
	}
	return l.sink.Info(l.depth, msg)
}
`

const callDepthKlogFixture = `package kloglike

import "%s"

type Verbose struct {
	enabled bool
	logger  logr.Logger
}

func infoS(logger logr.Logger, depth int, msg string) string {
	if msg == "" {
		return ""
	}
	return logger.WithCallDepth(depth+2).Info(msg)
}

// CONSTANT -- hands infoS a 0: infoS's +2 counts this frame.
func (v Verbose) InfoS(msg string) string {
	if v.enabled {
		return infoS(v.logger, 0, msg)
	}
	return ""
}

// PARAMETER -- hands infoS its own depth: counted whatever the depth.
func (v Verbose) InfoSDepth(depth int, msg string) string {
	if v.enabled {
		return infoS(v.logger, depth, msg)
	}
	return ""
}

// WRAPPER -- two levels over InfoSDepth with a constant 1: inner's 1 skips inner alone, so outer is the frame Go
// reports; outer is marked only as inner's tail forwarder.
func outer(v Verbose, msg string) string {
	if msg == "" {
		return ""
	}
	return inner(v, msg)
}

func inner(v Verbose, msg string) string {
	if msg == "" {
		return ""
	}
	return v.InfoSDepth(1, msg)
}

// HELPER -- a constant 1 straight to WithCallDepth: only this frame is counted.
func Helper(logger logr.Logger, msg string) string {
	if msg == "" {
		return ""
	}
	return logger.WithCallDepth(1).Info(msg)
}

func callsHelper(logger logr.Logger) string {
	out := Helper(logger, "x")
	return out
}

// ZERO -- WithCallDepth(0) counts nothing above Info's caller, and Info's caller is the REPORTED frame.
func Zero(logger logr.Logger, msg string) string {
	out := logger.WithCallDepth(0).Info(msg)
	return out
}

// REASSIGNED -- a depth the body changes carries nothing to the caller.
func reassigned(v Verbose, depth int, msg string) string {
	depth = 0
	return infoS(v.logger, depth, msg)
}

func callsReassigned(v Verbose) string {
	out := reassigned(v, 0, "x")
	return out
}

// CYCLE -- Ping and Pong add 2 to the depth and hand it to each other: the carrier offsets grow until the cap.
func Ping(logger logr.Logger, depth, n int, msg string) string {
	if n > 0 {
		return Pong(logger, depth+2, n-1, msg)
	}
	return infoS(logger, depth, msg)
}

func Pong(logger logr.Logger, depth, n int, msg string) string {
	if n > 0 {
		return Ping(logger, depth+2, n-1, msg)
	}
	return infoS(logger, depth, msg)
}

// BRANCH arms: each call sits inside an if, so no thin-forwarder rule marks the function; only the window does.

// LOWER -- a constant 1 into InfoSDepth: counted by its value, and only this frame.
func branchConst(v Verbose, msg string) string {
	out := ""
	if msg != "" {
		out = v.InfoSDepth(1, msg)
	}
	return out
}

func callsBranchConst(v Verbose) string {
	out := ""
	if v.enabled {
		out = branchConst(v, "x")
	}
	return out
}

// DEPTH -- a constant 2 skips this frame and its caller.
func branchTwo(v Verbose, msg string) string {
	out := ""
	if msg != "" {
		out = v.InfoSDepth(2, msg)
	}
	return out
}

func callsBranchTwo(v Verbose) string {
	out := ""
	if v.enabled {
		out = branchTwo(v, "x")
	}
	return out
}

// CHAIN -- a carrier that adds one to the depth it hands infoS: a 0 from its caller counts the caller too.
func branchCarrier(v Verbose, depth int, msg string) string {
	out := ""
	if msg != "" {
		out = infoS(v.logger, depth+1, msg)
	}
	return out
}

func callsBranchCarrier(v Verbose) string {
	out := ""
	if v.enabled {
		out = branchCarrier(v, 0, "x")
	}
	return out
}

// LITERAL -- a WithCallDepth inside a func literal counts from the literal's frame, never the enclosing one.
func litOnly(logger logr.Logger) func() string {
	return func() string { return logger.WithCallDepth(1).Info("x") }
}

// NOT FOLLOWED (disclosed) -- the count is taken at the WithCallDepth call. A logger kept in a field or handed
// to another function is not followed to the function that calls Info, so the frames marked are the ones at
// the WithCallDepth call: NewStored and Passed, not Log and emit, which Go would count from.
type Stored struct{ l logr.Logger }

func NewStored(logger logr.Logger) *Stored { return &Stored{l: logger.WithCallDepth(1)} }

func (s *Stored) Log(msg string) string {
	out := ""
	if msg != "" {
		out = s.l.Info(msg)
	}
	return out
}

func emit(logger logr.Logger, msg string) string {
	out := ""
	if msg != "" {
		out = logger.Info(msg)
	}
	return out
}

func Passed(logger logr.Logger, msg string) string {
	out := emit(logger.WithCallDepth(2), msg)
	return out
}

// NOT FOLLOWED (disclosed) -- a depth held in a local counts as 0, the least depth there can be, so nothing
// is marked here, although Go would skip this frame.
func Local(logger logr.Logger, msg string) string {
	out := ""
	if msg != "" {
		d := 1
		out = logger.WithCallDepth(d).Info(msg)
	}
	return out
}

// FUNCTION VALUE -- apimachinery's utilruntime shape: handle reaches logOne through a list of functions, so the 3
// logOne skips counts logOne, handle and Report, though no call names logOne.
type Handler func(logger logr.Logger, msg string)

var Handlers = []Handler{logOne}

func logOne(logger logr.Logger, msg string) {
	if msg != "" {
		logger.WithCallDepth(3).Info(msg)
	}
}

func handle(logger logr.Logger, msg string) {
	for _, fn := range Handlers {
		fn(logger, msg)
	}
}

func Report(logger logr.Logger, msg string) {
	if msg != "" {
		handle(logger, msg)
	}
}

func callsReport(logger logr.Logger) {
	if on {
		Report(logger, "x")
	}
}

// OTHER SIGNATURE -- a function value of another type cannot be logOne, so the depth counts nothing here; the call itself
// marks otherSignature (THE DYNAMIC-CALL FORWARDER), and its caller stays unmarked.
func otherSignature(fns []func(string), msg string) {
	for _, fn := range fns {
		fn(msg)
	}
}

func callsOtherSignature(fns []func(string)) {
	if on {
		otherSignature(fns, "x")
	}
}

// INTERFACE METHOD -- write's 3 counts write, dispatch and ReportVia, and dispatch names only the interface's write.
type writer interface{ write(logger logr.Logger, msg string) }

type fileWriter struct{}

func (fileWriter) write(logger logr.Logger, msg string) {
	if msg != "" {
		logger.WithCallDepth(3).Info(msg)
	}
}

func dispatch(ws []writer, logger logr.Logger, msg string) {
	for _, w := range ws {
		w.write(logger, msg)
	}
}

func ReportVia(ws []writer, logger logr.Logger, msg string) {
	if msg != "" {
		dispatch(ws, logger, msg)
	}
}

func callsReportVia(ws []writer, logger logr.Logger) {
	if on {
		ReportVia(ws, logger, "x")
	}
}

var on = true

// OFF PATH -- calls Info without a depth.
func Plain(logger logr.Logger, msg string) string {
	out := logger.Info(msg)
	return out
}
`

const callDepthBridgeFixture = `package bridge

import (
	"%s"

	"example.com/app/kloglike"
)

// klogr's shape in ANOTHER package: adds one for its own frame and calls InfoSDepth.
type Sink struct {
	depth int
	v     kloglike.Verbose
}

func (s *Sink) Info(logger logr.Logger, msg string) string {
	if msg == "" {
		return ""
	}
	return s.v.InfoSDepth(s.depth+1, msg)
}

// IMPORT -- a constant 1 into ANOTHER package's InfoSDepth, inside a branch: counted through the imported carrier.
func BranchImported(v kloglike.Verbose, msg string) string {
	out := ""
	if msg != "" {
		out = v.InfoSDepth(1, msg)
	}
	return out
}

// METHOD EXPRESSION -- the receiver is the first argument, so the depth is the second.
func ViaMethodExpr(v kloglike.Verbose, msg string) string {
	out := ""
	if msg != "" {
		out = kloglike.Verbose.InfoSDepth(v, 1, msg)
	}
	return out
}

// A depth of 0 through another package's carrier whose own offset counts nothing above it.
func Unwrapped(s *Sink, logger logr.Logger) string {
	out := kloglike.Zero(logger, "x")
	return out
}
`

// callDepthModule writes the fixture module at dir, with the logr stand-in at logrPath (replaced to ./logr).
func callDepthModule(t *testing.T, dir, logrPath string) {
	t.Helper()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":           "module example.com/app\n\ngo 1.23\n\nrequire " + logrPath + " v0.0.0\n\nreplace " + logrPath + " => ./logr\n",
		"logr/go.mod":      "module " + logrPath + "\n\ngo 1.23\n",
		"logr/logr.go":     callDepthLogrFixture,
		"kloglike/klog.go": sprintfFixture(callDepthKlogFixture, logrPath),
		"bridge/bridge.go": sprintfFixture(callDepthBridgeFixture, logrPath),
	})
}

func sprintfFixture(format, logrPath string) string {
	out := ""

	for i := 0; i < len(format); i++ {
		if format[i] == '%' && i+1 < len(format) && format[i+1] == 's' {
			out += logrPath
			i++
			continue
		}

		out += string(format[i])
	}

	return out
}

func TestCallDepthWindowSelectsModuleFrames(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "module")
	goRoot := filepath.Join(root, "goroot")

	callDepthModule(t, dir, "github.com/go-logr/logr")

	assertMarked(t, markedPackage(t, dir, "./kloglike", goRoot), map[string]bool{
		"infoS":           true,  // its WithCallDepth(depth+2) skips its own frame
		"InfoS":           true,  // a 0 into infoS's +2
		"InfoSDepth":      true,  // its own depth into infoS: counted whatever the depth
		"inner":           true,  // a 1 into InfoSDepth: counted
		"outer":           true,  // the frame Go reports (inner's 1 skips inner alone); marked as inner's tail forwarder
		"Helper":          true,  // WithCallDepth(1): its own frame
		"callsHelper":     false, // the reported frame, not a skipped one
		"Zero":            false, // WithCallDepth(0): the reported frame
		"reassigned":      true,  // infoS's +2 still counts it
		"callsReassigned": false, // a reassigned depth carries nothing up
		"Ping":            true,  // the cycle: skipped at every depth
		"Pong":            true,
		"Plain":           false, // no depth on the path
		// The branch arms: only the window marks them (no thin-forwarder rule applies inside an if).
		"branchConst":        true,  // a constant counts as its value
		"callsBranchConst":   false, // a 1 skips branchConst alone
		"branchTwo":          true,  // a 2 skips this frame ...
		"callsBranchTwo":     true,  // ... and its caller
		"branchCarrier":      true,  // depth+1 into infoS's +2
		"callsBranchCarrier": true,  // its 0 plus branchCarrier's carrier offset of 1
		"litOnly":            false, // the literal is the frame WithCallDepth counts from
		// Not followed (disclosed in source-generators.md): marked where WithCallDepth is called.
		"NewStored": true,
		"Log":       false,
		"Passed":    true,
		"emit":      false,
		"Local":     false, // a depth in a local counts as 0
		// Reached through a function value or an interface method of the package.
		"logOne":              true,
		"handle":              true,
		"Report":              true,
		"callsReport":         false, // the reported frame
		"otherSignature":      true,  // calls a function value: a frame of its own
		"callsOtherSignature": false,
		"write":               true,
		"dispatch":            true,
		"ReportVia":           true,
		"callsReportVia":      false, // the reported frame
	})

	assertMarked(t, markedPackage(t, dir, "./bridge", goRoot), map[string]bool{
		"Info":           true,  // s.depth+1 into another package's InfoSDepth
		"Unwrapped":      false, // through another package's Zero, which counts nothing above it
		"BranchImported": true,  // through the imported carrier, inside a branch
		"ViaMethodExpr":  true,  // the depth is the argument after the receiver
	})
}

func TestCallDepthWindowExcludesStandardLibrary(t *testing.T) {
	root := t.TempDir()
	goRoot := filepath.Join(root, "goroot")
	dir := filepath.Join(goRoot, "src", "app")

	callDepthModule(t, dir, "github.com/go-logr/logr")

	marked := markedPackage(t, dir, "./kloglike", goRoot)

	for _, name := range []string{"InfoS", "InfoSDepth", "inner", "outer", "Helper", "Ping", "Pong"} {
		if marked[name] {
			t.Errorf("%s: marked in the standard library (marked set %v)", name, marked)
		}
	}
}

// The window is keyed on logr's import path: the same Logger.WithCallDepth under another path selects nothing.
func TestCallDepthWindowIsKeyedOnLogr(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "module")

	callDepthModule(t, dir, "example.com/notlogr")

	marked := markedPackage(t, dir, "./kloglike", filepath.Join(root, "goroot"))

	// The frames only this window marks (Helper, Ping and Pong also forward to the marked Logger.Info).
	for _, name := range []string{"InfoS", "InfoSDepth", "inner", "outer", "reassigned"} {
		if marked[name] {
			t.Errorf("%s: marked through a WithCallDepth that is not logr's (marked set %v)", name, marked)
		}
	}
}

// A carrier chain that cycles while adding to the depth terminates, with both offsets at the cap.
func TestCallDepthCarrierCycleStopsAtTheCap(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "module")

	callDepthModule(t, dir, "github.com/go-logr/logr")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "./kloglike")

	if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
		t.Fatalf("fixture load: err=%v packages=%d", err, len(loaded))
	}

	pkg := loaded[0]

	var files []FileEntry

	for i, file := range pkg.Syntax {
		files = append(files, newFileEntry(file, pkg.CompiledGoFiles[i], false))
	}

	carriers, _ := callDepthAnalysis(files, pkg.Types, pkg.TypesInfo, pkg, nil, nil)

	offsets := map[string]map[int]int64{}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)

			if !ok {
				continue
			}

			obj, _ := pkg.TypesInfo.Defs[fn.Name].(*types.Func)

			for _, carrier := range carriers[obj] {
				if offsets[fn.Name.Name] == nil {
					offsets[fn.Name.Name] = map[int]int64{}
				}

				offsets[fn.Name.Name][carrier.index] = carrier.offset
			}
		}
	}

	want := map[string]map[int]int64{
		"infoS":      {1: 1},                  // depth+2 to WithCallDepth
		"InfoSDepth": {0: 0},                  // depth straight to infoS
		"Ping":       {1: callDepthOffsetCap}, // the cycle, capped
		"Pong":       {1: callDepthOffsetCap},
	}

	for name, params := range want {
		for index, offset := range params {
			if got, ok := offsets[name][index]; !ok || got != offset {
				t.Errorf("%s param %d: offset %v (present %v), want %d (all %v)", name, index, got, ok, offset, offsets)
			}
		}
	}

	if _, ok := offsets["reassigned"]; ok {
		t.Errorf("reassigned: a reassigned depth is a carrier (all %v)", offsets)
	}
}

// The same calls in front of runtime.Caller itself: a constant skip, and one a parameter carries. Each function on
// the way holds a loop, so the thin-forwarder rule does not mark it. In a module every function on the way is marked.
const dynamicSkipFixture = `package skips

import "runtime"

var hooks = []func(int) int{lineOf}

func lineOf(n int) int {
	_, _, line, _ := runtime.Caller(2)
	return line + n
}

func runHooks(n int) (out int) {
	for _, hook := range hooks {
		out += hook(n)
	}
	return out
}

func callsRunHooks() (out int) {
	for i := 0; i < 2; i++ {
		out += runHooks(i)
	}
	return out
}

type locator interface{ locate() int }

type byParam struct{}

func at(skip int) int {
	_, _, line, _ := runtime.Caller(skip)
	return line
}

func (*byParam) locate() (out int) {
	for i := 0; i < 2; i++ {
		out += at(3)
	}
	return out
}

func locateAll(ls []locator) (out int) {
	for _, l := range ls {
		out += l.locate()
	}
	return out
}

func callsLocateAll(ls []locator) (out int) {
	for i := 0; i < 2; i++ {
		out += locateAll(ls)
	}
	return out
}

type placer interface{ place() int }

type byAlias struct{}

type aliasOfPointer = *byAlias

func (aliasOfPointer) place() (out int) {
	for i := 0; i < 2; i++ {
		out += at(3)
	}
	return out
}

func placeAll(ps []placer) (out int) {
	for _, p := range ps {
		out += p.place()
	}
	return out
}

var literals = []func(string) int{func(s string) int {
	_, _, line, _ := runtime.Caller(2)
	return line + len(s)
}}

func runLiterals(s string) (out int) {
	for _, literal := range literals {
		out += literal(s)
	}
	return out
}

func callsRunLiterals(s string) (out int) {
	for i := 0; i < 2; i++ {
		out += runLiterals(s)
	}
	return out
}

func inPlace() (out int) {
	for i := 0; i < 2; i++ {
		out += func() int { return at(3) }()
	}
	return out
}

var skip = 3

var variable = []func(bool) int{func(bool) int {
	_, _, line, _ := runtime.Caller(skip)
	return line
}}

func runVariable() (out int) {
	for _, literal := range variable {
		out += literal(true)
	}
	return out
}

func callsRunVariable() int { return runVariable() }
`

func TestRuntimeCallerWindowFollowsDynamicCalls(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "module")
	goRoot := filepath.Join(root, "goroot")
	std := filepath.Join(goRoot, "src", "app")

	for _, dir := range []string{module, std} {
		writeModuleFiles(t, dir, map[string]string{
			"go.mod":         "module example.com/app\n\ngo 1.23\n",
			"skips/skips.go": dynamicSkipFixture,
		})
	}

	assertMarked(t, markedPackage(t, module, "./skips", goRoot), map[string]bool{
		"lineOf":         true,
		"runHooks":       true, // reaches lineOf through a function value
		"callsRunHooks":  true,
		"at":             true,
		"locate":         true,
		"locateAll":      true, // reaches locate through an interface
		"callsLocateAll": true,
		"placeAll":       true, // the same, and the method's receiver is an alias of a pointer type

		"runLiterals":      true, // reaches a func literal through a function value
		"callsRunLiterals": true,
		"inPlace":          true, // calls the literal in place, which skips itself and its caller
		"runVariable":      true,
		"callsRunVariable": true,
	})

	// The standard library keeps the direct calls alone.
	assertMarked(t, markedPackage(t, std, "./skips", goRoot), map[string]bool{
		"lineOf":    true,
		"runHooks":  false,
		"locate":    true,
		"locateAll": false,

		"runLiterals":      false,
		"inPlace":          false,
		"callsRunVariable": false,
	})
}

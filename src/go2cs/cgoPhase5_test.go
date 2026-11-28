// cgoPhase5_test.go - Gbtc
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

// cgo Phase 5, the same-thread slice (docs/phase4/DESIGN-cgo-phase5-same-thread.md): an //export callback that C calls
// synchronously, on the thread of the goroutine that called C. E1 is the export's native entry point; E2 is C.f, the
// export, used as a C function pointer. Each program pairs a side-built preamble (cgo Phase 4) that calls through the
// pointer with a second file holding the exports, whose preamble may only declare (cmd/cgo/doc.go).
//
// Every arm runs on the cgo-e2e legs as Phase 4's do: arm 1 converts, and arm 2 builds the converted program and runs it
// against go's own build.

// cgoPhase5Preamble declares the exports and defines the C that calls back through a function pointer.
const cgoPhase5Preamble = `/*
#include <stdint.h>
extern int twice_go(int);
extern int add_handle(void *, int);
extern int boom(int);
extern int nested(int);
extern int deref(int *);
extern int quit(int);
int call_twice(int (*f)(int), int v) { return f(f(v)); }
static int call_with(int (*f)(void *, int), void *h, int v) { return f(h, v); }
static int call_n(int (*f)(int), int n) { int s = 0; for (int i = 0; i < n; i++) s += f(i); return s; }
static int call_ptr(int (*f)(int *), int v) { int x = v; return f(&x); }
*/
import "C"
`

// cgoPhase5Exports is the second file: the exports, each a plain Go function over C types. Its preamble only declares,
// call_twice among them, which main.go's preamble defines (non-static, so the nested export can call it).
const cgoPhase5Exports = `package main

/*
extern int twice_go(int);
extern int call_twice(int (*f)(int), int v);
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

var handles = map[uintptr]int{7: 100}

var boomCalls int

//export twice_go
func twice_go(v C.int) C.int { return 2 * v }

//export add_handle
func add_handle(h unsafe.Pointer, v C.int) C.int { return C.int(handles[uintptr(h)]) + v }

//export boom
func boom(v C.int) C.int {
	boomCalls++

	if v == 1 {
		panic(fmt.Sprint("boom ", v))
	}

	return v
}

//export nested
func nested(v C.int) C.int { return C.call_twice((*[0]byte)(C.twice_go), v) + 1 }

//export deref
func deref(p *C.int) C.int { return *p + 1 }

var quitCalls int

//export quit
func quit(v C.int) C.int {
	quitCalls++

	if v == 1 {
		runtime.Goexit()
	}

	return v
}
`

func cgoPhase5Files(main string) map[string]string {
	return map[string]string{"main.go": "package main\n\n" + cgoPhase5Preamble + main, "export.go": cgoPhase5Exports}
}

// runCgoPhase5 runs one program over the exports file. Each of the two files has a preamble, so the side build
// compiles two translation units (cgo Phase 4b): main.go's definitions, and export.go's declarations.
func runCgoPhase5(t *testing.T, main string) {
	t.Helper()
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5Files(main), sideUnits: 2})
}

// The design's §7 red: C calls an export through the pointer go2cs hands it (E2), and the export runs (E1); a void *
// handle crosses and comes back, as go-sqlite3's newHandle does.
func TestCgoPhase5ASameThreadCallbackRunsAsGoDoes(t *testing.T) {
	runCgoPhase5(t, `
import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("twice", C.call_twice((*[0]byte)(C.twice_go), 5))
	fmt.Println("handle", C.call_with((*[0]byte)(C.add_handle), unsafe.Pointer(uintptr(7)), 5))
}
`)
}

// OQ-1, the owner's option (ii): a panic in a callback reaches the Go caller, which recovers it, as under go. C asks for
// three callbacks; the panic is the second, so under go the third never runs, and under go2cs it returns zero without
// running Go code: boomCalls is 2 on both sides.
func TestCgoPhase5BACallbackPanicTheCallerRecoversRunsAsGoDoes(t *testing.T) {
	runCgoPhase5(t, `
import "fmt"

func main() {
	func() {
		defer func() { fmt.Println("recovered", recover(), "calls", boomCalls) }()
		fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
	}()
	fmt.Println("after", C.call_n((*[0]byte)(C.boom), 1), "calls", boomCalls)
}
`)
}

// OQ-1: a callback panic no Go code recovers ends both programs with the panic's value line and the same exit code.
func TestCgoPhase5CAnUnrecoveredCallbackPanicEndsTheProgramAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5Files(`
import "fmt"

func main() {
	fmt.Println("start")
	fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
}
`), panicLine: "panic: boom 1", sideUnits: 2})
}

// A nested Go -> C -> Go -> C -> Go call: the callback itself calls C, which calls back again.
func TestCgoPhase5DANestedCallbackRunsAsGoDoes(t *testing.T) {
	runCgoPhase5(t, `
import "fmt"

func main() {
	fmt.Println("nested", C.call_twice((*[0]byte)(C.nested), 3))
}
`)
}

// A C pointer argument read in Go: the callback dereferences C memory C handed it.
func TestCgoPhase5EACPointerArgumentIsReadAsGoReadsIt(t *testing.T) {
	runCgoPhase5(t, `
import "fmt"

func main() {
	fmt.Println("deref", C.call_ptr((*[0]byte)(C.deref), 41))
}
`)
}

// G's condition 5 on OQ-1: Goexit in a callback (t.FailNow's path) takes the panic's slot, and the goroutine ends
// running its deferred calls, as under go, whose Goexit through C frames this arm is the first to probe.
func TestCgoPhase5FAGoexitInACallbackEndsItsGoroutineAsGoDoes(t *testing.T) {
	runCgoPhase5(t, `
import "fmt"

func main() {
	done := make(chan bool)

	go func() {
		defer close(done)
		defer func() { fmt.Println("deferred", quitCalls) }()
		fmt.Println("sum", C.call_n((*[0]byte)(C.quit), 3))
	}()

	<-done
	fmt.Println("after", quitCalls)
}
`)
}

// cgo Phase 5, offline (DESIGN-cgo-phase5-same-thread §3-§4): an //export's wrapper in the types file becomes a thunk in
// the pseudo-package, C.f used as a value names the thunk's address, and a C function-pointer parameter (*[0]byte)
// crosses through GoCgoArgs.FunctionPointer. The wrapper and the function value are cmd/cgo's shapes (out.go,
// writeExports; the phase1 fixture's _Cfpvar_fp_twice); the hosted e2e arms (TestCgoPhase5*) run them against go.
func TestCgoPhase5AnExportBecomesAThunkAndItsValueTheThunksAddress(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)

	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")
	files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
	files["fixture.cgo1.go"] += `
func twice_go(v _Ctype_int, h unsafe.Pointer, p *_Ctype_int) _Ctype_int { return 2 * v }

func callTwice() _Ctype_int {
	return _Cfunc_go2cs_call_twice((*[0]byte)(_Cgo_ptr(_Cfpvar_fp_twice_go)), 5)
}
`
	files["cgo_gotypes.go"] += `
//go:linkname __cgo_twice_go twice_go
//go:cgo_import_static twice_go
var __cgo_twice_go byte
var _Cfpvar_fp_twice_go unsafe.Pointer = (unsafe.Pointer)(unsafe.Pointer(&__cgo_twice_go))

//go:cgo_import_static _cgo_55dd9c1e1280_Cfunc_go2cs_call_twice
//go:linkname __cgofn__cgo_55dd9c1e1280_Cfunc_go2cs_call_twice _cgo_55dd9c1e1280_Cfunc_go2cs_call_twice
var __cgofn__cgo_55dd9c1e1280_Cfunc_go2cs_call_twice byte
var _cgo_55dd9c1e1280_Cfunc_go2cs_call_twice = unsafe.Pointer(&__cgofn__cgo_55dd9c1e1280_Cfunc_go2cs_call_twice)

//go:cgo_unsafe_args
func _Cfunc_go2cs_call_twice(p0 *[0]byte, p1 _Ctype_int) (r1 _Ctype_int) {
	_cgo_runtime_cgocall(_cgo_55dd9c1e1280_Cfunc_go2cs_call_twice, uintptr(unsafe.Pointer(&p0)))
	if _Cgo_always_false {
		_Cgo_use(p0)
		_Cgo_use(p1)
	}
	return
}

//go:cgo_export_dynamic twice_go
//go:linkname _cgoexp_55dd9c1e1280_twice_go _cgoexp_55dd9c1e1280_twice_go
//go:cgo_export_static _cgoexp_55dd9c1e1280_twice_go
func _cgoexp_55dd9c1e1280_twice_go(a *struct {
		p0 _Ctype_int
		p1 unsafe.Pointer
		p2 *_Ctype_int
		r0 _Ctype_int
	}) {
	a.r0 = twice_go(a.p0, a.p1, a.p2)
}
`
	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}

	converted := readConverted(t, output, "fixture.cs")
	bindings := readConverted(t, output, filepath.Join("linux-amd64", "cgophase3.cgo.cs"))

	for _, want := range []string{
		"[global::System.Runtime.InteropServices.UnmanagedCallersOnly(CallConvs = new[] { typeof(global::System.Runtime.CompilerServices.CallConvCdecl) })]",
		"internal static int twice_goᴍexport(int p0, nint p1, nint p2)",
		`if (!global::go.golib.GoNativeCall.EnterCallback("twice_go"))`,
		"r = (int32)cgophase3_package.twice_go((@int)(int32)p0, new @unsafe.Pointer((uintptr)(nuint)p1), global::go.golib.GoCgoArgs.PointerMemberBack<@int>((nuint)p2, null, 0));",
		"global::go.golib.GoNativeCall.CallbackPanicked(e);",
		"global::go.runtime_package.GoCallbackCrossing crossing = global::go.runtime_package.syscallCallbackEnter();",
		"global::go.runtime_package.syscallCallbackExit(crossing);",
		"global::go.golib.GoNativeCall.CallbackReturnFailed(e);",
		"internal static @unsafe.Pointer twice_goᴍfunc => new((uintptr)(nuint)(nint)(delegate* unmanaged[Cdecl]<int, nint, nint, int>)&twice_goᴍexport);",
		"internal static @unsafe.Pointer _Cgo_ptr(@unsafe.Pointer ptr) => ptr;",
		`nint a0 = global::go.golib.GoCgoArgs.FunctionPointer(p0, "go2cs_call_twice");`,
		"ж<array<byte>> p0",
	} {
		if !strings.Contains(bindings, want) {
			t.Errorf("the bindings do not carry %q:\n%s", want, bindings)
		}
	}

	// The export keeps its boxed signature, which the thunk calls: ref lowering's X5-cgo-export veto.
	if want := "internal static C.@int twice_go(C.@int v, @unsafe.Pointer h, ж<C.@int> p)"; !strings.Contains(converted, want) {
		t.Errorf("the export's signature does not read %q:\n%s", want, converted)
	}

	if want := "C.go2cs_call_twice(@unsafe.Pointer.ToArray<byte>(C._Cgo_ptr(C.twice_goᴍfunc), 0), 5)"; !strings.Contains(converted, want) {
		t.Errorf("the function value does not read %q:\n%s", want, converted)
	}
}

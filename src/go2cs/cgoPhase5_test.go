// cgoPhase5_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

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
`

func cgoPhase5Files(main string) map[string]string {
	return map[string]string{"main.go": "package main\n\n" + cgoPhase5Preamble + main, "export.go": cgoPhase5Exports}
}

// The design's §7 red: C calls an export through the pointer go2cs hands it (E2), and the export runs (E1); a void *
// handle crosses and comes back, as go-sqlite3's newHandle does.
func TestCgoPhase5ASameThreadCallbackRunsAsGoDoes(t *testing.T) {
	runCgoPhase4Files(t, cgoPhase5Files(`
import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("twice", C.call_twice((*[0]byte)(C.twice_go), 5))
	fmt.Println("handle", C.call_with((*[0]byte)(C.add_handle), unsafe.Pointer(uintptr(7)), 5))
}
`))
}

// OQ-1, the owner's option (ii): a panic in a callback reaches the Go caller, which recovers it, as under go. C asks for
// three callbacks; the panic is the second, so under go the third never runs, and under go2cs it returns zero without
// running Go code: boomCalls is 2 on both sides.
func TestCgoPhase5BACallbackPanicTheCallerRecoversRunsAsGoDoes(t *testing.T) {
	runCgoPhase4Files(t, cgoPhase5Files(`
import "fmt"

func main() {
	func() {
		defer func() { fmt.Println("recovered", recover(), "calls", boomCalls) }()
		fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
	}()
	fmt.Println("after", C.call_n((*[0]byte)(C.boom), 1), "calls", boomCalls)
}
`))
}

// OQ-1: a callback panic no Go code recovers ends both programs with the panic's value line and the same exit code.
func TestCgoPhase5CAnUnrecoveredCallbackPanicEndsTheProgramAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5Files(`
import "fmt"

func main() {
	fmt.Println("start")
	fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
}
`), panicLine: "panic: boom 1"})
}

// A nested Go -> C -> Go -> C -> Go call: the callback itself calls C, which calls back again.
func TestCgoPhase5DANestedCallbackRunsAsGoDoes(t *testing.T) {
	runCgoPhase4Files(t, cgoPhase5Files(`
import "fmt"

func main() {
	fmt.Println("nested", C.call_twice((*[0]byte)(C.nested), 3))
}
`))
}

// A C pointer argument read in Go: the callback dereferences C memory C handed it.
func TestCgoPhase5EACPointerArgumentIsReadAsGoReadsIt(t *testing.T) {
	runCgoPhase4Files(t, cgoPhase5Files(`
import "fmt"

func main() {
	fmt.Println("deref", C.call_ptr((*[0]byte)(C.deref), 41))
}
`))
}

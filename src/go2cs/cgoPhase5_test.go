// cgoPhase5_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"path/filepath"
	"regexp"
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
extern int wait_go(int);
#ifdef _WIN32
#include <windows.h>
static void go2cs_sleep_ms(int ms) { Sleep(ms); }
#else
#include <time.h>
static void go2cs_sleep_ms(int ms) { struct timespec ts = { ms / 1000, (ms % 1000) * 1000000L }; nanosleep(&ts, 0); }
#endif
int call_twice(int (*f)(int), int v) { return f(f(v)); }
static int call_with(int (*f)(void *, int), void *h, int v) { return f(h, v); }
static int call_n(int (*f)(int), int n) { int s = 0; for (int i = 0; i < n; i++) s += f(i); return s; }
static int call_ptr(int (*f)(int *), int v) { int x = v; return f(&x); }
static int slow_then_call(int (*f)(int), int v) { go2cs_sleep_ms(200); return f(v); }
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

// count_go is outside the slice (a Go int parameter): nothing takes its address, so it is a plain Go function every
// arm converts, and program A calls it from Go (P3's SHOULD-FIX on 23a952384b: the moved refusal's behavioral row).
//
//export count_go
func count_go(v int) C.int { return C.int(3 * v) }

var fill = make(chan C.int)

//export wait_go
func wait_go(v C.int) C.int { return <-fill + v }

//export quit
func quit(v C.int) C.int {
	quitCalls++

	if v == 1 {
		runtime.Goexit()
	}

	return v
}
`

// The programs, each main.go's body after the shared preamble.

// cgoPhase5ProgramA: the export called through a pointer, and a void * handle round trip.
const cgoPhase5ProgramA = `
import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("twice", C.call_twice((*[0]byte)(C.twice_go), 5))
	fmt.Println("handle", C.call_with((*[0]byte)(C.add_handle), unsafe.Pointer(uintptr(7)), 5))
	fmt.Println("count", count_go(4))
}
`

// cgoPhase5ProgramB: a callback panic the Go caller recovers, then a C call that runs on.
const cgoPhase5ProgramB = `
import "fmt"

func main() {
	func() {
		defer func() { fmt.Println("recovered", recover(), "calls", boomCalls) }()
		fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
	}()
	fmt.Println("after", C.call_n((*[0]byte)(C.boom), 1), "calls", boomCalls)
}
`

// cgoPhase5ProgramC: a callback panic nothing recovers.
const cgoPhase5ProgramC = `
import "fmt"

func main() {
	fmt.Println("start")
	fmt.Println("sum", C.call_n((*[0]byte)(C.boom), 3))
}
`

// cgoPhase5ProgramD: a nested Go -> C -> Go -> C -> Go call.
const cgoPhase5ProgramD = `
import "fmt"

func main() {
	fmt.Println("nested", C.call_twice((*[0]byte)(C.nested), 3))
}
`

// cgoPhase5ProgramE: a C pointer argument read in Go.
const cgoPhase5ProgramE = `
import "fmt"

func main() {
	fmt.Println("deref", C.call_ptr((*[0]byte)(C.deref), 41))
}
`

// cgoPhase5ProgramF: Goexit in a callback, on a goroutine of its own.
const cgoPhase5ProgramF = `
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
`

// cgoPhase5ProgramR1 (G's r1): a callback blocks on a channel another goroutine fills, twice in one C call.
const cgoPhase5ProgramR1 = `
import "fmt"

func main() {
	go func() {
		fill <- 30
		fill <- 30
	}()
	fmt.Println("waited", C.call_twice((*[0]byte)(C.wait_go), 12))
}
`

// cgoPhase5ProgramR2 (G's r2): C holds the call past two monitor ticks (200 ms) and then calls back. A second goroutine
// is ready while C holds the call, so the monitor has work waiting and retakes the call's P (GoScheduler retakes only
// then; round 6, linux 46194334652, read retakes=0 without it). It sleeps 20 ms before it sends, so it is ready during
// the call whichever runs first: queued since the go statement, or woken from its sleep (round 7 retook on linux and
// darwin/arm64 and not on windows or darwin/amd64, where it ran to its end before the call). Its value is read after
// the C call, so the output is the same whether it ran during the call or after it.
const cgoPhase5ProgramR2 = `
import (
	"fmt"
	"time"
)

func main() {
	other := make(chan int, 1)

	go func() {
		time.Sleep(20 * time.Millisecond)
		other <- 9
	}()

	fmt.Println("slow", C.slow_then_call((*[0]byte)(C.twice_go), 4), "other", <-other)
}
`

// The go-sqlite3 compile shapes (COORD's ruling of 2026-11-29T05:01:51Z, from the sizing at 20261129T050052Z): the
// three classes the reading's C# build of go-sqlite3 v1.14.53 met on the train 20 union, each in its own program so a
// red names one cut. Each pairs main.go with item.c, a C file of the package's own that defines the structs' functions.

// cgoPhase5SqliteItemC defines the functions over go2cs_item (left opaque to Go: no preamble defines the struct) and
// go2cs_pt (complete in every preamble).
const cgoPhase5SqliteItemC = `#include <stdlib.h>

struct go2cs_item { int v; };

struct go2cs_item *go2cs_item_new(int v) { struct go2cs_item *it = malloc(sizeof *it); it->v = v; return it; }

int go2cs_item_get(struct go2cs_item *it) { return it->v; }

void go2cs_item_free(struct go2cs_item *it) { free(it); }
`

// cgoPhase5SqliteArgv, cut (a): an export whose parameter is a pointer to a C pointer, read as go-sqlite3's
// callbackTrampoline reads argv (an unsafe.Pointer cast to an array of C pointers, sliced to argc). C calls it back
// through the pointer Go hands it, with a C array of two struct pointers.
var cgoPhase5SqliteArgv = map[string]string{
	"main.go": `package main

/*
typedef struct go2cs_pt { int v; } go2cs_pt;
extern void sum_pts(int, go2cs_pt **);
static void call_pts(void (*f)(int, go2cs_pt **), int a, int b) {
	go2cs_pt x = { a }, y = { b };
	go2cs_pt *argv[2] = { &x, &y };
	f(2, argv);
}
*/
import "C"

import "fmt"

func main() {
	C.call_pts((*[0]byte)(C.sum_pts), 3, 5)
	fmt.Println("sum", total)
}
`,
	"export.go": `package main

/*
typedef struct go2cs_pt { int v; } go2cs_pt;
*/
import "C"

import (
	"math"
	"unsafe"
)

var total C.int

//export sum_pts
func sum_pts(argc C.int, argv **C.go2cs_pt) {
	pts := (*[(math.MaxInt32 - 1) / unsafe.Sizeof((*C.go2cs_pt)(nil))]*C.go2cs_pt)(unsafe.Pointer(argv))[:int(argc):int(argc)]

	for _, pt := range pts {
		total += pt.v
	}
}
`,
}

// cgoPhase5SqliteOpaque, cut (b): a struct no preamble defines (cmd/cgo writes it as a struct of one runtime/cgo
// Incomplete), handed out by C and back to C, as go-sqlite3 holds *C.sqlite3.
var cgoPhase5SqliteOpaque = map[string]string{
	"main.go": `package main

/*
typedef struct go2cs_item go2cs_item;
go2cs_item *go2cs_item_new(int v);
int go2cs_item_get(go2cs_item *it);
void go2cs_item_free(go2cs_item *it);
*/
import "C"

import "fmt"

type holder struct{ it *C.go2cs_item }

func main() {
	h := holder{C.go2cs_item_new(4)}
	fmt.Println("item", C.go2cs_item_get(h.it), h.it != nil)
	C.go2cs_item_free(h.it)
}
`,
	"item.c": cgoPhase5SqliteItemC,
}

// cgoPhase5SqliteDefined, cut (c): a Go type defined over a C struct type, as go-sqlite3's
// `type SQLiteContext C.sqlite3_context`, converted back to the C type to call C.
var cgoPhase5SqliteDefined = map[string]string{
	"main.go": `package main

/*
typedef struct go2cs_pt { int v; } go2cs_pt;
static int pt_get(go2cs_pt *p) { return p->v; }
*/
import "C"

import "fmt"

type Point C.go2cs_pt

func (p *Point) get() int { return int(C.pt_get((*C.go2cs_pt)(p))) }

func main() {
	p := Point{v: 6}
	fmt.Println("point", p.get(), p.v)
}
`,
}

// Cut (a): an export taking argv as go-sqlite3's callbackTrampoline does. Red at 61e25054c8: refused at the use, "C.sum_pts used
// as a value: //export sum_pts's parameter 2 is **..._Ctype_go2cs_pt" (Phase 5's slice).
func TestCgoPhase5GAnExportTakingACPointerArrayRunsAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5SqliteArgv, sideUnits: 2})
}

// Cut (b): an opaque C struct held in Go and handed back to C. Red at 61e25054c8 (predicted from the reading): the
// struct's generated companion names runtime/cgo (CS0234).
func TestCgoPhase5HAnOpaqueCStructRunsAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5SqliteOpaque})
}

// Cut (c): a Go type defined over a C struct type, with a method. Red at 61e25054c8 (predicted from the reading): its
// generated companion spells the bare C qualifier (CS0246).
func TestCgoPhase5IATypeDefinedOverACTypeRunsAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5SqliteDefined})
}

// cgoPhase5SqliteArgvOpaque, cuts (a) and (b) together (P3's NIT 3 on 7f151c707d, COORD 20261129T202545Z): go-sqlite3's
// argv is an array of pointers to an OPAQUE struct (sqlite3_value), where Arm G's go2cs_pt is complete. The export reads
// argv through the array view and hands each element back to C, which alone knows the struct.
var cgoPhase5SqliteArgvOpaque = map[string]string{
	"main.go": `package main

/*
typedef struct go2cs_item go2cs_item;
extern void sum_items(int, go2cs_item **);
void call_items(void (*f)(int, go2cs_item **), int a, int b);
*/
import "C"

import "fmt"

func main() {
	C.call_items((*[0]byte)(C.sum_items), 3, 5)
	fmt.Println("sum", total)
}
`,
	"export.go": `package main

/*
typedef struct go2cs_item go2cs_item;
int go2cs_item_get(go2cs_item *it);
*/
import "C"

import (
	"math"
	"unsafe"
)

var total C.int

//export sum_items
func sum_items(argc C.int, argv **C.go2cs_item) {
	items := (*[(math.MaxInt32 - 1) / unsafe.Sizeof((*C.go2cs_item)(nil))]*C.go2cs_item)(unsafe.Pointer(argv))[:int(argc):int(argc)]

	for _, it := range items {
		total += C.go2cs_item_get(it)
	}
}
`,
	"item.c": cgoPhase5SqliteItemC + `
void call_items(void (*f)(int, struct go2cs_item **), int a, int b) {
	struct go2cs_item x = { a }, y = { b };
	struct go2cs_item *argv[2] = { &x, &y };
	f(2, argv);
}
`,
}

// Cuts (a) and (b) together (P3's NIT 3): an export taking an array of pointers to an opaque C struct, read as
// go-sqlite3 reads argv, each element handed back to C.
func TestCgoPhase5KAnExportTakingAnArrayOfOpaqueCPointersRunsAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5SqliteArgvOpaque, sideUnits: 2})
}

// cgoWall3Preamble is go-sqlite3's sqlite3_go_col shape: a C struct with a void * field, which C fills in an array it
// allocates (wall 3 of its test host, which P5's door B already serves; COORD's ruling of 2026-11-30 00:42Z keeps these
// rows as door B's guards). go2cs_bits adds bitfields, which cmd/cgo writes as blank `_ [N]byte` fields.
const cgoWall3Preamble = `/*
#include <stdlib.h>
#include <string.h>

typedef struct { int typ; long long i64; double f64; const void *ptr; int n; } go2cs_col;

static const char go2cs_text[] = "hello";

static go2cs_col *go2cs_cols_new(int n) {
	go2cs_col *c = calloc(n, sizeof *c);
	for (int i = 0; i < n; i++) {
		c[i].typ = i;
		c[i].i64 = 10LL * i;
		c[i].f64 = i + 0.5;
		c[i].ptr = (i % 2) ? go2cs_text : NULL;
		c[i].n = (i % 2) ? 5 : 0;
	}
	return c;
}

static void go2cs_cols_free(go2cs_col *c) { free(c); }

static void go2cs_cols_fill(int n, go2cs_col *c) {
	for (int i = 0; i < n; i++) {
		c[i].typ = i;
		c[i].i64 = 10LL * i;
		c[i].f64 = i + 0.5;
		c[i].ptr = (i % 2) ? go2cs_text : NULL;
		c[i].n = (i % 2) ? 5 : 0;
	}
}

static int go2cs_cols_sum(go2cs_col *c, int n) {
	int s = 0;
	for (int i = 0; i < n; i++)
		s += c[i].ptr ? ((const char *)c[i].ptr)[0] + c[i].n : c[i].typ;
	return s;
}

typedef struct { unsigned a : 3; unsigned b : 5; int c; const void *p; } go2cs_bits;

static go2cs_bits *go2cs_bits_new(int n) {
	go2cs_bits *v = calloc(n, sizeof *v);
	for (int i = 0; i < n; i++) {
		v[i].a = i & 7;
		v[i].b = (i * 3) & 31;
		v[i].c = 100 + i;
		v[i].p = (i % 2) ? go2cs_text : NULL;
	}
	return v;
}

static int go2cs_bits_a(go2cs_bits *v, int i) { return v[i].a; }
*/
import "C"
`

// Wall 3 guard (1), P5's door B (train 20, C-memory struct arrays): go-sqlite3's colvals shape. An array C allocates and
// fills, read through the array view `(*[N]T)(p)[:n:n]` and a pointer to each element, as readStepResult reads a row.
// With door B switched off (CgoStructWindow<T>.Admitted false, control run 46331673280) the view is refused at run time, "native-shadowed array ... whose element type carries managed references".
func TestCgoWall3ACArrayOfAVoidPointerStructReadsThroughTheView(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"unsafe"
)

func main() {
	p := C.go2cs_cols_new(4)
	defer C.go2cs_cols_free(p)

	cols := (*[1 << 20]C.go2cs_col)(unsafe.Pointer(p))[:4:4]

	for i := range cols {
		col := &cols[i]
		text := ""

		if col.ptr != nil {
			text = C.GoStringN((*C.char)(col.ptr), col.n)
		}

		fmt.Println(i, col.typ, col.i64, col.f64, col.ptr == nil, text)
	}
}
`}})
}

// Wall 3 guard (1b), door B: go-sqlite3's colvals shape as go-sqlite3 writes it (sqlite3.go:3063-3110). The row buffer
// is C.malloc'd from Go into a field of a Go struct, C fills it, and a method reads it on a goroutine through the view
// `(*[(math.MaxInt32-1)/unsafe.Sizeof(T{})]T)(unsafe.Pointer(r.colvals))[:n:n]`. With door B switched off (CgoStructWindow<T>.Admitted false, control run 46331673280) it is refused by name.
func TestCgoWall3TheRowBufferAsGoSqlite3ReadsIt(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"math"
	"unsafe"
)

type rows struct {
	colvals *C.go2cs_col
	n       int
}

func (r *rows) read() []string {
	cols := (*[(math.MaxInt32 - 1) / unsafe.Sizeof(C.go2cs_col{})]C.go2cs_col)(unsafe.Pointer(r.colvals))[:r.n:r.n]
	var out []string

	for i := range cols {
		col := &cols[i]
		text := ""

		if p := col.ptr; p != nil {
			text = C.GoStringN((*C.char)(p), col.n)
		}

		out = append(out, fmt.Sprint(i, col.typ, col.i64, col.f64, text))
	}

	return out
}

func main() {
	r := &rows{n: 4}
	r.colvals = (*C.go2cs_col)(C.malloc(C.size_t(r.n) * C.size_t(unsafe.Sizeof(C.go2cs_col{}))))
	defer C.free(unsafe.Pointer(r.colvals))

	filled := C.go2cs_cols_new(C.int(r.n))
	defer C.go2cs_cols_free(filled)
	C.memcpy(unsafe.Pointer(r.colvals), unsafe.Pointer(filled), C.size_t(r.n)*C.size_t(unsafe.Sizeof(C.go2cs_col{})))

	done := make(chan []string)
	go func() { done <- r.read() }()

	for _, line := range <-done {
		fmt.Println(line)
	}
}
`}})
}

// Wall 3 guard (1c), door B: C memory of the void * struct handed to a C function that fills it through a pointer to
// the struct (go-sqlite3's `C._sqlite3_column_values(rc.s.s, C.int(len(dest)), rc.colvals)`), then read through the view.
// With door B switched off (CgoStructWindow<T>.Admitted false, control run 46331673280) it is refused by name.
func TestCgoWall3CMemoryOfAVoidPointerStructCrossesToAFillingCall(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	n := 4
	colvals := (*C.go2cs_col)(C.malloc(C.size_t(n) * C.size_t(unsafe.Sizeof(C.go2cs_col{}))))
	defer C.free(unsafe.Pointer(colvals))

	C.go2cs_cols_fill(C.int(n), colvals)

	cols := (*[(math.MaxInt32 - 1) / unsafe.Sizeof(C.go2cs_col{})]C.go2cs_col)(unsafe.Pointer(colvals))[:n:n]

	for i := range cols {
		col := &cols[i]
		text := ""

		if p := col.ptr; p != nil {
			text = C.GoStringN((*C.char)(p), col.n)
		}

		fmt.Println(i, col.typ, col.i64, col.f64, text)
	}

	fmt.Println("sum", C.go2cs_cols_sum(colvals, C.int(n)))
}
`}})
}

// Wall 3 near-miss (2): a Go-allocated slice of the struct whose void * field holds C memory, handed to C through its
// first element, as go-sqlite3 hands C its cargs. Go memory, so not door B's: it passes with door B switched off too
// (control run 46331673280), and pins door 1's crossing of the same struct beside the guards.
func TestCgoWall3AGoSliceOfAVoidPointerStructHoldingCMemoryCrossesToC(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"unsafe"
)

func main() {
	text := C.CString("abc")
	defer C.free(unsafe.Pointer(text))

	cargs := make([]C.go2cs_col, 3)
	cargs[0].typ = 7
	cargs[1].ptr = unsafe.Pointer(text)
	cargs[1].n = 3
	cargs[2].ptr = unsafe.Add(unsafe.Pointer(text), 1)
	cargs[2].n = 2

	fmt.Println("sum", C.go2cs_cols_sum(&cargs[0], 3))
}
`}})
}

// Wall 3 guard (3), door B: the void * field compared to nil on the field itself, not through a typed local (go-sqlite3
// compares a local), in a Go-allocated struct and through the view. With door B switched off (CgoStructWindow<T>.Admitted false, control run 46331673280) the view's read is refused by name.
func TestCgoWall3AVoidPointerFieldComparesToNil(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"unsafe"
)

func main() {
	var c C.go2cs_col
	fmt.Println(c.ptr == nil, c.ptr != nil)

	text := C.CString("x")
	defer C.free(unsafe.Pointer(text))
	c.ptr = unsafe.Pointer(text)
	fmt.Println(c.ptr == nil, c.ptr != nil)

	p := C.go2cs_cols_new(2)
	defer C.go2cs_cols_free(p)
	cols := (*[1 << 20]C.go2cs_col)(unsafe.Pointer(p))[:2:2]
	fmt.Println(cols[0].ptr == nil, cols[1].ptr == nil)
}
`}})
}

// Wall 3 guard (4), door B: a struct with C bitfields, which cmd/cgo writes as blank `_ [N]byte` fields, read through the
// array view at Go's stride, so the field after them reads where C wrote it. With door B switched off (CgoStructWindow<T>.Admitted false, control run 46331673280) it is refused by name.
func TestCgoWall3ABitfieldStructKeepsItsBlankBytes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"unsafe"
)

func main() {
	p := C.go2cs_bits_new(3)
	defer C.free(unsafe.Pointer(p))

	vals := (*[1 << 20]C.go2cs_bits)(unsafe.Pointer(p))[:3:3]

	for i := range vals {
		v := &vals[i]
		fmt.Println(i, v.c, v.p == nil, C.go2cs_bits_a(p, C.int(i)))
	}

	fmt.Println("size", unsafe.Sizeof(C.go2cs_bits{}))
}
`}})
}

// Wall 3 near-miss (5): a Go pointer held ONLY in the void * field of a Go-allocated C struct, legal Go while the struct
// never reaches C. The field is an unsafe.Pointer that carries its box, so the pointee outlives a collection and the read
// prints go's 42. No view, so not door B's: it passes with door B switched off too (control run 46331673280). (The retired wall 3 remedy would have made the field a word and refused this read; COORD's ruling
// of 2026-11-30 00:42Z retired it, since P5's door B already serves go-sqlite3's view.)
func TestCgoWall3AGoPointerHeldOnlyInAVoidFieldOutlivesACollection(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: map[string]string{"main.go": "package main\n\n" + cgoWall3Preamble + `
import (
	"fmt"
	"runtime"
	"unsafe"
)

//go:noinline
func store(c *C.go2cs_col) {
	x := new(int)
	*x = 42
	c.ptr = unsafe.Pointer(x)
}

func main() {
	var c C.go2cs_col
	store(&c)

	for i := 0; i < 3; i++ {
		runtime.GC()
	}

	fmt.Println(*(*int)(c.ptr), C.go2cs_cols_sum(nil, 0))
}
`}})
}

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
	runCgoPhase5(t, cgoPhase5ProgramA)
}

// OQ-1, the owner's option (ii): a panic in a callback reaches the Go caller, which recovers it, as under go. C asks for
// three callbacks; the panic is the second, so under go the third never runs, and under go2cs it returns zero without
// running Go code: boomCalls is 2 on both sides.
func TestCgoPhase5BACallbackPanicTheCallerRecoversRunsAsGoDoes(t *testing.T) {
	runCgoPhase5(t, cgoPhase5ProgramB)
}

// OQ-1: a callback panic no Go code recovers ends both programs with the panic's value line and the same exit code.
func TestCgoPhase5CAnUnrecoveredCallbackPanicEndsTheProgramAsGoDoes(t *testing.T) {
	runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5Files(cgoPhase5ProgramC), panicLine: "panic: boom 1", sideUnits: 2})
}

// A nested Go -> C -> Go -> C -> Go call: the callback itself calls C, which calls back again.
func TestCgoPhase5DANestedCallbackRunsAsGoDoes(t *testing.T) {
	runCgoPhase5(t, cgoPhase5ProgramD)
}

// A C pointer argument read in Go: the callback dereferences C memory C handed it.
func TestCgoPhase5EACPointerArgumentIsReadAsGoReadsIt(t *testing.T) {
	runCgoPhase5(t, cgoPhase5ProgramE)
}

// G's condition 5 on OQ-1: Goexit in a callback (t.FailNow's path) takes the panic's slot, and the goroutine ends
// running its deferred calls, as under go, whose Goexit through C frames this arm is the first to probe.
func TestCgoPhase5FAGoexitInACallbackEndsItsGoroutineAsGoDoes(t *testing.T) {
	runCgoPhase5(t, cgoPhase5ProgramF)
}

// G's rows on §5, under GO2CS_MN=1 at GOMAXPROCS=1 (DESIGN-cgo-phase5-same-thread §9): every arm that ends normally,
// the nested one among them, plus r1 (a callback that blocks on a channel another goroutine fills) and r2 (a callback
// after C held the call past two monitor ticks, the retaken path). Each runs as go runs it and ends with F1's counters
// at base. Under M:N a MayBlock cgo call keeps its P, so r1's Blocks variant, which a cgo call cannot be, is not here.
//
// Each program runs on a goroutine of its own (cgoPhase5OnAGoroutine): a main that starts none never leaves its thread
// and the scheduler never starts (round 5, linux 46193215089: A, B, D, E and r2 wrote no reading), so the C call and
// its callbacks run on a multiplexed goroutine, the case the rows are about.
func TestCgoPhase5MArmsRunAsGoDoesUnderMN(t *testing.T) {
	for _, arm := range []struct {
		name, program   string
		handoff, retake bool
	}{
		{"A", cgoPhase5ProgramA, false, false},
		{"B", cgoPhase5ProgramB, false, false},
		{"D", cgoPhase5ProgramD, false, false},
		{"E", cgoPhase5ProgramE, false, false},
		{"F", cgoPhase5ProgramF, false, false},
		{"r1", cgoPhase5ProgramR1, true, false},
		{"r2", cgoPhase5ProgramR2, false, true},
	} {
		t.Run(arm.name, func(t *testing.T) {
			runCgoPhase4With(t, cgoPhase4Case{files: cgoPhase5Files(cgoPhase5OnAGoroutine(arm.program)), sideUnits: 2, mn: true, mnHandoff: arm.handoff, mnRetake: arm.retake})
		})
	}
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
		`if (!global::go.golib.GoCgoCallback.Enter("twice_go"))`,
		"r = (int32)cgophase3_package.twice_go((@int)(int32)p0, new @unsafe.Pointer((uintptr)(nuint)p1), global::go.golib.GoCgoArgs.PointerMemberBack<@int>((nuint)p2, null, 0));",
		"global::go.golib.GoCgoCallback.Panicked(e);",
		"global::go.runtime_package.GoCallbackCrossing crossing = default;",
		"crossing = global::go.runtime_package.syscallCallbackEnter();",
		"global::go.runtime_package.syscallCallbackExit(crossing);",
		`global::go.golib.GoCgoCallback.CrossingFailed("twice_go", e);`,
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

// Cut (a), offline: an export whose parameter is a pointer to a pointer to a C struct takes a thunk, and the parameter
// crosses as a native box over C's word (COORD's ruling of 2026-11-29T05:01:51Z). The wrapper is cmd/cgo's shape.
func TestCgoPhase5AnExportTakingAPointerToACStructPointerBecomesAThunk(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)

	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")
	files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
	files["fixture.cgo1.go"] += `
func sum_pts(argc _Ctype_int, argv **_Ctype_struct_go2cs_pt) {}

func callSum() _Ctype_int {
	return _Cfunc_go2cs_call_twice((*[0]byte)(_Cgo_ptr(_Cfpvar_fp_sum_pts)), 5)
}
`
	files["cgo_gotypes.go"] += `
type _Ctype_struct_go2cs_pt struct {
	v _Ctype_int
}

//go:linkname __cgo_sum_pts sum_pts
//go:cgo_import_static sum_pts
var __cgo_sum_pts byte
var _Cfpvar_fp_sum_pts unsafe.Pointer = (unsafe.Pointer)(unsafe.Pointer(&__cgo_sum_pts))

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

//go:cgo_export_dynamic sum_pts
//go:linkname _cgoexp_55dd9c1e1280_sum_pts _cgoexp_55dd9c1e1280_sum_pts
//go:cgo_export_static _cgoexp_55dd9c1e1280_sum_pts
func _cgoexp_55dd9c1e1280_sum_pts(a *struct {
		p0 _Ctype_int
		p1 **_Ctype_struct_go2cs_pt
	}) {
	sum_pts(a.p0, a.p1)
}
`
	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}

	bindings := readConverted(t, output, filepath.Join("linux-amd64", "cgophase3.cgo.cs"))

	for _, want := range []string{"internal static void sum_ptsᴍexport(int p0, nint p1)", "global::go.golib.GoCgoArgs.PointerMemberBack<ж<", ">>((nuint)p1, null, 0)"} {
		if !strings.Contains(bindings, want) {
			t.Errorf("the bindings do not carry %q:\n%s", want, bindings)
		}
	}
}

// Cut (a)'s near-miss (P3's SHOULD-FIX 2 on 7f151c707d): beside the array view go-sqlite3 reads argv through, a direct
// *argv reads C's first pointer and runs as go runs it. This arm was first written expecting a refusal by name (the
// fold 47f963639a); its first hosted run read go and go2cs both printing "sum 3" on all four flavours (46298109495,
// 46298114241, 46298118769), so the expectation, not the conversion, was wrong.
func TestCgoPhase5JADirectDereferenceOfACPointerArrayRunsAsGoRunsIt(t *testing.T) {
	files := map[string]string{}

	for name, contents := range cgoPhase5SqliteArgv {
		files[name] = contents
	}

	files["export.go"] = strings.Replace(files["export.go"], `	pts := (*[(math.MaxInt32 - 1) / unsafe.Sizeof((*C.go2cs_pt)(nil))]*C.go2cs_pt)(unsafe.Pointer(argv))[:int(argc):int(argc)]

	for _, pt := range pts {
		total += pt.v
	}`, `	_ = math.MaxInt32
	_ = unsafe.Pointer(argv)
	first := *argv
	total = first.v`, 1)

	if files["export.go"] == cgoPhase5SqliteArgv["export.go"] {
		t.Fatal("the program's export was not rewritten to dereference argv")
	}

	runCgoPhase4With(t, cgoPhase4Case{files: files, sideUnits: 2})
}

// Cut (b), offline: a C struct no preamble defines, which cmd/cgo writes as a type over runtime/cgo's Incomplete, is a
// plain empty struct of the package's own, never a wrapper naming runtime/cgo (COORD's ruling of 2026-11-29T05:01:51Z).
func TestCgoPhase5AnOpaqueCStructIsAnEmptyStructOfItsOwn(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)

	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")
	files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
	files["fixture.cgo1.go"] += `
type holder struct{ it *_Ctype_struct_go2cs_item }

func held(h holder) bool { return h.it != nil }
`
	files["cgo_gotypes.go"] += `
type _Ctype_struct_go2cs_item _cgopackage.Incomplete
`
	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}

	bindings := readConverted(t, output, filepath.Join("linux-amd64", "cgophase3.cgo.cs"))

	if want := "partial struct struct_go2cs_item {"; !strings.Contains(bindings, want) {
		t.Errorf("the opaque struct is not %q:\n%s", want, bindings)
	}

	if strings.Contains(bindings, "Incomplete") {
		t.Errorf("the bindings name runtime/cgo's Incomplete:\n%s", bindings)
	}
}

// Cut (c), offline: a Go type defined over a C struct type (go-sqlite3's `type SQLiteContext C.sqlite3_context`) names the
// C type in its GoType marker by the pseudo-package class, which the generated part can resolve, never by the file's
// `C` alias, which it cannot (COORD's ruling of 2026-11-29T05:01:51Z).
func TestCgoPhase5ATypeDefinedOverACStructNamesThePseudoPackageClass(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)

	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")
	files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
	files["fixture.cgo1.go"] += `
type Point _Ctype_struct_go2cs_pt

func (p *Point) get() int { return int(p.v) }

type Points []_Ctype_struct_go2cs_pt

type Quad [4]_Ctype_struct_go2cs_pt

type ByCode map[_Ctype_int]*_Ctype_struct_go2cs_pt

type Pipe chan _Ctype_int

func uses(ps Points, q Quad, m ByCode, c Pipe) int { return len(ps) + len(q) + len(m) + cap(c) }
`
	files["cgo_gotypes.go"] += `
type _Ctype_struct_go2cs_pt struct {
	v _Ctype_int
}
`
	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}

	converted := readConverted(t, output, "fixture.cs")
	var declaration string

	for _, line := range strings.Split(converted, "\n") {
		if strings.Contains(line, "partial struct Point ") || strings.Contains(line, "partial struct Point/") {
			declaration = strings.TrimSpace(line)
		}
	}

	for _, line := range strings.Split(converted, "\n") {
		if strings.HasPrefix(line, "namespace ") {
			t.Logf("READING the file's %s", strings.TrimSpace(line))
		}
	}

	t.Logf("READING the declaration: %s", declaration)

	if want := "/*global::go.example.com.cgooffline.cgophase3\ua4f8C_package.struct_go2cs_pt*/"; !strings.Contains(declaration, want) {
		t.Errorf("the defined type's marker does not name the pseudo-package class: %q", declaration)
	}

	// The slice, array, map and chan forms (P3's SHOULD-FIX 1 on 7f151c707d): each marker names the class, and none
	// spells the file's C alias.
	for _, name := range []string{"Points", "Quad", "ByCode", "Pipe"} {
		var line string

		for _, candidate := range strings.Split(converted, "\n") {
			if strings.Contains(candidate, "partial struct "+name+" ") || strings.Contains(candidate, "partial struct "+name+"/") {
				line = strings.TrimSpace(candidate)
			}
		}

		t.Logf("READING the %s declaration: %s", name, line)

		if line == "" || !strings.Contains(line, "global::go.example.com.cgooffline.cgophase3\ua4f8C_package.") || regexp.MustCompile(`(^|[^\p{L}\p{N}_.])C\.`).MatchString(line) {
			t.Errorf("the %s declaration does not name the pseudo-package class without the C alias: %q", name, line)
		}
	}
}

// Cut (e), offline: a C numeric converted to a FOREIGN named numeric (go-sqlite3's
// syscall.Errno(C.sqlite3_system_errno(db))) takes the inline cast and records no implicit conversion, whose host the
// generator could not realize (a phantom `partial struct Errno`, CS1061). A conversion between a C numeric and the
// package's OWN named numeric (go-sqlite3's C.int(err.Code) over `type ErrNo int`) keeps its record.
func TestCgoPhase5ACNumericToAForeignNumericRecordsNoImplicitConversion(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)

	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")
	files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
	files["fixture.cgo1.go"] = strings.Replace(files["fixture.cgo1.go"], "import \"unsafe\"", "import \"unsafe\"\nimport \"syscall\"", 1) + `
func sysErr(v _Ctype_int) syscall.Errno { return syscall.Errno(v) }

type ErrNo int

func back(e ErrNo) _Ctype_int { return _Ctype_int(e) }
`
	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}

	converted, info := readConverted(t, output, "fixture.cs"), readConverted(t, output, "package_info.cs")

	for _, want := range []string{"return (syscall.Errno)(uintptr)v;", "return (C.@int)(int32)e;"} {
		if !strings.Contains(converted, want) {
			t.Errorf("the conversion does not read %q:\n%s", want, converted)
		}
	}

	if want := "[assembly: GoImplicitConv<ErrNo, C.@int>(Inverted = true, ValueType = \"nint\")]"; !strings.Contains(info, want) {
		t.Errorf("the local pair's record %q is missing:\n%s", want, info)
	}

	if strings.Contains(info, "GoImplicitConv<syscall.Errno") {
		t.Errorf("a record over a C type and a foreign type was written:\n%s", info)
	}
}

// cgoPhase5OnAGoroutine renames a program's main to run and gives it a main that runs it on a goroutine and waits for
// it, so under M:N the program's C calls and their callbacks are on a multiplexed goroutine.
func cgoPhase5OnAGoroutine(program string) string {
	return strings.Replace(program, "func main() {", "func run() {", 1) + `
func main() {
	done := make(chan bool)

	go func() {
		defer close(done)
		run()
	}()

	<-done
}
`
}

// The four exports go2cs gives no thunk (DESIGN-cgo-phase5-same-thread §6), each read twice (P3's SHOULD-FIX 1 and 2 on
// e3041c7e1e, COORD 20261129T000511Z). With its address used as a value, the conversion is refused by name at the use;
// unused, the export is a plain Go function and the package converts as it did before Phase 5, with no thunk. The
// wrappers are cmd/cgo's shapes (out.go, writeExports), the pointer result with its _cgoCheckResult (P3's NIT 4).
func TestCgoPhase5AnExportOutsideTheSliceIsRefusedOnlyWhereItsAddressIsUsed(t *testing.T) {
	cgoPhase2Libraries["go2cs_call_twice"] = "libgo2csprobe.so"
	defer delete(cgoPhase2Libraries, "go2cs_call_twice")

	for _, shape := range []struct {
		name, goSource, block, body, refusal string
	}{
		{"bump", "type cgoCounter struct{ n int }\n\nfunc (c *cgoCounter) bump(v _Ctype_int) _Ctype_int { return v }\n",
			"recv *cgoCounter\n\t\tp0 _Ctype_int\n\t\tr0 _Ctype_int", "a.r0 = a.recv.bump(a.p0)", "//export bump is a method"},
		{"pair_go", "func pair_go(v _Ctype_int) (_Ctype_int, _Ctype_int) { return v, v }\n",
			"p0 _Ctype_int\n\t\tr0 _Ctype_int\n\t\tr1 _Ctype_int", "a.r0, a.r1 = pair_go(a.p0)", "//export pair_go returns more than one result"},
		{"count_go", "func count_go(v int) _Ctype_int { return _Ctype_int(v) }\n",
			"p0 int\n\t\tr0 _Ctype_int", "a.r0 = count_go(a.p0)", "//export count_go's parameter 1 is int"},
		// Outside cut (a), refused (P3's SHOULD-FIX 2 on 7f151c707d): a pointer to a pointer to a C scalar, and C's
		// char **argv.
		{"pint_go", "func pint_go(v **_Ctype_int) _Ctype_int { return 0 }\n",
			"p0 **_Ctype_int\n\t\tr0 _Ctype_int", "a.r0 = pint_go(a.p0)", "//export pint_go's parameter 1 is **"},
		{"argv_go", "func argv_go(argc _Ctype_int, argv **_Ctype_char) _Ctype_int { return argc }\n",
			"p0 _Ctype_int\n\t\tp1 **_Ctype_char\n\t\tr0 _Ctype_int", "a.r0 = argv_go(a.p0, a.p1)", "//export argv_go's parameter 2 is **"},
		{"ptr_go", "func ptr_go(v _Ctype_int) unsafe.Pointer { return nil }\n",
			"p0 _Ctype_int\n\t\tr0 unsafe.Pointer", "a.r0 = ptr_go(a.p0)\n\t_cgoCheckResult(a.r0)", "//export ptr_go returns unsafe.Pointer, which is not a C scalar"},
	} {
		for _, used := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s used=%v", shape.name, used), func(t *testing.T) {
				files := cgoFixtureFiles(t, cgoPhase3FixtureDir)
				files["cgo_import.go"] = strings.Replace(cgoOfflineImportFile(cgoPhase2Libraries), "package cgophase2", "package cgophase3", 1)
				files["fixture.cgo1.go"] += "\n" + shape.goSource
				files["cgo_gotypes.go"] += fmt.Sprintf(`
//go:cgo_export_dynamic %[1]s
//go:linkname _cgoexp_55dd9c1e1280_%[1]s _cgoexp_55dd9c1e1280_%[1]s
//go:cgo_export_static _cgoexp_55dd9c1e1280_%[1]s
func _cgoexp_55dd9c1e1280_%[1]s(a *struct {
		%[2]s
	}) {
	%[3]s
}
`, shape.name, shape.block, shape.body)

				if used {
					files["fixture.cgo1.go"] += fmt.Sprintf("\nfunc use_%[1]s() _Ctype_int {\n\treturn _Cfunc_go2cs_call_twice((*[0]byte)(_Cgo_ptr(_Cfpvar_fp_%[1]s)), 5)\n}\n", shape.name)
					files["cgo_gotypes.go"] += fmt.Sprintf(`
//go:linkname __cgo_%[1]s %[1]s
//go:cgo_import_static %[1]s
var __cgo_%[1]s byte
var _Cfpvar_fp_%[1]s unsafe.Pointer = (unsafe.Pointer)(unsafe.Pointer(&__cgo_%[1]s))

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
`, shape.name)
				}

				stderr, output, err := convertCgoOffline(t, files)

				if used {
					want := "C." + shape.name + " used as a value: " + shape.refusal

					if err == nil || !strings.Contains(stderr, want) {
						t.Errorf("the use of %s's address was to be refused naming %q, and the conversion read (err %v):\n%s", shape.name, shape.refusal, err, lastLines(stderr, 20))
					}

					// Positioned at the use, in the user's own file, never in cmd/cgo's types file (P3's NIT 5).
					for _, line := range strings.Split(stderr, "\n") {
						if strings.Contains(line, want) && !strings.Contains(line, "fixture.go(") {
							t.Errorf("the refusal is not positioned in the user's file: %q", strings.TrimSpace(line))
						}
					}

					return
				}

				if err != nil {
					t.Fatalf("a package whose unused export is outside the slice no longer converts (master converts it): %v\n%s", err, lastLines(stderr, 20))
				}

				if bindings := readConverted(t, output, filepath.Join("linux-amd64", "cgophase3.cgo.cs")); strings.Contains(bindings, shape.name+"ᴍexport") {
					t.Errorf("an export outside the slice got a thunk:\n%s", bindings)
				}
			})
		}
	}
}

// A wrapper with no //go:cgo_export_dynamic line means cmd/cgo's output changed shape: the package is refused by name at
// once, whether or not anything takes the export's address (P3's NIT 2 on 23a952384b).
func TestCgoPhase5AnExportWrapperWithNoSymbolLineIsRefusedByName(t *testing.T) {
	files := cgoFixtureFiles(t, cgoPhase3FixtureDir)
	files["fixture.cgo1.go"] += "\nfunc nameless_go(v _Ctype_int) _Ctype_int { return v }\n"
	files["cgo_gotypes.go"] += `
func _cgoexp_55dd9c1e1280_nameless_go(a *struct {
		p0 _Ctype_int
		r0 _Ctype_int
	}) {
	a.r0 = nameless_go(a.p0)
}
`

	stderr, _, err := convertCgoOffline(t, files)

	if want := "cmd/cgo's export wrapper _cgoexp_55dd9c1e1280_nameless_go carries no //go:cgo_export_dynamic line"; err == nil || !strings.Contains(stderr, want) {
		t.Errorf("a wrapper with no symbol line was to be refused naming %q, and the conversion read (err %v):\n%s", want, err, lastLines(stderr, 20))
	}
}

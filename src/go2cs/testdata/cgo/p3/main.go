// main.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Command p3 is cgo Phase 3's end-to-end program for increment 3.1 (docs/phase4/DESIGN-cgo-phase3-marshaling.md §16):
// cmd/cgo's own helpers, C.malloc and C.free, a void pointer both ways, and the deferred C call. Its one argument names
// an arm, and it runs that arm alone, so an arm that panics takes no other with it. The test builds it with go and
// converts it with go2cs on the same host, runs each arm both ways and compares what they print.
//
// The last arms hand C, or one of the helpers, a pointer into Go memory. Go allows each of them. go2cs refuses each by
// name until increment 3.2 pins or images Go memory, so those arms are asserted one side at a time.
package main

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

const char *go2cs_probe_text(void);
char *go2cs_probe_text_copy(const char *text);
int go2cs_probe_text_fill(char *buffer, int size);
long go2cs_probe_sum(const void *bytes, int count);
void *go2cs_probe_same(void *pointer);
uintptr_t go2cs_probe_word(uintptr_t word);
struct go2cs_probe_col { int typ; long long i64; double f64; const void *ptr; int n; };
typedef const char *go2cs_probe_fname_t;
void go2cs_probe_col_fill(struct go2cs_probe_col *cols, int ncol);
int go2cs_probe_col_len(const struct go2cs_probe_col *col);
go2cs_probe_fname_t go2cs_probe_fname(void);
long long go2cs_probe_col_back(const struct go2cs_probe_col *col);
struct go2cs_probe_col *go2cs_probe_col_at(struct go2cs_probe_col *col, int k);
void go2cs_probe_col_poke_prev(struct go2cs_probe_col *col);
void go2cs_probe_col_slow(struct go2cs_probe_col *col, int micros);
int go2cs_probe_fname_len(go2cs_probe_fname_t name);
typedef enum { go2cs_probe_red = 1, go2cs_probe_green = 2, go2cs_probe_blue = 4 } go2cs_probe_color;
uint64_t go2cs_probe_wide_into(void *dst, uint64_t value);
int go2cs_probe_color_into(void *dst, go2cs_probe_color color);
void go2cs_probe_keep(void *pointer);
int go2cs_probe_kept(void);
char *go2cs_probe_log_new(void);
void go2cs_probe_log_put(char *log, int value);
void go2cs_probe_release(void *pointer);

struct go2cs_probe_entry
{
    int family;
    char *name;
    struct go2cs_probe_entry *next;
};

struct go2cs_probe_pair { int a; int b; };
int go2cs_probe_add_into(struct go2cs_probe_pair *dst, const struct go2cs_probe_pair *x, const struct go2cs_probe_pair *y);
int go2cs_probe_pair_and_int(struct go2cs_probe_pair *dst, int *n);
void go2cs_probe_keep_pair(struct go2cs_probe_pair *pair);
int go2cs_probe_kept_pair_b(void);

struct go2cs_probe_entry *go2cs_probe_list(void);
void go2cs_probe_list_release(struct go2cs_probe_entry *node);
int go2cs_probe_next_family(struct go2cs_probe_entry *node);
void *go2cs_probe_address(void);

struct go2cs_probe_cursor
{
    int n;
    char *cur;
};

struct go2cs_probe_node
{
    int value;
    struct go2cs_probe_node *next;
};

// Door B's record with an array member and a nested struct of scalars beside its pointer word (design 23.8).
struct go2cs_probe_rec
{
    const void *ptr;
    int vals[3];
    struct go2cs_probe_pair pair;
};

// Door B's nested member: an array inside a nested struct, beside a pointer word.
struct go2cs_probe_inner
{
    int arr[2];
};

struct go2cs_probe_outer
{
    const void *ptr;
    struct go2cs_probe_inner inner;
};

int go2cs_probe_cursor_set(struct go2cs_probe_cursor *cursor, char *buffer, int k);
void go2cs_probe_cursor_poke_prev(struct go2cs_probe_cursor *cursor);
struct go2cs_probe_cursor go2cs_probe_cursor_at(char *buffer, int k);
int go2cs_probe_pick(int *a, int **out);
int go2cs_probe_pick_b(struct go2cs_probe_pair *pair, int **out);
void go2cs_probe_node_ring(struct go2cs_probe_node *node);
int go2cs_probe_pick_as_char(int *a, char **out);
int go2cs_probe_argv_count(char **argv);
int go2cs_probe_argv_count_void(void *argv);
int go2cs_probe_argv_fill(char **argv, int n);
void go2cs_probe_argv_self(char **argv);

struct go2cs_probe_gauge
{
	int count;
	long long total;
};

extern int go2cs_probe_counter;
extern struct go2cs_probe_gauge go2cs_probe_gauge_now;
extern int go2cs_probe_last_error;
int go2cs_probe_bump(int step);
*/
import "C"

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"time"
	"unsafe"
)

// colList is a named slice of C records, door 1's slicecolsnamed arm.
type colList []C.struct_go2cs_probe_col

// goAddress is a Go struct of scalars, the shape of go2cs_probe_address, that increment 3.2's reinterpret arm reads C
// memory through.
type goAddress struct {
	Family uint16
	Port   uint16
	Addr   uint32
}

// goHeader is a Go struct the derived-pointer arms view Go memory through.
type goHeader struct {
	pad  int32
	n    int32
	name [8]byte
}

// goCHeader is goHeader with a C-typed array field, so &h.name[0] is a *C.char with no conversion: an element of a native
// window over a view of Go memory (P3's review of 1b, item 2).
type goCHeader struct {
	pad  int32
	n    int32
	name [8]C.char
}

// goArgvHost holds an array of C pointers as a FIELD, so &h.ptrs[0] is item 2's argv shape inside a Go struct (P3's
// unconfirmed row, carried by item 2).
type goArgvHost struct {
	n    int32
	ptrs [4]*C.char
}

// goRefHost holds a Go reference, so no door can pin a view of one of its fields: its storage is a managed object
// (P3's review of 1b, item 3).
type goRefHost struct {
	p *int
	n int32
	c int8
}

// goPairHost holds a Go array, and the converter lays it out inline (GoInlineLayout), so a view of it as a C struct
// pins its own storage and C gets one memory with no image: the control for the struct image door's arms, whose root
// is net's own syscall.RawSockaddrInet4, which the corpus emits with its arrays as managed references (19.9).
type goPairHost struct {
	a, b int32
	pad  [8]byte
}

// same returns the pointer it was handed: a user function whose result is an unsafe.Pointer.
//
//go:noinline
func same(p unsafe.Pointer) unsafe.Pointer { return p }

// entryNext returns the address of an entry's next field: net's _C_ai_next shape (go1.24.13 net/cgo_unix_cgo.go:71),
// which the resolver's walk loads through (DESIGN-cgo-phase3-marshaling 18.10, 18.11).
func entryNext(e *C.struct_go2cs_probe_entry) **C.struct_go2cs_probe_entry { return &e.next }

// setNext stores through a pointer to a C pointer: the out-parameter idiom inside Go code (18.11, [P3 S2]).
func setNext(pp **C.struct_go2cs_probe_entry, v *C.struct_go2cs_probe_entry) { *pp = v }

// roundTrip copies a Go string into C memory and reads it back up to its first NUL.
func roundTrip(s string) string {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))

	return C.GoString(cs)
}

// deferred defers two C calls around a deferred Go function. The first deferred C call's argument is assigned again
// after its defer.
func deferred(log *C.char) {
	value := C.int(1)
	defer C.go2cs_probe_log_put(log, value)
	value = 9

	defer func() { C.go2cs_probe_log_put(log, 2) }()
	defer C.go2cs_probe_log_put(log, 3)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: p3 <arm>")
		os.Exit(64)
	}

	arm := os.Args[1]

	switch arm {
	case "text":
		// A C string the library owns, read into a Go string.
		fmt.Printf("text %q\n", C.GoString(C.go2cs_probe_text()))
	case "roundtrip":
		// A Go string to C memory and back, the free deferred.
		fmt.Printf("roundtrip %q %q\n", roundTrip("go2cs"), roundTrip(""))
	case "invalid":
		// The helpers copy bytes: text that is not UTF-8 comes back as it went.
		fmt.Printf("invalid %q\n", roundTrip("a\xffb\xc0\x80c"))
	case "nul":
		// C.CString copies the whole string, and C.GoString reads to the first NUL. C.GoStringN reads past it.
		s := "ab\x00cd"
		cs := C.CString(s)
		defer C.free(unsafe.Pointer(cs))
		fmt.Printf("nul %q %q\n", C.GoString(cs), C.GoStringN(cs, C.int(len(s))))
	case "nilstring":
		// A nil C string is the empty Go string.
		fmt.Printf("nilstring %q\n", C.GoString(nil))
	case "counted":
		// A counted read of C memory, as a string and as bytes.
		cs := C.CString("go2cs counted")
		defer C.free(unsafe.Pointer(cs))
		fmt.Printf("counted %q %v\n", C.GoStringN(cs, 5), C.GoBytes(unsafe.Pointer(cs), 5))
	case "zero":
		// A count of zero.
		cs := C.CString("go2cs")
		defer C.free(unsafe.Pointer(cs))
		b := C.GoBytes(unsafe.Pointer(cs), 0)
		fmt.Printf("zero %q %d %v\n", C.GoStringN(cs, 0), len(b), b == nil)
	case "negstring":
		// A negative count: how Go fails here is read on its own side first.
		cs := C.CString("go2cs")
		defer C.free(unsafe.Pointer(cs))
		fmt.Printf("negstring %q\n", C.GoStringN(cs, -1))
	case "negbytes":
		cs := C.CString("go2cs")
		defer C.free(unsafe.Pointer(cs))
		fmt.Printf("negbytes %v\n", C.GoBytes(unsafe.Pointer(cs), -1))
	case "cbytes":
		// A Go byte slice to C memory, summed by C behind a void pointer, read back, and freed by the caller.
		b := []byte{1, 0, 255, 2}
		p := C.CBytes(b)
		defer C.free(p)
		fmt.Println("cbytes", int64(C.go2cs_probe_sum(p, C.int(len(b)))), C.GoBytes(p, C.int(len(b))))
	case "emptybytes":
		// An empty slice: C.CBytes still allocates, and the caller still frees.
		p := C.CBytes(nil)
		defer C.free(p)
		fmt.Println("emptybytes", p != nil, int64(C.go2cs_probe_sum(p, 0)))
	case "copy":
		// C makes its own copy of a C string. The library that allocated it releases it, through a void pointer.
		cs := C.CString("copied by C")
		defer C.free(unsafe.Pointer(cs))
		copied := C.go2cs_probe_text_copy(cs)
		defer C.go2cs_probe_release(unsafe.Pointer(copied))
		fmt.Printf("copy %q %v\n", C.GoString(copied), copied != cs)
	case "fill":
		// C writes a string into a buffer from C.malloc.
		buffer := (*C.char)(C.malloc(8))
		defer C.free(unsafe.Pointer(buffer))
		n := C.go2cs_probe_text_fill(buffer, 8)
		fmt.Printf("fill %d %q\n", int(n), C.GoStringN(buffer, n))
	case "same":
		// A void pointer in and out: nil, C memory, and C memory through a uintptr held in a variable.
		p := C.malloc(8)
		defer C.free(p)
		number := uintptr(p)
		fmt.Println("same", C.go2cs_probe_same(nil) == nil, C.go2cs_probe_same(p) == p, uintptr(C.go2cs_probe_same(unsafe.Pointer(number))) == number)
	case "deferred":
		// Deferred C calls run last in, first out among Go's own, with the arguments they had at the defer: 3, 2, 1.
		log := C.go2cs_probe_log_new()
		defer C.go2cs_probe_release(unsafe.Pointer(log))
		deferred(log)
		fmt.Printf("deferred %q\n", C.GoString(log))
	case "innerdefer":
		// A deferred Go function that calls C further in is an ordinary defer. C memory crosses at the call inside it.
		p := C.malloc(8)
		defer C.free(p)

		func() {
			defer func() { fmt.Println("innerdefer", C.go2cs_probe_same(p) == p) }()
		}()
	case "innergo":
		// A goroutine on a Go function that calls C further in is an ordinary goroutine.
		p := C.malloc(8)
		defer C.free(p)
		done := make(chan bool)

		go func() { done <- C.go2cs_probe_same(p) == p }()

		fmt.Println("innergo", <-done)
	case "goinnerdefer":
		// The same deferred Go function over the address of a Go variable. Nothing about the defer lets it past the
		// void pointer's rule: go2cs refuses it at the call inside, when the deferred function runs.
		var x C.int = 7

		func() {
			defer func() { fmt.Println("goinnerdefer", C.go2cs_probe_same(unsafe.Pointer(&x)) != nil, int(x)) }()
		}()
	case "goinnergo":
		// And the same goroutine over the address of a Go variable.
		var x C.int = 7
		done := make(chan bool)

		go func() { done <- C.go2cs_probe_same(unsafe.Pointer(&x)) != nil }()

		fmt.Println("goinnergo", <-done, int(x))
	case "govoid":
		// The address of a Go variable through a void pointer. Go allows it; go2cs refuses it until 3.2.
		var x C.int = 7
		fmt.Println("govoid", C.go2cs_probe_same(unsafe.Pointer(&x)) != nil, int(x))
	case "govoidnumber":
		// The same address as a number held in a variable.
		var x C.int = 7
		number := uintptr(unsafe.Pointer(&x))
		fmt.Println("govoidnumber", C.go2cs_probe_same(unsafe.Pointer(number)) != nil, int(x))
	case "govoidexpr":
		// The same address through a uintptr and back in one expression.
		var x C.int = 7
		fmt.Println("govoidexpr", C.go2cs_probe_same(unsafe.Pointer(uintptr(unsafe.Pointer(&x)))) != nil, int(x))
	case "govoidnumberwrite":
		// S4 (design 20.4), an offset inside: a number one byte into a Go array, through a variable, names the array's
		// storage at that offset. memset writes two bytes there, and Go reads them back: [0 7 7 0].
		var x [4]byte
		n := uintptr(unsafe.Pointer(&x))
		C.memset(unsafe.Pointer(n+1), 7, 2)
		fmt.Println("govoidnumberwrite", x)
	case "slicecolsgo":
		// The go-sqlite3 slice, A, and door 1 (docs/phase4/DESIGN-cgo-struct-array-element.md): three records in Go
		// memory, each void * member written by C with a C string C owns, read back through the member, as go-sqlite3's
		// _sqlite3_column_values and its caller do. go run prints:
		//   slicecolsgo 1 10 0.5 alpha
		//   slicecolsgo 2 20 1 beta
		//   slicecolsgo 3 30 1.5 gamma
		var cols [3]C.struct_go2cs_probe_col
		C.go2cs_probe_col_fill(&cols[0], 3)
		for i := range cols {
			fmt.Println("slicecolsgo", int(cols[i].typ), int64(cols[i].i64), float64(cols[i].f64), C.GoStringN((*C.char)(cols[i].ptr), cols[i].n))
		}
	case "slicecolsgoptr2lit":
		// Door 1, the literal form: a Go pointer in element 2's void * member of a Go slice, the slice's first element
		// handed as &cols[0]. cmd/cgo checks the slice from its start through its capacity, before any C runs, and
		// names the member's kind. go run (hosted red at 816b5ffe75) panics:
		//   panic: runtime error: argument of cgo function has Go pointer to unpinned Go unsafe pointer
		var b [4]byte
		cols := make([]C.struct_go2cs_probe_col, 3)
		cols[2].ptr = unsafe.Pointer(&b[0])
		C.go2cs_probe_col_fill(&cols[0], 3)
		fmt.Println("slicecolsgoptr2lit", int(cols[0].typ))
	case "slicecolsgoptr2var":
		// Door 1, the variable form, go-sqlite3's (argp := &cargs[0]; C.f(argp)): cmd/cgo checks the whole heap object
		// and says "pointer" whatever the member's kind. go run panics:
		//   panic: runtime error: argument of cgo function has Go pointer to unpinned Go pointer
		var b [4]byte
		cols := make([]C.struct_go2cs_probe_col, 3)
		cols[2].ptr = unsafe.Pointer(&b[0])
		argp := &cols[0]
		C.go2cs_probe_col_fill(argp, 3)
		fmt.Println("slicecolsgoptr2var", int(cols[0].typ))
	case "slicecolsreslice":
		// Door 1, the literal form over a re-slice: a Go pointer in cols[0], BEFORE the slice cmd/cgo checks, so Go runs
		// the call. C writes a scalar of that record (p[-1].n = 7) and fills the record it is handed. Go then reads the
		// scalar changed and the pointer member intact. go run prints:
		//   slicecolsreslice 7 true 1 alpha
		var b [4]byte
		cols := make([]C.struct_go2cs_probe_col, 3)
		cols[0].ptr = unsafe.Pointer(&b[0])
		cols[0].n = 4
		rest := cols[1:]
		C.go2cs_probe_col_poke_prev(&rest[0])
		fmt.Println("slicecolsreslice", int(cols[0].n), cols[0].ptr == unsafe.Pointer(&b[0]), int(cols[1].typ), C.GoStringN((*C.char)(cols[1].ptr), cols[1].n))
	case "slicecursreslice":
		// Door 1, P3's MUST on bb60cf6f6e: slicecolsreslice's twin over a TYPED pointer member (char *cur). A Go pointer
		// in cursors[0].cur sits before the slice cmd/cgo checks, so Go runs the call. C writes cursors[0].n = 7, so that
		// element's bytes change and its copy-out runs; the cur word went in as 0 and is still 0, and Go keeps the
		// original pointer. go run prints:
		//   slicecursreslice 7 true 1
		var b [4]byte
		cursors := make([]C.struct_go2cs_probe_cursor, 3)
		kept := (*C.char)(unsafe.Pointer(&b[0]))
		cursors[0].cur = kept
		rest := cursors[1:]
		C.go2cs_probe_cursor_poke_prev(&rest[0])
		fmt.Println("slicecursreslice", int(cursors[0].n), cursors[0].cur == kept, int(cursors[1].n))
	case "slicecolsonce":
		// Door 1, P3's SHOULD 2 on bb60cf6f6e: the indexed operand is a call, &next()[0]. cmd/cgo evaluates it ONCE
		// (_cgoIndexN := next()), so next runs once. go run prints:
		//   slicecolsonce 1 alpha
		cols := make([]C.struct_go2cs_probe_col, 3)
		calls := 0
		next := func() []C.struct_go2cs_probe_col {
			calls++
			return cols
		}
		C.go2cs_probe_col_fill(&next()[0], 3)
		fmt.Println("slicecolsonce", calls, C.GoStringN((*C.char)(cols[0].ptr), cols[0].n))
	case "slicecolsnamed":
		// Door 1, P3's SHOULD 3 on bb60cf6f6e: the element form over a NAMED slice type. The window takes its
		// underlying slice type. go run prints:
		//   slicecolsnamed 3 gamma
		cl := make(colList, 3)
		C.go2cs_probe_col_fill(&cl[0], 3)
		fmt.Println("slicecolsnamed", int(cl[2].typ), C.GoStringN((*C.char)(cl[2].ptr), cl[2].n))
	case "slicecolsmid":
		// Door 1: &cols[1] with ncol 2. C fills records 1 and 2; record 0 is untouched. go run prints:
		//   slicecolsmid 0 42 1 2 beta
		cols := make([]C.struct_go2cs_probe_col, 3)
		cols[0].n = 42
		C.go2cs_probe_col_fill(&cols[1], 2)
		fmt.Println("slicecolsmid", int(cols[0].typ), int(cols[0].n), int(cols[1].typ), int(cols[2].typ), C.GoStringN((*C.char)(cols[2].ptr), cols[2].n))
	case "slicecolsback":
		// Door 1: &cols[1], and C reads p[-1]. The Go memory C may touch is the whole backing array, so record 0 is
		// there for C to read. go run prints:
		//   slicecolsback 77
		cols := make([]C.struct_go2cs_probe_col, 3)
		cols[0].i64 = 77
		fmt.Println("slicecolsback", int64(C.go2cs_probe_col_back(&cols[1])))
	case "slicecolsresult":
		// Door 1: C returns the record two past the one it is handed. It is &cols[2], as Go compares it. go run prints:
		//   slicecolsresult true false
		cols := make([]C.struct_go2cs_probe_col, 3)
		got := C.go2cs_probe_col_at(&cols[0], 2)
		fmt.Println("slicecolsresult", got == &cols[2], got == &cols[1])
	case "slicecolsarray":
		// Door 1 over a Go ARRAY: &arr[1] with ncol 2. go run prints:
		//   slicecolsarray 0 1 2 beta
		var arr [3]C.struct_go2cs_probe_col
		C.go2cs_probe_col_fill(&arr[1], 2)
		fmt.Println("slicecolsarray", int(arr[0].typ), int(arr[1].typ), int(arr[2].typ), C.GoStringN((*C.char)(arr[2].ptr), arr[2].n))
	case "slicecolsfield":
		// Door 1 over an ARRAY FIELD: &h.cols[0]. The literal form checks the field's array; the variable form would
		// check the whole enclosing object (cgocall.go:752-760), which go2cs does not (Limitations). go run prints:
		//   slicecolsfield 9 3 gamma
		var h struct {
			k    int
			cols [3]C.struct_go2cs_probe_col
		}
		h.k = 9
		C.go2cs_probe_col_fill(&h.cols[0], 3)
		fmt.Println("slicecolsfield", h.k, int(h.cols[2].typ), C.GoStringN((*C.char)(h.cols[2].ptr), h.cols[2].n))
	case "slicecolscap":
		// Door 1: a Go pointer in a record between len and cap (a re-used cargs[:0]-shaped buffer). cmd/cgo checks the
		// slice through its capacity, so Go panics before any C runs. go run panics:
		//   panic: runtime error: argument of cgo function has Go pointer to unpinned Go unsafe pointer
		var b [4]byte
		cols := make([]C.struct_go2cs_probe_col, 3, 4)
		cols[:4][3].ptr = unsafe.Pointer(&b[0])
		C.go2cs_probe_col_fill(&cols[0], 3)
		fmt.Println("slicecolscap", int(cols[0].typ))
	case "slicecolsconc":
		// Door 1: another goroutine writes record 2 while C, handed &cols[0], pauses and then writes only record 0. Both
		// writes survive. go run prints:
		//   slicecolsconc 5 99
		cols := make([]C.struct_go2cs_probe_col, 3)
		done := make(chan bool)
		go func() {
			time.Sleep(20 * time.Millisecond)
			cols[2].n = 99
			done <- true
		}()
		C.go2cs_probe_col_slow(&cols[0], 300000)
		<-done
		fmt.Println("slicecolsconc", int(cols[0].n), int(cols[2].n))
	case "slicecolsc":
		// The same three records in C memory, viewed through (*[3]T)(p): a C-memory array of a C struct whose Go side
		// holds a reference (door 2 on the BOARD, 2026-11-28). It runs as Go does since door B (docs/phase4/
		// DESIGN-array-pointer-doors.md 23.8): each element is read through its box. go run prints the same three lines
		// as slicecolsgo, with "slicecolsc".
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_col{}))
		cols := (*[3]C.struct_go2cs_probe_col)(C.malloc(3 * size))
		C.go2cs_probe_col_fill(&cols[0], 3)
		for i := range cols {
			fmt.Println("slicecolsc", int(cols[i].typ), int64(cols[i].i64), float64(cols[i].f64), C.GoStringN((*C.char)(cols[i].ptr), cols[i].n))
		}
		C.free(unsafe.Pointer(cols))
	case "slicecolsview":
		// Door B (design 23.8): the same records in C memory through unsafe.Slice, each access that starts at an index
		// going through the element's box. A scalar store and a pointer-word store through an index, a read by value,
		// and a read after C rewrites the word the value was read from. go run prints:
		//   slicecolsview 1 10 0.5 alpha
		//   slicecolsview 2 20 1 beta
		//   slicecolsview 3 30 1.5 gamma
		//   slicecolsview be alpha
		//   slicecolsview be alpha 1 11
		cols := cgoColsInC(3)
		for i := range cols {
			fmt.Println("slicecolsview", int(cols[i].typ), int64(cols[i].i64), float64(cols[i].f64), C.GoStringN((*C.char)(cols[i].ptr), cols[i].n))
		}
		cols[1].n = 2
		cols[2].ptr = cols[0].ptr
		cols[2].n = 5
		fmt.Println("slicecolsview", C.GoStringN((*C.char)(cols[1].ptr), cols[1].n), C.GoStringN((*C.char)(cols[2].ptr), cols[2].n))
		cols[0].ptr = cols[1].ptr
		cols[0].n = cols[1].n
		v := cols[0]
		C.go2cs_probe_col_fill(&cols[0], 1)
		cols[0].i64++
		fmt.Println("slicecolsview", C.GoStringN((*C.char)(v.ptr), v.n), C.GoStringN((*C.char)(cols[0].ptr), cols[0].n), int(v.typ), int64(cols[0].i64))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicerecview":
		// Door B: a record holding a nested struct of scalars beside its pointer word, in C memory. The nested struct's
		// fields stored and read through an index, and the pointer word stored nil. go run prints:
		//   slicerecview 7 8 true
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(2 * size)
		C.memset(p, 1, 2*size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 2)
		recs[1].ptr = nil
		recs[1].pair.a = 7
		recs[1].pair.b = recs[1].pair.a + 1
		fmt.Println("slicerecview", int(recs[1].pair.a), int(recs[1].pair.b), recs[1].ptr == nil)
		C.free(p)
	case "slicerecarrayread":
		// Door B: an element of an array member of a C struct in C memory, read through an index. The array member has
		// no reference into C memory (its CLR field is an array<T> object), so the read is out of the element's fresh
		// decode. go run prints:
		//   slicerecarrayread 16843009
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(size)
		C.memset(p, 1, size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 1)
		fmt.Println("slicerecarrayread", int(recs[0].vals[2]))
		C.free(p)
	case "slicerecarray":
		// Door B, refused by name: a store into an element of an array member of a C struct in C memory. go run prints:
		//   slicerecarray 9
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(size)
		C.memset(p, 0, size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 1)
		recs[0].vals[1] = 9
		fmt.Println("slicerecarray", int(recs[0].vals[1]))
		C.free(p)
	case "slicerecarrayaddr":
		// Door B: the address of an element of an array member of a C struct in C memory, taken through an index, and a
		// store through it. go run prints:
		//   slicerecarrayaddr 5
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(size)
		C.memset(p, 0, size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 1)
		q := &recs[0].vals[1]
		*q = 5
		fmt.Println("slicerecarrayaddr", int(recs[0].vals[1]))
		C.free(p)
	case "slicecolgostore":
		// Door B, refused by name: a Go pointer stored into a pointer word in C memory through an index. Go's default
		// cgocheck does not check a store, so go run prints:
		//   slicecolgostore 4
		cols := cgoColsInC(1)
		var b [4]byte
		cols[0].ptr = unsafe.Pointer(&b[0])
		cols[0].n = 4
		fmt.Println("slicecolgostore", int(cols[0].n))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicerecmember":
		// Door B: a slice of an array member of a C struct in C memory, taken through an index. Copy into it, a store
		// through a kept one, and clear, each landing in the C bytes (P3 CHANGES 172554Z, finding 1). go run prints:
		//   slicerecmember 3 4 9
		//   slicerecmember 0 0 6
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(2 * size)
		C.memset(p, 0, 2*size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 2)
		n := copy(recs[0].vals[:], []C.int{4, 5, 6})
		sl := recs[0].vals[1:]
		sl[0] = 9
		fmt.Println("slicerecmember", n, int(recs[0].vals[0]), int(recs[0].vals[1]))
		clear(recs[0].vals[:2])
		fmt.Println("slicerecmember", int(recs[0].vals[0]), int(recs[0].vals[1]), int(recs[0].vals[2]))
		C.free(p)
	case "slicecolrange":
		// Door B, refused by name: a range statement whose value target is an element of C memory, a whole-element store
		// each iteration (finding 2). go run prints:
		//   slicecolrange 2
		cols := cgoColsInC(2)
		for _, cols[0] = range cols[1:] {
		}
		fmt.Println("slicecolrange", int(cols[0].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolrangego":
		// Door B: the same range target over Go memory, the Go slice's own element, stored from a window read by value.
		// go run prints:
		//   slicecolrangego 3 30
		cols := cgoColsInC(3)
		gs := make([]C.struct_go2cs_probe_col, 1)
		for _, gs[0] = range cols {
		}
		fmt.Println("slicecolrangego", int(gs[0].typ), int64(gs[0].i64))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolsbyvalue":
		// Door B's answers by value over C memory, each against go run (finding 3): a range by value, copy out, an append
		// that grows, a window spread into append, and a reslice. go run prints:
		//   slicecolsbyvalue range 1 alpha
		//   slicecolsbyvalue range 2 beta
		//   slicecolsbyvalue range 3 gamma
		//   slicecolsbyvalue copy 2 2 beta
		//   slicecolsbyvalue grow 4 3 1
		//   slicecolsbyvalue spread 3 gamma
		//   slicecolsbyvalue reslice 2 2 3
		cols := cgoColsInC(3)
		for _, c := range cols {
			fmt.Println("slicecolsbyvalue range", int(c.typ), C.GoStringN((*C.char)(c.ptr), c.n))
		}
		out := make([]C.struct_go2cs_probe_col, 2)
		n := copy(out, cols)
		fmt.Println("slicecolsbyvalue copy", n, int(out[1].typ), C.GoStringN((*C.char)(out[1].ptr), out[1].n))
		grown := append(cols[:3:3], out[0])
		fmt.Println("slicecolsbyvalue grow", len(grown), int(grown[2].typ), int(grown[3].typ))
		spread := append([]C.struct_go2cs_probe_col(nil), cols...)
		fmt.Println("slicecolsbyvalue spread", len(spread), C.GoStringN((*C.char)(spread[2].ptr), spread[2].n))
		re := cols[1:3]
		fmt.Println("slicecolsbyvalue reslice", len(re), int(re[0].typ), int(re[1].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolkept":
		// Door B: fields of an element of C memory through a pointer to it, go-sqlite3's `col := &colvals[i]`. go run
		// prints:
		//   slicecolkept 2 be
		cols := cgoColsInC(2)
		col := &cols[1]
		col.n = 2
		fmt.Println("slicecolkept", int(col.typ), C.GoStringN((*C.char)(col.ptr), col.n))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolkeptvalue":
		// Door B: the whole element read through a pointer to it, a decode by value as through the index (B2's value
		// decode site; P3 CHANGES 172554Z, finding 4). go run prints:
		//   slicecolkeptvalue 2
		cols := cgoColsInC(2)
		col := &cols[1]
		v := *col
		fmt.Println("slicecolkeptvalue", int(v.typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicereckeptvalue":
		// Door B: the whole record, which holds an array member, read through a pointer to it (finding 4). go run
		// prints:
		//   slicereckeptvalue 16843009
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(size)
		C.memset(p, 1, size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 1)
		rec := &recs[0]
		v := *rec
		fmt.Println("slicereckeptvalue", int(v.vals[1]))
		C.free(p)
	case "slicenodekeptvalue":
		// Door B: the whole element of an array-free C struct with a pointer word, read through a pointer to it, and the
		// same read in a function handed the slice, a decode by value as through the index (P3 185725Z, finding 1).
		// go run prints:
		//   slicenodekeptvalue 7 true 7
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_node{}))
		p := C.malloc(2 * size)
		C.memset(p, 0, 2*size)
		ns := unsafe.Slice((*C.struct_go2cs_probe_node)(p), 2)
		ns[1].value = 7
		n1 := &ns[1]
		nv := *n1
		fmt.Println("slicenodekeptvalue", int(nv.value), nv.next == nil, int(cgoNodeAt(ns, 1).value))
		C.free(p)
	case "slicenodeptrarg":
		// Door B, refused by name: a pointer to an element of C memory handed to a function that reads the whole element.
		// The pointer parameter binds the box's slot, which a native box refuses (P3 120948Z, finding 1a). go run prints:
		//   slicenodeptrarg 7
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_node{}))
		p := C.malloc(2 * size)
		C.memset(p, 0, 2*size)
		ns := unsafe.Slice((*C.struct_go2cs_probe_node)(p), 2)
		ns[1].value = 7
		n1 := &ns[1]
		fmt.Println("slicenodeptrarg", int(cgoNodeOf(n1).value))
		C.free(p)
	case "slicenodederef":
		// Door B, refused by name: a field read through a written dereference of a pointer to an element of C memory,
		// where `n1.value` reads (P3 120948Z, finding 1b). go run prints:
		//   slicenodederef 7
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_node{}))
		p := C.malloc(2 * size)
		C.memset(p, 0, 2*size)
		ns := unsafe.Slice((*C.struct_go2cs_probe_node)(p), 2)
		ns[1].value = 7
		n1 := &ns[1]
		fmt.Println("slicenodederef", int((*n1).value))
		C.free(p)
	case "slicerecmembergo":
		// Door B: a slice of an array member of a C struct in Go memory, taken through an index. Copy into it, a store
		// through a kept one, and clear, each landing in the Go slice's element (P3 185725Z, NIT 2). go run prints:
		//   slicerecmembergo 3 0 9 6
		gs := make([]C.struct_go2cs_probe_rec, 2)
		n := copy(gs[1].vals[:], []C.int{4, 5, 6})
		sl := gs[1].vals[1:]
		sl[0] = 9
		clear(gs[1].vals[:1])
		fmt.Println("slicerecmembergo", n, int(gs[1].vals[0]), int(gs[1].vals[1]), int(gs[1].vals[2]))
	case "slicerecnested":
		// Door B: a slice of an array member of a nested struct of a C struct in C memory, taken through an index
		// (P3 185725Z, NIT 2). go run prints:
		//   slicerecnested 2 3 4
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_outer{}))
		p := C.malloc(size)
		C.memset(p, 0, size)
		outs := unsafe.Slice((*C.struct_go2cs_probe_outer)(p), 1)
		n := copy(outs[0].inner.arr[:], []C.int{3, 4})
		fmt.Println("slicerecnested", n, int(outs[0].inner.arr[0]), int(outs[0].inner.arr[1]))
		C.free(p)
	case "slicereckeptarray":
		// Door B, refused by name (a narrowing, docs/Limitations.md): an element of an array member read through a
		// pointer to the record, where the index reads it out of a decode (finding 4). go run prints:
		//   slicereckeptarray 16843009
		size := C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_rec{}))
		p := C.malloc(size)
		C.memset(p, 1, size)
		recs := unsafe.Slice((*C.struct_go2cs_probe_rec)(p), 1)
		rec := &recs[0]
		fmt.Println("slicereckeptarray", int(rec.vals[1]))
		C.free(p)
	case "slicecolwhole":
		// Door B, refused by name: a whole element of C memory stored by value. go run prints:
		//   slicecolwhole 0
		cols := cgoColsInC(1)
		cols[0] = C.struct_go2cs_probe_col{}
		fmt.Println("slicecolwhole", int(cols[0].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolswap":
		// Door B, refused by name: two elements of C memory swapped. go run prints:
		//   slicecolswap 2 1
		cols := cgoColsInC(2)
		cols[0], cols[1] = cols[1], cols[0]
		fmt.Println("slicecolswap", int(cols[0].typ), int(cols[1].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolgeneric":
		// Door B, refused by name: a generic function that writes the elements (slices.Reverse). go run prints:
		//   slicecolgeneric 3 1
		cols := cgoColsInC(3)
		slices.Reverse(cols)
		fmt.Println("slicecolgeneric", int(cols[0].typ), int(cols[2].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolcopy":
		// Door B, refused by name: copy into C memory. go run prints:
		//   slicecolcopy 3
		cols := cgoColsInC(3)
		copy(cols, cols[2:])
		fmt.Println("slicecolcopy", int(cols[0].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolclear":
		// Door B, refused by name: clear over C memory. go run prints:
		//   slicecolclear 0
		cols := cgoColsInC(2)
		clear(cols)
		fmt.Println("slicecolclear", int(cols[1].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolappend":
		// Door B, refused by name: an append within capacity, which stores into C memory. go run prints:
		//   slicecolappend 3
		cols := cgoColsInC(3)
		cols = append(cols[:1], cols[2])
		fmt.Println("slicecolappend", int(cols[1].typ))
		C.free(unsafe.Pointer(&cols[0]))
	case "slicecolgoptr":
		// A Go pointer in the void * member of a record in Go memory: cgo refuses it (cgocheck), and so does go2cs.
		var b [4]byte
		var col C.struct_go2cs_probe_col
		col.ptr = unsafe.Pointer(&b[0])
		col.n = 4
		fmt.Println("slicecolgoptr", int(C.go2cs_probe_col_len(&col)))
	case "slicecolone":
		// The go-sqlite3 slice, A, on ONE record in Go memory (P3's MUST on the slice): C writes a C string it owns into
		// the void * member, and Go reads the bytes back through it (the copy-back's new-address path). Handed back with
		// ptr now C memory, the member crosses as its number and comes back unchanged (the copy-back's unchanged-word
		// path); handed back with ptr nil, it crosses as NULL and comes back nil. go run prints:
		//   slicecolone 1 10 0.5 alpha 5
		//   slicecolone 5 true
		//   slicecolone 3 true
		var col C.struct_go2cs_probe_col
		C.go2cs_probe_col_fill(&col, 1)
		fmt.Println("slicecolone", int(col.typ), int64(col.i64), float64(col.f64), C.GoStringN((*C.char)(col.ptr), col.n), int(col.n))
		kept := col.ptr
		fmt.Println("slicecolone", int(C.go2cs_probe_col_len(&col)), col.ptr == kept)
		col.ptr = nil
		col.n = 3
		fmt.Println("slicecolone", int(C.go2cs_probe_col_len(&col)), col.ptr == nil)
	case "slicefnamelen":
		// The go-sqlite3 slice, B, as a PARAMETER (P3's SHOULD on the slice): the typedef'd pointer C returned is handed
		// back to C at the typedef. go run prints:
		//   slicefnamelen 7
		fmt.Println("slicefnamelen", int(C.go2cs_probe_fname_len(C.go2cs_probe_fname())))
	case "slicecolgoptrvar":
		// slicecolgoptr's record through a VARIABLE (P3's NIT 4 on the slice): cmd/cgo's check is
		// _cgoCheckPointer(_cgo0, nil), and the runtime checks the whole heap object and says "pointer", where the
		// address form names the member's kind. Door 1's fold passes the variable form's window. go run panics:
		//   panic: runtime error: argument of cgo function has Go pointer to unpinned Go pointer
		var b [4]byte
		var col C.struct_go2cs_probe_col
		col.ptr = unsafe.Pointer(&b[0])
		col.n = 4
		p := &col
		fmt.Println("slicecolgoptrvar", int(C.go2cs_probe_col_len(p)))
	case "slicefname":
		// The go-sqlite3 slice, B: a typedef of const char * as a result, as sqlite3_db_filename returns it.
		fmt.Println("slicefname", C.GoString(C.go2cs_probe_fname()))
	case "typedefwide":
		// The S4 cure's near miss (P3, F1): a uint64_t parameter, a typedef of a typedef on glibc, handed a constant above
		// 2^32 beside a void pointer. The void pointer is what makes cmd/cgo write its check closure, which declares the
		// constant at the typedef (a typed &out takes no closure and no cast). It must cross whole: 4886718345, and C
		// hands back its high word, 1.
		var out C.uint64_t
		high := C.go2cs_probe_wide_into(unsafe.Pointer(&out), 0x123456789)
		fmt.Println("typedefwide", uint64(out), uint64(high))
	case "typedefenum":
		// The same near miss at a typedef'd enum: blue (4) crosses, C stores 40 and returns 4.
		var out C.int
		got := C.go2cs_probe_color_into(unsafe.Pointer(&out), 4)
		fmt.Println("typedefenum", int(out), int(got))
	case "wordtoken":
		// S4, P3's read: a uintptr_t parameter handed the number of a Go value whose type holds Go pointers. Go hands C
		// its address; go2cs's number for it is a token that names no memory, so the call is refused by name.
		s := []int{1}
		u := uintptr(unsafe.Pointer(&s))
		fmt.Println("wordtoken", uintptr(C.go2cs_probe_word(C.uintptr_t(u))) == u)
	case "pinnerkeep":
		// cgo S6 (design 21): C keeps a Go pointer past the call, which Go allows while a runtime.Pinner pins the memory.
		// A collection runs, Go writes through its own pointer, and C reads through the one it kept: 9 both ways.
		var pinner runtime.Pinner
		x := new(C.int)
		*x = 7
		pinner.Pin(x)
		C.go2cs_probe_keep(unsafe.Pointer(x))
		runtime.GC()
		*x = 9
		fmt.Println("pinnerkeep", int(C.go2cs_probe_kept()))
		C.go2cs_probe_keep(nil)
		pinner.Unpin()
	case "pinnerkeepstruct":
		// S6, P3's MUST 2: a pinned C STRUCT passed to a TYPED parameter C keeps. It crosses in place under the pin (a
		// stack mirror would leave C a dead frame), and C reads Go's later write through it: 9 both ways.
		var pinner runtime.Pinner
		pair := new(C.struct_go2cs_probe_pair)
		pair.a, pair.b = 1, 2
		pinner.Pin(pair)
		C.go2cs_probe_keep_pair(pair)
		runtime.GC()
		pair.b = 9
		fmt.Println("pinnerkeepstruct", int(C.go2cs_probe_kept_pair_b()))
		C.go2cs_probe_keep_pair(nil)
		pinner.Unpin()
	case "wordint":
		// Its near-miss: an ordinary integer crosses a uintptr_t parameter as it is.
		fmt.Println("wordint", uint64(C.go2cs_probe_word(C.uintptr_t(42))))
	case "gobytes":
		// C.GoBytes over Go memory: a Go function reads it, and C is not involved. go2cs refuses it until 3.2.
		var x [4]C.char
		x[0], x[1] = 'g', 'o'
		fmt.Println("gobytes", C.GoBytes(unsafe.Pointer(&x), 2))
	case "gostring":
		// C.GoString over Go memory, the same way.
		var x [4]C.char
		x[0], x[1] = 'g', 'o'
		fmt.Printf("gostring %q\n", C.GoString((*C.char)(unsafe.Pointer(&x))))
	// The arms below hand C a pointer DERIVED from a view of Go memory, with no uintptr anywhere (the review of
	// increment 3.1, DESIGN-cgo-phase3-marshaling §16.11). Go allows each. go2cs refuses each until 3.2.
	case "goviewfield":
		// A field of a struct viewed over a slice's bytes.
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		fmt.Println("goviewfield", C.go2cs_probe_same(unsafe.Pointer(&h.n)) != nil, len(b))
	case "goviewfieldarray":
		// The same field, of a struct viewed over a Go array.
		var a [16]byte
		h := (*goHeader)(unsafe.Pointer(&a))
		fmt.Println("goviewfieldarray", C.go2cs_probe_same(unsafe.Pointer(&h.n)) != nil, len(a))
	case "goviewagain":
		// A second reinterpret of the view, read by a helper.
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		fmt.Printf("goviewagain %q %d\n", C.GoString((*C.char)(unsafe.Pointer(h))), len(b))
	case "goviewelem":
		// An element of an array field of the view, through a variable. Written in the call itself, `&h.name[1]` is an
		// element address cmd/cgo checks, and the route refuses that at conversion (read on the hosted leg 43375049312).
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		p := &h.name[1]
		fmt.Println("goviewelem", C.go2cs_probe_same(unsafe.Pointer(p)) != nil, len(b))
	case "goviewelemstring":
		// The same element, reinterpreted and read by a helper.
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		fmt.Printf("goviewelemstring %q %d\n", C.GoString((*C.char)(unsafe.Pointer(&h.name[0]))), len(b))
	case "goslice":
		// An element of unsafe.Slice over a view, through a variable, for the same reason.
		b := make([]byte, 16)
		sl := unsafe.Slice((*int32)(unsafe.Pointer(&b[0])), 4)
		p := &sl[1]
		fmt.Println("goslice", C.go2cs_probe_same(unsafe.Pointer(p)) != nil, len(b))
	case "goslicedata":
		// unsafe.SliceData of the same slice.
		b := make([]byte, 16)
		sl := unsafe.Slice((*int32)(unsafe.Pointer(&b[0])), 4)
		fmt.Println("goslicedata", C.go2cs_probe_same(unsafe.Pointer(unsafe.SliceData(sl))) != nil, len(b))
	case "goadd":
		// unsafe.Add over the address of a slice's element.
		b := make([]byte, 16)
		fmt.Println("goadd", C.go2cs_probe_same(unsafe.Add(unsafe.Pointer(&b[0]), 4)) != nil, len(b))
	case "goaddlocal":
		// unsafe.Add over the address of a local.
		var x [2]int64
		fmt.Println("goaddlocal", C.go2cs_probe_same(unsafe.Add(unsafe.Pointer(&x), 8)) != nil, len(x))
	// A pointer that reaches C as the RESULT OF A CALL (DESIGN-unsafe-pointer-call-result): through a variable, and
	// through a user function, for unsafe.Add and for a pointer derived from a view. goadd and goaddlocal above hand
	// the call's result to C as the argument itself.
	case "goaddvar":
		b := make([]byte, 16)
		p := unsafe.Add(unsafe.Pointer(&b[0]), 4)
		fmt.Println("goaddvar", C.go2cs_probe_same(p) != nil, len(b))
	case "goaddfunc":
		b := make([]byte, 16)
		fmt.Println("goaddfunc", C.go2cs_probe_same(same(unsafe.Add(unsafe.Pointer(&b[0]), 4))) != nil, len(b))
	case "goviewfieldfunc":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		fmt.Println("goviewfieldfunc", C.go2cs_probe_same(same(unsafe.Pointer(&h.n))) != nil, len(b))
	case "goviewfieldvar":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		p := same(unsafe.Pointer(&h.n))
		fmt.Println("goviewfieldvar", C.go2cs_probe_same(p) != nil, len(b))
	// The second review of increment 3.1 (DESIGN-cgo-phase3-marshaling §16.12), with no uintptr anywhere. MUST-FIX 1:
	// a typed pointer converted from an unsafe.Pointer VALUE that holds an interior Go address. MUST-FIX 2: an array
	// field of a struct viewed over Go memory. Go allows each, and go2cs is to refuse each until 3.2. The c* arms are
	// their twins over C memory, which run to their end both ways.
	case "goaddtyped":
		b := make([]byte, 16)
		copy(b[4:], "go")
		p := unsafe.Add(unsafe.Pointer(&b[0]), 4)
		fmt.Printf("goaddtyped %q %d\n", C.GoString((*C.char)(p)), len(b))
	case "goaddfill":
		// C writes through the typed pointer.
		b := make([]byte, 16)
		p := unsafe.Add(unsafe.Pointer(&b[0]), 4)
		n := C.go2cs_probe_text_fill((*C.char)(p), 8)
		fmt.Printf("goaddfill %d %q\n", int(n), string(b[4:4+int(n)]))
	case "gofieldtyped":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		p := unsafe.Pointer(&h.n)
		n := C.go2cs_probe_text_fill((*C.char)(p), 4)
		fmt.Printf("gofieldtyped %d %q\n", int(n), string(b[4:4+int(n)]))
	case "goviewnamestring":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		copy(h.name[:], "go")
		fmt.Printf("goviewnamestring %q %d\n", C.GoString((*C.char)(unsafe.Pointer(&h.name))), len(b))
	case "goviewnameadd":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		fmt.Println("goviewnameadd", C.go2cs_probe_same(unsafe.Add(unsafe.Pointer(&h.name), 1)) != nil, len(b))
	case "goviewnameslice":
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		s := h.name[:]
		p := &s[1]
		fmt.Println("goviewnameslice", C.go2cs_probe_same(unsafe.Pointer(p)) != nil, len(b))
	case "goviewnamedata":
		// C writes through unsafe.SliceData of the field's slice.
		b := make([]byte, 16)
		h := (*goHeader)(unsafe.Pointer(&b[0]))
		s := h.name[:]
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(unsafe.SliceData(s))), 8)
		fmt.Printf("goviewnamedata %d %q\n", int(n), string(s[:n]))
	// Increment 3.2 seat 1b (DESIGN-cgo-phase3-marshaling 18.12 item 5): cmd/cgo's element and slice check closures,
	// written as Go code writes them, so cmd/cgo itself makes the closures (checkIndex, checkSlice).
	case "goindex":
		// &b[2] straight into a void pointer: cmd/cgo's index form.
		b := make([]byte, 16)
		fmt.Println("goindex", C.go2cs_probe_same(unsafe.Pointer(&b[2])) != nil, len(b))
	case "goindexfill":
		// &b[4] as a typed pointer C writes through: the index form under conversions.
		b := make([]byte, 16)
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(&b[4])), 8)
		fmt.Printf("goindexfill %d %q\n", int(n), string(b[4:4+int(n)]))
	case "goviewcelemstring":
		// P3's review of 1b, item 2: C.GoString(&h.name[0]) with name [8]C.char, h a view over a Go slice, read by the
		// helper with no conversion. Refused before the fold (the helper asked the element with number 0).
		b := make([]byte, 16)
		copy(b[8:], "hi")
		h := (*goCHeader)(unsafe.Pointer(&b[0]))
		fmt.Printf("goviewcelemstring %q %d\n", C.GoString(&h.name[0]), len(b))
	case "goviewcelemfill":
		// The same element as a char * C fills, through a variable (written in the call, cmd/cgo checks the element).
		b := make([]byte, 16)
		h := (*goCHeader)(unsafe.Pointer(&b[0]))
		p := &h.name[0]
		n := C.go2cs_probe_text_fill(p, 8)
		fmt.Printf("goviewcelemfill %d %q\n", int(n), string(b[8:8+int(n)]))
	case "outstrtodelem":
		// P3's review of 1b, item 1: endptr is an element of a Go slice of C pointers, through a variable. Go writes it;
		// go2cs refuses by name, since the out-parameter's one-word mirror is not the array C may read or fill.
		cs := C.CString("1.5abc")
		defer C.free(unsafe.Pointer(cs))
		ends := make([]*C.char, 2)
		p := &ends[0]
		n := C.strtod(cs, p)
		fmt.Println("outstrtodelem", float64(n), C.GoString(ends[0]))
	case "outstrtodgo":
		// P3's review of 1b, item 4: strtod over a Go buffer leaves endptr INSIDE that buffer, which is Go memory. Go reads
		// it; go2cs refuses by name inside the call's pin, never minting a native box over Go memory that can move.
		b := []byte("2.5xyz\x00")
		var end *C.char
		n := C.strtod((*C.char)(unsafe.Pointer(&b[0])), &end)
		fmt.Println("outstrtodgo", float64(n), C.GoString(end))
	case "resultstrtokgo":
		// P3's read of the fold, 2a: a pointer RESULT inside the Go buffer C was handed. strtok skips the leading spaces
		// and returns &b[2]. Go prints the word; go2cs refuses by name inside the call's pin. strtok, not strchr: glibc's
		// C23 headers make strchr a const-preserving macro.
		b := []byte("  xy\x00")
		delim := C.CString(" ")
		defer C.free(unsafe.Pointer(delim))
		p := C.strtok((*C.char)(unsafe.Pointer(&b[0])), delim)
		fmt.Println("resultstrtokgo", C.GoString(p))
	case "resultstrcpyself":
		// Its near-miss: strcpy returns the destination it was handed, a pinned Go buffer. That is the identity return,
		// which maps back to the caller's own pointer and prints as Go does.
		b := make([]byte, 8)
		src := C.CString("abc")
		defer C.free(unsafe.Pointer(src))
		p := C.strcpy((*C.char)(unsafe.Pointer(&b[0])), src)
		fmt.Println("resultstrcpyself", C.GoString(p), string(b[:3]))
	case "goviewwide":
		// P3's read of the fold, 2b (item 3's shape): a char * over a 4-byte field of a struct that holds a Go reference.
		// Go lets C fill the field; go2cs refuses by name, since no door can pin it and a one-char copy would put C's
		// other bytes on the stack.
		s := goRefHost{p: new(int)}
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(&s.n)), 4)
		fmt.Println("goviewwide", int(n), s.n, s.p != nil)
	case "goviewsame":
		// Its near-miss: a char * over a one-byte field of the same struct keeps the one-char copy.
		s := goRefHost{p: new(int)}
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(&s.c)), 1)
		fmt.Println("goviewsame", int(n), s.c, s.p != nil)
	case "imgaddinto":
		// The struct image door, B5: three views of ONE Go value are one object to C, as under Go. The root is net's
		// sockaddr: a is Family (2, Port 0) and b is Addr (3) on a little-endian host. dst == x, and the second store
		// reads the first (a = 2+2, b = 4+3): Go prints 1 4 7, where three copies would read 0 4 5.
		sa := syscall.RawSockaddrInet4{Family: 2, Addr: [4]byte{3}}
		v := (*C.struct_go2cs_probe_pair)(unsafe.Pointer(&sa))
		same := C.go2cs_probe_add_into(v, v, v)
		fmt.Println("imgaddinto", int(same), sa.Family, sa.Addr[0])
	case "imgmixed":
		// B5's mixed case: a view of sa and a pointer into sa.Addr name one Go value. Go runs it on one memory; go2cs
		// refuses by name rather than hand C an image of sa and a pin of Addr, two copies of the same bytes.
		sa := syscall.RawSockaddrInet4{Family: 2, Addr: [4]byte{3}}
		v := (*C.struct_go2cs_probe_pair)(unsafe.Pointer(&sa))
		n := C.go2cs_probe_pair_and_int(v, (*C.int)(unsafe.Pointer(&sa.Addr)))
		fmt.Println("imgmixed", int(n), sa.Family, sa.Addr[0])
	case "inlinemixed":
		// The control: the same call over a root the converter lays out inline pins that root's own storage, so C gets
		// one memory and the program runs as Go does, with no image and no refusal.
		g := goPairHost{a: 2, b: 3}
		v := (*C.struct_go2cs_probe_pair)(unsafe.Pointer(&g))
		n := C.go2cs_probe_pair_and_int(v, (*C.int)(unsafe.Pointer(&g.b)))
		fmt.Println("inlinemixed", int(n), g.a, g.b)
	case "outstrtod":
		// The out-parameter, shape (i) (18.12 item 4): strtod's char ** endptr is &end, a Go variable C writes. strtod,
		// not strtol: glibc's C23 headers rename strtol to __isoc23_strtol, which go2cs refuses by name (GO2CS2001).
		cs := C.CString("1.5abc")
		defer C.free(unsafe.Pointer(cs))
		var end *C.char
		n := C.strtod(cs, &end)
		fmt.Println("outstrtod", float64(n), C.GoString(end))
	case "goslicefill":
		// unsafe.SliceData(b[4:]) as a typed pointer C writes through: cmd/cgo's slice form.
		b := make([]byte, 16)
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(unsafe.SliceData(b[4:]))), 8)
		fmt.Printf("goslicefill %d %q\n", int(n), string(b[4:4+int(n)]))
	// Increment 3.2's first reds (DESIGN-cgo-phase3-marshaling section 6): C memory that Go reads. Go runs each to its
	// end; what go2cs does with each is READ before 3.2 changes anything.
	case "s6field":
		// A scalar field of a C struct that also holds pointer fields.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		fmt.Println("s6field", int(l.family))
	case "s6next":
		// The address of a pointer field, loaded through.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		p := &l.next
		fmt.Println("s6next", int((*p).family), C.GoString((*p).name))
	// s6next's discriminators (DESIGN-cgo-phase3-marshaling 18.1): which read of a pointer FIELD of C memory fails.
	case "s6nextnil":
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		fmt.Println("s6nextnil", l.next == nil)
	case "s6nextdirect":
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		fmt.Println("s6nextdirect", int(l.next.family))
	case "s6name":
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		fmt.Println("s6name", C.GoString(l.name))
	case "s6reinterp":
		// C memory reinterpreted as a Go struct of scalars, and a field read.
		raw := C.go2cs_probe_address()
		defer C.go2cs_probe_release(raw)
		sa := (*goAddress)(raw)
		fmt.Println("s6reinterp", sa.Family, sa.Port, sa.Addr)
	case "s6slice":
		// An element of a slice over C memory, reinterpreted as a C struct pointer and handed back to C: C memory.
		buf := C.malloc(64)
		defer C.free(buf)
		mem := unsafe.Slice((*byte)(buf), 64)
		r := (*C.struct_go2cs_probe_entry)(unsafe.Pointer(&mem[0]))
		fmt.Println("s6slice", C.go2cs_probe_same(unsafe.Pointer(r)) == buf)
	// Increment 3.2's stores into a pointer field of C memory (DESIGN-cgo-phase3-marshaling 18.9, D-4), each read back
	// in C.
	case "s6store":
		// nil, then a pointer to C memory: C reads each back.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		second := l.next
		l.next = second.next
		none := int(C.go2cs_probe_next_family(l))
		l.next = second
		fmt.Println("s6store", none, int(C.go2cs_probe_next_family(l)))
	case "s6storego":
		// A pointer to Go memory. Go stores it, and C reads it back; g's last use keeps it alive until then. go2cs
		// refuses the store by name: C memory must not hold a Go pointer.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		second := l.next
		g := &C.struct_go2cs_probe_entry{family: 7}
		l.next = g
		fmt.Println("s6storego", int(C.go2cs_probe_next_family(l)), int(g.family))
		l.next = second
	// Increment 3.2 seat 1c (DESIGN-cgo-phase3-marshaling 18.11, E-3): the load and the store through a pointer to a C
	// pointer.
	case "s6nextstore":
		// Through pp := &l.next: nil, then the C pointer back. C reads each.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		pp := &l.next
		second := *pp
		*pp = nil
		none := int(C.go2cs_probe_next_family(l))
		*pp = second
		fmt.Println("s6nextstore", none, int(C.go2cs_probe_next_family(l)))
	case "s6nextstorego":
		// A Go pointer stored through pp. Go keeps it and C reads it back; go2cs refuses the store by name.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		pp := &l.next
		second := *pp
		g := &C.struct_go2cs_probe_entry{family: 7}
		*pp = g
		fmt.Println("s6nextstorego", int(C.go2cs_probe_next_family(l)), int(g.family))
		*pp = second
	case "s6nextwalk":
		// The resolver's own walk: for r := res; r != nil; r = *_C_ai_next(r).
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		n, sum := 0, 0
		for r := l; r != nil; r = *entryNext(r) {
			n++
			sum += int(r.family)
		}
		fmt.Println("s6nextwalk", n, sum)
	case "s6nextset":
		// The out-parameter idiom: set(&l.next, v). Go stores through it; go2cs's ref-lowered call reaches the floor.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		second := l.next
		setNext(&l.next, nil)
		none := int(C.go2cs_probe_next_family(l))
		setNext(&l.next, second)
		fmt.Println("s6nextset", none, int(C.go2cs_probe_next_family(l)))
	case "s6nexttuple":
		// A tuple target through pp keeps `.val`; over C memory the floor refuses it.
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		pp := &l.next
		second := *pp
		var n int
		*pp, n = nil, 1
		fmt.Println("s6nexttuple", n, int(C.go2cs_probe_next_family(l)))
		*pp = second
	case "s6nilslot":
		// A Go slot that holds a nil C pointer: *pp reads nil, and a C pointer stored there reads back.
		var p *C.struct_go2cs_probe_entry
		pp := &p
		isNil := *pp == nil
		l := C.go2cs_probe_list()
		defer C.go2cs_probe_list_release(l)
		*pp = l
		fmt.Println("s6nilslot", isNil, int((*pp).family))
	case "caddtyped":
		p := C.malloc(16)
		defer C.free(p)
		q := unsafe.Add(p, 4)
		n := C.go2cs_probe_text_fill((*C.char)(q), 8)
		fmt.Printf("caddtyped %d %q\n", int(n), C.GoString((*C.char)(q)))
	case "cfieldtyped":
		h := (*goHeader)(C.malloc(16))
		defer C.free(unsafe.Pointer(h))
		q := unsafe.Pointer(&h.n)
		n := C.go2cs_probe_text_fill((*C.char)(q), 4)
		fmt.Printf("cfieldtyped %d %q\n", int(n), C.GoString((*C.char)(q)))
	case "cviewnamestring":
		h := (*goHeader)(C.malloc(16))
		defer C.free(unsafe.Pointer(h))
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(&h.name)), 8)
		fmt.Printf("cviewnamestring %d %q\n", int(n), C.GoString((*C.char)(unsafe.Pointer(&h.name))))
	case "cviewnameadd":
		h := (*goHeader)(C.malloc(16))
		defer C.free(unsafe.Pointer(h))
		q := unsafe.Add(unsafe.Pointer(&h.name), 1)
		fmt.Println("cviewnameadd", C.go2cs_probe_same(q) == q)
	case "cviewnameslice":
		h := (*goHeader)(C.malloc(16))
		defer C.free(unsafe.Pointer(h))
		s := h.name[:]
		p := &s[1]
		fmt.Println("cviewnameslice", C.go2cs_probe_same(unsafe.Pointer(p)) == unsafe.Pointer(p))
	case "cviewnamedata":
		h := (*goHeader)(C.malloc(16))
		defer C.free(unsafe.Pointer(h))
		s := h.name[:]
		n := C.go2cs_probe_text_fill((*C.char)(unsafe.Pointer(unsafe.SliceData(s))), 8)
		fmt.Printf("cviewnamedata %d %q\n", int(n), string(s[:n]))
	// The .5 cgo items 1(a) and 1(b) (DESIGN-cgo-phase3-marshaling 18.12.3): pointers C hands BACK, inside a struct it
	// was handed, inside a struct it returns, and through an out-parameter. Go prints each; go2cs maps a stack copy's
	// own address to the argument and refuses an address inside Go memory or inside a copy, by name.
	case "membergo":
		// C writes &b[3] into a member of a Go struct: a pointer into the Go memory the call pinned.
		b := make([]byte, 8)
		var c C.struct_go2cs_probe_cursor
		k := C.go2cs_probe_cursor_set(&c, (*C.char)(unsafe.Pointer(&b[0])), 3)
		fmt.Println("membergo", int(k), int(c.n), c.cur == (*C.char)(unsafe.Pointer(&b[3])))
	case "memberc":
		// Its near-miss over C memory: the member is a C pointer.
		buf := (*C.char)(C.malloc(8))
		defer C.free(unsafe.Pointer(buf))
		var c C.struct_go2cs_probe_cursor
		k := C.go2cs_probe_cursor_set(&c, buf, 3)
		fmt.Println("memberc", int(k), int(c.n), c.cur == (*C.char)(unsafe.Add(unsafe.Pointer(buf), 3)))
	case "resultmembergo":
		// The same cursor returned by value, its member pointing into the Go buffer.
		b := make([]byte, 8)
		c := C.go2cs_probe_cursor_at((*C.char)(unsafe.Pointer(&b[0])), 5)
		fmt.Println("resultmembergo", int(c.n), c.cur == (*C.char)(unsafe.Pointer(&b[5])))
	case "resultmemberc":
		buf := (*C.char)(C.malloc(8))
		defer C.free(unsafe.Pointer(buf))
		c := C.go2cs_probe_cursor_at(buf, 5)
		fmt.Println("resultmemberc", int(c.n), c.cur == (*C.char)(unsafe.Add(unsafe.Pointer(buf), 5)))
	case "outself":
		// *out = a: out == &a, and a write through out is a write to a.
		a := C.int(41)
		var out *C.int
		r := C.go2cs_probe_pick(&a, &out)
		same := out == &a
		*out = 42
		fmt.Println("outself", int(r), same, int(a))
	case "outc":
		// Its near-miss: a in C memory, so out is that C pointer.
		ca := (*C.int)(C.malloc(4))
		defer C.free(unsafe.Pointer(ca))
		*ca = 7
		var out *C.int
		r := C.go2cs_probe_pick(ca, &out)
		fmt.Println("outc", int(r), out == ca)
	case "outothertype":
		// H's near-miss: *out is a's own address, through char * rather than int *. Go's answer is that address; go2cs has
		// no box of a's that names a char there, so it refuses by name rather than mapping.
		a := C.int(41)
		var out *C.char
		r := C.go2cs_probe_pick_as_char(&a, &out)
		fmt.Println("outothertype", int(r), unsafe.Pointer(out) == unsafe.Pointer(&a))
	case "outinterior":
		// *out = &pair.b, inside the struct C was handed: Go's answer is &pair.b, which go2cs refuses by name.
		pair := C.struct_go2cs_probe_pair{a: 1, b: 2}
		var out *C.int
		r := C.go2cs_probe_pick_b(&pair, &out)
		fmt.Println("outinterior", int(r), out == &pair.b)
	case "ringself":
		// node->next = node: the member is the node's own address.
		var n C.struct_go2cs_probe_node
		n.value = 9
		C.go2cs_probe_node_ring(&n)
		fmt.Println("ringself", int(n.value), n.next == &n)
	// The .5 cgo item 2, the argv shape (18.12.3; H's verdict (A), the word mirror): C reads or fills a whole Go array of
	// C pointers it was handed the first of. Go runs each; go2cs mirrors the backing array as words, pins it for the
	// call and copies it back, and refuses a Go pointer among the words (cgo's own panic) and a word C stores INTO the
	// array (inside the pin), by name.
	case "argvgo":
		a, bb := C.CString("a"), C.CString("bb")
		defer C.free(unsafe.Pointer(a))
		defer C.free(unsafe.Pointer(bb))
		argv := []*C.char{a, bb, nil}
		fmt.Println("argvgo", int(C.go2cs_probe_argv_count(&argv[0])))
	case "argvfill":
		z := C.CString("z")
		defer C.free(unsafe.Pointer(z))
		argv := []*C.char{nil, nil, z}
		n := C.go2cs_probe_argv_fill(&argv[0], 2)
		fmt.Println("argvfill", int(n), C.GoString(argv[0]), C.GoString(argv[1]), argv[2] == z)
	case "argvgoptr":
		// A Go pointer among the words: cgo's panic on both sides.
		b := []byte("g\x00")
		argv := []*C.char{(*C.char)(unsafe.Pointer(&b[0])), nil}
		fmt.Println("argvgoptr", int(C.go2cs_probe_argv_count(&argv[0])))
	case "argvself":
		// C stores &argv[2] into argv[0]. Go keeps it; go2cs refuses by name, since the mirror is one of the call's pins.
		argv := make([]*C.char, 3)
		C.go2cs_probe_argv_self(&argv[0])
		fmt.Println("argvself", unsafe.Pointer(argv[0]) == unsafe.Pointer(&argv[2]))
	case "argvc":
		// The near-miss: an argv in C memory, viewed as a Go slice, crosses by its own address.
		p := (**C.char)(C.malloc(C.size_t(3 * unsafe.Sizeof(uintptr(0)))))
		defer C.free(unsafe.Pointer(p))
		s := unsafe.Slice(p, 3)
		abc := C.CString("abc")
		defer C.free(unsafe.Pointer(abc))
		s[0], s[1], s[2] = abc, nil, nil
		fmt.Println("argvc", int(C.go2cs_probe_argv_count(&s[0])))
	case "argvcfill":
		// The same argv, handed over by the **C.char itself: C fills its own memory, and not one word of it.
		p := (**C.char)(C.calloc(4, C.size_t(unsafe.Sizeof(uintptr(0)))))
		defer C.free(unsafe.Pointer(p))
		n := C.go2cs_probe_argv_fill(p, 2)
		second := *(**C.char)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(uintptr(0))))
		fmt.Println("argvcfill", int(n), int(C.go2cs_probe_argv_count(p)), C.GoString(*p), C.GoString(second))
	case "argvcstore":
		// And a word stored through it, which C reads.
		p := (**C.char)(C.calloc(2, C.size_t(unsafe.Sizeof(uintptr(0)))))
		defer C.free(unsafe.Pointer(p))
		abc := C.CString("abc")
		defer C.free(unsafe.Pointer(abc))
		*p = abc
		fmt.Println("argvcstore", int(C.go2cs_probe_argv_count(p)), int(C.go2cs_probe_argv_count_void(unsafe.Pointer(p))), *p == abc)
	case "argvfield":
		// The array as a field of a Go struct (P3's row).
		x, yy := C.CString("x"), C.CString("yy")
		defer C.free(unsafe.Pointer(x))
		defer C.free(unsafe.Pointer(yy))
		var h goArgvHost
		h.ptrs[0], h.ptrs[1] = x, yy
		fmt.Println("argvfield", int(C.go2cs_probe_argv_count(&h.ptrs[0])))
	case "argvvoid":
		// The void door.
		x, yy, zzz := C.CString("x"), C.CString("yy"), C.CString("zzz")
		defer C.free(unsafe.Pointer(x))
		defer C.free(unsafe.Pointer(yy))
		defer C.free(unsafe.Pointer(zzz))
		argv := []*C.char{x, yy, zzz, nil}
		fmt.Println("argvvoid", int(C.go2cs_probe_argv_count_void(unsafe.Pointer(&argv[0]))))
	case "cvar":
		// A C int global: read, written from Go, then changed by C and read again.
		before := int(C.go2cs_probe_counter)
		C.go2cs_probe_counter = 10
		after := int(C.go2cs_probe_bump(5))
		fmt.Println("cvar", before, after, int(C.go2cs_probe_counter))
	case "cvarstruct":
		// A C struct global: whole-value read, field write from Go, a write by C, and a whole-value write from Go.
		g := C.go2cs_probe_gauge_now
		C.go2cs_probe_gauge_now.total = 1000
		C.go2cs_probe_bump(2)
		h := C.go2cs_probe_gauge_now
		C.go2cs_probe_gauge_now = C.struct_go2cs_probe_gauge{count: 40, total: 41}
		fmt.Println("cvarstruct", int(g.count), int64(g.total), int(h.count), int64(h.total),
			int(C.go2cs_probe_gauge_now.count), int64(C.go2cs_probe_gauge_now.total))
	case "cvarerrno":
		// An errno-style global: C sets it on a refused call and clears it on the next good one.
		r := int(C.go2cs_probe_bump(-1))
		bad := int(C.go2cs_probe_last_error)
		C.go2cs_probe_bump(1)
		fmt.Println("cvarerrno", r, bad, int(C.go2cs_probe_last_error))
	case "cvaraddr":
		// The global's address: a Go pointer to C memory, the same address on each use, written through.
		p := &C.go2cs_probe_counter
		*p = 77
		fmt.Println("cvaraddr", p == &C.go2cs_probe_counter, int(C.go2cs_probe_counter))
	default:
		fmt.Println("unknown arm", arm)
		os.Exit(64)
	}
}

// cgoNodeAt is the element at i of a slice of an array-free C struct with a pointer word, read through a pointer to it
// in a function handed the slice (P3 185725Z, finding 1).
func cgoNodeAt(ns []C.struct_go2cs_probe_node, i int) C.struct_go2cs_probe_node {
	p := &ns[i]
	return *p
}

// cgoNodeOf is the element a pointer to an array-free C struct with a pointer word points at, read in a function
// handed the pointer (P3 120948Z, finding 1a).
func cgoNodeOf(p *C.struct_go2cs_probe_node) C.struct_go2cs_probe_node {
	return *p
}

// cgoColsInC is n records C filled in C memory, viewed through unsafe.Slice: door B's slice of a C struct that holds a
// pointer word (design 23.8).
func cgoColsInC(n int) []C.struct_go2cs_probe_col {
	cols := unsafe.Slice((*C.struct_go2cs_probe_col)(C.malloc(C.size_t(n)*C.size_t(unsafe.Sizeof(C.struct_go2cs_probe_col{})))), n)
	C.go2cs_probe_col_fill(&cols[0], C.int(n))
	return cols
}

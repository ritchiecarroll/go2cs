// RetiredLimitationShapes holds shapes that docs/Limitations.md or docs/KnownIssues.md once listed as divergences
// and that now match Go. Each was measured against go run when its bullet was retired (2026-12-01 and 2026-12-02, the
// pin census); this row keeps them from coming back. The other two bullets retired that day have rows of their own: EmbeddedArrayCopy (a struct copy
// sharing an embedded struct's array) and VariadicSpreadShares (a variadic callee working on a private copy).
//
// Each arm runs under a recover that prints a panic, so a wrong answer is a line that differs from Go's and the
// arms after it still run.
package main

import (
	"fmt"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()

	fmt.Printf("%s: %s\n", name, f())
}

// ---- The array view over an array field of another element type, from the three roots the field view does not
// take: a promoted field, a field of a slice element, and a field of a call's result. The bullet said the program
// could end with an access violation; each now reads, and a write through the view reaches the field.

type dirent struct {
	ino  uint64
	name [8]int8
}

type wrap struct {
	dirent
	tag int
}

var kept = &dirent{ino: 3, name: [8]int8{'c', 'a', 'l', 'l'}}

func get() *dirent { return kept }

func trim(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}

	return string(b)
}

func promoted() string {
	var w wrap
	w.name = [8]int8{'p', 'r', 'o', 'm'}
	name := (*[8]byte)(unsafe.Pointer(&w.name))[:]
	name[0] = 'P'
	return trim(name) + " " + fmt.Sprint(w.name[0])
}

func sliceElement() string {
	ds := []dirent{{name: [8]int8{'z'}}, {name: [8]int8{'e', 'l', 'e', 'm'}}}
	name := (*[8]byte)(unsafe.Pointer(&ds[1].name))[:]
	name[0] = 'E'
	return trim(name) + " " + fmt.Sprint(ds[1].name[0])
}

func callResult() string {
	name := (*[8]byte)(unsafe.Pointer(&get().name))[:]
	name[0] = 'C'
	return trim(name) + " " + fmt.Sprint(len(name), get().name[0])
}

// ---- A slice of one number type laid over another's storage shares it: a write through it reaches the bytes.

func unsafeSliceOver() string {
	b := make([]byte, 16)
	u := unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), 2)
	u[0] = 0x0101010101010101
	u[1] = 0x0202020202020202
	b[15] = 9
	return fmt.Sprint(b[0], b[8], u[1]>>56)
}

// ---- A read beside a call whose several results pass straight into another call (KnownIssues, operand-order limits,
// retired 2026-12-02): Go runs two and sum before it reads g, so y is 2 + 3. Before C2's spread chain (769bb7ecd3)
// the converted program read g between them and printed 4. The arm was made red once with that converter.

var g int

func two() (int, int) {
	g++
	return 1, 2
}

func sum(a, b int) int {
	g++
	return a + b
}

func spreadBesideRead() string {
	g = 0
	y := g + sum(two())
	return fmt.Sprint(y)
}

func main() {
	try("array view of a promoted field", promoted)
	try("array view of a field of a slice element", sliceElement)
	try("array view of a field of a call's result", callResult)
	try("unsafe.Slice of uint64 over a byte slice", unsafeSliceOver)
	try("a read beside a spread call", spreadBesideRead)
}

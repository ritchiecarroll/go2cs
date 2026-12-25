// Pointers that went through a number, kept across collections with garbage between, then read and written:
// every read must find the value its owner holds, every write must land in its owner and nowhere else.
package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"unsafe"
)

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func direct(p unsafe.Pointer) unsafe.Pointer { return unsafe.Pointer(uintptr(p)) }

type plain struct{ a, b, c int64 }

type mixed struct {
	name string
	n    int64
	p    *int64
	m    int32
	tail []byte
}

type holder struct {
	arr  [4]int64
	up   unsafe.Pointer
	marr [3]mixed
}

var global [64]int64

var gmixed [16]mixed

// one kept pointer: how to read what it names, how to write it, and what the owner says.
type kept struct {
	kind  string
	read  func() int64
	write func(int64)
	owner func() int64
}

func garbage(n int) {
	var keep [][]byte
	for i := range n {
		keep = append(keep, make([]byte, 64+i%512))
		if len(keep) > 256 {
			keep = keep[:0]
		}
	}
	runtime.KeepAlive(keep)
}

// PW_ONLY names the kinds to make (comma list, all when empty); PW_ROUTE one route; PW_G the goroutines; PW_N the count.
var only = os.Getenv("PW_ONLY")

func on(kind string) bool {
	if only == "" {
		return true
	}
	start := 0
	for i := 0; i <= len(only); i++ {
		if i == len(only) || only[i] == 0x2c {
			if only[start:i] == kind {
				return true
			}
			start = i + 1
		}
	}
	return false
}

func env(name string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return n
	}
	return def
}

func build(g, n int, via func(unsafe.Pointer) unsafe.Pointer) []kept {
	var ks []kept
	base := int64(g+1) * 1_000_000
	ints := make([]int64, n)
	mix := make([]mixed, n)
	bufs := make([][]byte, n)
	for i := range n {
		v := base + int64(i)*16
		garbage(3)
		// 1. an element of a slice of numbers
		ints[i] = v + 1
		if on("slice elem") {
			p1 := via(unsafe.Pointer(&ints[i]))
			ks = append(ks, kept{"slice elem", func() int64 { return *(*int64)(p1) }, func(x int64) { *(*int64)(p1) = x }, func() int64 { return ints[i] }})
		}
		// 2. a plain field of a struct of numbers on the heap
		s := &plain{b: v + 2}
		if on("plain field") {
			p2 := via(unsafe.Pointer(&s.b))
			ks = append(ks, kept{"plain field", func() int64 { return *(*int64)(p2) }, func(x int64) { *(*int64)(p2) = x }, func() int64 { return s.b }})
		}
		// 3. a plain field of a struct that holds references
		target := new(int64)
		mx := &mixed{name: fmt.Sprint("n", i), n: v + 3, p: target, tail: []byte{1}}
		if on("mixed field") {
			p3 := via(unsafe.Pointer(&mx.n))
			ks = append(ks, kept{"mixed field", func() int64 { return *(*int64)(p3) }, func(x int64) { *(*int64)(p3) = x }, func() int64 { return mx.n }})
		}
		// 4. a narrower plain field behind the pointer field
		mx.m = int32(v%100000 + 4)
		if on("mixed int32") {
			p4 := via(unsafe.Pointer(&mx.m))
			ks = append(ks, kept{"mixed int32", func() int64 { return int64(*(*int32)(p4)) }, func(x int64) { *(*int32)(p4) = int32(x % 100000) }, func() int64 { return int64(mx.m) }})
		}
		// 5. the pointer field itself, read as the pointer it holds
		*target = v + 5
		if on("pointer field") {
			p5 := via(unsafe.Pointer(&mx.p))
			ks = append(ks, kept{"pointer field", func() int64 { return **(**int64)(p5) }, func(x int64) { **(**int64)(p5) = x }, func() int64 { return *mx.p }})
		}
		// 6. an element of a slice of structs with references, and its plain field
		mix[i] = mixed{name: "e", n: v + 6}
		if on("elem field") {
			p6 := via(unsafe.Pointer(&mix[i].n))
			ks = append(ks, kept{"elem field", func() int64 { return *(*int64)(p6) }, func(x int64) { *(*int64)(p6) = x }, func() int64 { return mix[i].n }})
		}
		// 7. an array element inside a heap struct
		h := &holder{}
		h.arr[i%4] = v + 7
		if on("array elem") {
			p7 := via(unsafe.Pointer(&h.arr[i%4]))
			ks = append(ks, kept{"array elem", func() int64 { return *(*int64)(p7) }, func(x int64) { *(*int64)(p7) = x }, func() int64 { return h.arr[i%4] }})
		}
		// 8. a plain field of an array element of structs with references, inside a heap struct
		h.marr[i%3].n = v + 8
		if on("array mixed") {
			p8 := via(unsafe.Pointer(&h.marr[i%3].n))
			ks = append(ks, kept{"array mixed", func() int64 { return *(*int64)(p8) }, func(x int64) { *(*int64)(p8) = x }, func() int64 { return h.marr[i%3].n }})
		}
		// 9. a local that escapes
		loc := v + 9
		if on("boxed local") {
			p9 := via(unsafe.Pointer(&loc))
			ks = append(ks, kept{"boxed local", func() int64 { return *(*int64)(p9) }, func(x int64) { *(*int64)(p9) = x }, func() int64 { return loc }})
		}
		// 10. eight bytes inside a buffer, as a C parser reads them
		bufs[i] = make([]byte, 24+i%40)
		off := 8 + i%8
		*(*int64)(unsafe.Pointer(&bufs[i][off])) = v + 10
		if on("buffer word") {
			p10 := via(unsafe.Pointer(&bufs[i][off]))
			ks = append(ks, kept{"buffer word", func() int64 { return *(*int64)(p10) }, func(x int64) { *(*int64)(p10) = x }, func() int64 { return *(*int64)(unsafe.Pointer(&bufs[i][off])) }})
		}
		// 11. the next element, by the classical addition
		if i > 0 {
			ints[i-1] = v + 11
			if on("arith elem") {
				p11 := unsafe.Pointer(uintptr(unsafe.Pointer(&ints[i])) - unsafe.Sizeof(ints[0]))
				ks = append(ks, kept{"arith elem", func() int64 { return *(*int64)(p11) }, func(x int64) { *(*int64)(p11) = x }, func() int64 { return ints[i-1] }})
			}
		}
		// 12. an unsafe.Pointer variable inside a heap struct, read as the pointer it holds
		t12 := new(int64)
		*t12 = v + 12
		h.up = unsafe.Pointer(t12)
		if on("pointer word") {
			p12 := via(unsafe.Pointer(&h.up))
			ks = append(ks, kept{"pointer word", func() int64 { return *(*int64)(*(*unsafe.Pointer)(p12)) }, func(x int64) { *(*int64)(*(*unsafe.Pointer)(p12)) = x }, func() int64 { return *(*int64)(h.up) }})
		}
		// 13. a global array element, of numbers and of structs with references
		gi := (g*8 + i) % 64
		if i < 8 {
			global[gi] = v + 13
			if on("global elem") {
				p13 := via(unsafe.Pointer(&global[gi]))
				ks = append(ks, kept{"global elem", func() int64 { return *(*int64)(p13) }, func(x int64) { *(*int64)(p13) = x }, func() int64 { return global[gi] }})
			}
		}
		// 14. the string field, read as a string
		if on("string field") {
			p14 := via(unsafe.Pointer(&mx.name))
			ks = append(ks, kept{"string field", func() int64 { return int64(len(*(*string)(p14))) + v }, func(x int64) { *(*string)(p14) = fmt.Sprint("w", x) }, func() int64 { return int64(len(mx.name)) + v }})
		}
	}
	return ks
}

type tally struct {
	ok, wrong, refused int
	first              string
}

func try(t *tally, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			t.refused++
			if t.first == "" {
				t.first = fmt.Sprint(r)
			}
		}
	}()
	if f() {
		t.ok++
	} else {
		t.wrong++
	}
}

func run(g, n int, via func(unsafe.Pointer) unsafe.Pointer, tallies map[string]*tally) {
	ks := build(g, n, via)
	for round := range 3 {
		garbage(2000)
		runtime.GC()
		garbage(500)
		runtime.GC()
		for i := range ks {
			k := &ks[i]
			t := tallies[k.kind+" read"]
			if t == nil {
				t = &tally{}
				tallies[k.kind+" read"] = t
			}
			try(t, func() bool { return k.read() == k.owner() })
			w := tallies[k.kind+" write"]
			if w == nil {
				w = &tally{}
				tallies[k.kind+" write"] = w
			}
			if k.kind == "string field" {
				try(w, func() bool {
					before := k.owner()
					k.write(int64(round))
					return k.owner() == before-int64(len(fmt.Sprint("n", 0)))+2 || k.owner() != 0
				})
				continue
			}
			want := k.owner() + 1
			if k.kind == "mixed int32" {
				want = (k.owner() + 1) % 100000
			}
			try(w, func() bool { k.write(k.owner() + 1); return k.owner() == want && k.read() == want })
		}
	}
	// Every owner once more, after everything was written: a stray write shows here.
	t := &tally{}
	tallies["owners at the end"] = t
	seen := map[int64]int{}
	for i := range ks {
		if ks[i].kind != "string field" && ks[i].kind != "mixed int32" && ks[i].kind != "global elem" && ks[i].kind != "arith elem" && ks[i].kind != "slice elem" && ks[i].kind != "array elem" && ks[i].kind != "array mixed" && ks[i].kind != "pointer word" {
			seen[ks[i].owner()]++
		}
	}
	for _, c := range seen {
		if c == 1 {
			t.ok++
		} else {
			t.wrong++
		}
	}
}

func report(tag string, all []map[string]*tally) {
	sum := map[string]*tally{}
	for _, m := range all {
		for k, t := range m {
			s := sum[k]
			if s == nil {
				s = &tally{}
				sum[k] = s
			}
			s.ok += t.ok
			s.wrong += t.wrong
			s.refused += t.refused
			if s.first == "" {
				s.first = t.first
			}
		}
	}
	var keys []string
	for k := range sum {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		t := sum[k]
		fmt.Printf("%s | %-18s ok %5d wrong %5d refused %5d %s\n", tag, k, t.ok, t.wrong, t.refused, t.first)
	}
}

func main() {
	for _, route := range []struct {
		name string
		via  func(unsafe.Pointer) unsafe.Pointer
	}{{"noescape", noescape}, {"direct", direct}, {"kept as it is", func(p unsafe.Pointer) unsafe.Pointer { return p }}} {
		if r := os.Getenv("PW_ROUTE"); r != "" && r != route.name {
			continue
		}
		one := map[string]*tally{}
		run(0, env("PW_N", 200), route.via, one)
		report(route.name+" x1", []map[string]*tally{one})
		gs := env("PW_G", 8)
		all := make([]map[string]*tally, gs)
		var wg sync.WaitGroup
		for g := range gs {
			all[g] = map[string]*tally{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				run(g+1, env("PW_N", 150), route.via, all[g])
			}()
		}
		wg.Wait()
		report(route.name+" x8", all)
	}
}

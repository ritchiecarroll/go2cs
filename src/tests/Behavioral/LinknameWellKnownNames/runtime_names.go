package main

import (
	"fmt"
	"io"
	"runtime"
	"runtime/pprof"
	"sync"
	"unsafe"
)

var runtimeNames = []test{
	{"runtime.cmpstring", testRuntimeCmpstring},
	{"sync.runtime_canSpin", testSyncRuntimeCanSpin},
	{"sync.runtime_doSpin", testSyncRuntimeDoSpin},
	{"sync.runtime_Semacquire", testSyncRuntimeSemacquire},
	{"sync.runtime_Semrelease", testSyncRuntimeSemrelease},
	{"sync.runtime_registerPoolCleanup", testSyncRuntimeRegisterPoolCleanup},
	{"sync.poolCleanup", testSyncPoolCleanup},
	{"runtime/pprof.runtime_cyclesPerSecond", testRuntimePprofRuntimeCyclesPerSecond},
	{"runtime/pprof.readProfile", testRuntimePprofReadProfile},
	{"runtime/pprof.runtime_setProfLabel", testRuntimePprofRuntimeSetProfLabel},
	{"runtime/pprof.runtime_getProfLabel", testRuntimePprofRuntimeGetProfLabel},
	{"runtime/pprof.runtime_FrameStartLine", testRuntimePprofRuntimeFrameStartLine},
	{"runtime/pprof.runtime_FrameSymbolName", testRuntimePprofRuntimeFrameSymbolName},
	{"runtime/pprof.runtime_expandFinalInlineFrame", testRuntimePprofRuntimeExpandFinalInlineFrame},
	{"runtime.memhash", testRuntimeMemhash},
	{"runtime.strhash", testRuntimeStrhash},
	{"runtime.nilinterhash", testRuntimeNilinterhash},
	{"runtime.typehash", testRuntimeTypehash},
	{"runtime.stringHash", testRuntimeStringHash},
	{"runtime.atomicwb", testRuntimeAtomicwb},
	{"runtime.cputicks", testRuntimeCputicks},
	{"runtime.iscgo", testRuntimeIscgo},
	{"runtime.cgocall", testRuntimeCgocall},
	{"runtime._cgo_setenv", testRuntimeCgoSetenv},
	{"runtime._cgo_unsetenv", testRuntimeCgoUnsetenv},
	{"runtime.getitab", testRuntimeGetitab},
	{"runtime.convT64", testRuntimeConvT64},
	{"runtime.convTstring", testRuntimeConvTstring},
	{"runtime.convTslice", testRuntimeConvTslice},
	{"runtime.mallocgc", testRuntimeMallocgc},
	{"runtime.newarray", testRuntimeNewarray},
	{"runtime.typedmemmove", testRuntimeTypedmemmove},
	{"runtime.typedslicecopy", testRuntimeTypedslicecopy},
	{"runtime.throw", testRuntimeThrow},
	{"runtime.gopark", testRuntimeGopark},
	{"runtime.goready", testRuntimeGoready},
	{"runtime.wakep", testRuntimeWakep},
	{"runtime.goyield", testRuntimeGoyield},
	{"runtime.entersyscall", testRuntimeEntersyscall},
	{"runtime.entersyscallblock", testRuntimeEntersyscallblock},
	{"runtime.procPin", testRuntimeProcPin},
	{"runtime.cheaprand", testRuntimeCheaprand},
	{"runtime.cheaprand64", testRuntimeCheaprand64},
	{"runtime.cheaprandn", testRuntimeCheaprandn},
	{"runtime.zeroVal", testRuntimeZeroVal},
	{"runtime.goarm", testRuntimeGoarm},
	{"runtime.makeslice", testRuntimeMakeslice},
	{"runtime.add", testRuntimeAdd},
	{"runtime.memclrNoHeapPointers", testRuntimeMemclrNoHeapPointers},
	{"runtime.memmove", testRuntimeMemmove},
	{"runtime.memequal", testRuntimeMemequal},
	{"runtime.noescape", testRuntimeNoescape},
	{"runtime.procyield", testRuntimeProcyield},
	{"runtime.morestack_noctxt", testRuntimeMorestackNoctxt},
	{"runtime.gcWriteBarrier2", testRuntimeGcWriteBarrier2},
	{"runtime.FuncForPC", testRuntimeFuncForPC},
	{"runtime.callers", testRuntimeCallers},
	{"runtime.callers", testRuntimeCallersRcaller1},
	{"runtime.entersyscall", testRuntimeEntersyscallExitsys},
}

//go:linkname runtimeCmpstring runtime.cmpstring
func runtimeCmpstring(a, b string) int

func testRuntimeCmpstring() {
	fmt.Println(runtimeCmpstring("a", "b"), runtimeCmpstring("b", "b"), runtimeCmpstring("bc", "b"))
}

//go:linkname syncRuntimeCanSpin sync.runtime_canSpin
func syncRuntimeCanSpin(i int) bool

func testSyncRuntimeCanSpin() {
	fmt.Println(syncRuntimeCanSpin(1000))
}

//go:linkname syncRuntimeDoSpin sync.runtime_doSpin
func syncRuntimeDoSpin()

func testSyncRuntimeDoSpin() {
	syncRuntimeDoSpin()
	fmt.Println("ok")
}

//go:linkname syncRuntimeSemacquire sync.runtime_Semacquire
func syncRuntimeSemacquire(addr *uint32)

func testSyncRuntimeSemacquire() {
	x := uint32(1)
	syncRuntimeSemacquire(&x)
	fmt.Println(x)
}

//go:linkname syncRuntimeSemrelease sync.runtime_Semrelease
func syncRuntimeSemrelease(addr *uint32, handoff bool, skipframes int)

func testSyncRuntimeSemrelease() {
	x := uint32(1)
	syncRuntimeSemrelease(&x, false, 0)
	fmt.Println(x)
}

//go:linkname syncRuntimeRegisterPoolCleanup sync.runtime_registerPoolCleanup
func syncRuntimeRegisterPoolCleanup(cleanup func())

func testSyncRuntimeRegisterPoolCleanup() {
	var p sync.Pool
	p.Put(1)
	n := 0
	syncRuntimeRegisterPoolCleanup(func() { n++ })
	runtime.GC()
	fmt.Println(n > 0)
}

//go:linkname syncPoolCleanup sync.poolCleanup
func syncPoolCleanup()

func testSyncPoolCleanup() {
	syncPoolCleanup()
	fmt.Println("ok")
}

//go:linkname runtimePprofRuntimeCyclesPerSecond runtime/pprof.runtime_cyclesPerSecond
func runtimePprofRuntimeCyclesPerSecond() int64

func testRuntimePprofRuntimeCyclesPerSecond() {
	fmt.Println(runtimePprofRuntimeCyclesPerSecond() > 0)
}

//go:linkname runtimePprofReadProfile runtime/pprof.readProfile
func runtimePprofReadProfile() (data []uint64, tags []unsafe.Pointer, eof bool)

func testRuntimePprofReadProfile() {
	pprof.StartCPUProfile(io.Discard)
	pprof.StopCPUProfile()
	_, _, eof := runtimePprofReadProfile()
	fmt.Println(eof)
}

//go:linkname runtimePprofRuntimeSetProfLabel runtime/pprof.runtime_setProfLabel
func runtimePprofRuntimeSetProfLabel(labels unsafe.Pointer)

func testRuntimePprofRuntimeSetProfLabel() {
	runtimePprofRuntimeSetProfLabel(nil)
	fmt.Println("ok")
}

//go:linkname runtimePprofRuntimeGetProfLabel runtime/pprof.runtime_getProfLabel
func runtimePprofRuntimeGetProfLabel() unsafe.Pointer

func testRuntimePprofRuntimeGetProfLabel() {
	fmt.Println(runtimePprofRuntimeGetProfLabel() == nil)
}

//go:linkname runtimePprofRuntimeFrameStartLine runtime/pprof.runtime_FrameStartLine
func runtimePprofRuntimeFrameStartLine(f *runtime.Frame) int

func testRuntimePprofRuntimeFrameStartLine() {
	pc := make([]uintptr, 1)
	runtime.Callers(1, pc)
	f, _ := runtime.CallersFrames(pc).Next()
	fmt.Println(runtimePprofRuntimeFrameStartLine(&f) > 0)
}

//go:linkname runtimePprofRuntimeFrameSymbolName runtime/pprof.runtime_FrameSymbolName
func runtimePprofRuntimeFrameSymbolName(f *runtime.Frame) string

func testRuntimePprofRuntimeFrameSymbolName() {
	pc := make([]uintptr, 1)
	runtime.Callers(1, pc)
	f, _ := runtime.CallersFrames(pc).Next()
	fmt.Println(runtimePprofRuntimeFrameSymbolName(&f))
}

//go:linkname runtimePprofRuntimeExpandFinalInlineFrame runtime/pprof.runtime_expandFinalInlineFrame
func runtimePprofRuntimeExpandFinalInlineFrame(stk []uintptr) []uintptr

func testRuntimePprofRuntimeExpandFinalInlineFrame() {
	pc := make([]uintptr, 1)
	runtime.Callers(1, pc)
	fmt.Println(len(runtimePprofRuntimeExpandFinalInlineFrame(pc)) >= 1)
}

//go:linkname runtimeMemhash runtime.memhash
func runtimeMemhash(p unsafe.Pointer, h, s uintptr) uintptr

func testRuntimeMemhash() {
	a, b := []byte("hello"), []byte("hello")
	fmt.Println(runtimeMemhash(unsafe.Pointer(&a[0]), 0, 5) == runtimeMemhash(unsafe.Pointer(&b[0]), 0, 5))
}

//go:linkname runtimeStrhash runtime.strhash
func runtimeStrhash(p unsafe.Pointer, h uintptr) uintptr

func testRuntimeStrhash() {
	a, b := "hello", string([]byte("hello"))
	fmt.Println(runtimeStrhash(unsafe.Pointer(&a), 7) == runtimeStrhash(unsafe.Pointer(&b), 7))
}

//go:linkname runtimeNilinterhash runtime.nilinterhash
func runtimeNilinterhash(p unsafe.Pointer, h uintptr) uintptr

func testRuntimeNilinterhash() {
	var a, b, c any = "hello", string([]byte("hello")), 5
	fmt.Println(runtimeNilinterhash(unsafe.Pointer(&a), 7) == runtimeNilinterhash(unsafe.Pointer(&b), 7), runtimeNilinterhash(unsafe.Pointer(&a), 7) == runtimeNilinterhash(unsafe.Pointer(&c), 7))
}

type k struct {
	a int
	b string
}

//go:linkname runtimeTypehash runtime.typehash
func runtimeTypehash(t uintptr, p unsafe.Pointer, h uintptr) uintptr

func testRuntimeTypehash() {
	a, b, c := k{1, "x"}, k{1, string([]byte("x"))}, k{2, "x"}
	t := uintptr(typ(a))
	fmt.Println(runtimeTypehash(t, unsafe.Pointer(&a), 3) == runtimeTypehash(t, unsafe.Pointer(&b), 3), runtimeTypehash(t, unsafe.Pointer(&a), 3) == runtimeTypehash(t, unsafe.Pointer(&c), 3))
}

//go:linkname runtimeStringHash runtime.stringHash
func runtimeStringHash(s string, seed uintptr) uintptr

func testRuntimeStringHash() {
	fmt.Println(runtimeStringHash("hello", 1) == runtimeStringHash(string([]byte("hello")), 1), runtimeStringHash("a", 1) == runtimeStringHash("b", 1))
}

//go:linkname runtimeAtomicwb runtime.atomicwb
func runtimeAtomicwb(ptr *unsafe.Pointer, new unsafe.Pointer)

func testRuntimeAtomicwb() {
	x := 1
	var p unsafe.Pointer
	runtimeAtomicwb(&p, unsafe.Pointer(&x))
	fmt.Println("ok")
}

//go:linkname runtimeCputicks runtime.cputicks
func runtimeCputicks() int64

func testRuntimeCputicks() {
	a := runtimeCputicks()
	fmt.Println(runtimeCputicks() >= a)
}

//go:linkname runtimeIscgo runtime.iscgo
var runtimeIscgo bool

func testRuntimeIscgo() {
	x := runtimeIscgo
	fmt.Println(x == runtimeIscgo)
}

//go:linkname runtimeCgocall runtime.cgocall
func runtimeCgocall(fn uintptr, arg unsafe.Pointer) int32

func testRuntimeCgocall() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeCgocall(0, nil)
	}
}

//go:linkname runtimeCgoSetenv runtime._cgo_setenv
var runtimeCgoSetenv unsafe.Pointer

func testRuntimeCgoSetenv() {
	x := runtimeCgoSetenv
	fmt.Println((x == nil) == (runtimeCgoSetenv == nil))
}

//go:linkname runtimeCgoUnsetenv runtime._cgo_unsetenv
var runtimeCgoUnsetenv unsafe.Pointer

func testRuntimeCgoUnsetenv() {
	x := runtimeCgoUnsetenv
	fmt.Println((x == nil) == (runtimeCgoUnsetenv == nil))
}

//go:linkname runtimeGetitab runtime.getitab
func runtimeGetitab(inter, typ unsafe.Pointer, canfail bool) unsafe.Pointer

func testRuntimeGetitab() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeGetitab(nil, nil, false)
	}
}

//go:linkname runtimeConvT64 runtime.convT64
func runtimeConvT64(val uint64) unsafe.Pointer

func testRuntimeConvT64() {
	fmt.Println(*(*uint64)(runtimeConvT64(12345678901)))
}

//go:linkname runtimeConvTstring runtime.convTstring
func runtimeConvTstring(val string) unsafe.Pointer

func testRuntimeConvTstring() {
	fmt.Println(*(*string)(runtimeConvTstring("hey")))
}

//go:linkname runtimeConvTslice runtime.convTslice
func runtimeConvTslice(val []byte) unsafe.Pointer

func testRuntimeConvTslice() {
	fmt.Println(*(*[]byte)(runtimeConvTslice([]byte{1, 2})))
}

//go:linkname runtimeMallocgc runtime.mallocgc
func runtimeMallocgc(size uintptr, typ unsafe.Pointer, needzero bool) unsafe.Pointer

func testRuntimeMallocgc() {
	p := runtimeMallocgc(8, nil, true)
	s := unsafe.Slice((*byte)(p), 8)
	s[3] = 1
	fmt.Println(s)
}

//go:linkname runtimeNewarray runtime.newarray
func runtimeNewarray(typ unsafe.Pointer, n int) unsafe.Pointer

func testRuntimeNewarray() {
	s := unsafe.Slice((*string)(runtimeNewarray(typ(""), 2)), 2)
	s[1] = "q"
	fmt.Printf("%q\n", s)
}

//go:linkname runtimeTypedmemmove runtime.typedmemmove
func runtimeTypedmemmove(typ, dst, src unsafe.Pointer)

func testRuntimeTypedmemmove() {
	a, b := "x", "y"
	runtimeTypedmemmove(typ(a), unsafe.Pointer(&a), unsafe.Pointer(&b))
	fmt.Println(a, b)
}

//go:linkname runtimeTypedslicecopy runtime.typedslicecopy
func runtimeTypedslicecopy(typ unsafe.Pointer, dstPtr unsafe.Pointer, dstLen int, srcPtr unsafe.Pointer, srcLen int) int

func testRuntimeTypedslicecopy() {
	a, b := make([]string, 2), []string{"x", "y", "z"}
	n := runtimeTypedslicecopy(typ(""), unsafe.Pointer(&a[0]), 2, unsafe.Pointer(&b[0]), 3)
	fmt.Println(n, a)
}

//go:linkname runtimeThrow runtime.throw
func runtimeThrow(s string)

func testRuntimeThrow() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeThrow("x")
	}
}

//go:linkname runtimeGopark runtime.gopark
func runtimeGopark(unlockf func(uintptr, unsafe.Pointer) bool, lock unsafe.Pointer, reason uint8, traceReason uint8, traceskip int)

func testRuntimeGopark() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeGopark(nil, nil, 0, 0, 0)
	}
}

//go:linkname runtimeGoready runtime.goready
func runtimeGoready(gp uintptr, traceskip int)

func testRuntimeGoready() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeGoready(0, 0)
	}
}

//go:linkname runtimeWakep runtime.wakep
func runtimeWakep()

func testRuntimeWakep() {
	runtimeWakep()
	fmt.Println("ok")
}

//go:linkname runtimeGoyield runtime.goyield
func runtimeGoyield()

func testRuntimeGoyield() {
	runtimeGoyield()
	fmt.Println("ok")
}

//go:linkname runtimeEntersyscall runtime.entersyscall
func runtimeEntersyscall()

//go:linkname runtimeExitsyscall runtime.exitsyscall
func runtimeExitsyscall()

func testRuntimeEntersyscall() {
	runtimeEntersyscall()
	runtimeExitsyscall()
	fmt.Println("ok")
}

//go:linkname runtimeEntersyscallblock runtime.entersyscallblock
func runtimeEntersyscallblock()

func testRuntimeEntersyscallblock() {
	runtimeEntersyscallblock()
	runtimeExitsyscall()
	fmt.Println("ok")
}

//go:linkname runtimeProcPin runtime.procPin
func runtimeProcPin() int

//go:linkname runtimeProcUnpin runtime.procUnpin
func runtimeProcUnpin()

func testRuntimeProcPin() {
	a := runtimeProcPin()
	b := runtimeProcPin()
	runtimeProcUnpin()
	runtimeProcUnpin()
	fmt.Println(a == b, a >= 0)
}

//go:linkname runtimeCheaprand runtime.cheaprand
func runtimeCheaprand() uint32

func testRuntimeCheaprand() {
	a, n := runtimeCheaprand(), 0
	for range 50 {
		if runtimeCheaprand() != a {
			n++
		}
	}
	fmt.Println(n > 40)
}

//go:linkname runtimeCheaprand64 runtime.cheaprand64
func runtimeCheaprand64() int64

func testRuntimeCheaprand64() {
	a, n := runtimeCheaprand64(), 0
	for range 50 {
		if runtimeCheaprand64() != a {
			n++
		}
	}
	fmt.Println(n > 40)
}

//go:linkname runtimeCheaprandn runtime.cheaprandn
func runtimeCheaprandn(n uint32) uint32

func testRuntimeCheaprandn() {
	ok, seen := true, map[uint32]bool{}
	for range 1000 {
		v := runtimeCheaprandn(10)
		ok = ok && v < 10
		seen[v] = true
	}
	fmt.Println(ok, len(seen))
}

//go:linkname runtimeZeroVal runtime.zeroVal
var runtimeZeroVal [1024]byte

func testRuntimeZeroVal() {
	fmt.Println(len(runtimeZeroVal), runtimeZeroVal[5])
	p := unsafe.Pointer(&runtimeZeroVal[0])
	fmt.Println(*(*int64)(p))
}

//go:linkname runtimeGoarm runtime.goarm
var runtimeGoarm uint8

func testRuntimeGoarm() {
	fmt.Println(runtimeGoarm)
}

//go:linkname runtimeMakeslice runtime.makeslice
func runtimeMakeslice(et unsafe.Pointer, len, cap int) unsafe.Pointer

func testRuntimeMakeslice() {
	s := unsafe.Slice((*string)(runtimeMakeslice(typ(""), 1, 2)), 2)
	s[1] = "q"
	fmt.Printf("%q\n", s)
}

//go:linkname runtimeAdd runtime.add
func runtimeAdd(p unsafe.Pointer, x uintptr) unsafe.Pointer

func testRuntimeAdd() {
	a := [2]int32{1, 2}
	fmt.Println(*(*int32)(runtimeAdd(unsafe.Pointer(&a[0]), 4)))
}

//go:linkname runtimeMemclrNoHeapPointers runtime.memclrNoHeapPointers
func runtimeMemclrNoHeapPointers(ptr unsafe.Pointer, n uintptr)

func testRuntimeMemclrNoHeapPointers() {
	a := []byte{1, 2, 3}
	runtimeMemclrNoHeapPointers(unsafe.Pointer(&a[0]), 2)
	fmt.Println(a)
}

//go:linkname runtimeMemmove runtime.memmove
func runtimeMemmove(to, from unsafe.Pointer, n uintptr)

func testRuntimeMemmove() {
	a, b := []byte{1, 2, 3}, []byte{7, 8, 9}
	runtimeMemmove(unsafe.Pointer(&a[0]), unsafe.Pointer(&b[0]), 2)
	fmt.Println(a)
}

//go:linkname runtimeMemequal runtime.memequal
func runtimeMemequal(a, b unsafe.Pointer, size uintptr) bool

func testRuntimeMemequal() {
	a, b := []byte{1, 2, 3}, []byte{1, 2, 9}
	fmt.Println(runtimeMemequal(unsafe.Pointer(&a[0]), unsafe.Pointer(&b[0]), 2), runtimeMemequal(unsafe.Pointer(&a[0]), unsafe.Pointer(&b[0]), 3))
}

//go:linkname runtimeNoescape runtime.noescape
func runtimeNoescape(p unsafe.Pointer) unsafe.Pointer

func testRuntimeNoescape() {
	x := 5
	fmt.Println(*(*int)(runtimeNoescape(unsafe.Pointer(&x))))
}

//go:linkname runtimeProcyield runtime.procyield
func runtimeProcyield(cycles uint32)

func testRuntimeProcyield() {
	runtimeProcyield(30)
	fmt.Println("ok")
}

//go:linkname runtimeMorestackNoctxt runtime.morestack_noctxt
func runtimeMorestackNoctxt()

func testRuntimeMorestackNoctxt() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeMorestackNoctxt()
	}
}

//go:linkname runtimeGcWriteBarrier2 runtime.gcWriteBarrier2
func runtimeGcWriteBarrier2()

func testRuntimeGcWriteBarrier2() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		runtimeGcWriteBarrier2()
	}
}

//go:linkname runtimeFuncForPC runtime.FuncForPC
func runtimeFuncForPC(pc uintptr) *runtime.Func

func testRuntimeFuncForPC() {
	pc, _, _, _ := runtime.Caller(0)
	fmt.Println(runtimeFuncForPC(pc).Name())
}

//go:linkname runtimeCallers runtime.callers
func runtimeCallers(skip int, pcbuf []uintptr) int

func testRuntimeCallers() {
	pc := make([]uintptr, 8)
	n := runtimeCallers(0, pc)
	f, _ := runtime.CallersFrames(pc[:n]).Next()
	fmt.Println(n > 1, f.Function != "")
}

//go:linkname runtimeCallersRcaller1 runtime.callers
func runtimeCallersRcaller1(skip int, pc *uintptr, len, cap int) int

func testRuntimeCallersRcaller1() {
	var pc uintptr
	n := runtimeCallersRcaller1(0, &pc, 1, 1)
	fmt.Println(n, runtime.FuncForPC(pc) != nil)
}

func testRuntimeEntersyscallExitsys() {
	runtimeEntersyscall()
	runtimeExitsyscall()
	fmt.Println("ok")
}

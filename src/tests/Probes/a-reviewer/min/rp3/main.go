package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type block struct {
	name string
	pad  [5]byte
	data [300]byte
	n    int
}

type rec struct {
	b   []byte
	at  unsafe.Pointer
	off int
}

// churn makes garbage around what is kept and collects, so that what nothing holds still moves.
func churn(n int) {
	var keep [][]byte
	for i := 0; i < n; i++ {
		b := make([]byte, 500+i%300)
		if i%4 == 0 {
			keep = append(keep, b)
		}
	}
	runtime.GC()
	time.Sleep(2 * time.Millisecond)
	runtime.GC()
	runtime.GC()
	runtime.KeepAlive(keep)
}

var m63 = uintptr(63)

var sinkB []byte

// each maker returns the rounded pointer and where it is in b; nothing else of b's address is kept
func upConst(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func upVar(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + m63) &^ m63)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func upAndNot(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) & ^m63)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func down(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer(uintptr(unsafe.Pointer(&b[90])) &^ 31)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func throughAdd(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer((uintptr(unsafe.Add(unsafe.Pointer(&b[0]), 40)) + 15) &^ 15)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func thenAdd(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Add(unsafe.Pointer((uintptr(unsafe.Pointer(&b[0]))+63)&^63), 8)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func sliceData(b []byte) (unsafe.Pointer, int) {
	at := unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.SliceData(b))) + 127) &^ 127)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

func typed(b []byte) (unsafe.Pointer, int) {
	p := (*byte)(unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63))
	return unsafe.Pointer(p), int(uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(&b[0])))
}

func twice(b []byte) (unsafe.Pointer, int) {
	first := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 15) &^ 15)
	at := unsafe.Pointer((uintptr(first) + 17) &^ 31)
	return at, int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
}

// run makes n buffers with mk, collects, writes through the pointers, collects, and reads through the slices.
func run(name string, n int, mk func([]byte) (unsafe.Pointer, int)) string {
	recs := make([]rec, n)
	for i := range recs {
		b := make([]byte, 400+i%64)
		at, off := mk(b)
		recs[i] = rec{b, at, off}
		if i%16 == 0 {
			churn(8)
		}
	}
	churn(200)
	moved, wrong, unequal, missing := 0, 0, 0, 0
	seen := map[unsafe.Pointer]int{}
	for i, r := range recs {
		seen[r.at] = i
		if uintptr(unsafe.Pointer(&r.b[0]))+uintptr(r.off) != uintptr(r.at) {
			moved++
		}
		for k := 0; k < 64; k++ {
			*(*byte)(unsafe.Add(r.at, k)) = byte(i + k)
		}
	}
	churn(200)
	for i, r := range recs {
		for k := 0; k < 64; k++ {
			if r.b[r.off+k] != byte(i+k) {
				wrong++
				break
			}
		}
		r.b[r.off] = 201
		if *(*byte)(r.at) != 201 {
			wrong++
		}
		if r.at != unsafe.Pointer(&r.b[r.off]) {
			unequal++
		}
		if j, ok := seen[unsafe.Pointer(&r.b[r.off])]; !ok || j != i {
			missing++
		}
	}
	return fmt.Sprint(name, " moved=", moved, " wrong=", wrong, " unequal=", unequal, " missing=", missing, " keys=", len(seen))
}

func main() {
	makers := []struct {
		name string
		mk   func([]byte) (unsafe.Pointer, int)
	}{{"constant up", upConst}, {"variable up", upVar}, {"and not", upAndNot}, {"down", down}, {"through Add", throughAdd}, {"then Add", thenAdd}, {"SliceData", sliceData}, {"typed", typed}, {"twice", twice}}
	for _, m := range makers {
		fmt.Println(run(m.name, 120, m.mk))
	}

	// several goroutines, each maker at once
	var wg sync.WaitGroup
	out := make([]string, len(makers))
	for g, m := range makers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[g] = run(m.name, 60, m.mk)
		}()
	}
	wg.Wait()
	for _, s := range out {
		fmt.Println("goroutine:", s)
	}

	// an array in a struct on the heap: only the rounded pointer is kept
	var blocks []*block
	var ats []unsafe.Pointer
	var offs []int
	for i := 0; i < 100; i++ {
		bl := &block{name: fmt.Sprint("b", i), n: i}
		at := unsafe.Pointer((uintptr(unsafe.Pointer(&bl.data[1])) + 31) &^ 31)
		blocks, ats, offs = append(blocks, bl), append(ats, at), append(offs, int(uintptr(at)-uintptr(unsafe.Pointer(&bl.data[0]))))
		if i%10 == 0 {
			churn(8)
		}
	}
	churn(200)
	for i, at := range ats {
		*(*uint32)(at) = uint32(0xA0000000 + i)
	}
	churn(200)
	wrong := 0
	for i, bl := range blocks {
		o := offs[i]
		got := uint32(bl.data[o]) | uint32(bl.data[o+1])<<8 | uint32(bl.data[o+2])<<16 | uint32(bl.data[o+3])<<24
		if got != uint32(0xA0000000+i) || bl.n != i || bl.name != fmt.Sprint("b", i) || ats[i] != unsafe.Pointer(&bl.data[o]) {
			wrong++
		}
	}
	fmt.Println("array in a struct wrong", wrong)

	// only the rounded pointers keep their buffers
	var only []unsafe.Pointer
	for i := 0; i < 100; i++ {
		b := make([]byte, 300)
		for k := range b {
			b[k] = byte(i)
		}
		only = append(only, unsafe.Pointer((uintptr(unsafe.Pointer(&b[0]))+63)&^63))
	}
	churn(300)
	wrong = 0
	for i, p := range only {
		for _, x := range unsafe.Slice((*byte)(p), 200) {
			if x != byte(i) {
				wrong++
				break
			}
		}
	}
	fmt.Println("only pointers wrong", wrong)

	// a string's bytes, made at run time
	var strs []string
	var sps []unsafe.Pointer
	var sos []int
	for i := 0; i < 100; i++ {
		s := strings.Repeat(string(rune('a'+i%26)), 100) + fmt.Sprint(i)
		sp := unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.StringData(s))) + 15) &^ 15)
		strs, sps, sos = append(strs, s), append(sps, sp), append(sos, int(uintptr(sp)-uintptr(unsafe.Pointer(unsafe.StringData(s)))))
	}
	churn(300)
	wrong = 0
	for i, sp := range sps {
		if unsafe.String((*byte)(sp), 20) != strs[i][sos[i]:sos[i]+20] || *(*byte)(sp) != byte('a'+i%26) {
			wrong++
		}
	}
	fmt.Println("strings wrong", wrong)

	// a view of an array from the middle of an array
	func() {
		defer func() {
			if e := recover(); e != nil {
				fmt.Println("array view PANIC", strings.SplitN(fmt.Sprint(e), ",", 2)[0])
			}
		}()
		a := [4]int{1, 2, 3, 4}
		byAdd := (*[2]int)(unsafe.Add(unsafe.Pointer(&a[1]), 8))
		fmt.Println("array view by Add", *byAdd, byAdd[1], byAdd == (*[2]int)(a[2:]))
		byRound := (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[1])) + 9) &^ 7))
		fmt.Println("array view by rounding", *byRound, byRound[1], byRound == (*[2]int)(a[2:]), byRound == byAdd)
	}()

	// memory that is not Go's: the number is the place
	func() {
		defer func() {
			if e := recover(); e != nil {
				fmt.Println("native PANIC", e)
			}
		}()
		k32 := syscall.NewLazyDLL("kernel32.dll")
		heap, _, _ := k32.NewProc("GetProcessHeap").Call()
		raw, _, _ := k32.NewProc("HeapAlloc").Call(heap, 8, 4096)
		p := unsafe.Pointer(raw)
		at := unsafe.Pointer((uintptr(p) + 255) &^ 255)
		dn := unsafe.Pointer(uintptr(unsafe.Add(at, 100)) &^ 255)
		*(*uint64)(at) = 0x1122334455667788
		churn(50)
		off := uintptr(at) - uintptr(p)
		fmt.Println("native", raw != 0, off < 256, uintptr(at)&255 == 0, at == dn, *(*uint64)(dn) == 0x1122334455667788, *(*byte)(unsafe.Add(p, off)) == 0x88, len(map[unsafe.Pointer]bool{at: true, dn: true, unsafe.Add(p, off): true}))
		k32.NewProc("HeapFree").Call(heap, 0, raw)
	}()

	// past the end: a number, not the buffer
	b := make([]byte, 64)
	sinkB = b
	end := unsafe.Pointer((uintptr(unsafe.Pointer(&b[63])) + 64) &^ 63)
	churn(100)
	fmt.Println("past the end", uintptr(end)-uintptr(unsafe.Pointer(&b[0])) >= 64, uintptr(end)-uintptr(unsafe.Pointer(&b[0])) < 128, uintptr(end)&63 == 0, end != unsafe.Pointer(&b[0]), end != unsafe.Pointer(&b[63]), len(sinkB))
}

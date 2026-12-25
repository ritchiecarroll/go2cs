// The runtime functions that modules pull by name: what mallocgc gives back, memhash within a process, nanotime.
package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

//go:linkname mallocgc runtime.mallocgc
func mallocgc(size uintptr, typ unsafe.Pointer, needzero bool) unsafe.Pointer

//go:noescape
//go:linkname memhash runtime.memhash
func memhash(p unsafe.Pointer, h, s uintptr) uintptr

//go:linkname strhash runtime.strhash
func strhash(p unsafe.Pointer, h uintptr) uintptr

//go:linkname nanotime runtime.nanotime
func nanotime() int64

//go:linkname cputicks runtime.cputicks
func cputicks() int64

//go:linkname memmove runtime.memmove
func memmove(to, from unsafe.Pointer, n uintptr)

//go:linkname memclrNoHeapPointers runtime.memclrNoHeapPointers
func memclrNoHeapPointers(p unsafe.Pointer, n uintptr)

const maxArrayLen = 1<<50 - 1

// rawNew is pebble's rawalloc.New.
func rawNew(len, cap int) []byte {
	ptr := mallocgc(uintptr(cap), nil, false)
	return (*[maxArrayLen]byte)(ptr)[:len:cap]
}

func zeroed(n int) []byte {
	return unsafe.Slice((*byte)(mallocgc(uintptr(n), nil, true)), n)
}

func hashBytes(b []byte, seed uintptr) uintptr {
	if len(b) == 0 {
		return memhash(nil, seed, 0)
	}
	return memhash(unsafe.Pointer(&b[0]), seed, uintptr(len(b)))
}

var sink [][]byte

func churn(rounds int) {
	for r := range rounds {
		for i := range 64 {
			g := make([]byte, 1<<14+i)
			for j := range g {
				g[j] = 0xFF
			}
			sink = append(sink, g)
		}
		if r%2 == 0 {
			sink = nil
		}
		runtime.GC()
	}
	sink = nil
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	r := ""
	for _, n := range []int{1, 7, 8, 16, 24, 100, 4096, 65536, 1 << 20} {
		bad := 0
		for round := range 20 {
			b := zeroed(n)
			for _, v := range b {
				if v != 0 {
					bad++
				}
			}
			for i := range b {
				b[i] = 0xAA
			}
			if round%5 == 4 {
				runtime.GC()
			}
		}
		b := zeroed(n)
		r += fmt.Sprint(n, ":", len(b), cap(b), bad, " ")
	}
	return r
}

func u0002() string {
	bufs := make([][]byte, 3000)
	for i := range bufs {
		bufs[i] = rawNew(48+i%32, 48+i%32)
		for j := range bufs[i] {
			bufs[i][j] = byte(i + j)
		}
	}
	churn(30)
	bad := 0
	for i, b := range bufs {
		if len(b) != 48+i%32 {
			bad++
		}
		for j := range b {
			if b[j] != byte(i+j) {
				bad++
				break
			}
		}
	}
	return fmt.Sprint("slices kept ", len(bufs), " bad ", bad)
}

func u0003() string {
	ptrs := make([]unsafe.Pointer, 3000)
	for i := range ptrs {
		ptrs[i] = mallocgc(32, nil, true)
		*(*uint64)(ptrs[i]) = uint64(i) * 0x9E3779B97F4A7C15
		*(*uint64)(unsafe.Add(ptrs[i], 24)) = ^uint64(i)
	}
	churn(30)
	bad := 0
	for i, p := range ptrs {
		if *(*uint64)(p) != uint64(i)*0x9E3779B97F4A7C15 || *(*uint64)(unsafe.Add(p, 24)) != ^uint64(i) || *(*uint64)(unsafe.Add(p, 8)) != 0 {
			bad++
		}
	}
	return fmt.Sprint("pointers kept ", len(ptrs), " bad ", bad)
}

func u0004() string {
	r := ""
	for _, n := range []int{8, 16, 64, 256, 4096, 1 << 16} {
		p := mallocgc(uintptr(n), nil, true)
		a := uintptr(p)
		s := unsafe.Slice((*byte)(p), n)
		*(*byte)(unsafe.Add(p, n-1)) = 77
		churn(4)
		s2 := unsafe.Slice((*byte)(p), n)
		s2[0] = 11
		r += fmt.Sprint(n, ":", uintptr(p) == a, uintptr(unsafe.Pointer(&s[0])) == a, a%8, s[n-1], s[0], uintptr(unsafe.Pointer(&s2[n-1]))-a == uintptr(n-1), " ")
	}
	return r
}

func u0005() string {
	p, q := mallocgc(0, nil, true), mallocgc(0, nil, false)
	b := rawNew(0, 0)
	b = append(b, 1, 2, 3)
	c := unsafe.Slice((*byte)(p), 0)
	return fmt.Sprint(p != nil, p == q, len(b), cap(b) >= 3, b, len(c), cap(c))
}

func u0006() string {
	a := []byte("a key of the cache, long enough to pass every short path of the hash: 0123456789abcdef0123456789abcdef")
	r := ""
	for _, n := range []int{0, 1, 3, 4, 8, 9, 16, 17, 32, 33, 64, 65, len(a)} {
		k := a[:n]
		c := append(make([]byte, 0, n+5), k...)
		h1 := hashBytes(k, 7)
		churn(1)
		d := append([]byte{}, k...)
		r += fmt.Sprint(n, ":", h1 == hashBytes(c, 7), h1 == hashBytes(d, 7), h1 == hashBytes(k, 7), n == 0 || h1 != hashBytes(k, 8), " ")
	}
	s := string(a[:20])
	t := string(a[:10]) + string(a[10:20])
	return r + fmt.Sprint(strhash(unsafe.Pointer(&s), 3) == strhash(unsafe.Pointer(&t), 3), strhash(unsafe.Pointer(&s), 3) == hashBytes(a[:20], 3), strhash(unsafe.Pointer(&s), 3) != strhash(unsafe.Pointer(&s), 4))
}

func u0007() string {
	seen := map[uintptr]bool{}
	var low [256]int
	zero := make([]byte, 64)
	lens := map[uintptr]bool{}
	for n := range 64 {
		lens[hashBytes(zero[:n+1], 1)] = true
	}
	for i := range 100000 {
		k := []byte(fmt.Sprint("key", i))
		h := hashBytes(k, 0)
		seen[h] = true
		low[h&255]++
	}
	lo, hi := 1<<30, 0
	for _, c := range low {
		lo, hi = min(lo, c), max(hi, c)
	}
	fmt.Fprintln(os.Stderr, "hash of one key, to compare between processes:", hashBytes([]byte("one key"), 0))
	return fmt.Sprint("distinct ", len(seen), " lengths ", len(lens), " low byte spread ok ", lo > 280 && hi < 500, " wide ", unsafe.Sizeof(uintptr(0)))
}

func u0008() string {
	back, prev := 0, nanotime()
	first := prev
	for range 1000000 {
		now := nanotime()
		if now < prev {
			back++
		}
		prev = now
	}
	t0, n0 := time.Now(), nanotime()
	time.Sleep(40 * time.Millisecond)
	dn, dt := time.Duration(nanotime()-n0), time.Since(t0)
	diff := dn - dt
	if diff < 0 {
		diff = -diff
	}
	var wg sync.WaitGroup
	backs := make([]int, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := nanotime()
			for range 200000 {
				n := nanotime()
				if n < p {
					backs[g]++
				}
				p = n
			}
		}()
	}
	wg.Wait()
	c0 := cputicks()
	time.Sleep(5 * time.Millisecond)
	return fmt.Sprint("back ", back, backs, " positive ", first > 0, " advanced ", prev > first, " sleep ", dn >= 40*time.Millisecond, dn < 5*time.Second, " near time.Since ", diff < 20*time.Millisecond, " ticks ", cputicks() > c0)
}

func u0009() string {
	b := zeroed(16)
	for i := range b {
		b[i] = byte(i)
	}
	memmove(unsafe.Pointer(&b[2]), unsafe.Pointer(&b[0]), 8)
	r := fmt.Sprint(b)
	memmove(unsafe.Pointer(&b[0]), unsafe.Pointer(&b[4]), 8)
	r += fmt.Sprint(b)
	memmove(nil, nil, 0)
	memmove(unsafe.Pointer(&b[0]), unsafe.Pointer(&b[0]), 16)
	memclrNoHeapPointers(unsafe.Pointer(&b[3]), 5)
	memclrNoHeapPointers(nil, 0)
	src := []byte("from a Go slice")
	dst := rawNew(len(src), 32)
	memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), uintptr(len(src)))
	return r + fmt.Sprint(b, string(dst), len(dst), cap(dst))
}

func u0010() string {
	var wg sync.WaitGroup
	bad := make([]int, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mine := make([][]byte, 1500)
			for i := range mine {
				mine[i] = rawNew(8+i%100, 8+i%100)
				for j := range mine[i] {
					mine[i][j] = byte(g*31 + i + j)
				}
				if i%500 == 0 {
					runtime.GC()
				}
			}
			for i, b := range mine {
				for j := range b {
					if b[j] != byte(g*31+i+j) {
						bad[g]++
						break
					}
				}
			}
		}()
	}
	wg.Wait()
	return fmt.Sprint("goroutines bad ", bad)
}

func u0011() string {
	b := rawNew(4, 4)
	copy(b, "abcd")
	c := append(b, 'e')
	c[0] = 'X'
	d := rawNew(2, 8)
	copy(d, "pq")
	e := append(d, 'r')
	e[0] = 'Y'
	f := d[:3]
	g := rawNew(3, 16)[1:2:5]
	return fmt.Sprint(string(b), string(c), string(d), string(e), string(f), len(g), cap(g), cap(c) >= 5)
}

func u0012() string {
	total := 0
	for i := range 40 {
		b := rawNew(32<<20, 32<<20)
		b[0], b[len(b)-1] = byte(i), byte(i+1)
		total += int(b[0]) + int(b[len(b)-1]) + int(b[len(b)/2])
	}
	return fmt.Sprint("large ", total)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
}

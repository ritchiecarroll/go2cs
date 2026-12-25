package main

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"
)

type page struct {
	id    uint64
	flags uint16
	count uint16
	over  uint32
}

type elem struct{ flags, pos, ksize, vsize uint32 }

type rec struct {
	a uint32
	b uint16
	c uint8
}

type named struct {
	id   uint32
	name [4]byte
}

type file struct {
	n   int
	buf [64]byte
}

const big = 1 << 28

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func view(p unsafe.Pointer, off uintptr, i, j int) []byte {
	return (*[big]byte)(unsafe.Add(p, off))[i:j:j]
}

func bytesOf(s []uint64) (out []byte) {
	for _, v := range s {
		for k := 0; k < 8; k++ {
			out = append(out, byte(v>>(8*k)))
		}
	}
	return
}

func main() {
	try("elem i", func() {
		buf := make([]byte, 128)
		p := (*page)(unsafe.Pointer(&buf[40]))
		p.id, p.count = 7, 3
		n := copy(view(unsafe.Pointer(p), 16, 0, 3), "abc")
		n += copy(view(unsafe.Pointer(p), 16, 3, 6), "def")
		fmt.Println("elem i", n, buf[36:64], p.id, p.count)
	})
	try("uint64", func() {
		buf := make([]uint64, 8)
		p := (*page)(unsafe.Pointer(&buf[2]))
		copy(view(unsafe.Pointer(p), 3, 0, 10), "0123456789")
		w := (*[big]uint16)(unsafe.Add(unsafe.Pointer(p), 24))[:4:4]
		w[3] = 0xbeef
		q := (*[big]uint64)(unsafe.Add(unsafe.Pointer(p), 32))[:2]
		q[1] = 42
		fmt.Println("uint64", buf, bytesOf(buf[2:4]))
		fmt.Println("uint64 same", &q[0] == &buf[6], unsafe.Pointer(&q[1]) == unsafe.Pointer(&buf[7]))
	})
	try("structs", func() {
		buf := make([]rec, 4)
		p := (*page)(unsafe.Pointer(&buf[1]))
		b := view(unsafe.Pointer(p), 0, 0, 16)
		b[0], b[4], b[6], b[8], b[13] = 1, 2, 3, 4, 5
		r := (*[big]rec)(unsafe.Add(unsafe.Pointer(p), 8))[:2:2]
		r[1].c = 9
		fmt.Println("structs", buf)
	})
	try("named", func() {
		buf := make([]named, 3)
		b := (*[big]byte)(unsafe.Pointer(&buf[1]))[:8:8]
		b[0], b[5] = 6, 'x'
		fmt.Println("named", buf[0].id, buf[1].id, buf[1].name[0], buf[1].name[1], buf[2].id)
	})
	try("exact end", func() {
		buf := make([]byte, 48)
		p := (*page)(unsafe.Pointer(&buf[0]))
		v := view(unsafe.Pointer(p), 16, 0, 32)
		v[31] = 1
		z := view(unsafe.Pointer(p), 47, 0, 1)
		z[0]++
		e := view(unsafe.Pointer(p), 32, 16, 16)
		fmt.Println("exact end", len(v), cap(v), buf[47], len(e), cap(e))
	})
	try("slice of slice", func() {
		all := make([]byte, 64)
		buf := all[8:24:24]
		p := (*page)(unsafe.Pointer(&buf[4]))
		copy(view(unsafe.Pointer(p), 0, 0, 20), "past the slice, not")
		fmt.Println("slice of slice", string(all[12:31]), all[31], len(buf))
	})
	try("moved by append", func() {
		buf := make([]byte, 32)
		p := (*page)(unsafe.Pointer(&buf[0]))
		v := view(unsafe.Pointer(p), 16, 0, 4)
		old := buf
		buf = append(buf, 1)
		copy(v, "old!")
		copy(view(unsafe.Pointer(p), 20, 0, 4), "too!")
		p = (*page)(unsafe.Pointer(&buf[0]))
		copy(view(unsafe.Pointer(p), 16, 0, 4), "new!")
		fmt.Println("moved by append", string(old[16:24]), string(buf[16:20]), buf[20:24])
	})
	try("append in view", func() {
		buf := make([]byte, 32)
		p := (*page)(unsafe.Pointer(&buf[0]))
		v := (*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:0:8]
		v = append(v, "abcd"...)
		w := append(v[:8:8], 'z')
		w[0] = '!'
		fmt.Println("append in view", string(buf[16:20]), len(w), string(w[:1]))
	})
	try("gc", func() {
		buf := make([]byte, 4096)
		p := (*page)(unsafe.Pointer(&buf[0]))
		keep := [][]byte{}
		for i := 0; i < 200; i++ {
			keep = append(keep, make([]byte, 1000+i))
			if i%20 == 0 {
				runtime.GC()
			}
			v := view(unsafe.Pointer(p), uintptr(16+i*8), 0, 8)
			keep = append(keep[1:], make([]byte, 5000))
			runtime.GC()
			copy(v, fmt.Sprintf("%08d", i))
		}
		bad := 0
		for i := 0; i < 200; i++ {
			if string(buf[16+i*8:24+i*8]) != fmt.Sprintf("%08d", i) {
				bad++
			}
		}
		fmt.Println("gc bad", bad)
	})
	try("view alone", func() {
		mk := func() []byte {
			buf := make([]byte, 256)
			for i := range buf {
				buf[i] = byte(i)
			}
			return view(unsafe.Pointer((*page)(unsafe.Pointer(&buf[3]))), 10, 0, 100)
		}
		var vs [][]byte
		for i := 0; i < 50; i++ {
			vs = append(vs, mk())
		}
		for i := 0; i < 5; i++ {
			runtime.GC()
			_ = make([]byte, 1<<20)
		}
		sum := 0
		for _, v := range vs {
			for _, b := range v {
				sum += int(b)
			}
		}
		fmt.Println("view alone", sum)
	})
	try("goroutines", func() {
		buf := make([]byte, 64*1024)
		p := (*page)(unsafe.Pointer(&buf[0]))
		var wg sync.WaitGroup
		for g := 0; g < 2; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 4000; i++ {
					if i%2 == g {
						v := view(unsafe.Pointer(p), uintptr(16+i*8), 0, 8)
						for k := range v {
							v[k] = byte(i + k)
						}
						if i%500 == 0 {
							runtime.GC()
						}
					}
				}
			}()
		}
		wg.Wait()
		bad := 0
		for i := 0; i < 4000; i++ {
			for k := 0; k < 8; k++ {
				if buf[16+i*8+k] != byte(i+k) {
					bad++
				}
			}
		}
		fmt.Println("goroutines bad", bad)
	})
	try("bbolt", func() {
		buf := make([]byte, 256)
		p := (*page)(unsafe.Pointer(&buf[0]))
		p.count = 3
		items := []string{"k1=one", "key2=second", "k=3"}
		es := (*[big / 16]elem)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(*p)))[:3:3]
		off := unsafe.Sizeof(*p) + 3*unsafe.Sizeof(elem{})
		for i, it := range items {
			e := &es[i]
			b := (*[big]byte)(unsafe.Add(unsafe.Pointer(p), off))[:len(it):len(it)]
			e.pos = uint32(uintptr(unsafe.Pointer(&b[0])) - uintptr(unsafe.Pointer(e)))
			e.ksize = uint32(len(it))
			copy(b, it)
			off += uintptr(len(it))
		}
		for i := 0; i < int(p.count); i++ {
			e := (*elem)(unsafe.Add(unsafe.Pointer(p), 16+i*16))
			k := (*[big]byte)(unsafe.Add(unsafe.Pointer(e), e.pos))[:e.ksize:e.ksize]
			fmt.Println("bbolt", e.pos, e.ksize, string(k))
		}
		fmt.Println("bbolt raw", string(buf[64:64+20]))
	})
	try("overlap", func() {
		buf := []byte("................0123456789abcdef")
		p := (*page)(unsafe.Pointer(&buf[0]))
		v := view(unsafe.Pointer(p), 16, 0, 16)
		copy(v[2:], buf[16:28])
		fmt.Println("overlap", string(buf[16:]))
		copy(buf[16:], v[4:])
		fmt.Println("overlap", string(buf[16:]))
	})
	try("array", func() {
		var arr [64]byte
		p := (*page)(unsafe.Pointer(&arr[0]))
		copy(view(unsafe.Pointer(p), 16, 0, 5), "array")
		f := &file{n: 1}
		q := (*page)(unsafe.Pointer(&f.buf[8]))
		q.id = 5
		copy(view(unsafe.Pointer(q), 16, 0, 5), "field")
		fmt.Println("array", string(arr[16:21]), string(f.buf[24:29]), f.buf[8], f.n)
	})
	try("store load", func() {
		buf := make([]byte, 64)
		p := (*page)(unsafe.Pointer(&buf[0]))
		*(*[4]byte)(unsafe.Add(unsafe.Pointer(p), 20)) = [4]byte{1, 2, 3, 4}
		x := *(*[2]uint16)(unsafe.Add(unsafe.Pointer(p), 20))
		(*[big]byte)(unsafe.Add(unsafe.Pointer(p), 24))[3] = 9
		*(*uint32)(unsafe.Add(unsafe.Pointer(p), 32)) = 0x01020304
		s := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(p), 40)), 4)
		s[2] = 8
		fmt.Println("store load", buf[16:48], x)
	})
	try("back and forth", func() {
		buf := make([]uint32, 16)
		b := (*page)(unsafe.Pointer(&buf[0]))
		h := (*elem)(unsafe.Add(unsafe.Pointer(b), 16))
		h.vsize = 77
		r := (*rec)(unsafe.Add(unsafe.Pointer(h), 16))
		r.b = 5
		v := view(unsafe.Add(unsafe.Pointer(r), -16), 0, 0, 24)
		v[0] = 1
		fmt.Println("back and forth", buf, v)
	})
}

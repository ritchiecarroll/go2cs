package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

type page struct {
	id    uint64
	flags uint16
	count uint16
	over  uint32
}

type ref struct {
	n uint64
	s string
}

const (
	big  = 1 << 28
	wide = 0xFFFFFFFFFFFF
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

type raw []byte

type holder struct{ p *page }

func (r raw) page(n int) *page { return (*page)(unsafe.Pointer(&r[n*32])) }

func (p *page) data(n int) []byte { return (*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:n:n] }

func v32(b []byte) uint32 { return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24 }

func main() {
	try("wide over a slice", func() {
		buf := make([]byte, 8192)
		data := (*[wide]byte)(unsafe.Pointer(&buf[0]))
		p := (*page)(unsafe.Pointer(&data[4096]))
		p.id = 3
		copy((*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:4:4], "wide")
		data[5000] = 7
		x := &data[5001]
		*x = 8
		s := data[4096:5002]
		s[1] = 9
		fmt.Println("wide over a slice", buf[4096:4116], buf[5000:5002], len(s), len(data))
	})
	try("mmap", func() {
		name := filepath.Join(os.TempDir(), "views2.map")
		f, err := os.Create(name)
		if err != nil {
			fmt.Println(err)
			return
		}
		defer os.Remove(name)
		f.Truncate(16384)
		m, err := syscall.Mmap(int(f.Fd()), 0, 16384, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
		if err != nil {
			fmt.Println(err)
			return
		}
		data := (*[wide]byte)(unsafe.Pointer(&m[0]))
		for i := 0; i < 4; i++ {
			p := (*page)(unsafe.Pointer(&data[uint64(i)*4096]))
			p.id = uint64(i)
			copy((*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:6:6], fmt.Sprintf("page %d", i))
			if i == 2 {
				runtime.GC()
			}
		}
		last := &data[16383]
		*last = 'z'
		b := make([]byte, 16384)
		f.ReadAt(b, 0)
		fmt.Println("mmap", b[4096], string(b[16:22]), string(b[3*4096+16:3*4096+22]), b[16383], m[2*4096+21])
		s := data[4096+16 : 4096+22]
		s[5] = '!'
		fmt.Println("mmap slice", string(s), m[4096+21])
		try("mmap read", func() { fmt.Println("mmap read", data[16383]) })
		try("mmap write", func() { data[16382] = 4; fmt.Println("mmap write", m[16382]) })
		try("mmap index", func() {
			i := wide - 1
			i += 1
			_ = &data[i]
		})
		syscall.Munmap(m)
		f.Close()
	})
	try("other elements", func() {
		buf := make([]byte, 64)
		p := (*page)(unsafe.Pointer(&buf[0]))
		f := (*[big / 8]float64)(unsafe.Add(unsafe.Pointer(p), 16))[:2:2]
		f[1] = 1.5
		b := (*[big]bool)(unsafe.Add(unsafe.Pointer(p), 40))[:4:4]
		b[2] = true
		s := unsafe.String(&buf[30], 2)
		fmt.Println("other elements", buf[16:48], len(s))
	})
	try("odd room", func() {
		buf := make([]byte, 21)
		p := (*page)(unsafe.Pointer(&buf[0]))
		w := (*[big]uint16)(unsafe.Add(unsafe.Pointer(p), 16))[:2:2]
		w[1] = 0x0102
		fmt.Println("odd room", buf[16:])
	})
	try("range", func() {
		buf := make([]uint32, 12)
		p := (*page)(unsafe.Pointer(&buf[1]))
		v := (*[big]uint32)(unsafe.Add(unsafe.Pointer(p), 16))[:4:4]
		for i := range v {
			v[i] = uint32(i + 1)
		}
		for i, x := range v {
			q := &v[i]
			*q += x
		}
		clear(v[3:])
		fmt.Println("range", buf, v)
	})
	try("uintptr", func() {
		buf := make([]byte, 96)
		p := (*page)(unsafe.Pointer(&buf[0]))
		copy((*[big]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 16))[:3:3], "abc")
		q := (*page)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 32))
		q.id = 1
		copy((*[big]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(q)) + 16))[2:5:5], "def")
		u := uintptr(unsafe.Pointer(&buf[0]))
		copy((*[big]byte)(unsafe.Pointer(u + 64))[:3:3], "ghi")
		runtime.KeepAlive(buf)
		fmt.Println("uintptr", string(buf[16:19]), string(buf[50:53]), string(buf[64:67]), buf[32])
	})
	try("field", func() {
		buf := make([]byte, 64)
		p := (*page)(unsafe.Pointer(&buf[8]))
		copy((*[big]byte)(unsafe.Pointer(&p.over))[:8:8], "over+aft")
		v := (*[big]uint16)(unsafe.Pointer(&p.flags))[:4:4]
		v[1] = 0x3030
		fmt.Println("field", string(buf[18:28]), p.count, p.over == v32(buf[20:]))
	})
	try("read", func() {
		buf := []byte("0123456789abcdefghijklmnopqrstuv")
		p := (*page)(unsafe.Pointer(&buf[0]))
		out := make([]byte, 6)
		n := copy(out, (*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:])
		x := (*[big]byte)(unsafe.Add(unsafe.Pointer(p), 20))[3]
		y := *(*[4]byte)(unsafe.Add(unsafe.Pointer(p), 24))
		fmt.Println("read", n, string(out), x, y, string((*[big]byte)(unsafe.Pointer(p))[10:14]))
	})
	try("named slice", func() {
		buf := make(raw, 64)
		p := buf.page(1)
		copy(p.data(4), "data")
		var h holder
		h.p = p
		var a any = h
		copy(a.(holder).p.data(8)[4:], "more")
		fmt.Println("named slice", string(buf[48:56]))
	})
	try("pool", func() {
		pool := sync.Pool{New: func() any { b := make([]byte, 64); return &b }}
		bad := 0
		for i := 0; i < 300; i++ {
			b := pool.Get().(*[]byte)
			p := (*page)(unsafe.Pointer(&(*b)[0]))
			p.id = uint64(i)
			copy(p.data(8), fmt.Sprintf("%08d", i))
			if i%50 == 0 {
				runtime.GC()
			}
			if string((*b)[16:24]) != fmt.Sprintf("%08d", i) || (*b)[0] != byte(i) {
				bad++
			}
			pool.Put(b)
		}
		fmt.Println("pool bad", bad)
	})
	try("two at once", func() {
		buf := make([]byte, 8+16*2000)
		p := (*page)(unsafe.Pointer(&buf[8]))
		done := make(chan int)
		for g := 0; g < 2; g++ {
			go func() {
				bad := 0
				for i := 1; i < 1000; i++ {
					v := (*[big / 16]page)(unsafe.Pointer(p))[i : i+1 : i+1]
					w := (*[big]byte)(unsafe.Add(unsafe.Pointer(p), i*16+8+g))[:1:1]
					w[0] = byte(i + g)
					if g == 0 && i%100 == 0 {
						runtime.GC()
					}
					if w[0] != byte(i+g) || len(v) != 1 {
						bad++
					}
				}
				done <- bad
			}()
		}
		bad := <-done + <-done
		for i := 1; i < 1000; i++ {
			if buf[8+i*16+8] != byte(i) || buf[8+i*16+9] != byte(i+1) {
				bad++
			}
		}
		fmt.Println("two at once bad", bad)
	})
	try("array elements", func() {
		buf := make([]byte, 64)
		p := (*page)(unsafe.Pointer(&buf[0]))
		v := (*[big / 4][4]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:3:3]
		v[1] = [4]byte{1, 2, 3, 4}
		v[2][1] = 5
		fmt.Println("array elements", buf[16:28], v)
	})
	if len(os.Args) > 1 { // past the storage: Go reads or writes other memory, go2cs refuses by name
		try("one past", func() {
			buf := make([]byte, 32)
			p := (*page)(unsafe.Pointer(&buf[0]))
			v := (*[big]byte)(unsafe.Add(unsafe.Pointer(p), 16))[:17:17]
			v[16] = 1
			fmt.Println("one past: written", len(v))
		})
		try("copy one past", func() {
			buf := make([]byte, 32)
			p := (*page)(unsafe.Pointer(&buf[8]))
			n := copy((*[big]byte)(unsafe.Add(unsafe.Pointer(p), 20))[:], "12345")
			fmt.Println("copy one past: written", n, buf)
		})
		try("references", func() {
			buf := make([]ref, 2)
			p := (*page)(unsafe.Pointer(&buf[0]))
			v := (*[big]byte)(unsafe.Pointer(p))[:8:8]
			v[0] = 5
			fmt.Println("references", buf[0].n)
		})
		try("references element", func() {
			buf := make([]ref, 2)
			v := (*[big]byte)(unsafe.Pointer(&buf[1]))[:8:8]
			v[0] = 5
			fmt.Println("references element", buf[1].n)
		})
	}
}

// Views of a byte slice through a pointer to a struct: the shapes a page store uses (bbolt's page.go and unsafe.go).
// One line a unit; every unit runs under recover.
package main

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

type page struct {
	id       uint64
	flags    uint16
	count    uint16
	overflow uint32
}

type elem struct {
	flags uint32
	pos   uint32
	ksize uint32
	vsize uint32
}

const big = 0x7FFFFFFF
const psz = 4096

func add(base unsafe.Pointer, off uintptr) unsafe.Pointer { return unsafe.Pointer(uintptr(base) + off) }

func index(base unsafe.Pointer, off, sz uintptr, n int) unsafe.Pointer {
	return unsafe.Pointer(uintptr(base) + off + uintptr(n)*sz)
}

func bytesAt(base unsafe.Pointer, off uintptr, i, j int) []byte {
	return (*[big]byte)(add(base, off))[i:j:j]
}

func (p *page) elems() []elem {
	return unsafe.Slice((*elem)(add(unsafe.Pointer(p), unsafe.Sizeof(*p))), int(p.count))
}

func (p *page) elem(i int) *elem {
	return (*elem)(index(unsafe.Pointer(p), unsafe.Sizeof(*p), unsafe.Sizeof(elem{}), i))
}

func (e *elem) key() []byte {
	i := int(e.pos)
	return bytesAt(unsafe.Pointer(e), 0, i, i+int(e.ksize))
}

func (e *elem) value() []byte {
	i := int(e.pos) + int(e.ksize)
	return bytesAt(unsafe.Pointer(e), 0, i, i+int(e.vsize))
}

func pageAt(buf []byte, n int) *page { return (*page)(unsafe.Pointer(&buf[n*psz])) }

func show(id int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d panic %v\n", id, r)
		}
	}()
	fmt.Printf("%02d %s\n", id, f())
}

// write lays out a leaf page the way a page store does: the elements, then the keys and values behind them.
func write(p *page, kv ...string) {
	p.flags = 2
	p.count = uint16(len(kv) / 2)
	off := unsafe.Sizeof(*p) + uintptr(p.count)*unsafe.Sizeof(elem{})
	for i := 0; i < len(kv); i += 2 {
		e := p.elem(i / 2)
		e.pos = uint32(uintptr(add(unsafe.Pointer(p), off)) - uintptr(unsafe.Pointer(e)))
		e.ksize = uint32(len(kv[i]))
		e.vsize = uint32(len(kv[i+1]))
		b := bytesAt(unsafe.Pointer(p), off, 0, len(kv[i])+len(kv[i+1]))
		copy(b, kv[i])
		copy(b[len(kv[i]):], kv[i+1])
		off += uintptr(len(kv[i]) + len(kv[i+1]))
	}
}

func main() {
	buf := make([]byte, 4*psz)
	show(1, func() string {
		p := pageAt(buf, 0)
		p.id, p.flags, p.count, p.overflow = 0x0102030405060708, 0x1112, 0x2122, 0x31323334
		return fmt.Sprint(buf[:16])
	})
	show(2, func() string {
		p := pageAt(buf, 1)
		b := bytesAt(unsafe.Pointer(p), 16, 0, 8)
		copy(b, "abcdefgh")
		return fmt.Sprint(string(buf[psz+16:psz+24]), len(b), cap(b))
	})
	show(3, func() string {
		p := pageAt(buf, 1)
		b := bytesAt(unsafe.Pointer(p), 32, 4, 8)
		buf[psz+36], buf[psz+39] = 'x', 'y'
		return fmt.Sprint(b, len(b), cap(b))
	})
	show(4, func() string {
		p := pageAt(buf, 2)
		write(p, "apple", "red", "kiwi", "green", "plum", "")
		var sb strings.Builder
		for i := 0; i < int(p.count); i++ {
			e := p.elem(i)
			fmt.Fprintf(&sb, "%s=%s;", e.key(), e.value())
		}
		return sb.String()
	})
	show(5, func() string {
		p := pageAt(buf, 2)
		es := p.elems()
		return fmt.Sprint(len(es), cap(es), es[0].ksize, es[1].vsize, es[2].ksize, es[1].pos-es[0].pos)
	})
	show(6, func() string {
		raw := string(buf[2*psz+16+3*16 : 2*psz+16+3*16+21])
		return raw
	})
	show(7, func() string {
		p := pageAt(buf, 2)
		es := p.elems()
		es[1].flags = 0xAABBCCDD
		k := p.elem(1).key()
		k[0] = 'K'
		return fmt.Sprint(buf[2*psz+16+16:2*psz+16+20], string(buf[2*psz+16+48+8:2*psz+16+48+12]))
	})
	show(8, func() string {
		p := pageAt(buf, 3)
		w := (*[big / 2]uint16)(add(unsafe.Pointer(p), 16))[:4:4]
		w[0], w[3] = 0x0201, 0x0807
		return fmt.Sprint(buf[3*psz+16:3*psz+24], len(w), cap(w))
	})
	show(9, func() string {
		p := pageAt(buf, 3)
		q := (*[big]byte)(unsafe.Pointer(p))
		q[100] = 42
		buf[3*psz+101] = 43
		return fmt.Sprint(buf[3*psz+100], q[101], &q[100] == &buf[3*psz+100])
	})
	show(10, func() string {
		p := pageAt(buf, 3)
		b := bytesAt(unsafe.Pointer(p), 0, psz-4, psz)
		copy(b, "tail")
		return fmt.Sprint(string(buf[4*psz-4:]), len(b), cap(b))
	})
	show(11, func() string {
		p := pageAt(buf, 3)
		b := bytesAt(unsafe.Pointer(p), 200, 0, 4)
		c := append(b, 'z')
		c[0] = 'q'
		return fmt.Sprint(b[0], buf[3*psz+200], buf[3*psz+204], len(c))
	})
	show(12, func() string {
		sub := buf[psz+100 : psz+200]
		p := (*page)(unsafe.Pointer(&sub[0]))
		b := bytesAt(unsafe.Pointer(p), 16, 0, 4)
		copy(b, "sub!")
		return fmt.Sprint(string(buf[psz+116:psz+120]), string(sub[16:20]))
	})
	show(13, func() string {
		var arr [64]byte
		p := (*page)(unsafe.Pointer(&arr[0]))
		p.id = 0x4142434445464748
		b := bytesAt(unsafe.Pointer(p), 16, 0, 4)
		copy(b, "arr!")
		return fmt.Sprint(string(arr[:8]), string(arr[16:20]))
	})
	show(14, func() string {
		var two struct {
			p    page
			rest [32]byte
		}
		b := bytesAt(unsafe.Pointer(&two.p), 16, 0, 4)
		copy(b, "rest")
		return fmt.Sprint(string(two.rest[:4]), two.p.id)
	})
	show(15, func() string {
		p := pageAt(buf, 0)
		h := (*[16]byte)(unsafe.Pointer(p))
		h[0] = 0xEE
		s := h[4:8]
		s[0] = 0xDD
		return fmt.Sprint(p.id&0xFF, buf[0], buf[4], len(s), cap(s))
	})
	show(16, func() string {
		words := make([]uint32, 64)
		p := (*page)(unsafe.Pointer(&words[4]))
		p.id = 0x1111111122222222
		b := bytesAt(unsafe.Pointer(p), 8, 0, 4)
		copy(b, []byte{1, 0, 0, 0})
		e := (*[big / 4]uint32)(add(unsafe.Pointer(p), 16))[:2:2]
		e[1] = 77
		return fmt.Sprint(words[4], words[5], words[6], words[9])
	})
	show(17, func() string {
		p := pageAt(buf, 2)
		runtime.GC()
		junk := make([][]byte, 0, 64)
		for i := 0; i < 64; i++ {
			junk = append(junk, make([]byte, 1<<16))
		}
		runtime.GC()
		return fmt.Sprintf("%s %d", p.elem(0).key(), len(junk))
	})
	show(18, func() string {
		p := pageAt(buf, 1)
		b := bytesAt(unsafe.Pointer(p), 0, 0, 3*psz)
		b[3*psz-1] = 99
		return fmt.Sprint(buf[4*psz-1], len(b))
	})
	fmt.Println("done")
}

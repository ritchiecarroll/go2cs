package main

import (
	"fmt"
	"net/url"
	"sync/atomic"
	"unsafe"
)

type Base struct {
	id   int
	name string
	Tag  string
}

func (b *Base) Bump()    { b.id++ }
func (b Base) ID() int   { return b.id }
func (b Base) Kind() int { return 5 }

type emb struct {
	Base
	x int
}
type embView struct {
	Base
	x int
}
type embPtr struct {
	*Base
	y int
}
type embPtrView struct {
	*Base
	y int
}
type deep struct {
	emb
	u *int
}
type deepView struct {
	emb
	u *int
}
type shadow struct {
	Base
	Kind int
}
type shadowView struct {
	Base
	Kind int
}

func embeds() {
	try("embed value", func() string {
		e := &emb{Base{1, "n", "t"}, 2}
		(*embView)(unsafe.Pointer(e)).id = 5
		(*embView)(unsafe.Pointer(e)).Base.name = "m"
		(*embView)(unsafe.Pointer(e)).name += "!"
		(*embView)(unsafe.Pointer(e)).Bump()
		(*embView)(unsafe.Pointer(e)).Base.Bump()
		p := &(*embView)(unsafe.Pointer(e)).id
		*p += 10
		b := (*embView)(unsafe.Pointer(e)).Base
		b.id = 0
		return fmt.Sprint((*embView)(unsafe.Pointer(e)).id, (*embView)(unsafe.Pointer(e)).ID(), *e, (*embView)(unsafe.Pointer(e)).x)
	})
	try("embed pointer", func() string {
		e := &embPtr{&Base{1, "n", "t"}, 2}
		(*embPtrView)(unsafe.Pointer(e)).id = 5
		(*embPtrView)(unsafe.Pointer(e)).Bump()
		(*embPtrView)(unsafe.Pointer(e)).Base.name = "q"
		p := &(*embPtrView)(unsafe.Pointer(e)).name
		*p += "w"
		(*embPtrView)(unsafe.Pointer(e)).Base = &Base{e.id, e.name, "u"}
		return fmt.Sprint(*e.Base, (*embPtrView)(unsafe.Pointer(e)).Tag, (*embPtrView)(unsafe.Pointer(e)).y)
	})
	try("embed nil pointer", func() string {
		e := &embPtr{nil, 2}
		return fmt.Sprint((*embPtrView)(unsafe.Pointer(e)).id)
	})
	try("embed deep", func() string {
		n := 3
		e := &deep{emb{Base{1, "n", "t"}, 2}, &n}
		(*deepView)(unsafe.Pointer(e)).id++
		(*deepView)(unsafe.Pointer(e)).x = 8
		(*deepView)(unsafe.Pointer(e)).emb.Base.Tag = "tt"
		(*deepView)(unsafe.Pointer(e)).emb.Bump()
		*(*deepView)(unsafe.Pointer(e)).u = 4
		return fmt.Sprint(e.emb, n, (*deepView)(unsafe.Pointer(e)).name)
	})
	try("field shadows method", func() string {
		e := &shadow{Base{1, "n", "t"}, 2}
		(*shadowView)(unsafe.Pointer(e)).Kind = 6
		return fmt.Sprint((*shadowView)(unsafe.Pointer(e)).Kind, (*shadowView)(unsafe.Pointer(e)).Base.Kind())
	})
}

type odd struct {
	Value, of, at, val, IsNil int
	class, ref, string        string
	Equals, GetHashCode       *int
	ToString                  func() string
	odd                       int
	main                      int
	Pointer                   unsafe.Pointer
	Δx                        int
}
type oddView struct {
	Value, of, at, val, IsNil int
	class, ref, string        string
	Equals, GetHashCode       *int
	ToString                  func() string
	odd                       int
	main                      int
	Pointer                   unsafe.Pointer
	Δx                        int
}

func names() {
	try("names", func() string {
		n := 3
		o := &odd{1, 2, 3, 4, 5, "c", "r", "s", &n, &n, func() string { return "ts" }, 6, 7, unsafe.Pointer(&n), 8}
		(*oddView)(unsafe.Pointer(o)).Value++
		(*oddView)(unsafe.Pointer(o)).of = 20
		(*oddView)(unsafe.Pointer(o)).class += "lass"
		(*oddView)(unsafe.Pointer(o)).string = "str"
		(*oddView)(unsafe.Pointer(o)).odd *= 2
		(*oddView)(unsafe.Pointer(o)).Δx = 9
		return fmt.Sprint((*oddView)(unsafe.Pointer(o)).Value, (*oddView)(unsafe.Pointer(o)).of, (*oddView)(unsafe.Pointer(o)).at, (*oddView)(unsafe.Pointer(o)).val,
			(*oddView)(unsafe.Pointer(o)).IsNil, (*oddView)(unsafe.Pointer(o)).class, (*oddView)(unsafe.Pointer(o)).ref, (*oddView)(unsafe.Pointer(o)).string,
			*(*oddView)(unsafe.Pointer(o)).Equals, (*oddView)(unsafe.Pointer(o)).GetHashCode == &n, (*oddView)(unsafe.Pointer(o)).ToString(),
			(*oddView)(unsafe.Pointer(o)).odd, (*oddView)(unsafe.Pointer(o)).main, *(*int)((*oddView)(unsafe.Pointer(o)).Pointer), (*oddView)(unsafe.Pointer(o)).Δx)
	})
}

type node[T any] struct {
	next *node[T]
	val  T
	n    int
}
type nodeView[T any] struct {
	next *node[T]
	val  T
	n    int
}

func viewVal[T any](n *node[T], v T) (T, int) {
	old := (*nodeView[T])(unsafe.Pointer(n)).val
	(*nodeView[T])(unsafe.Pointer(n)).val = v
	(*nodeView[T])(unsafe.Pointer(n)).n++
	return old, (*nodeView[T])(unsafe.Pointer(n)).n
}

func generics() {
	try("generic", func() string {
		a := &node[string]{nil, "a", 1}
		b := &node[int]{nil, 2, 1}
		x, y := viewVal(a, "z")
		p, q := viewVal(b, 9)
		return fmt.Sprint(x, y, p, q, a.val, b.val, (*nodeView[int])(unsafe.Pointer(b)).val, (*nodeView[string])(unsafe.Pointer(a)).next == nil)
	})
	try("local types", func() string {
		type src struct {
			p *int
			k int
		}
		type dst struct {
			p *int
			k int
		}
		n := 1
		s := src{&n, 2}
		(*dst)(unsafe.Pointer(&s)).k = 6
		(*dst)(&s).k++
		return fmt.Sprint(s.k, *(*dst)(&s).p, (*struct {
			p *int
			k int
		})(&s).k)
	})
}

type hdr struct {
	magic uint32
	kind  uint16
	flag  bool
	pad   uint8
	size  uint64
	tag   [4]byte
	in    struct{ a, b uint16 }
	last  int32
}
type onlyArr struct{ data [8]byte }
type ptrs struct {
	next *ptrs
	n    int
	raw  uintptr
}

func native() {
	try("bytes as struct", func() string {
		buf := make([]byte, 64)
		for i := range buf {
			buf[i] = byte(i + 1)
		}
		q := unsafe.Pointer(&buf[8])
		(*hdr)(q).flag = true
		(*hdr)(q).size = 0x0102030405060708
		(*hdr)(q).last--
		(*hdr)(q).in.b = 0xffff
		atomic.AddInt32(&(*hdr)(q).last, 5)
		r := fmt.Sprintf("%x %x %v %x %x %x %x", (*hdr)(q).magic, (*hdr)(q).kind, (*hdr)(q).flag, (*hdr)(q).size, (*hdr)(q).in.a, (*hdr)(q).last, buf[8:40])
		return r
	})
	try("bytes as struct, array field", func() string {
		buf := make([]byte, 64)
		for i := range buf {
			buf[i] = byte(i + 1)
		}
		q := unsafe.Pointer(&buf[8])
		return fmt.Sprintf("%x %x", (*hdr)(q).tag, (*hdr)(q).tag[1])
	})
	try("bytes as struct, array store", func() string {
		buf := make([]byte, 64)
		q := unsafe.Pointer(&buf[8])
		(*hdr)(q).tag[2] = 0xee
		(*hdr)(q).tag[1]++
		return fmt.Sprintf("%x", buf[24:28])
	})
	try("bytes as struct, array slice", func() string {
		buf := make([]byte, 64)
		q := unsafe.Pointer(&buf[8])
		copy((*hdr)(q).tag[:], "abcd")
		s := (*hdr)(q).tag[1:3]
		s[0] = 'X'
		return fmt.Sprintf("%s %d", buf[24:28], len(s))
	})
	try("bytes as array struct", func() string {
		buf := []byte("01234567")
		(*onlyArr)(unsafe.Pointer(&buf[0])).data[3] = 'Z'
		c := (*onlyArr)(unsafe.Pointer(&buf[0])).data
		c[0] = '!'
		return string(buf) + " " + string(c[:])
	})
	try("words as pointers", func() string {
		words := make([]uintptr, 6)
		words[1] = 5
		words[2] = 6
		q := unsafe.Pointer(&words[0])
		(*ptrs)(q).n++
		(*ptrs)(q).raw = 9
		return fmt.Sprint((*ptrs)(q).n, (*ptrs)(q).raw, (*ptrs)(q).next == nil, words)
	})
	try("element of slice", func() string {
		s := []hdr{{size: 1}, {size: 2}, {size: 3}}
		(*hdr)(unsafe.Pointer(&s[1])).size = 20
		(*hdr)(unsafe.Add(unsafe.Pointer(&s[0]), 2*unsafe.Sizeof(s[0]))).size = 30
		return fmt.Sprint(s[0].size, s[1].size, s[2].size, (*hdr)(unsafe.Pointer(&s[2])).size)
	})
	try("prefix view", func() string {
		type big struct {
			ptrs
			extra string
		}
		b := &big{ptrs{nil, 4, 5}, "x"}
		(*ptrs)(unsafe.Pointer(b)).n = 44
		return fmt.Sprint(b.n, (*big)(unsafe.Pointer(&b.ptrs)).extra)
	})
}

type myURL url.URL
type PP *full

func (u *myURL) host() string { (*url.URL)(u).Host += ":80"; return (*url.URL)(u).Host }

func pick(w *full) *full { w.c++; return w }

func defined() {
	try("defined over foreign", func() string {
		u, _ := url.Parse("http://h/p?q=1")
		m := (*myURL)(u)
		(*url.URL)(m).Path = "/z"
		(*myURL)(u).RawQuery = "r=2"
		return fmt.Sprint(m.host(), " ", u, " ", (*myURL)(u).Scheme, " ", (*url.URL)(m).User == nil)
	})
	try("named pointer source", func() string {
		w := mk()
		var pp PP = w
		(*full)(pp).b = 12
		(*fullView)(unsafe.Pointer(pp)).c = 13
		return fmt.Sprint(w.b, w.c, (*full)(pp).s, (PP)(w).b, (*(*full)(pp)).c)
	})
	try("one evaluation", func() string {
		w := mk()
		w.c = 0
		(*fullView)(unsafe.Pointer(pick(w))).b += 2
		(*fullView)(unsafe.Pointer(pick(w))).b++
		(*fullView)(unsafe.Pointer(pick(w))).arr[0] += 3
		(*full)(pick(w)).s += "u"
		return fmt.Sprint(w.b, w.c, w.arr, w.s)
	})
	try("double pointer", func() string {
		w := mk()
		q := unsafe.Pointer(&w)
		(*(**fullView)(q)).b = 70
		return fmt.Sprint(w.b, (*(**fullView)(q)).s)
	})
	try("through func pointer", func() string {
		w := mk()
		f := pick
		fp := &f
		(*fp)(w).b = 31
		return fmt.Sprint(w.b, w.c, (*fp)(w).c)
	})
	try("closure capture", func() string {
		var fs []func() int
		for i := 0; i < 3; i++ {
			w := full{b: i}
			fs = append(fs, func() int { (*fullView)(unsafe.Pointer(&w)).b *= 10; return (*fullView)(unsafe.Pointer(&w)).b + w.b })
		}
		return fmt.Sprint(fs[0](), fs[1](), fs[2](), fs[2]())
	})
}

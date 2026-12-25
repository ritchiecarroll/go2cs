package main

import (
	"fmt"
	"sort"
	"unsafe"

	"github.com/dolthub/maphash"
	"github.com/dolthub/swiss"
	"github.com/puzpuzpuz/xsync/v3"
	sjson "github.com/segmentio/encoding/json"
	"github.com/segmentio/encoding/proto"
)

type level float64
type name string
type key struct {
	A int
	B string
}
type msg struct {
	A int64    `protobuf:"varint,1,opt,name=a"`
	B string   `protobuf:"bytes,2,opt,name=b"`
	C []string `protobuf:"bytes,3,rep,name=c"`
	D float64  `protobuf:"fixed64,4,opt,name=d"`
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func plain(p unsafe.Pointer) unsafe.Pointer { return p }

func main() {
	y := &key{3, "why"}
	for i, f := range []func(unsafe.Pointer) unsafe.Pointer{plain, noescape} {
		p := unsafe.Pointer(y)
		try(fmt.Sprint("one ", i), func() { fmt.Println("one", *(*string)(unsafe.Pointer(uintptr(f(p)) + 8)), (*key)(f(p)).B) })
		try(fmt.Sprint("load ", i), func() { r := *(*unsafe.Pointer)(f(unsafe.Pointer(&p))); fmt.Println("load", (*key)(r).B) })
		try(fmt.Sprint("load+ ", i), func() {
			r := *(*unsafe.Pointer)(f(unsafe.Pointer(&p)))
			fmt.Println("load+", *(*string)(unsafe.Pointer(uintptr(r) + 8)))
		})
		try(fmt.Sprint("typed ", i), func() { r := *(**key)(f(unsafe.Pointer(&p))); fmt.Println("typed", r.B) })
	}
	try("json", func() {
		var a any
		err := sjson.Unmarshal([]byte(`{"x":[1,300.5,"s",true,null,{"y":-9}]}`), &a)
		fmt.Println(a, err)
		b, err := sjson.Marshal(a)
		fmt.Println(string(b), err)
		l := level(-2.5)
		for _, v := range []any{l, name("w"), int8(3), []any{l, &l}, map[string]level{"k": 500}, [2]level{1, 2}, &l, nil, []key{{1, "b"}}, key{2, "c"}} {
			b, err := sjson.Marshal(v)
			fmt.Println(string(b), err)
		}
	})
	m := msg{A: 300, B: "x", C: []string{"p", "qq"}, D: 256.25}
	try("proto", func() { pb, err := proto.Marshal(&m); fmt.Printf("%x %v\n", pb, err) })
	try("proto2", func() { pb, err := proto.Marshal(m); fmt.Printf("%x %v\n", pb, err) })
	var m2 msg
	try("proto3", func() {
		fmt.Println(proto.Unmarshal([]byte{8, 0xac, 2, 0x12, 1, 0x78, 0x1a, 1, 0x70}, &m2), m2)
	})
	try("maphash", func() {
		h := maphash.NewHasher[name]()
		fmt.Println(h.Hash("a") == h.Hash("a"), h.Hash("a") == h.Hash("b"))
		h2 := maphash.NewHasher[key]()
		fmt.Println(h2.Hash(key{1, "x"}) == h2.Hash(key{1, "x"}))
	})
	try("swiss", func() {
		sw := swiss.NewMap[name, level](8)
		for i := 0; i < 1000; i++ {
			sw.Put(name(fmt.Sprint(i)), level(i))
		}
		for i := 0; i < 1000; i += 3 {
			sw.Delete(name(fmt.Sprint(i)))
		}
		var sum level
		sw.Iter(func(k name, v level) bool { sum += v; return false })
		fmt.Println(sw.Count(), sum)
	})
	try("xsync", func() {
		xm := xsync.NewMapOf[name, level]()
		for i := 0; i < 500; i++ {
			xm.Store(name(fmt.Sprint(i%100)), level(i))
		}
		var ks []string
		xm.Range(func(k name, v level) bool { ks = append(ks, fmt.Sprint(k, v)); return true })
		sort.Strings(ks)
		fmt.Println(xm.Size(), ks[:5])
	})
	try("counter", func() { c := xsync.NewCounter(); c.Add(41); c.Inc(); fmt.Println(c.Value()) })
	try("queue", func() { q := xsync.NewMPMCQueueOf[key](4); q.Enqueue(key{1, "q"}); fmt.Println(q.Dequeue()) })
}

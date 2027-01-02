package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

type holder struct {
	Name string
	Addr windows.RawSockaddrInet4
	More [2]windows.RawSockaddrInet4
}

type plain struct {
	N  int32
	Sa windows.RawSockaddrInet6
}

type embeds struct {
	windows.RawSockaddrInet4
	Extra int
}

type deep struct {
	*embeds
	T windows.GUID
}

func change(h holder) holder { h.Addr.Addr[0] = 42; h.More[1].Addr[1] = 43; return h }

func held() {
	h := holder{Name: "h", Addr: windows.RawSockaddrInet4{Addr: [4]byte{1, 2, 3, 4}}}
	h.More[1].Addr = [4]byte{5, 6, 7, 8}
	g := h
	h.Addr.Addr[0] = 9
	h.More[1].Addr[0] = 9
	fmt.Println(h.Addr.Addr, g.Addr.Addr, h.More[1].Addr, g.More[1].Addr, h == g)
	c := change(h)
	fmt.Println(h.Addr.Addr, c.Addr.Addr, h.More[1].Addr, c.More[1].Addr)
	p := &h.Addr.Addr
	p[2] = 33
	q := &h.More[0].Addr[3]
	*q = 11
	fmt.Println(h.Addr.Addr, h.More[0].Addr, h.More[1].Addr[1:3])

	pl := plain{N: 3}
	pl.Sa.Addr[15] = 1
	pm := pl
	pm.Sa.Addr[15]++
	fmt.Println(pl.Sa.Addr, pm.Sa.Addr, unsafe.Sizeof(pl), pl == pm)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&pl)), int(unsafe.Sizeof(pl)))
	fmt.Println(raw)

	e := embeds{RawSockaddrInet4: windows.RawSockaddrInet4{Port: 7, Addr: [4]byte{4, 3, 2, 1}}, Extra: 5}
	f := e
	e.Addr[0] = 0
	fmt.Println(e.Addr, f.Addr, e.Port, e == f, e.RawSockaddrInet4 == f.RawSockaddrInet4)
	for i := range e.Addr {
		e.Addr[i] *= 2
	}
	s := e.Addr[:]
	s[1] = 100
	fmt.Println(e.Addr, s)

	d := deep{embeds: &e}
	d.T.Data4[3] = 8
	d.Addr[2] = 55
	dd := d
	dd.T.Data4[3]++
	dd.Addr[3] = 66
	fmt.Println(e.Addr, d.T.Data4[3], dd.T.Data4[3], d == dd)
	fmt.Printf("%+v\n", f)
	list := []holder{h, g}
	list[0].Addr.Addr[1] = 200
	m := map[string]holder{"a": h}
	x := m["a"]
	x.Addr.Addr[1] = 201
	fmt.Println(list[0].Addr.Addr, h.Addr.Addr, m["a"].Addr.Addr, x.Addr.Addr)
	ch := make(chan windows.RawSockaddrInet4, 1)
	ch <- h.Addr
	h.Addr.Addr[0] = 250
	fmt.Println((<-ch).Addr, h.Addr.Addr)
	fn := func() [4]byte { return h.Addr.Addr }
	w := fn()
	w[0] = 1
	fmt.Println(w, h.Addr.Addr, fn() == h.Addr.Addr)
}

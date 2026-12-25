package main

import (
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"syscall"

	"t1/lib"
	"t1/lib2"
)

type rawConn = syscall.Conn

// grpc's syscallConn.
type syscallConn struct {
	net.Conn
	rawConn
}

type fakeRaw struct{}

func (fakeRaw) SyscallConn() (syscall.RawConn, error) { return nil, fmt.Errorf("no raw") }

type lib2Conn = lib2.Conn

type two struct {
	lib.Conn
	lib2Conn
}

type override struct {
	lib.Conn
	lib2Conn
	n int
}

func (o *override) Handle() int { return o.n }

type Conn interface{ Local() string }
type localConn = Conn
type localImpl struct{}

func (localImpl) Local() string { return "local" }

type three struct {
	lib.Conn
	lib2Conn
	localConn
}

type libReader = lib.Reader
type lib2Reader = lib2.Reader

// Read is in io.Reader and lib.Reader at one depth: neither is promoted; Peek is.
type clash struct {
	io.Reader
	libReader
}

type calm struct {
	io.Reader
	lib2Reader
}

type clash3 struct {
	io.Reader
	libReader
	lib2Reader
}

type above struct{ two }
type aboveP struct{ *two }
type overLib struct{ lib2.Both }
type overLibP struct{ *lib2.Both }

type intGetter = lib.Getter[int]
type strGetter = lib.Getter[string]
type l2Getter = lib2.Getter
type str string

func (s str) Get() string { return string(s) }

type gets struct {
	intGetter
	l2Getter
}

type getsBoth struct {
	intGetter
	strGetter
}

func show(name string, v any) {
	_, c1 := v.(lib.Conn)
	_, c2 := v.(lib2.Conn)
	_, c3 := v.(Conn)
	_, c4 := v.(net.Conn)
	_, c5 := v.(syscall.Conn)
	_, r1 := v.(io.Reader)
	_, r2 := v.(lib.Reader)
	_, r3 := v.(lib2.Reader)
	_, p := v.(interface{ Peek() string })
	_, g1 := v.(lib.Getter[int])
	_, g2 := v.(lib.Getter[string])
	_, g3 := v.(lib2.Getter)
	t := reflect.TypeOf(v)
	names := []string{}
	for i := range t.NumMethod() {
		names = append(names, t.Method(i).Name)
	}
	fmt.Println(name, c1, c2, c3, c4, c5, r1, r2, r3, p, g1, g2, g3, strings.Join(names, ","))
	if c, ok := v.(lib.Conn); ok {
		fmt.Println("  send", c.Send("!"), c.Close())
	}
	if c, ok := v.(lib2.Conn); ok {
		fmt.Println("  handle", c.Handle())
	}
}

func main() {
	a, b := net.Pipe()
	go func() { b.Write([]byte("piped")) }()
	sc := &syscallConn{Conn: a, rawConn: fakeRaw{}}
	var nc net.Conn = sc
	buf := make([]byte, 5)
	n, err := nc.Read(buf)
	_, rerr := nc.(syscall.Conn).SyscallConn()
	fmt.Println(string(buf[:n]), err, rerr)
	_, rerr = sc.SyscallConn()
	fmt.Println(sc.LocalAddr(), rerr)
	show("syscallConn", sc)
	show("syscallConn value", *sc)

	t := two{lib.Wire("w"), lib2.H(4)}
	show("two", t)
	show("&two", &t)
	var lc lib.Conn = t
	var hc lib2.Conn = &t
	fmt.Println(lc.Send("a"), hc.Handle(), t.Send("b"), t.Handle())
	f, g := t.Send, (&t).Handle
	fmt.Println(f("c"), g(), two.Handle(t), (*two).Send(&t, "d"))

	o := override{lib.Wire("o"), lib2.H(5), 50}
	show("override", o)
	show("&override", &o)
	fmt.Println(o.Handle(), o.lib2Conn.Handle())

	th := three{lib.Wire("3"), lib2.H(6), localImpl{}}
	show("three", th)
	show("&three", &th)
	var l3 Conn = th
	fmt.Println(l3.Local(), th.Local())

	show("clash", clash{strings.NewReader("x"), lib.Peeker("p")})
	show("&clash", &clash{strings.NewReader("x"), lib.Peeker("p")})
	show("clash3", clash3{strings.NewReader("x"), lib.Peeker("p"), lib2.H(3)})
	ca := calm{strings.NewReader("calm"), lib2.H(8)}
	show("calm", ca)
	all, _ := io.ReadAll(ca)
	fmt.Println(string(all), ca.Lines())

	show("above", above{t})
	show("&above", &above{t})
	show("aboveP", aboveP{&t})
	show("overLib", overLib{*lib2.MakeBoth(lib.Wire("m"), 9)})
	show("overLibP", &overLibP{lib2.MakeBoth(lib.Wire("m"), 9)})
	show("Both", lib2.MakeBoth(lib.Wire("b"), 1))

	gs := gets{lib.Int(3), lib2.F("f")}
	show("gets", gs)
	var ig lib.Getter[int] = &gs
	fmt.Println(ig.Get(), gs.Fetch())
	show("getsBoth", getsBoth{lib.Int(3), str("s")})
	gb := &getsBoth{lib.Int(3), str("s")}
	fmt.Println(gb.intGetter.Get(), gb.strGetter.Get())
}

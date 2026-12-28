package main

import (
	"fmt"

	"EmbeddedFuncTypePromotion/fnlib"
)

// mongo-driver's shape: a named func type with methods, embedded in a struct, its methods promoted.
type DecoderFunc func(n int) string

func (fn DecoderFunc) Decode(n int) string { return "decode:" + fn(n) }

func (fn DecoderFunc) Name() string { return "decoderfunc" }

// A pointer receiver on a func type: reached through the address of the embedding struct.
func (fn *DecoderFunc) Reset() { *fn = nil }

type Decoder interface {
	Decode(n int) string
}

type typeDecoder struct {
	DecoderFunc
	name string
}

// go-redis's shape: an unexported func type whose methods are the command set, called through *Client.
type cmdable func(cmd string) string

func (c cmdable) Ping() string { return c("ping") }

func (c cmdable) Get(key string) string { return c("get " + key) }

type Client struct {
	cmdable
	addr string
}

func NewClient(addr string) *Client {
	c := &Client{addr: addr}
	c.cmdable = c.process
	return c
}

func (c *Client) process(cmd string) string { return c.addr + " <- " + cmd }

type Pinger interface {
	Ping() string
}

// baseClient is the pointer embed of the go-redis shape; it declares Process but none of cmdable's methods.
type baseClient struct{ addr string }

func (c *baseClient) Process(cmd string) string { return c.addr + " <= " + cmd }

// hooks is a value struct embed, so the struct carries mixed embed kinds.
type hooks struct{ n int }

func (h hooks) Hooks() int { return h.n }

// redisClient is go-redis's Client: ONE pointer embed, an embedded func type and a value struct.
// Ping and Get come from cmdable alone; a forwarder routed through *baseClient binds nothing.
type redisClient struct {
	*baseClient
	cmdable
	hooks
}

// pingProcessor needs members from the func-type embed AND the pointer embed.
type pingProcessor interface {
	Ping() string
	Process(cmd string) string
}

// Another package's func type, embedded.
type server struct {
	fnlib.Handler
	id int
}

func main() {
	d := typeDecoder{DecoderFunc: func(n int) string { return fmt.Sprint(n * 2) }, name: "t"}
	fmt.Println(d.Decode(3), d.Name(), d.name)

	var dec Decoder = d
	fmt.Println(dec.Decode(4))

	pd := &d
	fmt.Println(pd.Decode(5), pd.DecoderFunc(6))

	pd.Reset()
	fmt.Println(pd.DecoderFunc == nil, d.DecoderFunc == nil)

	// The zero value, and a literal that omits the embed: the func is nil.
	var z typeDecoder
	o := typeDecoder{name: "o"}
	fmt.Println(z.DecoderFunc == nil, z.name == "", o.DecoderFunc == nil, o.name)

	c := NewClient("h:1")
	fmt.Println(c.Ping(), "|", c.Get("k"))

	var p Pinger = c
	fmt.Println(p.Ping())

	cv := *c
	fmt.Println(cv.Get("v"))

	s := server{Handler: func(x int) int { return x + 1 }, id: 1}
	fmt.Println(s.Serve(2), s.Twice(3), s.id)

	ps := &s
	fmt.Println(ps.Serve(4))

	var srv fnlib.Server = s
	fmt.Println(srv.Serve(5))

	var srvp fnlib.Server = ps
	fmt.Println(srvp.Serve(6))

	// Dynamic assertions read the promoted methods from the run-time method set.
	var a any = s
	_, ok1 := a.(fnlib.Server)
	t2, ok2 := a.(interface{ Twice(x int) int })
	fmt.Println(ok1, ok2, t2.Twice(1))

	var ad any = d
	_, ok3 := ad.(Decoder)
	_, ok4 := ad.(interface{ Name() string })
	var ac any = c
	pg, ok5 := ac.(Pinger)
	var acv any = cv
	g, ok6 := acv.(interface{ Get(key string) string })
	fmt.Println(ok3, ok4, ok5, pg.Ping(), ok6, g.Get("w"))

	// go-redis's Client by VALUE and by POINTER: Ping promotes from the func-type embed, Process from *baseClient.
	rc := redisClient{baseClient: &baseClient{addr: "r:1"}, hooks: hooks{n: 2}}
	rc.cmdable = rc.baseClient.Process
	var pp pingProcessor = rc
	fmt.Println(pp.Ping(), "|", pp.Process("x"), rc.Hooks())
	var ppp pingProcessor = &rc
	fmt.Println(ppp.Ping(), "|", ppp.Process("y"))

	generics()
	ties()
}

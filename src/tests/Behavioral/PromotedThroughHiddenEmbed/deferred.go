package main

import (
	"fmt"

	"PromotedThroughHiddenEmbed/codec"
)

// A pointer method of another package's unexported embed, deferred, spawned or kept in a variable. No path from here
// can name the embed, so each binds the box of the exported struct, and sees what is written after the statement.

type Server struct {
	codec.Conn
	name string
}

type Entry struct {
	id [2]int
	Server
}

type Holder struct{ C codec.Conn }

type Keyed[K any] struct {
	key K
	codec.Pool[K]
}

var shared codec.Conn

func deferredLocal() {
	var c codec.Conn
	defer c.Close()
	defer c.Log("a")
	defer c.Flush()
	defer c.Add(3)
	defer c.Many()
	defer c.Many(1, 2)
	c.N = 10
}

func deferredOwn() {
	var s Server
	var e Entry
	defer s.Close()
	defer e.Log("two deep")
	defer e.Flush()
	s.N, e.N = 20, 30
}

func deferredParameter(c codec.Conn, p *codec.Conn) {
	defer c.Close()
	defer p.Close()
	defer c.Log("parameter")
	defer p.Flush()
	c.N, p.N = 40, 50
}

func (s *Server) deferredReceiver() {
	defer s.Close()
	defer s.Conn.Log("field")
	s.N = 60
}

func deferredField() {
	var h Holder
	p := &Holder{}
	defer h.C.Close()
	defer p.C.Log("pointer")
	defer p.C.Flush()
	h.C.N, p.C.N = 70, 80
}

// The index is read at the statement, the element's fields when the call runs.
func deferredElement() {
	s := make([]codec.Conn, 2)
	var a [2]codec.Conn
	i := 1
	defer s[i].Close()
	defer s[i].Flush()
	defer a[i].Add(1)
	defer a[i].Many()
	i = 0
	s[1].N, a[1].N = 90, 100
}

func deferredGeneric[K any](k K) {
	x := Keyed[K]{key: k}
	defer x.Close()
	defer x.Log("generic")
	defer x.Flush()
	x.N = 110
}

func deferredShared() {
	defer shared.Close()
	defer shared.Add(2)
	shared.N = 120
}

func deferredInClosure() {
	var c codec.Conn
	func() {
		defer c.Close()
		defer c.Flush()
		c.N = 130
	}()
	fmt.Println(c.N)
}

func spawnedCalls() {
	var c codec.Conn
	h := &Holder{}
	s := make([]Server, 1)
	done := make(chan bool)
	go c.Run(done)
	<-done
	go c.Send("spawned", done)
	<-done
	go h.C.Run(done)
	<-done
	go s[0].Send("element", done)
	<-done
	fmt.Println(c.N, h.C.N, s[0].N)
}

func values() {
	var c codec.Conn
	s := make([]Server, 1)
	h := &Holder{}
	closeC, addS, logH, manyC := c.Close, s[0].Add, h.C.Log, c.Many
	c.N, s[0].N, h.C.N = 1, 2, 3
	closeC()
	fmt.Println(addS(5))
	logH("value")
	manyC(7)
	defer closeC()
	fmt.Println(c.N, s[0].N, h.C.N)
}

// A pointer to an unnamed struct: the plain call too.
func unnamed() {
	p := &struct {
		C codec.Conn
		n int
	}{}
	p.C.Close()
	p.C.Log("unnamed")
	defer p.C.Flush()
	p.C.N = 140
}

// The value methods of an embed that is exported, with an array beside it: the statement copies the embed.
type Record struct {
	id [2]int
	codec.Stamp
}

type Book struct{ R Record }

func deferredStamps(r Record) {
	b := &Book{R: r}
	s := []Record{r, r}
	i := 1
	defer r.Show()
	defer r.Many()
	defer r.Many(1, 2)
	defer r.Next(3)
	defer b.R.Show()
	defer b.R.Next(4)
	defer s[i].Many(5)
	func() {
		defer r.Show()
		defer b.R.Many()
		r.N = 200
	}()
	c := make(chan string)
	go r.Send(c)
	fmt.Println(<-c)
	go b.R.Send(c)
	fmt.Println(<-c)
	show, next := r.Show, b.R.Next
	i, r.N, b.R.N, s[1].N = 0, 300, 400, 500
	show()
	next(6)
}

func deferredCalls() {
	deferredLocal()
	deferredOwn()
	deferredParameter(codec.Conn{}, &codec.Conn{})
	new(Server).deferredReceiver()
	deferredField()
	deferredElement()
	deferredGeneric("k")
	deferredGeneric(1)
	deferredShared()
	deferredInClosure()
	spawnedCalls()
	values()
	unnamed()
	deferredStamps(Record{Stamp: codec.Stamp{N: 100}})
}

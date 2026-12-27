package main

import (
	"fmt"
	"sync"

	"PromotedThroughHiddenEmbed/codec"
)

// A second name for another package's struct is that struct: a deferred or spawned pointer method of its hidden embed
// works on the variable.
type Link = codec.Conn
type Second = Link
type Bundle[T any] = codec.Pool[T]

type linked struct {
	l  Link
	id int
}

type own struct{ n int }

func (o *own) Add(n int) int { o.n += n; fmt.Println("own add", o.n); return o.n }

func (o *own) Send(c chan<- int) { c <- o.n }

type Own = own
type Mutex = sync.Mutex

type guarded struct {
	mu Mutex
	n  int
}

func (g *guarded) bump() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	return g.n
}

func makeLink(n int) Link {
	var l Link
	l.N = n
	return l
}

func deferredAliased() {
	var l Link
	l.N = 10
	defer func() { fmt.Println("aliased:", l.N) }()
	defer l.Close()
	defer l.Log("aliased")
	defer l.Flush()
	defer l.Add(3)
	defer l.Many(1, 2)
	l.N = 20
}

func deferredAliasedPlaces(p Second, q *Link) {
	made := makeLink(5)
	list := []Link{makeLink(1), makeLink(2)}
	field := &linked{l: makeLink(30)}
	local := linked{l: makeLink(40)}
	var bundle Bundle[string]
	i := 1
	defer func() { fmt.Println("places:", p.N, made.N, list[0].N, list[1].N, field.l.N, local.l.N, bundle.N) }()
	defer p.Add(1)
	defer q.Add(2)
	defer made.Log("made")
	defer list[i].Add(100)
	defer field.l.Many(1, 2, 3)
	defer local.l.Log("field of a local")
	defer bundle.Add(7)
	i = 0
	if p.N == 0 {
		defer p.Log("in an if")
	}
	func() {
		defer made.Add(1000)
	}()
}

func spawnedAliased() {
	done := make(chan bool)
	l := makeLink(50)
	go l.Run(done)
	<-done
	go l.Send("aliased", done)
	<-done
	add := l.Add
	fmt.Println(add(1), l.N)
}

// ownAliased defers the methods of a type of this package by its second name.
func ownAliased() {
	os := []Own{{1}, {2}}
	var o Own
	i := 1
	defer func() { fmt.Println("own:", o.n, os[0].n, os[1].n) }()
	defer o.Add(5)
	defer os[i].Add(10)
	i = 0
	o.n = 7
	c := make(chan int, 1)
	go o.Send(c)
	fmt.Println("sent", <-c)
	var mu Mutex
	func() {
		mu.Lock()
		defer mu.Unlock()
	}()
	g := guarded{}
	g.bump()
	fmt.Println("unlocked:", mu.TryLock(), g.bump())
}

func aliasedCalls() {
	deferredAliased()
	q := makeLink(60)
	deferredAliasedPlaces(makeLink(0), &q)
	fmt.Println("q:", q.N)
	spawnedAliased()
	ownAliased()
}

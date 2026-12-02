package main

import "fmt"

type counter struct{ n int }

type getter struct{ x counter }

func (g getter) show(tag string) { fmt.Println(tag, g.x.n) }

func (g getter) showDone(tag string, done chan bool) { fmt.Println(tag, g.x.n); done <- true }

type mid struct{ e getter }

type top struct{ *mid }

type vtop struct{ mid }

func plain() {
	r := top{&mid{}}
	defer r.e.show("plain deferred")
	r.e.x.n = 5
}

func captured() {
	r := top{&mid{}}
	defer r.e.show("captured deferred")
	defer func() { r.e.show("captured closure") }()
	r.e.x.n = 5
}

func addressed() {
	r := top{&mid{}}
	p := &r
	defer r.e.show("addressed deferred")
	p.e.x.n = 5
}

func spawned() {
	r := top{&mid{}}
	p := &r
	done := make(chan bool)
	go r.e.showDone("spawned", done)
	<-done
	p.e.x.n = 5
}

func valueEmbed() {
	r := vtop{}
	p := &r
	defer r.e.show("value embed deferred")
	p.e.x.n = 5
}

func main() {
	plain()
	captured()
	addressed()
	spawned()
	valueEmbed()
}

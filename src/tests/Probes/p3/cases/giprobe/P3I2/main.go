package main

import "fmt"

type Object interface{ Name() string }

type Handler[T Object] interface{ OnAdd(o T) int }

type handler[T Object] interface{ onAdd(o T) int }

type item struct {
	name string
	hits [2]int
}

func (i item) Name() string { return i.name }

type pod struct{ name string }

func (p *pod) Name() string { return p.name }

type count struct{ n int }

func (c *count) OnAdd(o item) int {
	c.n++
	o.hits[0]++
	return c.n + o.hits[0]
}
func (c *count) onAdd(o item) int {
	c.n += 10
	return c.n
}

type pcount struct{ n int }

func (c pcount) OnAdd(o *pod) int {
	o.name += "."
	return len(o.name) + c.n
}

type ItemHandler = Handler[item]

type PodHandler Handler[*pod]

type HandlerFunc[T Object] func(o T) int

func (f HandlerFunc[T]) OnAdd(o T) int { return f(o) }

type registry[T Object] struct {
	byName map[string]Handler[T]
	order  []Handler[T]
	ch     chan Handler[T]
	last   Handler[T]
}

func (r *registry[T]) add(name string, h Handler[T]) {
	if r.byName == nil {
		r.byName = map[string]Handler[T]{}
		r.ch = make(chan Handler[T], 4)
	}
	r.byName[name] = h
	r.order = append(r.order, h)
	r.ch <- h
	r.last = h
}

func (r *registry[T]) fire(o T) (sum int) {
	for _, h := range r.order {
		sum += h.OnAdd(o)
	}
	return sum + len(o.Name())
}

func (r *registry[T]) drain(o T) (sum int) {
	close(r.ch)
	for h := range r.ch {
		sum += h.OnAdd(o)
	}
	return sum
}

func (r *registry[T]) same(name string) bool { return r.byName[name] == r.last }

func describe(v any) string {
	switch h := v.(type) {
	case Handler[item]:
		return fmt.Sprint("item handler ", h.OnAdd(item{name: "d"}))
	case Handler[*pod]:
		return fmt.Sprint("pod handler ", h.OnAdd(&pod{"d"}))
	case handler[item]:
		return "unexported"
	}
	return "none"
}

func main() {
	c := &count{}
	it := item{name: "i"}
	var h Handler[item] = c
	fmt.Println(h.OnAdd(it), it.hits, c.n)
	var ih ItemHandler = h
	fmt.Println(ih.OnAdd(it), ih == h)
	var ph PodHandler = pcount{3}
	p := &pod{"p"}
	fmt.Println(ph.OnAdd(p), p.name)
	var hh Handler[*pod] = ph
	fmt.Println(hh.OnAdd(p), p.name)
	f := h.OnAdd
	fmt.Println(f(it), c.n)
	g := Handler[item].OnAdd
	fmt.Println(g(c, it), c.n)
	defer func() { fmt.Println("deferred", c.n) }()
	defer h.OnAdd(it)
	var lower handler[item] = c
	fmt.Println(lower.onAdd(it))
	fmt.Println(describe(c), describe(pcount{1}), describe(HandlerFunc[*pod](func(o *pod) int { return 7 })), describe(3))
	var nilh Handler[item]
	fmt.Println(nilh == nil, h != nil, describe(nilh))

	r := &registry[item]{}
	r.add("f", HandlerFunc[item](func(o item) int { return len(o.name) }))
	r.add("c", c)
	fmt.Println(r.fire(it), r.same("f"), r.same("c"), r.drain(it))
	rp := &registry[*pod]{}
	rp.add("p", pcount{1})
	rp.add("q", ph)
	fmt.Println(rp.fire(p), p.name)
	fmt.Println(rp.drain(p), p.name)
}

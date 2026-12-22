package main

import "fmt"

// A pointer in an interface-typed map key keeps its identity: the receiver or parameter itself is the key, as an
// index, as the key of a map literal, in a delete and in a comma-ok read.

type incr interface{ Inc() int }

type ctr struct{ n int }

func (c *ctr) Inc() int { c.n++; return c.n }

func (c *ctr) asKey() map[incr]string { return map[incr]string{c: "key"} }
func (c *ctr) asVal() map[string]incr { return map[string]incr{"v": c} }
func (c *ctr) asBoth() map[incr]incr  { return map[incr]incr{c: c} }
func paramKey(p *ctr) map[incr]string { return map[incr]string{p: "param"} }
func paramBoth(p *ctr) map[incr]incr  { return map[incr]incr{p: p} }
func anyKey(p *ctr) map[any]int       { return map[any]int{p: 7} }

func (c *ctr) sliceOf() []incr { return []incr{c} }
func (c *ctr) indexed() []incr { return []incr{1: c} }

func (c *ctr) look(m map[incr]int) int   { return m[c] }
func (c *ctr) store(m map[incr]int)      { m[c] = 9 }
func (c *ctr) has(m map[incr]int) bool   { _, ok := m[c]; return ok }
func (c *ctr) drop(m map[incr]int)       { delete(m, c) }
func (c *ctr) lookAny(m map[any]int) int { return m[c] }
func (c *ctr) storeAny(m map[any]int)    { m[c] = 8 }
func (c *ctr) copyKey() map[incr]int     { d := *c; return map[incr]int{&d: 1, c: 2} }
func lookP(m map[incr]int, p *ctr) int   { return m[p] }

// A local of the receiver's name is another variable: the index reads the local.
func (c *ctr) shadowed(m map[incr]int) (before, inner int) {
	before = m[c]
	{
		c := &ctr{n: 40}
		m[c] = 41
		inner = m[c]
	}
	return
}

func indexes() {
	c := &ctr{}
	m, a := map[incr]int{}, map[any]int{}
	c.store(m)
	c.storeAny(a)
	fmt.Println(c.look(m), c.has(m), lookP(m, c), c.lookAny(a), len(c.copyKey()), c.copyKey()[c])
	before, inner := c.shadowed(m)
	fmt.Println(before, inner, len(m))
	c.drop(m)
	fmt.Println(c.has(m), len(m))
}

func literals() {
	c := &ctr{}
	for k, v := range c.asKey() {
		fmt.Println(k.Inc(), v)
	}
	fmt.Println(c.asVal()["v"].Inc(), c.n)
	for k, v := range c.asBoth() {
		fmt.Println(k.Inc(), v.Inc(), k == v)
	}
	for k, v := range paramKey(c) {
		fmt.Println(k.Inc(), v)
	}
	for k, v := range paramBoth(c) {
		fmt.Println(k.Inc(), v.Inc(), k == v)
	}
	fmt.Println(anyKey(c)[c], c.n)
	fmt.Println(c.sliceOf()[0].Inc(), c.indexed()[1].Inc())
}

func main() {
	indexes()
	literals()
}

// A generic function under the pointer-method constraint of another package, `[T low.Buildable[N], N any]`, that calls a method
// through T. The package that declares the constraint cannot know the type, and T's pointer is all the C# type parameter says.
package main

import (
	"fmt"

	"PointerMethodForeignConstraint/base"
	"PointerMethodForeignConstraint/low"
)

type param struct {
	s string
	n int
}

func (p *param) Build(s string) error { p.s, p.n = s, p.n+1; return nil }

func (p *param) Name() string { return fmt.Sprint(p.s, p.n) }

type result[T any] struct {
	key   string
	value low.Reference[T]
}

func extract[T low.Buildable[N], N any](label string) (T, error) {
	build := func(l string) (T, error) {
		var n T = new(N)
		err := n.Build(l)
		return n, err
	}
	return build(label)
}

// values keeps T in a struct, a map and a channel, as libopenapi's extractComponentValues does.
func values[T low.Buildable[N], N any](keys ...string) (map[string]low.Reference[T], error) {
	ch := make(chan result[T], len(keys))
	for _, k := range keys {
		go func() {
			var n T = new(N)
			if err := n.Build(k); err != nil {
				ch <- result[T]{}
				return
			}
			ch <- result[T]{key: k, value: low.Reference[T]{Value: n, Key: k}}
		}()
	}
	out := map[string]low.Reference[T]{}
	for range keys {
		if r := <-ch; r.key != "" {
			out[r.key] = r.value
		}
	}
	if len(out) == 0 {
		return nil, low.ErrEmpty
	}
	return out, nil
}

// forward selects no method itself: it hands T on.
func forward[T low.Buildable[N], N any](label string) (string, error) {
	n, err := extract[T](label)
	if err != nil {
		return "", err
	}
	return any(n).(low.Named).Name(), nil
}

// erased selects no method and hands T to nothing.
func erased[T low.Buildable[N], N any](v *N) (T, bool) { var t T = v; return t, t == nil }

func zero[T low.Buildable[N], N any]() string {
	var t T
	return t.Name()
}

func main() {
	a, err := extract[*base.Proxy]("a")
	b, _ := extract[*param]("b")
	fmt.Println(a.S, b.s, err)
	_, err = extract[*base.Proxy]("")
	fmt.Println(err, err == low.ErrEmpty)

	m, err := values[*param]("x", "y", "z")
	fmt.Println(len(m), m["y"].Value.Name(), m["z"].Key, err)
	p, err := values[*base.Proxy]("")
	fmt.Println(p == nil, err)

	fmt.Println(forward[*param]("f"))
	fmt.Println(forward[*base.Proxy]("g"))
	all, err := base.All[*param]("1", "2")
	fmt.Println(all[0].s, all[1].Name(), err)
	some, err := base.All[*base.Proxy]("1", "", "3")
	fmt.Println(len(some), some[0].S, err)
	r, err := low.Extract[*param]("r")
	fmt.Println(r.Value.Name(), r.Key, err)

	v := &param{s: "same"}
	w, isNil := erased[*param](v)
	w.s = "changed"
	fmt.Println(v.s, isNil, zero[*base.Proxy]())
	fmt.Printf("%T %T\n", a, r)
}

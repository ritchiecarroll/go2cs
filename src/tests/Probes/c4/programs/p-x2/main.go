package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"x2/event"
	"x2/store"
)

type ID string
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age,omitempty"`
}
type jsonCodec struct{}

func (jsonCodec) Enc(v any) ([]byte, error)   { return json.Marshal(v) }
func (jsonCodec) Dec(b []byte, v any) error   { return json.Unmarshal(b, v) }

type depth int

func (d depth) Visit(n event.Node) event.Visitor {
	switch n := n.(type) {
	case event.Leaf:
		fmt.Print(int(d), ":", n.V, " ")
		return nil
	case nil:
		fmt.Print("end", int(d), " ")
		return nil
	case *event.Inner:
		return d + 1
	}
	return d
}

type multi struct{ errs []error }

func (m multi) Error() string   { return fmt.Sprint(len(m.errs), " errors") }
func (m multi) Unwrap() []error { return m.errs }

type named struct {
	*store.Store[ID, *User]
	store.Level
	hits map[ID]int
}

func (n *named) Get(id ID) (*User, error) { n.hits[id]++; return n.Store.Get(id) }

func main() {
	var log []string
	s := store.New(store.WithHook(func(k ID, u *User) { log = append(log, string(k)+u.Name) }))
	s.Put("b", &User{"bob", 3})
	s.Put("a", &User{Name: "amy"})
	old, had := s.Put("b", &User{"bill", 4})
	fmt.Println(old.Name, had, log)
	n := &named{Store: s, Level: store.Warn, hits: map[ID]int{}}
	u, err := n.Get("zz")
	var ke store.KeyErr[ID]
	var ki store.KeyErr[int]
	fmt.Println(u == nil, err, errors.Is(err, store.ErrMissing), errors.As(err, &ke), ke.Key, errors.As(err, &ki))
	fmt.Println(n.Enabled(store.Info), n.Enabled(2), n.hits)
	for k, u := range n.All() {
		fmt.Print(k, *u, " ")
		if k == "a" {
			continue
		}
	}
	fmt.Println()
	is := store.New[int, []string]()
	is.Def = []string{"def"}
	is.Put(3, nil)
	v, err := is.Get(3)
	v2, err2 := is.Get(4)
	fmt.Println(v == nil, err, v2, err2)
	fmt.Println(store.SortBy([]User{{"z", 1}, {"a", 3}, {"b", 1}}, func(u User) int { return u.Age }))
	fmt.Println(store.Default, store.Limit, store.Debug, store.Limit<<store.Shift, len(store.Default[store.Info]))
	fmt.Printf("%T %T %T %T\n", s, ke, is.Def, store.Limit)
	tag := func(t string) event.Middleware {
		return func(h event.Handler) event.Handler {
			return event.HandlerFunc(func(e event.Event) error {
				fmt.Print("<", t)
				defer fmt.Print(t, ">")
				return h.Handle(e)
			})
		}
	}
	b := &event.Bus{Middleware: event.Chain(tag("1"), tag("2"))}
	b.OnFunc("x", func(e event.Event) error { fmt.Print(e.Name, e.Args, len(e.Args)); return nil }).
		OnFunc("x", func(e event.Event) error { return fmt.Errorf("bad %v: %w", e.Args[0], os.ErrExist) }).
		OnFunc("p", func(e event.Event) error { panic(e.Args[1]) }).
		OnFunc("q", func(e event.Event) error { var m map[string]int; m["a"] = e.Args[0].(int); return nil })
	err = b.Emit("x", 1, "two", nil)
	fmt.Println(err, errors.Is(err, os.ErrExist))
	fmt.Println(b.Emit("p", 1, errors.New("e")))
	fmt.Println(b.Emit("p"))
	fmt.Println(b.Emit("q", 1))
	fmt.Println(b.Emit("q", "s"))
	fmt.Println(b.Emit("none"))
	event.Walk(depth(0), &event.Inner{Kids: []event.Node{event.Leaf{1}, &event.Inner{[]event.Node{event.Leaf{V: 2}}}, event.Leaf{3}}})
	fmt.Println()
	var c store.Codec = jsonCodec{}
	bs, err := c.Enc(map[ID][]User{"k": {{"n", 0}}})
	fmt.Println(string(bs), err)
	var back map[ID][]*User
	fmt.Println(c.Dec(bs, &back), back["k"][0].Name, c.Dec([]byte("{"), &back))
	me := multi{[]error{ke, fmt.Errorf("w: %w", os.ErrClosed)}}
	j := errors.Join(me, nil, errors.New("last"))
	fmt.Println(errors.Is(j, os.ErrClosed), errors.Is(j, store.ErrMissing), errors.As(j, &me), len(me.errs), j)
	if errors.Is(j, os.ErrClosed) {
		os.Exit(int(store.Warn) + 6)
	}
}

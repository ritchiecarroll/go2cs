package main

import (
	"errors"
	"fmt"
	"strings"

	util "example.com/s03mod/cmdutil"
	"example.com/s03mod/internal/store"
	. "example.com/s03mod/shape"
)

type square = Rect

func total(ss ...Shape) (a float64) {
	for _, s := range ss {
		a += s.Area()
	}
	return
}
func init() { order = append(order, "init") }

func main() {
	defer util.Section("main")()
	fmt.Println(order, x, y, z)
	util.Logf("hidden")
	util.Verbose = !util.Verbose
	n := util.Logf("%s %d", "shown", 1)
	fmt.Println(n, util.Prefix, Unit, Origin, KindAll, KindRect)
	c, err := New(KindCircle, 2)
	fmt.Printf("%.3f %v %T\n", c.Perimeter(), err, c)
	_, err = New(KindCircle)
	var pe *ParamError
	fmt.Println(err, errors.Is(err, ErrEmpty), errors.As(err, &pe), pe.Kind)
	_, err = New(KindRect, 1)
	fmt.Println(err == ErrEmpty)
	_, err = New(KindAll)
	fmt.Println(err)
	r := util.Must(New(KindRect, 3, 4))
	rp := r.(*Rect)
	rp.Min.Shift(1, 1)
	rp.Label("r").Max.X++
	fmt.Println(rp, r.(Named), total(r, c.(Circle), Unit, square{Max: Point{2, 2}}) > 20, rp.Dx())
	ci := c.(Circle)
	ci.Shift(5, 6)
	ci.X *= 2
	fmt.Println(ci, ci.Point, c)
	var log []string
	us := store.New(store.WithHook[string, user](func(op string, k string) { log = append(log, op+":"+k) }))
	us.Put(user{"Bob", 30, Origin}, user{name: "Ann", age: 25, home: Point{1, 2}}).Put(user{name: "Cy"})
	us.Delete("bob")
	_, ok := us.Delete("zed")
	for k, u := range us.All() {
		fmt.Print(k, u, " ")
	}
	fmt.Println(ok, us.Total(), us.Stats, strings.Join(log, ","))
	ts := store.New[int, tile]()
	ts.Put(tile{Rect: *Unit, cost: 9}, tile{cost: 4, tags: map[string]struct{}{"a": {}}})
	for _, t := range ts.All() {
		t.Max.Y += 3
		t.cost++
		if _, has := t.tags["a"]; has {
			t.Label("tagged")
		}
		ts.Put(t)
	}
	fmt.Println(store.Map(ts, func(t tile) string { return fmt.Sprint(t, t.cost, t.Perimeter(), t.Rect.Perimeter(), t.Area()) }))
	fmt.Println(Unit.Max, store.Map(us, user.Key))
	var s Shape = ts2(ts)
	switch v := s.(type) {
	case *Rect:
		fmt.Println("rect", v)
	case interface{ Key() int }:
		fmt.Println("keyed", v.Key())
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		util.Must(New(9))
	}()
}
func ts2(s *store.Store[int, tile]) *tile {
	for _, t := range s.All() {
		return &t
	}
	return nil
}

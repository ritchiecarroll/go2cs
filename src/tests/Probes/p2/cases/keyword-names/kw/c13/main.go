// A deferred or spawned interface method call evaluates its receiver at the statement, so a nil interface panics
// there and nothing after the statement runs.
package main

import (
	"errors"
	"fmt"
)

type Closer interface {
	Close() error
	lock()
	event(s string) int
	checked(xs ...int) int
	params(v any) int
}

type file struct{ name string }

func (f *file) Close() error { fmt.Println("  close", f.name); return nil }
func (f *file) lock()        { fmt.Println("  reset", f.name) }
func (f *file) event(s string) int {
	fmt.Println("  put", f.name, s)
	return len(s)
}
func (f *file) checked(xs ...int) int { fmt.Println("  sum", f.name, len(xs)); return len(xs) }
func (f *file) params(v any) int      { fmt.Println("  take", f.name, v); return 0 }

type holder struct{ c Closer }

type wrap struct{ Closer }

type outer struct{ *wrap }

type outerValue struct{ wrap }

type server struct{ conn Closer }

// serve reads s.conn before the defer, so a nil s would already have panicked; only s.conn can be nil at it.
func (s *server) serve() {
	fmt.Println("  serving", s.conn != nil)
	defer s.conn.Close()
	s.conn = &file{"other"}
	fmt.Println("  committed")
}

var global Closer

func open(name string) (Closer, error) {
	if name == "" {
		return nil, errors.New("open failed")
	}
	return &file{name}, nil
}

func next(calls *int, name string) Closer {
	*calls++
	c, _ := open(name)
	return c
}

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked:", r)
		} else {
			fmt.Println(name, "returned")
		}
	}()
	f()
}

func trace(s string) string { fmt.Println("  trace", s); return s }

func pair() (string, error) { return "pair", nil }

func main() {
	for _, name := range []string{"", "f"} {
		fmt.Printf("name %q\n", name)

		run("variable", func() {
			c, err := open(name)
			defer c.Close()
			fmt.Println("  committed", err)
		})
		run("no result", func() {
			c, _ := open(name)
			defer c.lock()
			fmt.Println("  committed")
		})
		run("field", func() {
			c, _ := open(name)
			h := holder{c}
			defer h.c.Close()
			h.c = &file{"other"}
			fmt.Println("  committed")
		})
		run("pointer field", func() {
			c, _ := open(name)
			h := &holder{c}
			defer h.c.Close()
			h.c = &file{"other"}
			fmt.Println("  committed")
		})
		run("map entry", func() {
			c, _ := open(name)
			m := map[string]Closer{}
			if c != nil {
				m["a"] = c
			}
			defer m["a"].Close()
			m["a"] = &file{"other"}
			fmt.Println("  committed")
		})
		run("slice element", func() {
			c, _ := open(name)
			s := []Closer{c}
			defer s[0].Close()
			s[0] = &file{"other"}
			fmt.Println("  committed")
		})
		run("embedded", func() {
			c, _ := open(name)
			w := wrap{c}
			defer w.Close()
			fmt.Println("  committed")
		})
		run("embedded pointer", func() {
			c, _ := open(name)
			w := &wrap{c}
			defer w.Close()
			fmt.Println("  committed")
		})
		run("embedded twice", func() {
			c, _ := open(name)
			o := outer{&wrap{c}}
			defer o.Close()
			o.wrap.Closer = &file{"other"}
			fmt.Println("  committed")
		})
		run("embedded twice, no result", func() {
			c, _ := open(name)
			o := &outerValue{wrap{c}}
			defer o.lock()
			fmt.Println("  committed")
		})
		run("type assertion", func() {
			c, _ := open(name)
			var v any = &wrap{c}
			defer v.(*wrap).Closer.Close()
			fmt.Println("  committed")
		})
		run("receiver's field", func() {
			c, _ := open(name)
			(&server{c}).serve()
		})
		run("package variable", func() {
			global, _ = open(name)
			defer global.Close()
			global = &file{"other"}
			fmt.Println("  committed")
		})
		run("reassigned", func() {
			c, _ := open(name)
			defer c.Close()
			c = &file{"other"}
			fmt.Println("  committed", c != nil)
		})
		run("constant argument", func() {
			c, _ := open(name)
			defer c.event("x")
			fmt.Println("  committed")
		})
		run("argument", func() {
			c, _ := open(name)
			s := name + "y"
			defer c.event(s)
			s = "late"
			fmt.Println("  committed", s)
		})
		run("no variadic argument", func() {
			c, _ := open(name)
			defer c.checked()
			fmt.Println("  committed")
		})
		run("variadic arguments", func() {
			c, _ := open(name)
			defer c.checked(1, len(name))
			fmt.Println("  committed")
		})
		run("spread", func() {
			c, _ := open(name)
			xs := []int{1, 2}
			defer c.checked(xs...)
			fmt.Println("  committed")
		})
		run("interface argument", func() {
			c, _ := open(name)
			n := len(name)
			defer c.params(n)
			fmt.Println("  committed")
		})
		run("call result", func() {
			calls := 0
			defer func() { fmt.Println("  calls", calls) }()
			defer next(&calls, name).Close()
			fmt.Println("  committed", calls)
		})
		run("loop", func() {
			for i := range 2 {
				c, _ := open(name)
				defer c.Close()
				fmt.Println("  registered", i)
			}
		})
		run("method value", func() {
			c, _ := open(name)
			f := c.Close
			fmt.Println("  bound", f != nil)
		})
		run("discarded method value", func() {
			c, _ := open(name)
			_ = c.Close
			fmt.Println("  bound")
		})
		run("discarded no result method value", func() {
			c, _ := open(name)
			_ = c.lock
			fmt.Println("  bound")
		})
	}

	run("nil error", func() {
		_, err := pair()
		defer err.Error()
		fmt.Println("  committed")
	})
	run("nil error value", func() {
		_, err := open("")
		defer err.Error()
		fmt.Println("  committed")
	})

	var none Closer

	run("go", func() {
		go none.Close()
		fmt.Println("  spawned")
	})
	run("go no result", func() {
		go none.lock()
		fmt.Println("  spawned")
	})
	run("go constant argument", func() {
		go none.event("x")
		fmt.Println("  spawned")
	})
	run("go field", func() {
		h := holder{}
		go h.c.Close()
		fmt.Println("  spawned")
	})
	run("go spread", func() {
		go none.checked([]int{1}...)
		fmt.Println("  spawned")
	})
}

// When a deferred or spawned method call reads its receiver: each receiver is replaced right after the statement.
package main

import "fmt"

type pinger interface {
	Ping()
	Close() error
}

var out = make(chan string, 4)

type conn struct{ id string }

func (c *conn) Ping()        { out <- "ping " + c.id }
func (c *conn) Close() error { out <- "close " + c.id; return nil }

type val struct{ id string }

func (v val) Ping()         { out <- "vping " + v.id }
func (v val) Close() error  { out <- "vclose " + v.id; return nil }
func (v *val) PPing()       { out <- "pping " + v.id }

type holder struct {
	c  pinger
	p  *conn
	v  val
	fn func()
}

type wrap struct{ pinger }
type outer struct{ wrap }
type pouter struct{ *wrap }

var pkgC pinger = &conn{"old"}
var pkgP = &conn{"old"}
var pkgV = val{"old"}

func say(name string) {
	select {
	case s := <-out:
		fmt.Println(name+":", s)
	default:
		fmt.Println(name+":", "nothing")
	}
}

func d(name string, f func()) {
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(name, "panicked:", r)
			}
		}()
		f()
	}()
	say("defer " + name)
}

func g(name string, f func()) {
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(name, "panicked:", r)
				out <- "none"
			}
		}()
		f()
	}()
	fmt.Println("go "+name+":", <-out)
}

func main() {
	// defer
	d("interface local", func() { var c pinger = &conn{"old"}; defer c.Ping(); c = &conn{"new"}; _ = c })
	d("interface local, result", func() { var c pinger = &conn{"old"}; defer c.Close(); c = &conn{"new"}; _ = c })
	d("interface holding a struct", func() { var c pinger = val{"old"}; defer c.Ping(); c = val{"new"}; _ = c })
	d("interface field", func() { h := holder{c: &conn{"old"}}; defer h.c.Ping(); h.c = &conn{"new"} })
	d("interface field, pointer", func() { h := &holder{c: &conn{"old"}}; defer h.c.Ping(); h.c = &conn{"new"} })
	d("interface field, holder replaced", func() { h := &holder{c: &conn{"old"}}; defer h.c.Ping(); h = &holder{c: &conn{"new"}}; _ = h })
	d("map entry", func() { m := map[string]pinger{"k": &conn{"old"}}; defer m["k"].Ping(); m["k"] = &conn{"new"} })
	d("map entry, struct", func() { m := map[string]val{"k": {"old"}}; defer m["k"].Ping(); m["k"] = val{"new"} })
	d("slice element", func() { s := []pinger{&conn{"old"}}; defer s[0].Ping(); s[0] = &conn{"new"} })
	d("slice element, struct", func() { s := []val{{"old"}}; defer s[0].Ping(); s[0].id = "new" })
	d("slice element, struct, pointer method", func() { s := []val{{"old"}}; defer s[0].PPing(); s[0].id = "new"; s = nil; _ = s })
	d("array element", func() { a := [2]pinger{&conn{"old"}, nil}; defer a[0].Ping(); a[0] = &conn{"new"} })
	d("array element, struct", func() { a := [1]val{{"old"}}; defer a[0].Ping(); a[0].id = "new" })
	d("package variable", func() { defer pkgC.Ping(); pkgC = &conn{"new"} })
	d("package pointer", func() { defer pkgP.Ping(); pkgP = &conn{"new"} })
	d("package struct", func() { defer pkgV.Ping(); pkgV.id = "new" })
	d("promoted", func() { w := wrap{&conn{"old"}}; defer w.Ping(); w.pinger = &conn{"new"} })
	d("promoted twice", func() { o := outer{wrap{&conn{"old"}}}; defer o.Ping(); o.wrap.pinger = &conn{"new"} })
	d("promoted through a pointer", func() { o := pouter{&wrap{&conn{"old"}}}; defer o.Ping(); o.wrap.pinger = &conn{"new"} })
	d("promoted, pointer replaced", func() { o := pouter{&wrap{&conn{"old"}}}; defer o.Ping(); o.wrap = &wrap{&conn{"new"}} })
	d("struct value", func() { v := val{"old"}; defer v.Ping(); v.id = "new" })
	d("struct value, pointer method", func() { v := val{"old"}; defer v.PPing(); v.id = "new" })
	d("struct field", func() { h := holder{v: val{"old"}}; defer h.v.Ping(); h.v.id = "new" })
	d("pointer", func() { p := &conn{"old"}; defer p.Ping(); p = &conn{"new"}; _ = p })
	d("pointer field", func() { h := &holder{p: &conn{"old"}}; defer h.p.Ping(); h.p = &conn{"new"} })
	d("pointer to struct, value method", func() { p := &val{"old"}; defer p.Ping(); p.id = "new" })
	d("func field", func() { h := &holder{fn: func() { out <- "fn old" }}; defer h.fn(); h.fn = func() { out <- "fn new" } })
	d("method value", func() { var c pinger = &conn{"old"}; f := c.Ping; c = &conn{"new"}; _ = c; defer f() })

	// go
	g("interface local", func() { var c pinger = &conn{"old"}; go c.Ping(); c = &conn{"new"}; _ = c })
	g("interface local, result", func() { var c pinger = &conn{"old"}; go c.Close(); c = &conn{"new"}; _ = c })
	g("interface holding a struct", func() { var c pinger = val{"old"}; go c.Ping(); c = val{"new"}; _ = c })
	g("interface field", func() { h := holder{c: &conn{"old"}}; go h.c.Ping(); h.c = &conn{"new"} })
	g("interface field, pointer", func() { h := &holder{c: &conn{"old"}}; go h.c.Close(); h.c = &conn{"new"} })
	g("map entry", func() { m := map[string]pinger{"k": &conn{"old"}}; go m["k"].Ping(); m["k"] = &conn{"new"} })
	g("map entry, result", func() { m := map[string]pinger{"k": &conn{"old"}}; go m["k"].Close(); m["k"] = &conn{"new"} })
	g("slice element", func() { s := []pinger{&conn{"old"}}; go s[0].Ping(); s[0] = &conn{"new"} })
	g("slice element, struct", func() { s := []val{{"old"}}; go s[0].Ping(); s[0].id = "new" })
	g("array element", func() { a := [2]pinger{&conn{"old"}, nil}; go a[0].Close(); a[0] = &conn{"new"} })
	g("package variable", func() { pkgC = &conn{"old"}; go pkgC.Ping(); pkgC = &conn{"new"} })
	g("package variable, result", func() { pkgC = &conn{"old"}; go pkgC.Close(); pkgC = &conn{"new"} })
	g("package struct", func() { pkgV = val{"old"}; go pkgV.Ping(); pkgV.id = "new" })
	g("promoted", func() { w := wrap{&conn{"old"}}; go w.Ping(); w.pinger = &conn{"new"} })
	g("promoted twice", func() { o := outer{wrap{&conn{"old"}}}; go o.Ping(); o.wrap.pinger = &conn{"new"} })
	g("promoted twice, result", func() { o := outer{wrap{&conn{"old"}}}; go o.Close(); o.wrap.pinger = &conn{"new"} })
	g("promoted through a pointer", func() { o := pouter{&wrap{&conn{"old"}}}; go o.Ping(); o.wrap.pinger = &conn{"new"} })
	g("struct value", func() { v := val{"old"}; go v.Ping(); v.id = "new" })
	g("struct field", func() { h := holder{v: val{"old"}}; go h.v.Ping(); h.v.id = "new" })
	g("pointer", func() { p := &conn{"old"}; go p.Ping(); p = &conn{"new"}; _ = p })
	g("pointer field", func() { h := &holder{p: &conn{"old"}}; go h.p.Ping(); h.p = &conn{"new"} })
	g("pointer to struct, value method", func() { p := &val{"old"}; go p.Ping(); p.id = "new" })
	g("func field", func() { h := &holder{fn: func() { out <- "fn old" }}; go h.fn(); h.fn = func() { out <- "fn new" } })
	g("nil interface field", func() { h := &holder{}; go h.c.Ping(); out <- "spawned" })
}

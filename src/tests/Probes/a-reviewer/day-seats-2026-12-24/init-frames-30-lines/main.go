// The frames of stacks taken while the packages initialize, and after main has started.
package main

import (
	"bytes"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"strings"

	"if2/dep"
)

var out []string

func add(name, s string) bool { out = append(out, name+": "+s); return true }

func caller(skip int) string {
	pc, file, line, ok := runtime.Caller(skip + 1)
	name := "?"
	if f := runtime.FuncForPC(pc); f != nil {
		name = f.Name()
	}
	return fmt.Sprint(name, "@", filepath.Base(file), ":", line, " ", ok)
}

func helper() string { return caller(1) + " | " + caller(0) }

type point struct{ x int }

func (p point) where() string     { return dep.Frames(0) }
func (p *point) wherePtr() string { return dep.Frames(0) }

func generic[T any](v T) string { return dep.Frames(0) }

type shower interface{ where() string }

var late = early + "!"
var early = dep.Frames(0)

var v1 = add("var", dep.Frames(0))
var v2 = add("var closure", func() string { return dep.Frames(0) }())
var v3 = add("var helper", helper())
var v4 = add("var method", point{}.where()+" || "+(&point{}).wherePtr())
var v5 = add("var generic", generic(1)+" || "+generic("s"))
var v6 = add("var interface", shower(point{}).where())
var v7 = add("var through dep", dep.Call(func() string { return dep.Frames(0) }))
var v8 = add("var g file", inGFile())
var v9 = add("var ordered", late)

func init() {
	add("init", dep.Frames(0))
	add("init caller", caller(0))
	func() { add("init closure", dep.Frames(0)) }()
	done := make(chan string)
	go func() { done <- dep.Frames(0) }()
	add("init goroutine", <-done)
	go named(done)
	add("init named goroutine", <-done)
}

func named(done chan string) { done <- dep.Frames(0) }

func init() {
	defer func() {
		r := recover()
		add("init recovered", fmt.Sprint(r, " ", dep.Frames(0)))
	}()
	var m map[string]int
	m["a"] = 1
}

func init() {
	defer func() { add("init deferred", dep.Frames(0)) }()
	var buf bytes.Buffer
	l := log.New(&buf, "", log.Lshortfile)
	l.Print("from init")
	func() { l.Print("from a closure") }()
	add("init log", strings.ReplaceAll(strings.TrimSpace(buf.String()), "\n", " | "))
	t := &dep.Taker{}
	t.Take()
	add("init dep method", t.Got)
	add("dep's own", dep.AtVar+" || "+dep.AtInit)
}

func Main() string { return caller(0) + " | " + dep.Frames(0) }

func main() {
	for _, s := range out {
		fmt.Println(s)
	}
	fmt.Println("main:", dep.Frames(0))
	fmt.Println("main caller:", caller(0), "|", helper())
	fmt.Println("main closure:", func() string { return dep.Frames(0) }())
	done := make(chan string)
	go func() { done <- dep.Frames(0) }()
	fmt.Println("main goroutine:", <-done)
	go named(done)
	fmt.Println("main named goroutine:", <-done)
	fmt.Println("main method:", point{}.where(), "||", (&point{}).wherePtr(), "||", generic(1))
	fmt.Println("main g file:", inGFile())
	func() {
		defer func() { fmt.Println("main recovered:", recover(), dep.Frames(0)) }()
		var p *point
		_ = p.x
	}()
	var buf bytes.Buffer
	log.New(&buf, "", log.Lshortfile).Print("from main")
	fmt.Println("main log:", strings.TrimSpace(buf.String()))
	fmt.Println("user Main:", Main())
	walk := ""
	for i := 0; ; i++ {
		c := caller(i)
		walk += c + " ; "
		if strings.HasSuffix(c, "false") || i > 8 {
			break
		}
	}
	fmt.Println("main walk:", walk)
}

// gen16: control flow through panics. Every unit raises one panic (a value or a runtime error) under one way of
// recovering it and one shape of the call stack, and prints what was recovered, by type and by value apart.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type source struct{ name, code string }

var sources = []source{
	{"string", `panic("boom")`},
	{"int", `panic(42)`},
	{"error", `panic(errBase)`},
	{"wrapped error", `panic(fmt.Errorf("wrap %d: %w", 7, errBase))`},
	{"struct error", `panic(myErr{3})`},
	{"pointer error", `panic(&ptrErr{"p"})`},
	{"stringer", `panic(str5(5))`},
	{"struct", `panic(P{1, 2})`},
	{"nil", `panic(nil)`},
	{"nil error", "var e error\npanic(e)"},
	{"slice", `panic([]int{1, 2})`},
	{"wrapped myErr", `panic(fmt.Errorf("outer: %w", myErr{9}))`},
	{"slice index", "xs := []int{1, 2, 3}\n_ = xs[idx(5)]"},
	{"slice index negative", "xs := []int{1, 2, 3}\n_ = xs[idx(-1)]"},
	{"array index", "var a [3]int\n_ = a[idx(3)]"},
	{"string index", "s := \"abc\"\n_ = s[idx(3)]"},
	{"nil map write", "var m map[string]int\nm[\"a\"] = 1"},
	{"nil pointer read", "var p *P\n_ = p.a"},
	{"nil pointer write", "var p *P\np.b = 2"},
	{"nil pointer deref", "var p *int\n_ = *p"},
	{"division", "_ = 10 / idx(0)"},
	{"modulo", "_ = 10 % idx(0)"},
	{"assert to string", "var x any = 5\n_ = x.(string)"},
	{"assert to interface", "var x any = 5\n_ = x.(fmt.Stringer)"},
	{"assert nil interface", "var x any\n_ = x.(int)"},
	{"assert named", "var x any = P{1, 2}\n_ = x.(myErr)"},
	{"assert error to type", "var x error = errBase\n_ = x.(myErr)"},
	{"slice bounds order", "xs := []int{1, 2, 3}\n_ = xs[idx(2):idx(1)]"},
	{"slice bounds high", "xs := []int{1, 2, 3}\n_ = xs[:idx(9)]"},
	{"slice bounds three", "xs := []int{1, 2, 3}\n_ = xs[idx(1):idx(2):idx(9)]"},
	{"string bounds", "s := \"abc\"\n_ = s[idx(5):]"},
	{"array slice bounds", "var a [3]int\n_ = a[idx(2):idx(7)]"},
	{"close closed", "c := make(chan int)\nclose(c)\nclose(c)"},
	{"close nil", "var c chan int\nclose(c)"},
	{"send closed", "c := make(chan int, 1)\nclose(c)\nc <- 1"},
	{"make negative", "_ = make([]int, idx(-1))"},
	{"make chan negative", "_ = make(chan int, idx(-1))"},
	{"nil func", "var f func()\nf()"},
	{"slice to array", "xs := []int{1}\n_ = [2]int(xs)"},
	{"slice to array pointer", "xs := []int{1}\n_ = (*[2]int)(xs)"},
	{"nil error method", "var e error\n_ = e.Error()"},
	{"nil mutex", "var mu *sync.Mutex\nmu.Lock()"},
	{"strings.Repeat", `_ = strings.Repeat("x", idx(-1))`},
	{"regexp.MustCompile", `_ = regexp.MustCompile("(")`},
	{"reflect Len", "_ = reflect.ValueOf(1).Len()"},
	{"WaitGroup negative", "var wg sync.WaitGroup\nwg.Add(idx(-1))"},
	{"NewTicker zero", "_ = time.NewTicker(0)"},
	{"errors.As nil target", "_ = errors.As(errBase, nil)"},
	{"shift negative", "_ = 1 << idx(-1)"},
	{"append huge", "_ = make([]int, idx(1)<<62)"},
	{"nil map in struct", "var w struct{ m map[int]int }\nw.m[1]++"},
	{"embedded nil pointer", "var o outerPtr\no.got = 1"},
	{"unhashable key", "m := map[any]int{}\nm[[]int{1}] = 1"},
	{"compare uncomparable", "var x, y any = []int{1}, []int{1}\n_ = x == y"},
}

// A style is the deferred statements of a function with the named result out and a local got; PANICS marks where the
// panic is raised when the shape puts it in the same function.
type style struct{ name, defers string }

var styles = []style{
	{"direct", "defer func() { out = desc(recover()) }()"},
	{"direct, twice", "defer func() {\nr1 := recover()\nr2 := recover()\nout = desc(r1) + \" / \" + desc(r2)\n}()"},
	{"through a helper", "defer func() {\nr := helperRecover()\nout = \"helper: \" + desc(r)\nif r2 := recover(); r2 != nil {\nout += \" then direct: \" + desc(r2)\n}\n}()"},
	{"a call inside the deferred func", "defer func() {\nvar r any\nfunc() { r = recover() }()\nout = \"inner call: \" + desc(r)\nout += \" then direct: \" + desc(recover())\n}()"},
	{"nested defer", "defer func() {\ndefer func() { out = \"nested: \" + desc(recover()) }()\n}()"},
	{"method value", "rc := &rec{}\ndefer func() { out = \"method: \" + desc(rc.got) }()\ndefer rc.run()"},
	{"method value kept", "rc := &rec{}\nmk := rc.run\ndefer func() { out = \"kept: \" + desc(rc.got) }()\ndefer mk()"},
	{"method expression", "rc := &rec{}\ndefer func() { out = \"expr: \" + desc(rc.got) }()\ndefer (*rec).run(rc)"},
	{"value receiver", "rc := &rec{}\nrv := recV{rc}\ndefer func() { out = \"value: \" + desc(rc.got) }()\ndefer rv.run()"},
	{"promoted method", "oc := &outerRec{name: \"o\"}\ndefer func() { out = \"promoted: \" + desc(oc.got) }()\ndefer oc.run()"},
	{"promoted through a pointer", "op := outerPtr{rec: &rec{}}\ndefer func() { out = \"promoted ptr: \" + desc(op.got) }()\ndefer op.run()"},
	{"interface method", "rc := &rec{}\nvar ri runner = rc\ndefer func() { out = \"iface: \" + desc(rc.got) }()\ndefer ri.run()"},
	{"generic function", "var got any\ndefer func() { out = \"generic: \" + desc(got) }()\ndefer recG(&got, 1)"},
	{"named function", "var got any\ndefer func() { out = \"named: \" + desc(got) }()\ndefer recTo(&got)"},
	{"closure variable", "var got any\nrf := func() { got = recover() }\ndefer func() { out = \"closure: \" + desc(got) }()\ndefer rf()"},
	{"recover deferred itself", "defer func() { out += \" after\" }()\ndefer recover()"},
	{"recover and report", "defer func() {\nif r := recover(); r != nil {\nout = fmt.Sprintf(\"recovered %v, out was %q\", r != nil, out)\n}\n}()\nout = \"set before\""},
}

// A shape is a function body: DEFERS is the style, PANIC the source.
type shape struct {
	name, body string
	styles     []int
}

var all = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
var few = []int{0, 4, 5, 9, 13}

var shapes = []shape{
	{"same function", "DEFERS\nPANIC\nreturn \"not reached\"", all},
	{"three calls down", "DEFERS\ncall1(func() {\nPANIC\n})\nreturn \"not reached\"", few},
	{"from a deferred call", "DEFERS\ndefer func() {\nPANIC\n}()\nreturn \"returned\"", few},
	{"replacing another", "DEFERS\ndefer func() {\nPANIC\n}()\npanic(\"first\")", few},
	{"recovered below, then go on", "inner := func() (out string) {\nDEFERS\nPANIC\nreturn \"not reached\"\n}\nr := inner()\nreturn \"went on after: \" + r", few},
	{"in a goroutine", "done := make(chan string)\ngo func() {\nres := func() (out string) {\nDEFERS\nPANIC\nreturn \"not reached\"\n}()\ndone <- res\n}()\nreturn \"goroutine: \" + <-done", []int{0, 5, 13}},
	{"recovered and raised again", "defer func() { out = \"outer: \" + desc(recover()) }()\nfunc() {\ndefer func() {\nr := recover()\npanic(r)\n}()\nPANIC\n}()\nreturn \"not reached\"", []int{0}},
	{"recovered and wrapped", "defer func() { out = \"outer: \" + desc(recover()) }()\nfunc() {\ndefer func() {\nr := recover()\nif err, ok := r.(error); ok {\npanic(fmt.Errorf(\"again: %w\", err))\n}\npanic(fmt.Sprint(\"again: \", r))\n}()\nPANIC\n}()\nreturn \"not reached\"", []int{0}},
	{"named results", "n, err := func() (n int, err error) {\ndefer func() {\nif r := recover(); r != nil {\nn = -1\nif e, ok := r.(error); ok {\nerr = e\n} else {\nerr = fmt.Errorf(\"%v\", r)\n}\n}\n}()\nn = 7\nPANIC\nreturn 8, nil\n}()\nreturn fmt.Sprint(n, \" \", err, \" \", errors.Is(err, errBase))", []int{0}},
}

func main() {
	skip := map[int]bool{}
	from, to := 0, 1<<30
	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "-from="); ok {
			from, _ = strconv.Atoi(v)
			continue
		}
		if v, ok := strings.CutPrefix(a, "-to="); ok {
			to, _ = strconv.Atoi(v)
			continue
		}
		f, err := os.Open(a)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if n, err := strconv.Atoi(strings.TrimSpace(sc.Text())); err == nil {
				skip[n] = true
			}
		}
		f.Close()
	}
	pre, err := os.ReadFile("pre.go.txt")
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	w.Write(pre)
	id := 0
	var ids []int
	var labels []string
	for _, sh := range shapes {
		for _, si := range sh.styles {
			st := styles[si]
			for _, src := range sources {
				id++
				if id < from || id > to || skip[id] {
					continue
				}
				body := strings.Replace(sh.body, "DEFERS", st.defers, 1)
				body = strings.Replace(body, "PANIC", src.code, 1)
				fmt.Fprintf(w, "\nfunc u%05d() (out string) {\n%s\n}\n", id, body)
				ids = append(ids, id)
				labels = append(labels, fmt.Sprintf("%s; %s; %s", sh.name, st.name, src.name))
			}
		}
	}
	fmt.Fprintf(w, "\nfunc main() {\n")
	for i, n := range ids {
		fmt.Fprintf(w, "show(%d, %q, u%05d)\n", n, labels[i], n)
	}
	fmt.Fprintf(w, "}\n")
}

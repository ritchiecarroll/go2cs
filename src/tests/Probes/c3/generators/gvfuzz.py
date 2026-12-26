#!/usr/bin/env python3
"""gvfuzz.py <from> <to>: random bodies of generic functions that store values of a type parameter through pointers, slice
elements, fields, locals and maps, in single and parallel assignments, with calls back into the caller between them. The
caller holds a slice of each array from before the call (a view); it prints the values and the views, and its callbacks
write through the views and through pointers the body hands out. $OUT, $REF as in fsone.py."""
import os, random, re, subprocess, sys, tempfile

first, last = int(sys.argv[1]), int(sys.argv[2]); OUT, REF = os.environ.get("OUT", "out"), os.environ.get("REF")
FUNCS = int(os.environ.get("FUNCS", "8"))
HEAD = '''package main

import "fmt"

type Box[T any] struct {
	V T
	N int
}
type S struct {
	K [2]int
	N int
}
type D [2]int
type Kit[T any] struct {
	name string
	mk   func(int) T
	view func(*T) func() string
	poke func(*T, int)
}
type Env[T any] struct {
	Kit[T]
	a, b T
	r    []T
	x    Box[T]
	kept []*T
	seen []func() string
	log  string
	n    int
}

func (e *Env[T]) next() T { e.n++; return e.mk(e.n) }

// cb writes into one of the caller's places, or into what a pointer handed out names.
func (e *Env[T]) cb(k int) {
	e.n++
	places := []*T{&e.a, &e.b, &e.r[0], &e.r[1], &e.r[2], &e.x.V}
	places = append(places, e.kept...)
	e.poke(places[k%len(places)], e.n)
}

// keep takes a view of a local of the generic body.
func (e *Env[T]) keep(p *T) { e.kept = append(e.kept, p); e.seen = append(e.seen, e.view(p)) }

func (e *Env[T]) show(what string, vs ...T) {
	e.log += fmt.Sprint(" ", what, vs)
	for _, f := range e.seen {
		e.log += "/" + f()
	}
}

'''
TAIL = '''
func arr(n int) [2]int { return [2]int{n, n + 100} }

func run[T any](k Kit[T]) {
	for i, f := range []func(*Env[T], *T, *T, []T, *Box[T]) []T{%s} {
		e := &Env[T]{Kit: k, n: 10}
		e.a, e.b, e.r, e.x = k.mk(1), k.mk(2), []T{k.mk(3), k.mk(4), k.mk(5)}, Box[T]{V: k.mk(6), N: 1}
		var views []func() string
		for _, p := range []*T{&e.a, &e.b, &e.r[0], &e.r[1], &e.r[2], &e.x.V} {
			views = append(views, k.view(p))
		}
		got := f(e, &e.a, &e.b, e.r, &e.x)
		fmt.Print(k.name, " ", i, e.log, " =>", got, e.a, e.b, e.r, e.x)
		for _, v := range views {
			fmt.Print(" ", v())
		}
		for _, v := range e.seen {
			fmt.Print("/", v())
		}
		for j := range got {
			k.poke(&got[j], 900+j)
		}
		fmt.Println(" |", e.a, e.b, e.r, e.x)
	}
}

func main() {
	run(Kit[[2]int]{"array", arr, func(p *[2]int) func() string { s := p[:]; return func() string { return fmt.Sprint(s) } }, func(p *[2]int, n int) { p[0] = n }})
	run(Kit[S]{"struct", func(n int) S { return S{arr(n), n} }, func(p *S) func() string { s := p.K[:]; return func() string { return fmt.Sprint(s) } }, func(p *S, n int) { p.K[1], p.N = n, n }})
	run(Kit[D]{"defined", func(n int) D { return arr(n) }, func(p *D) func() string { s := p[:]; return func() string { return fmt.Sprint(s) } }, func(p *D, n int) { p[1] = n }})
	run(Kit[[2][2]int]{"nested", func(n int) [2][2]int { return [2][2]int{arr(n), arr(-n)} }, func(p *[2][2]int) func() string { s := p[1][:]; return func() string { return fmt.Sprint(s) } }, func(p *[2][2]int, n int) { p[1][0] = n }})
	run(Kit[int]{"int", func(n int) int { return n }, func(p *int) func() string { return func() string { return fmt.Sprint(*p) } }, func(p *int, n int) { *p = n }})
	run(Kit[string]{"string", func(n int) string { return fmt.Sprint("s", n) }, func(p *string) func() string { return func() string { return *p } }, func(p *string, n int) { *p = fmt.Sprint("t", n) }})
}
'''


class Body:
    def __init__(self, R): self.R, self.vars, self.boxes, self.k, self.lines, self.boxed = R, [], [], 0, [], set()

    def place(self):
        c = ["*p", "*p", "*q", "s[0]", "s[1]", "s[i]", "b.V"] + self.vars * 2 + [x + ".V" for x in self.boxes]
        return self.R.choice(c)

    def value(self):
        r = self.R.random()
        return "e.next()" if r < .1 else "m[1]" if r < .2 else "func() T { return %s }()" % self.place() if r < .24 else self.place()

    def new(self):
        self.k += 1; return f"v{self.k}"

    def stmt(self, ind, depth):
        R, t = self.R, "\t" * ind; r = R.random(); add = lambda s: self.lines.append(t + s)
        if r < .16: v = self.new(); add(f"{v} := {self.value()}"); self.vars.append(v) if ind == 1 else add(f"_ = {v}"); 
        elif r < .2: v = self.new(); add(f"var {v} T"); self.vars.append(v) if ind == 1 else add(f"_ = {v}")
        elif r < .42: add(f"{self.place()} = {self.value()}")
        elif r < .52: a, b = self.place(), self.place(); add(f"{a}, {b} = {b}, {a}")
        elif r < .6: add(f"{self.place()}, {self.place()} = {self.value()}, {self.value()}")
        elif r < .63: a, b, c = self.place(), self.place(), self.place(); add(f"{a}, {b}, {c} = {b}, {c}, {a}")
        elif r < .67: add(f"m[1] = {self.value()}")
        elif r < .74: add(f"e.cb({R.randrange(9)})")
        elif r < .79 and self.vars: add(f"e.keep(&{R.choice(self.vars)})")
        elif r < .82: add(f"e.show(\"x\", {self.value()}, {self.value()})")
        elif r < .85 and ind == 1: v = "c" + self.new(); add(f"{v} := *b"); self.boxes.append(v)
        elif r < .88: add(R.choice(["*b = " + (R.choice(self.boxes) if self.boxes else "Box[T]{V: " + self.place() + "}"), "b.N++"]))
        elif r < .9: add(f"var a{self.k} any = {self.place()}; e.show(\"any\", a{self.k}.(T))"); self.k += 1
        elif r < .92: add(f"func() {{ {self.place()} = {self.value()} }}()")
        elif r < .94: add(f"i = {R.randrange(3)}")
        elif r < .97 and depth < 2: add(f"for j := 0; j < 2; j++ {{"); [self.stmt(ind + 1, depth + 1) for _ in range(R.randrange(1, 4))]; add("}")
        elif depth < 2: add(f"for _, {self.place()} = range s {{"); [self.stmt(ind + 1, depth + 1) for _ in range(R.randrange(0, 3))]; add("}")
        else: add("i = 1")


def program(seed, name):
    R = random.Random(seed); out = [HEAD]
    for f in range(FUNCS):
        b = Body(R)
        for _ in range(R.randrange(3, 10)): b.stmt(1, 0)
        ret = [R.choice(b.vars + ["*p", "s[1]", "m[1]"]) for _ in range(R.randrange(1, 4))]
        use = "".join(f"\t_ = {v}\n" for v in b.vars + b.boxes)
        out.append(f"func f{f}[T any](e *Env[T], p, q *T, s []T, b *Box[T]) []T {{\n\ti, m := 2, map[int]T{{1: *q}}\n\t_, _ = i, m\n" + "\n".join(b.lines) + "\n" + use + "\treturn []T{" + ", ".join(ret) + "}\n}\n")
    return "\n".join(out) + TAIL.replace("%s", ", ".join(f"f{f}[T]" for f in range(FUNCS)), 1)


made = lines = 0
for seed in range(first, last + 1):
    name = f"gv{seed}"; folder = os.path.join(OUT, name); os.makedirs(folder, exist_ok=True); binary = os.path.join(tempfile.gettempdir(), "gvfuzz.bin")
    open(os.path.join(folder, "main.go"), "w").write(program(seed, name)); open(os.path.join(folder, "go.mod"), "w").write(f"module {name}\n\ngo 1.23\n")
    built = subprocess.run(["go", "build", "-o", binary, "."], cwd=folder, capture_output=True, text=True)
    if built.returncode: print(name, "Go refuses it:", "\n".join(built.stderr.split("\n")[1:3])[:200]); continue
    made += 1
    if REF:
        ran = subprocess.run([binary], capture_output=True); ref = os.path.join(REF, name); os.makedirs(ref, exist_ok=True); lines += ran.stdout.count(b"\n")
        for file, data in (("go.out", ran.stdout), ("go.err", ran.stderr), ("go.code", str(ran.returncode).encode()), ("mod", name.encode())): open(os.path.join(ref, file), "wb").write(data)
print(made, "programs", lines, "lines")

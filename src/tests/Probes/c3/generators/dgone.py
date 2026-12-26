#!/usr/bin/env python3
"""dgone.py <from> <to>: `defer x.M()` and `go x.M()`, with x changed after the statement. Go evaluates the receiver AT the
statement: a value method (also a promoted one, also through a pointer) sees the copy made there, a pointer method the
variable it pointed to there. Kinds of type (embeds by value and pointer, of another package, hidden, alias, defined,
generic, unnamed), of place (variable, pointer, field, element, map) and of change. $OUT, $REF as in fsone.py."""
import os, random, re, subprocess, sys, tempfile

first, last = int(sys.argv[1]), int(sys.argv[2])
OUT, REF = os.environ.get("OUT", "out"), os.environ.get("REF")
HIDDEN = "HIDDEN" in os.environ                       # the forms the converter refuses, one or two for each program
USES = int(os.environ.get("USES", "10"))
LIB = '''package lib

import (
	"fmt"
	"sync"
	"time"
)

var (
	mu  sync.Mutex
	log string
)

func Add(s string) { mu.Lock(); log += s; mu.Unlock() }
func Get() string  { mu.Lock(); defer mu.Unlock(); return log }
func Reset()       { mu.Lock(); log = ""; mu.Unlock() }

// Wait returns when the goroutine has written its line, or after ten seconds.
func Wait() {
	for i := 0; i < 10000 && Get() == ""; i++ {
		time.Sleep(time.Millisecond)
	}
}

type B struct{ N int }

func (b B) V(tag string)  { Add(fmt.Sprintf(" V%d%s", b.N, tag)) }
func (b *B) P(tag string) { Add(fmt.Sprintf(" P%d%s", b.N, tag)) }

type E struct {
	B
	K int
}
type F struct{ *B }
type G struct{ E }
type H struct{ *E }
type hidden struct{ N int }

func (b hidden) V(tag string)  { Add(fmt.Sprintf(" hV%d%s", b.N, tag)) }
func (b *hidden) P(tag string) { Add(fmt.Sprintf(" hP%d%s", b.N, tag)) }

type Hid struct{ hidden }
type HidP struct{ *hidden }

func NewHid(n int) Hid       { return Hid{hidden{n}} }
func NewHidP(n int) HidP     { return HidP{&hidden{n}} }
func (h *Hid) Set(n int)     { h.hidden.N = n }
func (h HidP) Set(n int)     { h.hidden.N = n }
func (h *HidP) Swap(n int)   { h.hidden = &hidden{n} }

type Gen[T any] struct {
	B
	X T
}
type Arr [2]int

func (a Arr) V(tag string)  { Add(fmt.Sprintf(" aV%d%s", a[0], tag)) }
func (a *Arr) P(tag string) { Add(fmt.Sprintf(" aP%d%s", a[0], tag)) }

type VP interface {
	V(string)
	P(string)
}
'''
MAIN = '''type B struct{ N int }

func (b B) V(tag string)  { lib.Add(fmt.Sprintf(" V%d%s", b.N, tag)) }
func (b *B) P(tag string) { lib.Add(fmt.Sprintf(" P%d%s", b.N, tag)) }

type E struct {
	B
	K int
}
type F struct{ *B }
type G struct{ E }
type LE struct{ lib.B }
type LF struct{ *lib.E }
type LH struct{ lib.Hid }
type A = B
type AE = E
type AL = lib.E
type D E
type DB B

func (b DB) V(tag string)  { lib.Add(fmt.Sprintf(" dV%d%s", b.N, tag)) }
func (b *DB) P(tag string) { lib.Add(fmt.Sprintf(" dP%d%s", b.N, tag)) }

type Gen[T any] struct {
	B
	X T
}
type Arr [2]int

func (a Arr) V(tag string)  { lib.Add(fmt.Sprintf(" aV%d%s", a[0], tag)) }
func (a *Arr) P(tag string) { lib.Add(fmt.Sprintf(" aP%d%s", a[0], tag)) }

type S [E0]int

func say(tag string) string { return tag }
'''.replace("type S [E0]int\n\n", "")
# type: (constructor of n, statement that changes the value in place to n)
TYPES = {
    "B": ("B{%s}", "%s.N = %s"), "E": ("E{B{%s}, 1}", "%s.N = %s"), "F": ("F{&B{%s}}", "%s.B = &B{%s}"),
    "F ": ("F{&B{%s}}", "%s.N = %s"), "G": ("G{E{B{%s}, 1}}", "%s.B = B{%s}"), "LE": ("LE{lib.B{%s}}", "%s.N = %s"),
    "LF": ("LF{&lib.E{lib.B{%s}, 1}}", "%s.E = &lib.E{lib.B{%s}, 1}"), "LF ": ("LF{&lib.E{lib.B{%s}, 1}}", "%s.N = %s"),
    "LH": ("LH{lib.NewHid(%s)}", "%s.Set(%s)"), "A": ("A{%s}", "%s.N = %s"), "AE": ("AE{B{%s}, 1}", "%s.N = %s"),
    "AL": ("AL{lib.B{%s}, 1}", "%s.B.N = %s"), "D": ("D{B{%s}, 1}", "%s.N = %s"), "DB": ("DB{%s}", "%s.N = %s"),
    "Gen[string]": ("Gen[string]{B{%s}, \"x\"}", "%s.N = %s"), "Arr": ("Arr{%s, 0}", "%s[0] = %s"),
    "lib.B": ("lib.B{%s}", "%s.N = %s"), "lib.E": ("lib.E{lib.B{%s}, 1}", "%s.N = %s"), "lib.F": ("lib.F{&lib.B{%s}}", "%s.B = &lib.B{%s}"),
    "lib.G": ("lib.G{lib.E{lib.B{%s}, 1}}", "%s.N = %s"), "lib.H": ("lib.H{&lib.E{lib.B{%s}, 1}}", "%s.E = &lib.E{lib.B{%s}, 1}"),
    "lib.Hid": ("lib.NewHid(%s)", "%s.Set(%s)"), "lib.HidP": ("lib.NewHidP(%s)", "%s.Swap(%s)"), "lib.HidP ": ("lib.NewHidP(%s)", "%s.Set(%s)"),
    "lib.Gen[int]": ("lib.Gen[int]{lib.B{%s}, 7}", "%s.N = %s"), "lib.Arr": ("lib.Arr{%s, 0}", "%s[0] = %s"),
    "struct{ B }": ("struct{ B }{B{%s}}", "%s.N = %s"), "struct{ lib.B }": ("struct{ lib.B }{lib.B{%s}}", "%s.N = %s"),
}


def use(R, key):
    t = R.choice([x for x in TYPES if ("Hid" in x or x == "LH") == HIDDEN]); new, change = TYPES[t]; T = t.strip(); m = R.choice("VP")
    place = R.choice(["var", "var", "ptr", "ptr", "field", "fieldptr", "slice", "array", "map", "mapptr", "param", "deref", "iface", "loop", "range", "result", "closure"])
    stmt = "defer" if R.random() < .7 else "go"
    pre, x, whole, inplace = "", "x", None, "x"
    one, two = new % 1, new % 2
    if place in ("var", "closure"): pre, whole = f"x := {one}", f"x = {two}"
    elif place == "ptr": pre, whole = f"x := &{one}" if "New" not in one else f"y := {one}; x := &y", f"z := {two}; x = &z"
    elif place == "deref": pre, x, whole = f"y := {one}; x := &y", "(*x)", f"*x = {two}"
    elif place == "field": pre, x, whole, inplace = f"var s struct{{ x {T}; n int }}; s.x = {one}", "s.x", f"s.x = {two}", "s.x"
    elif place == "fieldptr": pre, x, whole, inplace = f"var s struct{{ x *{T}; n int }}; y := {one}; s.x = &y", "s.x", f"z := {two}; s.x = &z", "s.x"
    elif place == "slice": pre, x, whole, inplace = f"i := 1; s := []{T}{{{new % 5}, {one}, {new % 6}}}", "s[i]", R.choice(["i = 2", f"s[i] = {two}", f"s = []{T}{{{two}, {two}}}"]), "s[1]"
    elif place == "array": pre, x, whole, inplace = f"i := 1; s := [3]{T}{{{new % 5}, {one}, {new % 6}}}", "s[i]", R.choice(["i = 2", f"s[i] = {two}"]), "s[1]"
    elif place == "map": m = "V"; pre, x, whole, inplace = f"s := map[string]{T}{{\"a\": {one}}}", 's["a"]', f's["a"] = {two}', None
    elif place == "mapptr": pre, x, whole, inplace = f"y := {one}; s := map[string]*{T}{{\"a\": &y}}", 's["a"]', f'z := {two}; s["a"] = &z', "y"
    elif place == "param": pre, whole = "", f"x = {two}"
    elif place == "iface": pre, whole, inplace = f"y := {one}; var x lib.VP = &y", f"z := {two}; x = &z", "y"
    elif place == "result": m, x, pre, whole, inplace = "V", "get(&y)", f"y := {one}; get := func(p *{T}) {T} {{ return *p }}", f"y = {two}", "y"
    elif place == "loop": stmt = "defer"; pre, x, whole, inplace = f"s := []{T}{{{one}, {new % 3}}}", "s[i]", None, "s[1]"
    elif place == "range": stmt = "defer"; pre, x, whole, inplace = f"s := []{T}{{{one}, {new % 3}}}", "x", None, "s[1]"
    change = change % (inplace, 9) if inplace else whole
    after = R.choice([whole or change, change, change if whole is None else change + "; " + whole])
    pointee = m == "P" or t.endswith(" ") or "*" in T or True
    if stmt == "go" and after != whole: after = whole or change          # a change of the pointee would be a race
    raced = stmt == "go" and (m == "P" and place in ("var", "closure", "param", "field", "slice", "array", "deref") or place == "iface" and False)
    if raced: stmt = "defer"
    how = R.choice(["call"] * 5 + ["value", "expr"])
    tag = R.choice(['"a"', 'say("b")', 'fmt.Sprint(len(lib.Get()))'])
    if how == "call": call = f"{x}.{m}({tag})"
    elif how == "value": pre_f = f"f := {x}.{m}"; call = f"f({tag})"
    elif place in ("map", "result", "iface", "loop", "range"): how = "call"; call = f"{x}.{m}({tag})"
    else:
        pt = place in ("ptr", "fieldptr", "mapptr")
        recv = (x if pt else f"&{x}") if m == "P" else (f"*{x}" if pt else x)
        call = f"({'*' if m == 'P' else ''}{T}).{m}({recv}, {tag})"
    if stmt == "go":
        run = f"done := make(chan bool); go func() {{ done <- true }}(); <-done; go {call}" if False else f"go {call}"
    body = []
    if place in ("loop", "range"):
        body.append(pre); body.append(("for i := range s {" if place == "loop" else R.choice(["for _, x := range s {", "for i := 0; i < len(s); i++ { x := s[i]"])) + (f" {pre_f};" if how == "value" else "") + f" defer {call} }}"); body.append(after)
    else:
        if pre: body.append(pre)
        if how == "value": body.append(pre_f)
        if place == "closure": body.append(f"func() {{ defer {call}; {after} }}()")
        else: body.append(f"{stmt} {call}"); body.append(after)
    param = f"x {T}" if place == "param" else ""
    lines = "\n".join(f"\t{b}" for b in body)
    wait = "\n\tlib.Wait()" if stmt == "go" else ""
    return f"// {t.strip()} {place} {m} {how}\nfunc f{key}({param}) {{\n{lines}{wait}\n}}\n", f'\ttry("{key} {T} {place} {stmt} {m} {how}", func() {{ f{key}({one if param else ""}) }}) //{key}'


def program(seed, name, refused):
    R = random.Random(seed); funcs, calls = [], []
    for i in range(USES):
        f, c = use(R, f"k{i}")
        if f"k{i}" not in refused: funcs.append(f); calls.append(c)
    text = "\n".join(funcs)
    imports = '\t"fmt"\n' + ('\t"time"\n' if "time." in text else "") + f'\n\t"{name}/lib"\n'
    return f'package main\n\nimport (\n{imports})\n\n{MAIN}\n{text}\n' + '''func try(key string, f func()) {
	lib.Reset()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(key, "panic:", r)
		}
	}()
	f()
	fmt.Println(key + lib.Get())
}

func main() {
''' + "\n".join(calls) + "\n}\n"


def main():
    made = lines = 0
    for seed in range(first, last + 1):
        name, refused = f"dg{seed}", set()
        folder = os.path.join(OUT, name); os.makedirs(os.path.join(folder, "lib"), exist_ok=True)
        binary = os.path.join(tempfile.gettempdir(), "dgone.bin")
        for _ in range(6):
            text = program(seed, name, refused)
            for file, data in (("main.go", text), ("lib/lib.go", LIB), ("go.mod", f"module {name}\n\ngo 1.23\n")): open(os.path.join(folder, file), "w").write(data)
            built = subprocess.run(["go", "build", "-gcflags=-e", "-o", binary, "."], cwd=folder, capture_output=True, text=True)
            if built.returncode == 0: break
            source = text.split("\n"); more = set()
            for line in re.findall(r"^\./main\.go:(\d+)", built.stderr, re.M):
                i = int(line) - 1
                while i >= 0 and not re.match(r"func f(k\d+)\(", source[i]): i -= 1
                more |= set(re.findall(r"//(k\d+)$", source[int(line) - 1])) or ({re.match(r"func f(k\d+)\(", source[i])[1]} if i >= 0 else set())
            if not more - refused: break
            refused |= more
        if built.returncode: print(name, "Go refuses it:", built.stderr.split("\n")[1][:150]); continue
        made += 1
        if REF:
            ran = [subprocess.run([binary], capture_output=True) for _ in range(3)]
            if len({r.stdout for r in ran}) > 1: print(name, "not deterministic in Go"); continue
            ref = os.path.join(REF, name); os.makedirs(ref, exist_ok=True); lines += ran[0].stdout.count(b"\n")
            for file, data in (("go.out", ran[0].stdout), ("go.err", ran[0].stderr), ("go.code", str(ran[0].returncode).encode()), ("mod", name.encode())): open(os.path.join(ref, file), "wb").write(data)
    print(made, "programs", lines, "lines")


main()

#!/usr/bin/env python3
"""initgen.py <first> <count> [hidden]: random package variables over three files and two packages; each initializer that runs code says so.
The programs go to the folder OUT names, ini<seed>. With `hidden`, methods reached through an interface also read variables that Go's order does not track."""
import os, random, sys
HID = 'hidden' in sys.argv
STATIC = [('re', '*regexp.Regexp', 'regexp.MustCompile("x+")', '{} != nil'), ('mp', 'map[string]int', 'make(map[string]int)', '{} != nil'), ('ch', 'chan int', 'make(chan int, 2)', '{} != nil'),
          ('er', 'error', 'errors.New("e")', '{} != nil'), ('sl', '[]string', '[]string{"a", "b"}', 'len({})'), ('ar', '[3]int', '[3]int{4, 5, 6}', '{}'), ('st', 'pair', 'pair{1, "s"}', '{}'),
          ('no', 'int', '17', '{}'), ('sr', 'string', '"text"', '{}'), ('fn', 'func(int) int', 'func(x int) int { return x + 1 }', '{} != nil'), ('pt', '*pair', '&pair{2, "p"}', '{} != nil'), ('li', 'map[string]int', 'map[string]int{"k": 1}', 'len({})')]

def package(r, name, n, others):
    files = [[], [], []]
    vs = []  # (name, kind, expression that shows it)
    decl = lambda s: files[r.randrange(3)].append(s)
    rank = list(range(n)); texts = []
    ready = list(others)  # int expressions usable by a later rank
    funcs = 0
    shows = []
    kinds = [r.choice(STATIC) if r.random() < .4 else None for _ in range(n)]
    for i in range(n):
        if kinds[i]:
            k = kinds[i]; shows.append(k[3].format(f'{k[0]}{i}'))
        else: shows.append(f'v{i}')
    def dep(i):
        c = [f'v{j}' for j in range(i) if not kinds[j]] + [f'len(fmt.Sprint({shows[j]}))' for j in range(i) if kinds[j]] + others
        return r.choice(c) if c and r.random() < .75 else str(r.randrange(50))
    def body(i):  # an int expression for a function that may read earlier ranks
        return f'{dep(i)} + {dep(i)}'
    for i in range(n):
        if kinds[i]:
            k = kinds[i]; texts.append(f'var {k[0]}{i} = {k[2]}' if r.random() < .8 else f'var {k[0]}{i} {k[1]} = {k[2]}'); continue
        nm = f'"{name}.v{i}"'; c = r.randrange(15); hid = ''
        if HID and r.random() < .6: hid = ', ' + ', '.join(shows[j] for j in r.sample(range(n), min(3, n)))
        if c == 0: e = f'note({nm}, {body(i)})'
        elif c == 1: decl(f'func f{i}() int {{ return {body(i)} }}\n'); e = f'note({nm}, f{i}())'
        elif c in (2, 3, 4):
            go = c == 4; decl(f'type t{i} struct{{ k int }}\n\nfunc (t t{i}) do() int {{\n' + (f'\td := make(chan int)\n\tgo func() {{ d <- t.k + {body(i)} }}()\n\tx := <-d\n' if go else f'\tx := t.k + {body(i)}\n') + (f'\tfmt.Println("hidden", {nm}{hid})\n' if hid else '') + '\treturn x\n}\n')
            e = f'note({nm}, run(t{i}{{{dep(i)}}}))'
            if not hid and False: pass
        elif c == 5: e = f'note({nm}, func() int {{\n\td := make(chan int)\n\tgo func() {{ d <- {body(i)} }}()\n\treturn <-d\n}}())'
        elif c == 6: e = f'call({nm}, func() int {{ return {body(i)} }})'
        elif c == 7: decl(f'var fs{i} = []func() int{{func() int {{ return {body(i)} }}, func() int {{\n\td := make(chan int)\n\tgo func() {{ d <- {body(i)} }}()\n\treturn <-d\n}}}}\n'); e = f'note({nm}, fs{i}[{r.randrange(2)}]())'
        elif c == 8: e = f'note({nm}, tool.Wait(func() int {{ return {body(i)} }}))'
        elif c == 9: e = f'note({nm}, tool.Call(func() int {{ return {body(i)} }}))'
        elif c == 10: decl(f'type j{i} struct{{}}\n\nfunc (j{i}) Do() int {{ return {body(i)} }}\n'); e = f'note({nm}, tool.Job(j{i}{{}}, {r.choice(["true", "false"])}))'
        elif c == 11: decl(f'func g{i}() func() int {{\n\tx := {dep(i)}\n\treturn func() int {{ return x + {dep(i)} }}\n}}\n'); e = f'note({nm}, g{i}()())'
        elif c == 12:
            e = None; texts.append(f'var v{i}, w{i} = two({nm}, {body(i)})'); decl(f'var x{i} = note("{name}.x{i}", w{i})\n')
        elif c == 13: e = f'holder{{f: func() int {{ return {body(i)} }}, n: {nm}}}.get()'
        else: e = f'{dep(i)}*2 + len(fmt.Sprint({dep(i)}))'
        if e: texts.append(f'var v{i} = {e}')
    for t in texts: decl(t + '\n')
    for _ in range(r.randrange(3)): decl(f'var _ = note("{name}.blank", {dep(n)})\n')
    for f in range(3):
        if r.random() < .6: files[f].append(f'func init() {{ fmt.Println("{name} init {f}", {", ".join(r.sample(shows, min(4, n)))}) }}\n')
    for f in files: r.shuffle(f)
    return files, shows

COMMON = '''type job interface{ do() int }

type pair struct {
	a int
	b string
}

type holder struct {
	f func() int
	n string
}

func (h holder) get() int { return note(h.n, h.f()) }

func run(j job) int { return j.do() }

func note(name string, x int) int {
	fmt.Println(name, x)
	return x
}

func call(name string, f func() int) int { return note(name, f()) }

func two(name string, x int) (int, int) { return note(name, x), x + 1 }
'''
TOOL = '''package tool

type Doer interface{ Do() int }

func Wait(f func() int) int {
	d := make(chan int)
	go func() { d <- f() }()
	return <-d
}

func Call(f func() int) int { return f() }

func Job(j Doer, start bool) int {
	if start {
		return Wait(j.Do)
	}
	return j.Do()
}
'''
def write(d, pkg, files, mod, imports, tail=''):
    os.makedirs(d, exist_ok=True)
    for k, f in zip('abc', files):
        imps = ['"fmt"', '"errors"', '"regexp"', f'"{mod}/tool"'] + imports
        open(f'{d}/{k}.go', 'w').write(f'package {pkg}\n\nimport (\n' + ''.join(f'\t{i}\n' for i in imps) + ')\n\nvar _ = errors.New\nvar _ = regexp.Compile\nvar _ = tool.Call\nvar _ = fmt.Sprint\n' + ('var _ = lib.Show\n' if imports else '') + '\n' + '\n'.join(f) + (COMMON if k == 'b' else '') + (tail if k == 'c' else ''))
for seed in range(int(sys.argv[1]), int(sys.argv[1]) + int(sys.argv[2])):
    r = random.Random(seed); n = f'ini{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d + '/tool', exist_ok=True)
    open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n'); open(d + '/tool/tool.go', 'w').write(TOOL)
    fl, sl = package(r, 'lib', r.randrange(4, 9), [])
    ints = [s for s in sl if s.startswith('v')][:3]
    exp = '\n' + '\n'.join(f'func Get{i}() int {{ return {s} }}\n\nvar V{i} = {s}\n' for i, s in enumerate(ints))
    write(d + '/lib', 'lib', fl, n, [], exp)
    oth = [f'lib.Get{i}()' for i in range(len(ints))] + [f'lib.V{i}' for i in range(len(ints))]
    fm, sm = package(r, 'main', r.randrange(6, 13), oth)
    write(d, 'main', fm, n, [f'"{n}/lib"'], '\nfunc main() {\n\tlib.Show()\n\tfmt.Println("main", ' + ', '.join(sm) + ')\n}\n')
    open(d + '/lib/show.go', 'w').write('package lib\n\nimport "fmt"\n\nfunc Show() { fmt.Println("lib", ' + ', '.join(sl) + ') }\n')

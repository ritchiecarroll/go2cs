#!/usr/bin/env python3
"""places.py <first seed> <count> [layouts]: random struct layouts, and what a program can ask of the places in them.

Writes <count> modules pl<seed> to the folder OUT names. Each program prints one line for each check, `key = answer`, and a check that
panics prints `key = PANIC text` and takes nothing else with it. So two versions of go2cs compare line by line (placescmp.py).

A key is  l<layout>.<ref|num>.<local|new|pkg|slice>.<kind>.<place...>  (ref: the struct holds a reference) with these kinds:

  num   the number of a place minus the number of the struct
  gap   the number of a place minus the number of another one
  numgc num, with a collection between the two numbers
  eq    == of two pointers to one place, made in two ways
  up    the same as unsafe.Pointer
  map   a map entry under the one, found by the other
  ld    a store through the one, a collection now and then, a load through the other
  own   numbers stored by name, x.F = 7, and read by name after all of them are

The ways: fld &x.F, cut &x.F[:][i], par through a pointer to the value around the place, add unsafe.Add from the struct, back out to the
struct's start and back, sum by uintptr arithmetic, oth from another place in the struct.
"""
import os
import random
import sys

SIZE = {'uint8': 1, 'int8': 1, 'uint16': 2, 'int16': 2, 'uint32': 4, 'int32': 4, 'float32': 4, 'uint64': 8, 'int64': 8, 'float64': 8}
REF = {'string': (16, 8), '*int': (8, 8), '[]int': (24, 8), 'any': (16, 8), 'map[string]int': (8, 8), 'func()': (8, 8)}


class T:
    def __init__(self, kind, name, size, align, **more):
        self.kind, self.name, self.size, self.align = kind, name, size, align
        self.__dict__.update(more)


def up(o, a):
    return (o + a - 1) // a * a


def holds(t):
    """Whether a value of the type has a reference in it."""
    return t.kind == 'ref' or t.kind == 'array' and holds(t.elem) or t.kind == 'struct' and any(holds(f[1]) for f in t.fields)


class Gen:
    def __init__(self, r):
        self.r, self.n, self.decl, self.structs, self.arrays, self.refs = r, 0, [], [], [], False

    def name(self, p):
        self.n += 1
        return f'{p}{self.n}'

    def scalar(self):
        if self.refs and self.r.random() < .3:
            n = self.r.choice(list(REF))
            return T('ref', n, *REF[n])
        n = self.r.choice(list(SIZE))
        return T('num', n, SIZE[n], SIZE[n])

    def array(self, d):
        n, e = self.r.choice([1, 2, 2, 3, 4, 5, 8]), self.type(d - 1)
        t = T('array', f'[{n}]{e.name}', n * e.size, e.align, elem=e, n=n)
        if self.r.random() < .3:
            nn = self.name('A')
            self.decl.append(f'type {nn} {t.name}\n')
            t = T('array', nn, t.size, t.align, elem=e, n=n)
            self.arrays.append((t, self.refs))
        return t

    def struct(self, d, top=False):
        nn, o, a, fs = self.name('S'), 0, 1, []
        for i in range(self.r.randrange(3, 7) if top else self.r.randrange(1, 4)):
            t = self.type(d - 1)
            if top and i == 1 and self.r.random() < .7:
                t = self.array(d - 1)
            emb = t.kind == 'struct' and self.r.random() < .35 and not any(f[0] == t.name for f in fs)
            o = up(o, t.align)
            fs.append((t.name if emb else f'F{i}', t, o, emb))
            o, a = o + t.size, max(a, t.align)
        t = T('struct', nn, up(o, a), a, fields=fs)
        self.decl.append(f'type {nn} struct {{\n' + ''.join(f'\t{"" if e else n + " "}{x.name}\n' for n, x, _, e in fs) + '}\n')
        self.structs.append((t, self.refs))
        return t

    def type(self, d):
        k = self.r.random()
        if d <= 0 or k < .4:
            return self.scalar()
        if k < .5:
            old = [t for t, ref in self.structs + self.arrays if (self.refs or not ref)]
            if old:
                return self.r.choice(old)
        return self.array(d) if k < .8 else self.struct(d)

    def places(self, e, t, o=0, steps=()):
        """(expression, type, offset, steps), a step being (expression of the value around it, what follows it)."""
        out = [(e, t, o, steps)] if steps else []
        if t.kind == 'struct':
            for n, x, fo, _ in t.fields:
                out += self.places(f'{e}.{n}', x, o + fo, steps + ((e, f'.{n}'),))
        elif t.kind == 'array':
            for i in sorted({0, t.n - 1, self.r.randrange(t.n)}):
                out += self.places(f'{e}[{i}]', t.elem, o + i * t.elem.size, steps + ((e, f'[{i}]'),))
        return out

    def ways(self, base, ptr, p, all_places):
        e, t, o, steps = p
        w = [('fld', f'&{e}')]
        cuts = [i for i, s in enumerate(steps) if s[1].startswith('[')]
        if cuts:
            i = self.r.choice(cuts)
            w.append(('cut', f'&{steps[i][0]}[:]' + ''.join(s[1] for s in steps[i:])))
        if len(steps) > 1:
            i = self.r.randrange(1, len(steps))
            tail = ''.join(s[1] for s in steps[i:])
            w.append(('par', f'func() *{t.name} {{ q := &{steps[i][0]}; return &q{tail} }}()'))
        w.append(('add', f'(*{t.name})(unsafe.Add({ptr}, {o}))'))
        w.append(('back', f'(*{t.name})(unsafe.Add(unsafe.Add(unsafe.Pointer(&{e}), -{o}), {o}))'))
        w.append(('sum', f'(*{t.name})(unsafe.Pointer(uintptr({ptr}) + {o}))'))
        oth = self.r.choice(all_places)
        w.append(('oth', f'(*{t.name})(unsafe.Add(unsafe.Pointer(&{oth[0]}), {o - oth[2]}))'))
        return w

    def value(self, t):
        return f'{t.name}({self.r.randrange(1, 100)})'

    def body(self, key, base, ptr, t):
        r = self.r
        every = self.places(base, t)
        some = r.sample(every, min(len(every), 9))
        out = []
        short = lambda e: e[len(base):].lstrip('.') or 'x'
        for e, x, o, _ in some:
            out.append(f'\tchk("{key}.num.{short(e)}", func() any {{ return uintptr(unsafe.Pointer(&{e})) - uintptr({ptr}) }})\n')
        for i, a in enumerate(some):
            for b in some[i + 1:]:
                out.append(f'\tchk("{key}.gap.{short(a[0])}.to.{short(b[0])}", func() any {{ return int(uintptr(unsafe.Pointer(&{b[0]})) - uintptr(unsafe.Pointer(&{a[0]}))) }})\n')
        for e, x, o, _ in some[:3]:
            out.append(f'\tchk("{key}.numgc.{short(e)}", func() any {{\n\t\ta := uintptr({ptr})\n\t\truntime.GC()\n\t\treturn uintptr(unsafe.Pointer(&{e})) - a\n\t}})\n')
        nums = [p for p in every if p[1].kind == 'num']
        for p in r.sample(nums, min(len(nums), 4)):
            w, k = self.ways(base, ptr, p, every), f'{key}.%s.{short(p[0])}'
            names = ', '.join(f'"{n}"' for n, _ in w)
            makes = ''.join(f'\t\tfunc() *{p[1].name} {{ return {x} }},\n' for _, x in w)
            out.append(f'\tways("{key}", "{short(p[0])}", []string{{{names}}}, []func() *{p[1].name}{{\n{makes}\t}})\n')
        wide = [p for p in some if p[1].kind in ('array', 'struct')]
        for p in wide[:3]:
            w = self.ways(base, ptr, p, every)
            for i, a in enumerate(w):
                b = w[(i + 1) % len(w)]
                k = f'{short(p[0])}.{a[0]}.{b[0]}'
                out.append(f'\tchk("{key}.eq.{k}", func() any {{ a, b := {a[1]}, {b[1]}; return a == b }})\n')
                out.append(f'\tchk("{key}.map.{k}", func() any {{ return map[*{p[1].name}]int{{{a[1]}: 1}}[{b[1]}] }})\n')
        for i, p in enumerate(nums[:8]):
            out.append(f'\t{p[0]} = {i * 13 + 5}\n')
        for p in nums[:8]:
            out.append(f'\tchk("{key}.own.{short(p[0])}", func() any {{ return {p[0]} }})\n')
        return ''.join(out)

    def layout(self, i):
        self.refs = self.r.random() < .5
        t = self.struct(4, True)
        kind = 'ref' if holds(t) else 'num'
        roots = {
            'local': ('\tvar v %s\n\tsink = &v\n' % t.name, 'v', 'unsafe.Pointer(&v)'),
            'new': ('\tx := new(%s)\n' % t.name, 'x', 'unsafe.Pointer(x)'),
            'pkg': ('', f'g{i}', f'unsafe.Pointer(&g{i})'),
            'slice': ('\tvs := make([]%s, 3)\n' % t.name, 'vs[1]', 'unsafe.Pointer(&vs[1])'),
        }
        out, names = f'var g{i} {t.name}\n\n', []
        for n, (head, base, ptr) in roots.items():
            out += f'func l{i}{n}() {{\n{head}{self.body(f"l{i}.{kind}.{n}", base, ptr, t)}}}\n\n'
            names.append(f'l{i}{n}')
        return out, names


HEAD = '''package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

var sink any

func chk(key string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(key, "= PANIC", e)
		}
	}()
	v := f()
	fmt.Println(key, "=", v)
}

type number interface {
	uint8 | int8 | uint16 | int16 | uint32 | int32 | float32 | uint64 | int64 | float64
}

func ways[T number](key, place string, names []string, makes []func() *T) {
	ps := make([]*T, len(makes))
	for i, f := range makes {
		chk(key+".made."+place+"."+names[i], func() any { ps[i] = f(); return ps[i] != nil })
	}
	runtime.GC()
	for i, p := range ps {
		for j, q := range ps {
			if p == nil || q == nil || i == j {
				continue
			}
			k := place + "." + names[i] + "." + names[j]
			if i < j {
				chk(key+".eq."+k, func() any { return p == q })
				chk(key+".up."+k, func() any { return unsafe.Pointer(p) == unsafe.Pointer(q) })
				chk(key+".map."+k, func() any { return map[*T]int{p: 1}[q] })
			}
			chk(key+".ld."+k, func() any {
				v := (len(place)*31 + i*7 + j*3) % 97
				*p = T(v)
				if v%16 == 0 {
					runtime.GC()
				}
				return *q
			})
		}
	}
}

'''


def main():
    out, first, count = os.environ['OUT'], int(sys.argv[1]), int(sys.argv[2])
    layouts = int(sys.argv[3]) if len(sys.argv) > 3 else 3
    for seed in range(first, first + count):
        g = Gen(random.Random(seed))
        parts = [g.layout(i) for i in range(layouts)]
        d = os.path.join(out, f'pl{seed}')
        os.makedirs(d, exist_ok=True)
        with open(os.path.join(d, 'go.mod'), 'w') as f:
            f.write(f'module pl{seed}\n\ngo 1.24\n')
        with open(os.path.join(d, 'main.go'), 'w') as f:
            f.write(HEAD + '\n'.join(g.decl) + '\n' + ''.join(p for p, _ in parts) + 'func main() {\n' + ''.join(f'\t{n}()\n' for _, ns in parts for n in ns) + '}\n')


if __name__ == '__main__':
    main()

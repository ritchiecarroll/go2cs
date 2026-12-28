#!/usr/bin/env python3
"""reflarm.py <first seed> <count> [layouts]: random structs that Go's library reads and writes through a POINTER to them.

Writes <count> modules rf<seed> to the folder OUT names. One line for each check, `key = answer`, as places.py; placescmp.py compares two versions.
Most of the structs are also looked at through unsafe.Pointer, so go2cs lays them out as Go does, and half of those use an array as a whole.

A key is  l<layout>.<ref|num>.<new|local|slice|bytes>.<kind>...  with these kinds:

  fmt    %v, %+v and %#v of the pointer and of the value
  bin    encoding/binary, written and read back          json, gob, xml    the same through each
  deq    reflect.DeepEqual of two pointers, equal and not
  get    a place read through reflection                 set    a store through reflection, read by name
  dir    a store by name, read through reflection        adr    Addr().Interface(): equal, a map key, and a store through it
  sub    Slice, reflect.Copy, Swapper and SetZero of an array
"""
import os
import random
import re
import sys

import places
from places import Gen, T, holds

places.REF.clear()
places.REF.update({'string': (16, 8), '[]int': (24, 8)})


class Refl(Gen):
    def lit(self, t, d=0):
        if t.kind == 'num':
            return f'{t.name}({self.r.randrange(1, 100)})'
        if t.kind == 'ref':
            return f'"s{self.r.randrange(99)}"' if t.name == 'string' else f'[]int{{{self.r.randrange(99)}, 2}}'
        if t.kind == 'array':
            return f'{t.name}{{{", ".join(self.lit(t.elem) for _ in range(self.r.randrange(1, t.n + 1)))}}}'
        return f'{t.name}{{{", ".join(f"{n}: {self.lit(x)}" for n, x, _, _ in t.fields if self.r.random() < .8)}}}'

    def through(self, e):
        return 'reflect.ValueOf(x).Elem()' + re.sub(r'\.(\w+)|\[(\d+)\]', lambda m: f'.FieldByName("{m[1]}")' if m[1] else f'.Index({m[2]})', e[1:])

    def layout(self, i):
        r = self.r
        self.refs = r.random() < .4
        t = self.struct(4, True)
        kind, size = 'ref' if holds(t) else 'num', t.size
        comparable = '[]int' not in self.names(t)
        same = (lambda a, b: f'*{a} == *{b}') if comparable else (lambda a, b: f'reflect.DeepEqual({a}, {b})')
        every = self.places('x', t)
        first = r.choice([p for p in every if p[1].kind == 'num'] or every)
        out = [f'func mk{i}() *{t.name} {{\n\tv := {self.lit(t)}\n\treturn &v\n}}\n\n']
        body = []
        add = lambda k, code: body.append(f'\tchk(key+".{k}", func() any {{\n\t\tx := h()\n\t\t{code}\n\t}})\n')
        add('fmt.v', 'return fmt.Sprintf("%v", x)')
        add('fmt.plus', 'return fmt.Sprintf("%+v %+v", x, *x)')
        add('fmt.sharp', 'return fmt.Sprintf("%#v", *x)')
        add('bin.write', 'var b bytes.Buffer\n\t\terr := binary.Write(&b, binary.LittleEndian, x)\n\t\treturn fmt.Sprint(err, b.Bytes(), binary.Size(x))')
        add('bin.read', f'var b bytes.Buffer\n\t\tbinary.Write(&b, binary.BigEndian, x)\n\t\ty := new({t.name})\n\t\terr := binary.Read(&b, binary.BigEndian, y)\n\t\treturn fmt.Sprint(err, {same("x", "y")}, *y)')
        for pk, ext in (('json', 'json.Marshal(x)'), ('xml', 'xml.Marshal(x)')):
            add(f'{pk}.write', f'b, err := {ext}\n\t\treturn fmt.Sprint(string(b), err)')
        add('json.read', f'b, _ := json.Marshal(x)\n\t\ty := new({t.name})\n\t\terr := json.Unmarshal(b, y)\n\t\treturn fmt.Sprint(err, {same("x", "y")}, *y)')
        add('xml.read', f'b, _ := xml.Marshal(x)\n\t\ty := new({t.name})\n\t\terr := xml.Unmarshal(b, y)\n\t\treturn fmt.Sprint(err, *y)')
        add('gob.both', f'var b bytes.Buffer\n\t\te1 := gob.NewEncoder(&b).Encode(x)\n\t\ty := new({t.name})\n\t\te2 := gob.NewDecoder(&b).Decode(y)\n\t\treturn fmt.Sprint(e1, e2, {same("x", "y")}, *y)')
        add('deq.same', f'return reflect.DeepEqual(x, mk{i}())')
        add('deq.other', f'y := mk{i}()\n\t\t{first[0].replace("x", "y", 1)} = {self.lit(first[1])}\n\t\treturn fmt.Sprint(reflect.DeepEqual(x, y), reflect.DeepEqual(*x, *y))')
        some = r.sample(every, min(len(every), 9))
        for e, u, _, _ in some:
            q, name, n = self.through(e), e[1:].lstrip('.'), u.name
            add(f'get.{name}', f'v := {q}\n\t\treturn fmt.Sprint(v.Interface(), v, v.Type(), v.CanSet())')
            add(f'set.{name}', f'{q}.Set(reflect.ValueOf({self.lit(u)}))\n\t\treturn fmt.Sprint({e}, *x)')
            add(f'dir.{name}', f'v := {q}\n\t\t{e} = {self.lit(u)}\n\t\treturn fmt.Sprint(v.Interface(), v)')
            add(f'adr.eq.{name}', f'a, b := {q}.Addr().Interface(), {q}.Addr().Interface()\n\t\treturn fmt.Sprint(a == b, map[any]int{{a: 1}}[b])')
            add(f'adr.store.{name}', f'p := {q}.Addr().Interface().(*{n})\n\t\truntime.GC()\n\t\t*p = {self.lit(u)}\n\t\treturn fmt.Sprint({e}, *p, *x)')
            if not (u.kind == 'array' and u.elem.kind == 'array'):
                add(f'adr.name.{name}', f'return {q}.Addr().Interface() == any(&{e})')
            if u.kind == 'array':
                add(f'sub.slice.{name}', f'v := {q}.Slice(0, {u.n})\n\t\tv.Index({r.randrange(u.n)}).Set(reflect.ValueOf({self.lit(u.elem)}))\n\t\treturn fmt.Sprint({e}, v.Len(), v.Interface())')
                add(f'sub.swap.{name}', f'v := {q}.Slice(0, {u.n})\n\t\treflect.Swapper(v.Interface())(0, {u.n - 1})\n\t\treturn fmt.Sprint({e})')
                add(f'sub.copy.{name}', f'n := reflect.Copy({q}, reflect.ValueOf({self.lit(u)}))\n\t\treturn fmt.Sprint(n, {e})')
                add(f'sub.zero.{name}', f'v := {q}\n\t\tv.Index(0).SetZero()\n\t\ta := fmt.Sprint({e})\n\t\tv.SetZero()\n\t\treturn fmt.Sprint(a, {e})')
        inline = r.random() < .8
        out.append(f'func l{i}(key string, h func() *{t.name}) {{\n{"".join(body)}}}\n\n')
        cast = f'\tsink = (*[{size}]byte)(unsafe.Pointer(mk{i}()))[0]\n' if inline and kind == 'num' else f'\tsink = (*{t.name})(unsafe.Pointer(mk{i}())).{t.fields[0][0]}\n'
        wholes = [p for p in every if p[1].kind == 'array']
        if wholes and r.random() < .5:
            cast += f'\t{{\n\t\tx := mk{i}()\n\t\ta := {r.choice(wholes)[0]}\n\t\tsink = &a\n\t}}\n'
        roots = [('new', f'mk{i}'), ('local', f'func() *{t.name} {{ var v {t.name}; v = *mk{i}(); return &v }}'),
                 ('slice', f'func() *{t.name} {{ vs := make([]{t.name}, 3); vs[1] = *mk{i}(); return &vs[1] }}')]
        if kind == 'num' and inline:
            roots.append(('bytes', f'func() *{t.name} {{ b := make([]uint64, {(size + 7) // 8}); p := (*{t.name})(unsafe.Pointer(&b[0])); *p = *mk{i}(); return p }}'))
        cast = '\tfunc() {\n\t\tdefer func() { recover() }()\n' + cast + '\t}()\n'
        return out, cast, [f'\tl{i}("l{i}.{kind}.{n}", {f})\n' for n, f in roots]

    def names(self, t):
        return [t.name] + (self.names(t.elem) if t.kind == 'array' else [n for f in t.fields for n in self.names(f[1])] if t.kind == 'struct' else [])


HEAD = '''package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"unsafe"
)

var sink any

func chk(key string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(key, "= PANIC", e)
		}
	}()
	fmt.Println(key, "=", strings.ReplaceAll(fmt.Sprint(f()), "\\n", "|"))
}

'''


def main():
    first, count = int(sys.argv[1]), int(sys.argv[2])
    layouts = int(sys.argv[3]) if len(sys.argv) > 3 else 3
    for seed in range(first, first + count):
        g = Refl(random.Random(seed))
        made = [g.layout(i) for i in range(layouts)]
        d = os.path.join(os.environ['OUT'], f'rf{seed}')
        os.makedirs(d, exist_ok=True)
        with open(os.path.join(d, 'go.mod'), 'w') as f:
            f.write(f'module rf{seed}\n\ngo 1.24\n')
        with open(os.path.join(d, 'main.go'), 'w') as f:
            f.write(HEAD + '\n'.join(g.decl) + '\n' + ''.join(''.join(o) for o, _, _ in made) + 'func main() {\n' + ''.join(c for _, c, _ in made) + ''.join(''.join(l) for _, _, l in made) + '}\n')


if __name__ == '__main__':
    main()

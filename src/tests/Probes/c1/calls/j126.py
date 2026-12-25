# j126.py COUNTS GOFILE : prints a program of defer calls with that many arguments (15,16,17,18) for every kind of callee; writes the go calls to GOFILE.
import sys
forms=[]; 
out=['package main','','import "fmt"','','type V struct{ s string }','type E struct{ V }','type P struct{ *V }','type I interface{ M() }','']
Ns=[int(x) for x in sys.argv[1].split(',')]
body=[]
iface=[]
for n in Ns:
    ps=', '.join(f'a{i} int' for i in range(n)); s=' + '.join(f'a{i}' for i in range(n))
    out+= [f'func F{n}({ps}) {{ fmt.Println("F{n}", {s}) }}',f'func R{n}({ps}) int {{ fmt.Println("R{n}", {s}); return a0 }}',
     f'func X{n}(a0 int, rest ...int) {{ fmt.Println("X{n}", a0, len(rest), rest) }}',
     f'func G{n}[T any](g T, {", ".join(f"a{i} int" for i in range(1,n))}) {{ fmt.Println("G{n}", g, a1) }}',
     f'func Q{n}(p *int, {", ".join(f"a{i} int" for i in range(1,n))}) {{ fmt.Println("Q{n}", *p, a1) }}',
     f'func W{n}(w any, e error, st string, {", ".join(f"a{i} int" for i in range(3,n))}) {{ fmt.Println("W{n}", w, e, st, a3) }}',
     f'func (v V) MV{n}({ps}) {{ fmt.Println("MV{n}", v.s, {s}) }}',f'func (v *V) MP{n}({ps}) {{ fmt.Println("MP{n}", v.s, {s}) }}',
     f'func (v *V) MR{n}({ps}) (int, string) {{ fmt.Println("MR{n}", v.s, {s}); return a0, v.s }}',
     f'type I{n} interface{{ MV{n}({ps}) }}',f'type D{n} func({ps})','']
    args=lambda f='x':', '.join([f]+[str(i) for i in range(1,n)])
    A=args()
    for kw in ('defer','go'):
        def u(name,setup,call,after):
            f=f'{kw}_{name}_{n}'; wait='\n\tdefer wait()' if 0 else ''
            c=call
            out.append(f'func {f}() {{\n\tx := 1\n\t{setup}\n\t{kw} {c}\n\t{after}\n\tx = 100\n\t_ = x\n}}\n'); body.append((kw,f))
        u('func','_ = 0',f'F{n}({A})','_ = 0')
        u('result','_ = 0',f'R{n}({A})','_ = 0')
        u('variadic','_ = 0',f'X{n}({A})','_ = 0')
        u('spread','r := []int{1, 2}',f'X{n}(x, r...)','r[0] = 9; r = nil')
        u('generic','_ = 0',f'G{n}({args(chr(34)+"g"+chr(34))})','_ = 0')
        u('ptrarg','_ = 0',f'Q{n}({args("&x")})','_ = 0')
        u('boxed','_ = 0',f'W{n}(x, nil, "st", {", ".join(str(i) for i in range(3,n))})','_ = 0')
        u('value','v := V{"a"}',f'v.MV{n}({A})','v.s = "b"')
        u('ptr','v := &V{"a"}',f'v.MP{n}({A})','v = &V{"b"}')
        u('ptrvalue','v := &V{"a"}',f'v.MV{n}({A})','v.s = "b"; v = &V{"c"}')
        u('addr','v := V{"a"}',f'v.MP{n}({A})','v.s = "b"')
        u('methres','v := &V{"a"}',f'v.MR{n}({A})','v = &V{"b"}')
        u('promoted','v := E{V{"a"}}',f'v.MV{n}({A})','v.s = "b"')
        u('promptr','v := P{&V{"a"}}',f'v.MP{n}({A})','v.V = &V{"b"}')
        u('iface',f'var v I{n} = V{{"a"}}',f'v.MV{n}({A})','v = V{"b"}')
        u('expr','v := V{"a"}',f'V.MV{n}(v, {A})','v.s = "b"')
        u('exprptr','v := &V{"a"}',f'(*V).MP{n}(v, {A})','v = &V{"b"}')
        u('funcvar',f'f := F{n}',f'f({A})','f = nil')
        u('defined',f'f := D{n}(F{n})',f'f({A})','f = nil')
        u('field',f'h := struct{{ f func({ps}) }}{{F{n}}}',f'h.f({A})','h.f = nil')
        u('lit','_ = 0',f'func({ps}) {{ fmt.Println("lit", x, {s}) }}({A})','_ = 0')
        u('mval','v := V{"a"}\n\tf := v.MV'+str(n),f'f({A})','v.s = "b"; f = nil')
        u('elem','vs := []*V{{"a"}, {"b"}}\n\ti := 0',f'vs[i].MP{n}({A})','i = 1; vs[0] = vs[1]')
        u('call','mk := func(s string) *V { fmt.Println("mk", s); return &V{s} }',f'mk("a").MP{n}({A})','fmt.Println("after")')
out.append('func main() {')
for kw,f in body:
    if kw=='defer': out.append(f'\tfmt.Println("{f}:"); {f}()')
out.append('}\n')
gof='\n'.join(out)
# go forms: every callee prints, so run each with a channel is not possible; wait by yielding until its line is out
pre='''
'''
lines=[f'\tfmt.Println("{f}:"); {f}(); time.Sleep(20 * time.Millisecond)' for kw,f in body if kw=='go']
gof=gof.replace('import "fmt"','import (\n\t"fmt"\n\t"time"\n)')
i=gof.rindex('}\n'); gof=gof[:i]+'\n'.join(lines)+'\n}\n'
open(sys.argv[2],'w').write(gof)

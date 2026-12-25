# genarr.py SEED CASES NAME: GENERIC code only, T a type that holds an array: nil, zero and made values of T become any and are compared, asserted,
# switched, used as map keys, printed with %T and %v. One line for a question. A type switch asks one type at a time, so that 1.26.11.1 builds it.
import os,random,sys,subprocess,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
# underlying types and their made values; the twins differ in the array's length alone
TY={'[2]int':['[2]int{1, 2}','[2]int{}'],'[3]int':['[3]int{1, 2, 3}'],'[2]string':['[2]string{"a"}'],'[2][3]int':['[2][3]int{{1}, {2}}'],'[0]int':['[0]int{}'],
 '[][2]int':['[][2]int{{1, 2}}','[][2]int{}','make([][2]int, 1)','make([][2]int, 0, 3)'],'[][3]int':['[][3]int{{1}}','[][3]int{}'],'[][2][3]int':['[][2][3]int{{{1}}}'],
 'map[string][2]int':['map[string][2]int{"a": {1, 2}}','map[string][2]int{}','make(map[string][2]int)'],'map[string][3]int':['map[string][3]int{"a": {1}}','map[string][3]int{}'],'map[[2]int]string':['map[[2]int]string{{1, 2}: "x"}','map[[2]int]string{}'],
 '*[2]int':['&[2]int{1, 2}','new([2]int)'],'*[3]int':['&[3]int{1}'],'func([2]int)':['func([2]int) {}'],'func([3]int)':['func([3]int) {}'],'func() [2]int':['func() [2]int { return [2]int{1} }'],
 'chan [2]int':['make(chan [2]int)','make(chan [2]int, 1)'],'chan [3]int':['make(chan [3]int)'],'[]*[2]int':['[]*[2]int{{1, 2}}','[]*[2]int{nil}'],
 'struct{ A [2]int }':['struct{ A [2]int }{[2]int{1}}'],'struct{ S [][2]int }':['struct{ S [][2]int }{[][2]int{{1}}}'],'Box[[2]int]':['Box[[2]int]{[2]int{1}}'],'Box[[][2]int]':['Box[[][2]int]{[][2]int{{1}}}'],'*Box[[2]int]':['&Box[[2]int]{}']}
NAMES={}; decl=''
for i,(t,v) in enumerate(list(TY.items())):
    if t.startswith('*') or 'Box' in t or t.startswith('func'): continue   # 1.26.11.1 does not build a defined func type as a type argument
    d='D'+str(i); decl+=f'type {d} {t}\n'; NAMES[d]=t
D=dict(TY)
for d,t in NAMES.items(): D[d]=[f'{d}({x})' for x in TY[t]]
D['DP']=['DP(&[2]int{1})']; decl+='type DP *[2]int\n'
NIL={t for t in D if (NAMES.get(t,t))[:2] in('[]','ma','*[','*B','fu','ch') or t=='DP'}
CMP={t for t in D if (NAMES.get(t,t))[:2] not in('[]','ma','fu') and 'S []' not in NAMES.get(t,t) and '[][' not in NAMES.get(t,t) or t=='DP'}
HEAD='''package main

import (
	"fmt"
	"strings"
)

type Box[T any] struct{ V T }

func (b Box[T]) Any() any         { return b.V }
func (b Box[T]) Is(w any) bool    { return any(b.V) == w }
func (b *Box[T]) Zero() any       { var z T; return z }
func (b Box[T]) As(v any) string  { x, ok := v.(T); return fmt.Sprintf("%T %v", x, ok) }

func ask(id string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0])
		}
	}()
	fmt.Println(id, f())
}

func box[T any](v T) any              { return v }
func zero[T any]() any                { var z T; return z }
func fresh[T any]() any               { return *new(T) }
func same[T any](a, b T) bool         { return any(a) == any(b) }
func isZero[T any](v T) bool          { var z T; return any(v) == any(z) }
func eqAny[T any](v T, w any) bool    { return any(v) == w }
func eqTyped[T comparable](a, b T) bool { return a == b }
func as[T any](v any) bool            { _, ok := v.(T); return ok }
func must[T any](v any) any           { return v.(T) }
func sw[T any](v any) bool {
	switch v.(type) {
	case T:
		return true
	}
	return false
}
func swv[T any](v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case T:
		return fmt.Sprintf("T %T %v", x, any(x) == nil)
	default:
		return "other"
	}
}
func typ[T any](v T) string   { return fmt.Sprintf("%T", v) }
func val[T any](v T) string   { return fmt.Sprintf("%v", v) }
func goval[T any](v T) string { return fmt.Sprintf("%#v", v) }
func typz[T any]() string     { var z T; return fmt.Sprintf("%T", z) }
func valz[T any]() string     { var z T; return fmt.Sprintf("%v", z) }
func typp[T any]() string     { return fmt.Sprintf("%T", new(T)) }
func key[T any](v T, w any) int { m := map[any]int{v: 1}; return m[w] }
func keys[T any](v T) int     { var z T; m := map[any]int{v: 1}; m[z] = 2; return len(m)*10 + m[v] }
func sl[T any](v T) string    { return fmt.Sprintf("%T %T", []T{v}, []any{v}[0]) }
func slz[T any]() string      { s := make([]T, 1); return fmt.Sprintf("%T %v", s[0], s) }
func mp[T any](v T) string    { m := map[string]T{"a": v}; return fmt.Sprintf("%T %T %T", m, m["a"], m["b"]) }
func ch[T any](v T) any       { c := make(chan T, 1); c <- v; return <-c }
func arr[T any](v T) string   { a := [2]T{v}; return fmt.Sprintf("%T %T", a, a[1]) }
func st[T any](v T) any       { return struct{ V T }{v}.V }
func clo[T any](v T) any      { f := func() T { return v }; return f() }
func vari[T any](v ...T) any  { return v }
func pass[T any](v T) any     { return box(v) }
func pp[T any](v T) any       { p := &v; return *p }
func bothOf[T, U any](v T) bool { _, ok := any(v).(U); return ok }

'''
out=[HEAD,decl]; asks=[]; K=list(D); H=[t for t in K if t not in CMP]
def V(t): return pick(([f'{t}(nil)' if t[0] not in '*f<' else f'({t})(nil)']*2 if t in NIL else [f'*new({t})'])+D[t]*1)
def twin(t):
    u=NAMES.get(t,t); near=[x for x in K if x!=t and (NAMES.get(x,x).replace('3','2')==u.replace('3','2'))]
    return pick(near) if near and P(.7) else pick(K)
def U(t):   # an interface value from a T: generic, or direct
    v=V(t); return pick([f'any({v})',f'box[{t}]({v})',f'zero[{t}]()',f'fresh[{t}]()',f'pass[{t}]({v})',f'ch[{t}]({v})',f'st[{t}]({v})',f'clo[{t}]({v})',f'pp[{t}]({v})',f'Box[{t}]{{{v}}}.Any()',f'(&Box[{t}]{{}}).Zero()'])
for c in range(N):
    t=pick(K); u=twin(t); a,b=V(t),V(t)
    for _ in range(3):
        x=pick([f'same[{t}]({a}, {b})',f'isZero[{t}]({a})',f'eqAny[{t}]({a}, {U(pick([t,t,u]))})',f'eqTyped[{t}]({a}, {b})',f'as[{t}]({U(pick([t,t,u]))})',f'as[{u}]({U(t)})',f'must[{t}]({U(pick([t,t,t,u]))}) == nil',f'fmt.Sprintf("%T", must[{t}]({U(t)}))',f'sw[{t}]({U(pick([t,u]))})',f'swv[{pick([t,u])}]({U(t)})',f'typ[{t}]({a})',f'val[{t}]({a})',f'goval[{t}]({a})',f'typz[{t}]()',f'valz[{t}]()',f'typp[{t}]()',f'key[{t}]({a}, {U(pick([t,t,u]))})',f'keys[{t}]({a})',f'sl[{t}]({a})',f'slz[{t}]()',f'mp[{t}]({a})',f'arr[{t}]({a})',f'fmt.Sprintf("%T", vari[{t}]({a}))',f'fmt.Sprintf("%T", vari[{t}]())',f'bothOf[{t}, {pick([t,u])}]({a})',f'fmt.Sprintf("%T", {U(t)})',f'{U(t)} == {U(pick([t,t,u]))}',f'Box[{t}]{{{a}}}.Is({U(pick([t,t,u]))})',f'Box[{t}]{{}}.As({U(pick([t,u]))})',f'fmt.Sprintf("%T %T", Box[{t}]{{{a}}}, zero[Box[{t}]]())',f'func() any {{ _, ok := {U(t)}.({pick([t,u])}); return ok }}()'])
        if 'func()' in x and P(0): continue
        if ('goval' in x or 'val[' in x) and ('chan' in NAMES.get(t,t) or 'func' in NAMES.get(t,t) or '*' in NAMES.get(t,t) or t=='DP') and '(nil)' not in x: continue   # an address
        asks.append((c,x))
keep=list(enumerate(asks)); os.makedirs(name,exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
for _ in range(10):
    s='\n'.join(out)+'\n'; base=s.count('\n'); s+=''.join(f'func q{i}() any {{ return {x} }}\n' for i,(c,x) in keep)+'\nfunc main() {\n'+''.join(f'\task("q{i}", q{i})\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k

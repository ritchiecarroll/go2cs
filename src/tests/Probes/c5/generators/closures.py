# closures.py OUTDIR [PROGRAM...] : writes Go programs that change a variable while a closure, a defer, a goroutine or a method value
# holds it, and print what the holder reads. It takes every kind of holder (C) with every kind of write (W, and E at a function's
# end), for each type (T) and each place the variable can stand: a local, a parameter, a named result, the variable of a loop.
# Nothing is random: the same call writes the same files. closures.skip names the cells that Go refuses to compile.
# Without PROGRAM it writes all of them; a PROGRAM is TYPE_PLACE, such as struct_param or slice_end.
import re,os,sys,collections
OUT=sys.argv.pop(1) if len(sys.argv)>1 else sys.exit('usage: closures.py OUTDIR [PROGRAM...]')
HERE=os.path.dirname(os.path.abspath(__file__))
# ---- types: go spelling, v1, v2, show expr over v, traits
T=collections.OrderedDict()
def ty(n,go,v1,v2,show,**k): T[n]=dict(go=go,v1=v1,v2=v2,show=show,**k)
ty('int','int','1','2','fmt.Sprint(v)',cmp=1,num=1,add=1)
ty('string','string','"a"','"b"','v',cmp=1,add=1)
ty('error','error','errors.New("a")','errors.New("b")','fmt.Sprint(v)',cmp=1)
ty('struct','S','S{A: 1, B: "a", K: [2]int{1, 1}}','S{A: 2, B: "b", K: [2]int{2, 2}, In: In{C: 5}}','fmt.Sprint(v)',cmp=1,meth=1,struct=1)
ty('array','[2]int','[2]int{1, 1}','[2]int{2, 2}','fmt.Sprint(v)',cmp=1,arr=1)
ty('darray','D','D{1, 1}','D{2, 2}','fmt.Sprint([2]int(v))',cmp=1,arr=1,meth=1)
ty('dint','N','1','2','fmt.Sprint(int(v))',cmp=1,num=1,add=1,meth=1)
ty('slice','[]int','[]int{1, 1}','[]int{2, 2}','fmt.Sprint(v)',slice=1)
ty('map','map[string]int','map[string]int{"a": 1}','map[string]int{"b": 2}','fmt.Sprint(v)')
ty('iface','any','any(1)','any("b")','fmt.Sprint(v)',cmp=1)
ty('stringer','fmt.Stringer','fmt.Stringer(N(1))','fmt.Stringer(S{A: 2})','v.String()',cmp=1)
ty('ptr','*int','ptr(1)','ptr(2)','fmt.Sprint(*v)',cmp=1)
ty('pstruct','*S','&S{A: 1}','&S{A: 2}','v.String()',cmp=1)
ty('func','func() int','func() int { return 1 }','func() int { return 2 }','fmt.Sprint(v())')
ty('chan','chan int','make(chan int, 1)','make(chan int, 2)','fmt.Sprint(cap(v))',cmp=1)
for n,go,a,b in [('tpstruct','S',*[T['struct'][k] for k in('v1','v2')]),('tparray','[2]int','[2]int{1, 1}','[2]int{2, 2}'),('tpint','int','1','2'),('tpslice','[]int','[]int{1, 1}','[]int{2, 2}'),('tpgen','G[int]','G[int]{V: 1, A: [2]int{1, 1}}','G[int]{V: 2, A: [2]int{2, 2}}')]:
    ty(n,'T',a,b,'fmt.Sprint(any(v))',tp=go)
ty('gstruct','G[T]','G[int]{V: 1, A: [2]int{1, 1}}','G[int]{V: 2, A: [2]int{2, 2}}','fmt.Sprint(v)',tp='int',tpv=1,gen=1,meth=1)
# ---- closures: (pre, make, use, global make, global use, declared make)
R='out(id, show(x))'
C=collections.OrderedDict()
def cl(n,make,use,pre='',decl=None,gmake=None,guse=None,need=None): C[n]=dict(make=make,use=use,pre=pre,decl=decl,gmake=gmake,guse=guse,need=need)
cl('defer','defer func() { %s }()'%R,'',gmake='defer func() { %s }()'%R,guse='')
cl('defernamed','g = func() { %s }\ndefer g()'%R,'','var g func()\n_ = g',decl='g := func() { %s }\ndefer g()'%R,gmake='gf = func() { %s }\ndefer gf()'%R,guse='')
cl('deferarg','defer func(y V) { out(id, show(y)+show(x)) }(x)','',gmake='defer func(y V) { out(id, show(y)+show(x)) }(x)',guse='')
cl('go','go func() { <-start; %s; close(done) }()'%R,'close(start)\n<-done','start, done := make(chan bool), make(chan bool)',gmake='gstart, gdone = make(chan bool), make(chan bool)\ngo func() { <-gstart; %s; close(gdone) }()'%R,guse='close(gstart)\n<-gdone')
cl('kept','g = func() { %s }'%R,'g()','var g func()',decl='g := func() { %s }'%R,gmake='gf = func() { %s }'%R,guse='gf()')
cl('get','g = func() V { return x }','out(id, show(g()))','var g func() V',decl='g := func() V { return x }',gmake='get := func() V { return x }\ngf = func() { out(id, show(get())) }',guse='gf()')
cl('instruct','h = holder{f: func() { %s }}'%R,'h.f()','var h holder',decl='h := holder{f: func() { %s }}'%R,gmake='gh = &holder{f: func() { %s }}'%R,guse='gh.f()')
cl('inmap','m["k"] = func() { %s }'%R,'m["k"]()','m := map[string]func(){}',decl='m := map[string]func(){"k": func() { %s }}'%R,gmake='gm = map[string]func(){"k": func() { %s }}'%R,guse='gm["k"]()')
cl('inslice','fs = append(fs, func() { %s })'%R,'for _, f := range fs {\nf()\n}','var fs []func()',decl='fs := []func(){func() { %s }}'%R,gmake='gs = append(gs[:0], func() { %s })'%R,guse='gs[0]()')
cl('returned','g = func() func() { return func() { %s } }()'%R,'g()','var g func()',decl='g := func() func() { return func() { %s } }()'%R,gmake='gf = func() func() { return func() { %s } }()'%R,guse='gf()')
cl('passed','later(func() { %s })'%R,'runLater()',gmake='later(func() { %s })'%R,guse='runLater()')
cl('iter','it = func(yield func(V) bool) { yield(x) }','for y := range it {\nout(id, show(y))\n}','var it func(func(V) bool)',decl='it := func(yield func(V) bool) { yield(x) }',gmake='it := func(yield func(V) bool) { yield(x) }\ngf = func() {\nfor y := range it {\nout(id, show(y))\n}\n}',guse='gf()')
cl('nested','g = func() { func() { %s }() }'%R,'g()','var g func()',decl='g := func() { func() { %s }() }'%R,gmake='gf = func() { func() { %s }() }'%R,guse='gf()')
cl('nestdefer','g = func() { h := func() { %s }; defer h() }'%R,'g()','var g func()',decl='g := func() { h := func() { %s }; defer h() }'%R,gmake='gf = func() { h := func() { %s }; defer h() }'%R,guse='gf()')
cl('loopbody','g = func() {\nfor range 1 {\n%s\n}\n}'%R,'g()','var g func()',decl='g := func() {\nfor range 1 {\n%s\n}\n}'%R,gmake='gf = func() {\nfor range seq(1) {\n%s\n}\n}'%R,guse='gf()')
cl('copyin','g = func() { y := x; out(id, show(y)) }','g()','var g func()',decl='g := func() { y := x; out(id, show(y)) }',gmake='gf = func() { y := x; out(id, show(y)) }',guse='gf()')
P={'struct':'fmt.Sprint(x.A, x.K[1], x.In.C)','arr':'fmt.Sprint(x[1])','slice':'fmt.Sprint(len(x), x[0])','gen':'fmt.Sprint(x.V, x.A[1])'}
cl('part','g = func() { out(id, @P) }','g()','var g func()',decl='g := func() { out(id, @P) }',gmake='gf = func() { out(id, @P) }',guse='gf()',need='part')
cl('partdefer','defer func() { out(id, @P) }()','',gmake='defer func() { out(id, @P) }()',guse='',need='part')
cl('mvptr','g = x.ShowP','out(id, g())','var g func() string',decl='g := x.ShowP',gmake='g := x.ShowP\ngf = func() { out(id, g()) }',guse='gf()',need='meth')
cl('mvval','g = x.ShowV','out(id, g())','var g func() string',decl='g := x.ShowV',gmake='g := x.ShowV\ngf = func() { out(id, g()) }',guse='gf()',need='meth')
cl('defermp','defer x.OutP(id)','',gmake='defer x.OutP(id)',guse='',need='meth')
cl('defermv','defer x.OutV(id)','',gmake='defer x.OutV(id)',guse='',need='meth')
cl('callmp','g = func() { x.OutP(id) }','g()','var g func()',decl='g := func() { x.OutP(id) }',gmake='gf = func() { x.OutP(id) }',guse='gf()',need='meth')
cl('ptrkept','g = func() { }','','',gmake='p := &x\ngf = func() { out(id, show(*p)) }',guse='gf()',need='endonly')
cl('ptrpassed','g = func() { }','','',gmake='laterp(&x, func(y V) { out(id, show(y)) })',guse='runLater()',need='endonly')
cl('slicekept','g = func() { }','','',gmake='s := x[:]\ngf = func() { out(id, fmt.Sprint(s)) }',guse='gf()',need='endarr')
cl('fieldptr','g = func() { }','','',gmake='p := &x.A\nq := x.K[:]\ngf = func() { out(id, fmt.Sprint(*p, q)) }',guse='gf()',need='endstruct')
cl('helper','g = func() { }','','',gmake='help := func() { %s }\ngf = func() { help() }'%R,guse='gf()',need='endonly')
cl('helpergo','g = func() { }','','',gmake='gstart, gdone = make(chan bool), make(chan bool)\nhelp := func() { <-gstart; %s; close(gdone) }\ngo help()'%R,guse='close(gstart)\n<-gdone',need='endonly')
cl('writer','g = func() { }','','',gmake='gf = func() { %s; x = v1; %s }'%(R,R),guse='gf()',need='endonly')
# ---- writes
W=collections.OrderedDict()
def w(n,code,pre='',need=None,no=(),loop=0): W[n]=dict(code=code,pre=pre,need=need,no=no,loop=loop)
w('none','')
w('assign','x = v2')
w('paren','(x) = v2')
w('tuple','var y V\nx, y = v2, x\n_ = y')
w('swap','y := v2\nx, y = y, x')
w('op','x += v2',need='add'); w('inc','x++',need='num')
w('redef','x, ok := v2, true\n_ = ok',no=('loop','blockloop'))
w('redefcall','x, ok := two(v2)\n_ = ok',no=('loop','blockloop'))
w('call2','x, _ = two(v2)')
w('mapok','x, _ = map[int]V{1: v2}[1]')
w('assertok','x, _ = any(v2).(V)')
w('rangeval','for _, x = range []V{v1, v2} {\n}')
w('rangearr','for _, x = range [2]V{v1, v2} {\n}')
w('rangekeyint','for x = range V(4) {\n}',need='num')
w('rangekey','for x = range map[V]bool{v2: true} {\n}',need='cmp')
w('rangefunc','for x = range seq(v2) {\n}')
w('rangefunc2','for _, x = range seq2(v2) {\n}')
w('rangefuncbody','for y := range seq(v2) {\nx = y\n}')
w('rangechan','for x = range ch(v2) {\nbreak\n}')
w('recv','x = <-ch(v2)'); w('recvok','x, _ = <-ch(v2)')
w('select','select {\ncase x = <-ch(v2):\n}')
w('selectok','ok := false\nselect {\ncase x, ok = <-ch(v2):\n}\n_ = ok')
w('ifinit','if x = v2; true {\n}'); w('ifelse','if false {\n} else if x = v2; true {\n}')
w('swinit','switch x = v2; {\ndefault:\n}'); w('tsinit','switch x = v2; any(x).(type) {\ndefault:\n}')
w('swbody','switch {\ncase true:\nx = v2\n}'); w('tsbody','switch y := any(v2).(type) {\ncase V :\nx = y\n}')
w('forinit','for x = v2; ; {\nbreak\n}')
w('forpost','for i := 0; i < 1; i, x = i+1, v2 {\n}')
w('block','{\nx = v2\n}')
w('addrbefore','*p = v2',pre='p := &x'); w('addrafter','p := &x\n*p = v2'); w('addrcall','set(&x, v2)')
w('addrstruct','h2.p = &x\n*h2.p = v2',pre='h2 := struct{ p *V }{}')
w('ptrptr','**q = v2',pre='p := &x\nq := &p')
w('addrlit','*(&x) = v2')
w('closure','c := func() { x = v2 }\nc()'); w('closurebefore','c()',pre='c := func() { x = v2 }')
w('iife','func() { x = v2 }()'); w('closure2','func() { func() { x = v2 }() }()')
w('closureparam','func(p *V) { *p = v2 }(&x)')
w('goroutine','dn := make(chan bool)\ngo func() {\nmu.Lock()\ndefer mu.Unlock()\nx = v2\nclose(dn)\n}()\n<-dn')
w('recover','func() {\ndefer func() {\nif recover() != nil {\nx = v2\n}\n}()\npanic(1)\n}()')
w('deferin','func() {\ndefer func() { x = v2 }()\n}()')
w('goto','again:\nif n == 1 {\nx = v2\n} else {\n{MAKE}\nn++\ngoto again\n}',pre='n := 0',loop=1)
w('for','for i := range 2 {\nif i == 1 {\nx = v2\nbreak\n}\n{MAKE}\n}',loop=1)
w('labelcont','outer:\nfor i := 0; i < 2; i++ {\nfor {\nif i == 1 {\nx = v2\nbreak outer\n}\n{MAKE}\ncontinue outer\n}\n}',loop=1)
w('postwrap','for i := 0; i < 1; i, x = i+1, v2 {\n{MAKE}\n}',loop=1)
w('rangewrap','first := true\nfor _, x = range []V{v1, v2} {\nif first {\n{MAKE}\n}\nfirst = false\n}',loop=1)
w('condwrap','for i := 0; i < 2 && set(&x, []V{v1, v2}[i]); i++ {\nif i == 0 {\n{MAKE}\n}\n}',loop=1)
w('field','x.A = 2\nx.B = "f"',need='struct'); w('fieldinc','x.A++\nx.In.C += 3',need='struct')
w('fieldarr','x.K[1] = 7',need='struct'); w('fieldslice','k := x.K[:]\nk[0], k[1] = 8, 9',need='struct')
w('fieldslicebefore','k[0], k[1] = 8, 9',pre='k := x.K[:]',need='struct')
w('fieldptr','p := &x.In.C\n*p = 9',need='struct'); w('fieldptrbefore','*p = 9',pre='p := &x.In.C',need='struct')
w('fieldrange','for x.A = range 6 {\n}',need='struct'); w('fieldrangekv','for x.A, x.K[1] = range []int{7, 8} {\n}',need='struct')
w('fieldselect','select {\ncase x.K[0] = <-ch(6):\n}',need='struct'); w('fieldtuple','x.A, x.K[1] = 6, 7',need='struct')
w('fieldcall','x.A, _ = two(6)',need='struct'); w('fieldmeth','x.In.Bump()',need='struct'); w('fieldmv','b()',pre='b := x.In.Bump',need='struct')
w('promoted','x.Raise()',need='struct'); w('fieldcopy','copy(x.K[:], []int{4, 4})',need='struct'); w('fieldrec','for i := range x.K {\nx.K[i] += 5\n}',need='struct')
w('elem','x[0] = v2[0]\nx[1] = 5',need='arr'); w('eleminc','x[1]++',need='arr')
w('slicebefore','s[0], s[1] = 8, 9',pre='s := x[:]',need='arr'); w('sliceafter','s := x[:]\ns[0], s[1] = 8, 9',need='arr')
w('slicecall','fill(x[1:])',need='arr'); w('copy','copy(x[:], []int{4, 4})',need='arr'); w('elemptr','p := &x[1]\n*p = 7',need='arr')
w('elemptrbefore','*p = 7',pre='p := &x[1]',need='arr'); w('elemrange','for i := range x {\nx[i] += 5\n}',need='arr'); w('elemrange2','for _, x[1] = range []int{3, 6} {\n}',need='arr')
w('arrptr','p := &x\np[1] = 7',need='arr'); w('arrptrrange','for i, y := range &x {\nx[i] = y + 4\n}',need='arr')
w('selem','x[0] = 5',need='slice'); w('append','x = append(x, 5)',need='slice'); w('reslice','x = x[:1]',need='slice')
w('meth','x.Set(v2)',need='meth'); w('methval','f := x.Set\nf(v2)',need='meth'); w('methvalbefore','f(v2)',pre='f := x.Set',need='meth')
w('methexpr','(*V).Set(&x, v2)',need='meth'); w('methiface','var i setter = &x\ni.SetAny(v2)',need='meth'); w('methptr','(&x).Set(v2)',need='meth')
w('methdefer','func() {\ndefer x.Set(v2)\n}()',need='meth'); w('methgo','x.SetDone(v2)',need='meth')
# writes at the function's end: reader runs after
E=collections.OrderedDict([
 ('ret',('','return v2',0)),('retbare',('','x = v2\nreturn',0)),('retcall',('','return id1(v2)',0)),('ret2',('','return v2, true',1)),
 ('retcall2',('','return two(v2)',1)),('retpart',('','return v2, x == nil',9)),('retif',('','if len(id) > 0 {\nreturn v2\n}\nreturn x',0)),
 ('retloop',('','for range 3 {\nreturn v2\n}\nreturn x',0)),('retsw',('','switch {\ncase len(id) > 0:\nreturn v2\n}\nreturn x',0)),('retself',('','return x',0)),
 ('retpanic',('','defer func() { recover() }()\nreturn boom(v2)',0)),('retidx',('','defer func() { recover() }()\nreturn []V{v2}[len(id)]',0)),('retblock',('','{\nvar y V = v2\nreturn y\n}',0)),('retafter',('','x = v2\nreturn x',0)),('retrange',('','for y := range seq(v2) {\nreturn y\n}\nreturn x',0)),('retsel',('','select {\ncase y := <-ch(v2):\nreturn y\n}',0)),
 ('deferw',('','defer func() { x = v2 }()\nreturn',0)),('deferrec',('','defer func() {\nif recover() != nil {\nx = v2\n}\n}()\npanic(1)',0)),
 ('deferset',('','defer set(&x, v2)\nreturn',0)),('deferlate',('','defer func() {\ndefer func() { x = v2 }()\n}()\nreturn',0))])
END=False
def okneed(t,need):
    if need is None: return True
    if need=='endonly': return END
    if need=='endarr': return END and bool(t.get('arr'))
    if need=='endstruct': return END and bool(t.get('struct'))
    if need=='part': return any(t.get(k) for k in('struct','arr','slice','gen'))
    return bool(t.get(need))
def part(t):
    for k in('struct','arr','slice','gen'):
        if t.get(k): return P[k]
MAIN='''package main

import (
	"errors"
	"fmt"
	"sync"
)

var _ = errors.New

type In struct{ C int }

func (i *In) Bump() { i.C += 10 }

type Up struct{ U int }

func (u *Up) Raise() { u.U++ }

type S struct {
	A int
	B string
	K [2]int
	In In
	Up
}

func (s S) String() string { return fmt.Sprint(s.A, s.B, s.K, s.In.C, s.U) }

type D [2]int
type N int

func (n N) String() string { return fmt.Sprint("N", int(n)) }

type G[T any] struct {
	V T
	A [2]int
}
type setter interface{ SetAny(v any) }
type holder struct{ f func() }

var (
	gf            func()
	gh            *holder
	gm            map[string]func()
	gs            []func()
	gstart, gdone chan bool
	mu            sync.Mutex
	kept          []func()
)

func later(f func()) { kept = append(kept[:0], f) }
func laterp[E any](p *E, f func(E)) { later(func() { f(*p) }) }
func runLater()      { kept[0]() }
func out(id, s string) { fmt.Println(id, s) }
func ptr(i int) *int { return &i }
func two[E any](e E) (E, bool) { return e, true }
func boom[E any](e E) E { panic(1) }
func id1[E any](e E) E { return e }
func set[E any](p *E, e E) bool { *p = e; return true }
func fill(s []int) {
	for i := range s {
		s[i] = 6
	}
}
func ch[E any](e E) chan E { c := make(chan E, 1); c <- e; return c }
func seq[E any](e E) func(func(E) bool) { return func(y func(E) bool) { y(e) } }
func seq2[E any](e E) func(func(int, E) bool) { return func(y func(int, E) bool) { y(1, e) } }
'''
def meths(rt,ex,sh): return f'''
func (p *{rt}) Set(v {rt}) {{ *p = v }}
func (p *{rt}) SetAny(v any) {{ *p = v.({rt}) }}
func (p *{rt}) SetDone(v {rt}) {{ c := make(chan bool); go func() {{ *p = v; close(c) }}(); <-c }}
func (p *{rt}) ShowP() string {{ return {sh.replace("v","(*p)") if rt!="G[T]" else "fmt.Sprint(*p)"} }}
func (p {rt}) ShowV() string {{ return {sh.replace("v","p") if rt!="G[T]" else "fmt.Sprint(p)"} }}
func (p *{rt}) OutP(id string) {{ out(id, p.ShowP()) }}
func (p {rt}) OutV(id string) {{ out(id, p.ShowV()) }}
'''
def main():
    kinds=['local','param','result','loop','blockloop','end']; names=[]
    skip=set(open(HERE+'/closures.skip').read().split())
    only=sys.argv[1:]
    total=0
    for tn,t in T.items():
        V=t['go']; tp='[T any]' if t.get('tp') else ''; inst='['+t['tp']+']' if t.get('tp') else ''
        if t.get('tp') is not None and tn=='gstruct': inst='[int]'
        for kind in kinds:
            pn=f'{tn}_{kind}'
            if only and pn not in only: continue
            global END; END=kind=='end'
            d=f'{OUT}/{pn}'; os.makedirs(d,exist_ok=True)
            for f in os.listdir(d): os.remove(d+'/'+f)
            files=collections.OrderedDict(); calls=[]
            def sub(s): return re.sub(r'\bV\b(?!:)',lambda m:V,s) if tn!='gstruct' else re.sub(r'(?<![.\w])V\b(?!:)',lambda m:V,s)
            def emit(wn,cn,sig,body,callx):
                nonlocal total
                fn=f'{wn}_{cn}'; idv=f'{pn}/{wn}/{cn}'
                if idv in skip: return
                body=body.replace('@P',part(t) or '')
                files.setdefault(wn,[]).append(sub(f'func {fn}{tp}{sig} {{\nid := "{wn}/{cn}"\n{body}\n}}\n')); calls.append((wn,callx.replace('FN',fn+inst))); total+=1
            a,b=t['v1'],t['v2']
            if kind!='end':
                for wn,wd in W.items():
                    if not okneed(t,wd['need']) or kind in wd['no']: continue
                    for cn,cd in C.items():
                        if not okneed(t,cd['need']): continue
                        if wd['loop']: core='\n'.join(x for x in[cd['pre'],wd['pre'],wd['code'].replace('{MAKE}',cd['make']),cd['use']] if x)
                        elif cd['decl']: core='\n'.join(x for x in[wd['pre'],cd['decl'],wd['code'],cd['use']] if x)
                        else: core='\n'.join(x for x in[cd['pre'],wd['pre'],cd['make'],wd['code'],cd['use']] if x)
                        if kind=='local': emit(wn,cn,'(v1, v2 V)','x := v1\n'+core,f'FN({a}, {b})')
                        if kind=='param': emit(wn,cn,'(x, v1, v2 V)',core,f'FN({a}, {a}, {b})')
                        if kind=='result': emit(wn,cn,'(v1, v2 V) (x V)','x = v1\n'+core+'\nreturn',f'FN({a}, {b})')
                        if kind=='loop': 
                            if wd['loop'] and wn=='goto': continue
                            emit(wn,cn,'(v1, v2 V)','for _, x := range []V{v1} {\n'+core+'\n}',f'FN({a}, {b})')
                        if kind=='blockloop':
                            if wn=='goto': continue
                            emit(wn,cn,'(v1, v2 V)','for x, i := v1, 0; i < 2; i++ {\n'+core+'\n}',f'FN({a}, {b})')
            else:
                for wn,(pre,code,two) in E.items():
                    if two==9: continue
                    for cn,cd in C.items():
                        if not okneed(t,cd['need']): continue
                        res='(x V, ok bool)' if two else '(x V)'
                        emit(wn+'_top',cn,f'(v1, v2 V) {res}',f'x = v1\n{cd["gmake"]}\n{code}',f'FN({a}, {b})\n{cd["guse"]}')
                        code2=code
                        emit(wn+'_lit',cn,'(v1, v2 V)',f'f := func() {res} {{\nx = v1\n{cd["gmake"]}\n{code2}\n}}\nf()\n{cd["guse"]}',f'FN({a}, {b})')
                        if wn.startswith('defer'):
                            emit(wn+'_loc',cn,'(v1, v2 V)',f'x := v1\n{cd["gmake"]}\n{code}'.replace('panic(1)','defer func() { recover() }()\npanic(1)') if wn!='deferrec' else f'x := v1\n{cd["gmake"]}\n{code}',f'FN({a}, {b})\n{cd["guse"]}')
            m=MAIN
            if tn=='gstruct': m+=meths('G[T]','','fmt.Sprint(v)')
            else:
                m+=meths('S','','fmt.Sprint(v)')+meths('D','','fmt.Sprint([2]int(v))')+meths('N','','fmt.Sprint(int(v))')
            if tp: m+=sub(f'\nfunc show[T any](v V) string {{ return {t["show"]} }}\n')
            else: m+=f'\nfunc show(v {V}) string {{ return {t["show"]} }}\n'
            m+='\nfunc main() {\n'+'\n'.join(f'run_{wn}()' for wn in files)+'\n}\n'
            open(d+'/main.go','w').write(m); open(d+'/go.mod','w').write(f'module {pn}\n\ngo 1.24\n')
            for wn,fs in files.items():
                src='package main\n\n'+('import "fmt"\n\nvar _ = fmt.Sprint\n\n' if any('fmt.' in x for x in fs) or 'fmt.' in a+b else '')
                if 'errors.' in a+b: src=src.replace('package main\n\n','package main\n\nimport "errors"\n\n')
                src+='\n'.join(fs)+f'\nfunc run_{wn}() {{\n'+'\n'.join(c for x,c in calls if x==wn)+'\n}\n'
                open(d+f'/z_{wn}.go','w').write(src)
            names.append(pn)
    open(OUT+'/names','w').write('\n'.join(names)+'\n'); print(len(names),'programs',total,'functions')
main()

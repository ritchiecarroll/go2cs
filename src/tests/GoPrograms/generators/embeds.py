import random,sys,os
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); d=f'./{name}'
for x in('lib','mid'): os.makedirs(d+'/'+x,exist_ok=True)
open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.26\n')
open(d+'/lib/lib.go','w').write('''package lib

import "fmt"

type Sealed interface {
	Decode() string
	seal() string
	Take(a string, b ...int) (int, error)
}
type Small interface{ seal() string }
type Two interface {
	Small
	Decode() string
	open(n int) (string, bool)
}

type V struct{ Name string }

func (v V) Decode() string                        { return "decode " + v.Name }
func (v V) seal() string                          { return "seal " + v.Name }
func (v V) open(n int) (string, bool)             { return v.Name, n > 1 }
func (v V) Take(a string, b ...int) (int, error)  { return len(a) + len(b) + len(v.Name), nil }

type Counter struct{ Count int }

func (c *Counter) Decode() string                       { c.Count++; return fmt.Sprint("count ", c.Count) }
func (c *Counter) seal() string                         { c.Count += 10; return fmt.Sprint("sealed at ", c.Count) }
func (c *Counter) Take(a string, b ...int) (int, error) { c.Count += len(b); return c.Count, fmt.Errorf(a) }

type SealOnly struct{ S string }

func (s SealOnly) seal() string { return "only " + s.S }

type Text struct{ Txt string }

func (t Text) Decode() string                       { return "text " + t.Txt }
func (t Text) Take(a string, b ...int) (int, error) { return -len(b), nil }

type inner struct{ V }
type Holder struct{ inner }

func NewHolder(name string) Holder { return Holder{inner{V{name}}} }

type Gen[T any] struct {
	V
	Item T
}
type PGen[T any] struct {
	Item T
	*Counter
}

func Ask(value any) string {
	r := ""
	if s, ok := value.(Sealed); ok {
		n, err := s.Take("ab", 1, 2, 3)
		r += s.Decode() + ", " + s.seal() + fmt.Sprint(" ", n, err)
	} else {
		r += "no"
	}
	if s, ok := value.(Two); ok {
		x, y := s.open(2)
		r += fmt.Sprint("; two ", x, y, s.Decode())
	}
	switch s := value.(type) {
	case nil:
	case Small:
		r += "; small " + s.seal()
	}
	return r
}
''')
open(d+'/mid/mid.go','w').write(f'''package mid

import "{name}/lib"

type Mid struct{{ lib.V }}
type low struct{{ lib.V }}
type Twice struct {{
	low
	lib.V
}}
type seals struct{{}}

func (seals) seal() string {{ return "mid seal" }}

type Both struct {{
	seals
	lib.Holder
}}
type GTwice[T any] struct {{
	Held T
	*lib.Counter
	lib.Text
}}
type Over Twice

func NewTwice(s string) Twice {{ return Twice{{low{{lib.V{{s + "low"}}}}, lib.V{{s}}}} }}
func NewBoth(s string) Both  {{ return Both{{seals{{}}, lib.NewHolder(s)}} }}
''')
cnt=0
def lab():
    global cnt; cnt+=1; return f'"n{cnt}"'
base={ # embed text, field name, ctor
'lib.V':('V',lambda:f'lib.V{{Name: {lab()}}}'),'*lib.V':('V',lambda:f'&lib.V{{Name: {lab()}}}'),
'lib.Counter':('Counter',lambda:'lib.Counter{Count: 1}'),'*lib.Counter':('Counter',lambda:'&lib.Counter{Count: 2}'),
'lib.Text':('Text',lambda:f'lib.Text{{Txt: {lab()}}}'),'*lib.Text':('Text',lambda:f'&lib.Text{{Txt: {lab()}}}'),
'lib.SealOnly':('SealOnly',lambda:f'lib.SealOnly{{S: {lab()}}}'),'*lib.SealOnly':('SealOnly',lambda:f'&lib.SealOnly{{S: {lab()}}}'),
'lib.Holder':('Holder',lambda:f'lib.NewHolder({lab()})'),'lib.Sealed':('Sealed',lambda:f'lib.V{{Name: {lab()}}}'),
'lib.Gen[int]':('Gen',lambda:f'lib.Gen[int]{{V: lib.V{{Name: {lab()}}}}}'),'lib.PGen[string]':('PGen',lambda:'lib.PGen[string]{Counter: &lib.Counter{Count: 5}}'),
'mid.Mid':('Mid',lambda:f'mid.Mid{{V: lib.V{{Name: {lab()}}}}}'),'*mid.Mid':('Mid',lambda:f'&mid.Mid{{V: lib.V{{Name: {lab()}}}}}'),
'mid.Twice':('Twice',lambda:f'mid.NewTwice({lab()})'),'mid.Both':('Both',lambda:f'mid.NewBoth({lab()})'),
'mid.GTwice[int]':('GTwice',lambda:f'mid.GTwice[int]{{Counter: &lib.Counter{{Count: 7}}, Text: lib.Text{{Txt: {lab()}}}}}'),
'mid.Over':('Over',lambda:f'mid.Over(mid.NewTwice({lab()}))'),
'dec':('dec',lambda:'dec{}'),'*dec':('dec',lambda:'&dec{}'),'mine':('mine',lambda:'mine{}'),'fdec':('fdec',lambda:'fdec{}'),'fseal':('fseal',lambda:'fseal{}'),'taker':('taker',lambda:'taker{}'),
}
own={} 
decl=[]; main=[]
def shape(depthpool):
    k=random.choice([1,2,2,2,3]); out=[]; names=set()
    for _ in range(k*3):
        if len(out)==k: break
        pool=list(own) if own and random.random()<.45 else list(base)
        t=random.choice(pool); fn,_=(own.get(t) or base[t])
        if t in own and random.random()<.3 and not t.startswith('*') : t='*'+t
        if fn in names: continue
        names.add(fn); out.append((t,fn))
    return out
def ctor(t):
    p=t.startswith('*'); 
    if t in base: return base[t][1]()
    b=own[t.lstrip('*')][1](); return '&'+b if p else b
for i in range(N):
    e=shape(own); kind=random.choice(['named']*6+['generic']*3+['over']*2+['method']*2+['decoder']+['local'])
    n=f't{i}'; body='; '.join(t for t,_ in e)
    lit=lambda n=n,e=e,extra='':f'{n}{{'+', '.join(f'{fn}: {ctor(t)}' for t,fn in e)+'}'
    if kind=='local':
        main.append(f'\tfunc() {{\n\t\ttype {n} struct {{ {body} }}\n\t\tx := {lit()}\n\t\tshow("{n}", x)\n\t\tshow("*{n}", &x)\n\t}}()'); continue
    if kind=='generic':
        decl.append(f'type {n}[T any] struct {{ {body}; item{i} T }}'); full=f'{n}[int]'
        own[full]=(n,lambda full=full,e=e:f'{full}{{'+', '.join(f'{fn}: {ctor(t)}' for t,fn in e)+'}')
    else:
        full=n
        if kind=='over':
            decl.append(f'type {n}s struct {{ {body} }}\ntype {n} {n}s')
        else: decl.append(f'type {n} struct {{ {body} }}')
        if kind=='method': decl.append(random.choice([f'func ({n}) seal() string {{ return "own {n}" }}',f'func (*{n}) seal() string {{ return "own *{n}" }}']))
        if kind=='decoder': decl.append(random.choice([f'func ({n}) Decode() string {{ return "Decode {n}" }}',f'func (*{n}) Decode() string {{ return "Decode *{n}" }}']))
        own[full]=(n,lit)
    main.append(f'\tshow("{full}", {own[full][1]()})\n\tshow("*{full}", &{own[full][1]()})')
open(d+'/main.go','w').write(f'''package main

import (
	"fmt"
	"{name}/lib"
	"{name}/mid"
)

type dec struct{{}}

func (dec) Decode() string {{ return "dec" }}

type mine struct{{}}

func (mine) seal() string {{ return "mine" }}

type fdec struct{{ Decode int }}
type fseal struct{{ seal int }}
type taker struct{{}}

func (*taker) Take(a string, b ...int) (int, error) {{ return 99, nil }}

type sealer interface {{ seal() string }}

var _ = mid.Mid{{}}
var _ = lib.V{{}}

func show(name string, v any) {{
	s, ok := v.(sealer)
	own := ""
	if ok {{
		own = s.seal()
	}}
	fmt.Println(name, "|", lib.Ask(v), "|", ok, own)
}}

'''+'\n\n'.join(decl)+'\n\nfunc main() {\n'+'\n'.join(main)+'\n}\n')

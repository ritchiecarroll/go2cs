# refl.py SEED N DIR : N random type declarations with random values, printed by fmt verbs, encoding/json, gob, xml-free, reflect walks, DeepEqual, map keys, comparisons
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed)
B=['int','int8','uint8','int16','uint16','int32','uint32','int64','uint64','uint','float32','float64','string','bool','complex128','rune','uintptr']
decl=[];names=[];info={}  # name -> (kind, details)
def lit(b,d=0):
    if b in('int8',): return str(R.randint(-128,127))
    if b in('uint8',): return str(R.randint(0,255))
    if b=='int16': return str(R.randint(-32768,32767))
    if b=='uint16': return str(R.randint(0,65535))
    if b=='rune' : return R.choice(["'a'","'é'","'世'","'\\n'","0x10FFFF"])
    if b=='int32': return str(R.randint(-2**31,2**31-1))
    if b=='uint32': return str(R.randint(0,2**32-1))
    if b in('int64','int'): return R.choice(['0','-1','9223372036854775807','-9223372036854775808',str(R.randint(-10**6,10**6))])
    if b in('uint64','uint'): return R.choice(['0','18446744073709551615',str(R.randint(0,10**6))])
    if b=='uintptr': return str(R.randint(0,4096))
    if b=='float32': return R.choice(['0','1.5','-0.1','3.4e38','1e-45','16777216','0.3'])
    if b=='float64': return R.choice(['0','1.5','-0.1','1e21','1e20','1e-7','123456789.125','5e-324','1.7976931348623157e308','0.1'])
    if b=='string': return R.choice(['""','"a"','"héllo"','"q\\"<&>"','"tab\\t"','"\x5cxff\x5cx00z"','"世界"','"\x5cu2028"','`b\x5cq`'])
    if b=='bool': return R.choice(['true','false'])
    if b=='complex128': return R.choice(['1+2i','-0.5i','0'])
def comparable(t):
    k=t[0]
    if k=='b': return True
    if k in('sl','map','fn'): return False
    if k=='arr': return comparable(t[2])
    if k=='ptr' or k=='any': return k=='ptr'
    if k=='n': return info[t[1]]['cmp']
    if k=='st': return all(comparable(f[1]) for f in t[1])
def jsonable(t):
    k=t[0]
    if k=='b': return t[1]!='complex128'
    if k in('sl','ptr'): return jsonable(t[1])
    if k=='arr': return jsonable(t[2])
    if k=='map': return t[1][1] in('string','int','int8','uint8','uint16','int64') and jsonable(t[2])
    if k=='any': return True
    if k=='n': return info[t[1]]['json']
    if k=='st': return all(jsonable(f[1]) for f in t[1])
def src(t):
    k=t[0]
    if k=='b': return t[1]
    if k=='sl': return '[]'+src(t[1])
    if k=='ptr': return '*'+src(t[1])
    if k=='arr': return '[%d]%s'%(t[1],src(t[2]))
    if k=='map': return 'map[%s]%s'%(src(t[1]),src(t[2]))
    if k=='any': return 'any'
    if k=='n': return t[1]
    if k=='st': return 'struct { '+'; '.join('%s %s%s'%(n,src(u),' `json:"%s"`'%g if g else '') for n,u,g in t[1])+' }'
def ty(d=0):
    k=R.random()
    if d>2 or k<.42: return ('b',R.choice(B))
    if k<.52: return ('sl',ty(d+1))
    if k<.60: return ('arr',R.randint(0,3),ty(d+1))
    if k<.68: return ('map',('b',R.choice(['string','int','int8','uint16','int64'])),ty(d+1))
    if k<.76: return ('ptr',ty(d+1))
    if k<.80: return ('any',)
    if k<.86 and d<2: return ('st',[('F%d'%i,ty(d+2),R.choice([None,None,'x%d'%i,'y%d,omitempty'%i])) for i in range(R.randint(1,3))])
    if names: return ('n',R.choice(names))
    return ('b',R.choice(B))
def val(t,d=0):
    k=t[0]
    if k=='b': return '%s(%s)'%(t[1],lit(t[1])) if t[1]!='complex128' else 'complex128(%s)'%lit(t[1])
    if k=='sl': return 'nil' if R.random()<.15 else src(t)+'{'+', '.join(val(t[1],d+1) for _ in range(R.randint(0,3)))+'}'
    if k=='arr': return src(t)+'{'+', '.join(val(t[2],d+1) for _ in range(R.randint(0,t[1])))+'}'
    if k=='map':
        if R.random()<.1: return 'nil'
        ks={lit(t[1][1]) for _ in range(R.randint(0,3))};
        return src(t)+'{'+', '.join('%s: %s'%(q,val(t[2],d+1)) for q in sorted(ks) if q not in('`b\x5cq`',))+'}'
    if k=='ptr': return 'nil' if R.random()<.25 else 'ref[%s](%s)'%(src(t[1]),val(t[1],d+1))
    if k=='any': return R.choice(['nil','any(7)','any("s")','any(2.5)','any([]int{1, 2})','any(map[string]any{"k": 1, "a": nil})','any([2]bool{true})'])
    if k=='st': return src(t)+'{'+', '.join('%s: %s'%(n,val(u,d+1)) for n,u,g in t[1] if R.random()<.8)+'}'
    if k=='n':
        I=info[t[1]]
        if I['k']=='struct': return t[1]+'{'+', '.join('%s: %s'%(n,val(u,d+1)) for n,u in I['f'] if R.random()<.85)+'}'
        v=val(I['u'],d+1); return '%s(%s)'%(t[1],v)
for i in range(N):
    n='T%d'%i; k=R.random()
    if k<.3:
        u=ty(1)
        if u[0] in('n','any','ptr'): u=('b','int')
        info[n]=dict(k='def',u=u,cmp=comparable(u),json=jsonable(u)); decl.append('type %s %s'%(n,src(u)))
    else:
        f=[];emb=set();L=[]
        for j in range(R.randint(1,6)):
            r=R.random()
            if r<.15 and names:
                e=R.choice(names)
                if e in emb: continue
                emb.add(e); f.append((e,('n',e))); L.append('\t%s%s'%(e,R.choice(['','',' `json:"%s"`'%('e%d'%j)]))); continue
            t=ty(); g=R.choice(['','','',' `json:"n%d"`'%j,' `json:"m%d,omitempty"`'%j,' `json:",string"`',' `json:"-"`',' `k:"v" json:"z%d,omitzero"`'%j]); nm=('f%d' if R.random()<.15 else 'G%d')%j
            f.append((nm,t)); L.append('\t%s %s%s'%(nm,src(t),g))
        info[n]=dict(k='struct',f=f,cmp=all(comparable(t) for _,t in f),json=all(jsonable(t) for a,t in f if not a.startswith('f'))); decl.append('type %s struct {\n%s\n}'%(n,'\n'.join(L)))
    m=R.random()
    names.append(n)
    st=info[n]['k']=='struct' or info[n]['u'][0]!='ptr'
    if m<.10: decl.append('func (t %s) String() string { return "%s!" }'%(n,n))
    elif m<.16: decl.append('func (t *%s) String() string { return "p%s" }'%(n,n))
    elif m<.20: decl.append('func (t %s) Error() string { return "err%s" }'%(n,n))
    elif m<.24: decl.append('func (t %s) GoString() string { return "go%s" }'%(n,n))
    elif m<.28: decl.append('func (t %s) MarshalText() ([]byte, error) { return []byte("mt%s"), nil }'%(n,n))
    elif m<.31: decl.append('func (t %s) Format(f fmt.State, c rune) { w, ok := f.Width(); fmt.Fprint(f, "fm", string(c), w, ok, f.Flag(\'+\')) }'%n)
VERBS=['%v','%+v','%#v','%T','%d','%s','%q','%x','%X','% x','%#x','%08v','%-12v|','%6.2f','%e','%g','%t','%c','%U','%#U','%o','%b','%.3v','%+q','%[1]v %[1]T','%+d','%#q','%*v']
H='''package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

func ref[T any](v T) *T { return &v }

func clean(s string) string { // pointers have other addresses on every run
	var b strings.Builder
	for {
		i := strings.Index(s, "0xc0")
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i] + "PTR")
		s = s[i+4:]
		for len(s) > 0 && strings.IndexByte("0123456789abcdef", s[0]) >= 0 {
			s = s[1:]
		}
	}
}

func walk(v reflect.Value, d int) string {
	if !v.IsValid() {
		return "invalid"
	}
	s := fmt.Sprintf("%s/%s/%d/%d/%v", v.Kind(), v.Type(), v.Type().Size(), v.Type().Align(), v.IsZero())
	if d > 4 {
		return s
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)
			s += fmt.Sprintf(" {%s %q %v %d %v %s}", f.Name, f.Tag, f.Anonymous, f.Offset, f.IsExported(), walk(v.Field(i), d+1))
		}
	case reflect.Slice, reflect.Array:
		s += fmt.Sprint(" len", v.Len())
		for i := 0; i < v.Len(); i++ {
			s += " " + walk(v.Index(i), d+1)
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			s += " ->" + walk(v.Elem(), d+1)
		}
	case reflect.Map:
		s += fmt.Sprint(" key ", v.Type().Key(), " len", v.Len())
	}
	return s
}

func methods(t reflect.Type) string {
	s := ""
	for i := 0; i < t.NumMethod(); i++ {
		s += t.Method(i).Name + t.Method(i).Type.String() + ";"
	}
	return s
}

func try(n string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", clean(fmt.Sprint(r)))
		}
	}()
	fmt.Println(n, clean(f()))
}

func one[T any](n string, a, b T, verbs []string) {
	for _, vb := range verbs {
		try(n+" "+vb, func() string { return fmt.Sprintf(vb, a) })
		try(n+" &"+vb, func() string { return fmt.Sprintf(vb, &a) })
	}
	try(n+" print", func() string { return fmt.Sprint(a, b) + fmt.Sprintln(a, 1, b) })
	try(n+" walk", func() string { return walk(reflect.ValueOf(&a).Elem(), 0) })
	try(n+" meth", func() string { return methods(reflect.TypeFor[T]()) + " ptr " + methods(reflect.TypeFor[*T]()) })
	try(n+" deep", func() string { return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, a), reflect.DeepEqual(&a, &b)) })
	try(n+" eq", func() string { return fmt.Sprint(any(a) == any(b), any(a) == any(a)) })
	try(n+" key", func() string { m := map[any]int{a: 1}; m[b]++; m[a]++; return fmt.Sprint(len(m), m[a], m[b]) })
	try(n+" cmp", func() string { return fmt.Sprint(reflect.TypeFor[T]().Comparable(), reflect.ValueOf(&a).Elem().Comparable()) })
	try(n+" set", func() string { v := reflect.New(reflect.TypeFor[T]()).Elem(); v.Set(reflect.ValueOf(&b).Elem()); c := a; reflect.ValueOf(&c).Elem().Set(v); return fmt.Sprintf("%+v", c) })
	try(n+" swap", func() string { s := []T{a, b}; reflect.Swapper(s)(0, 1); return fmt.Sprintf("%+v", s) })
	try(n+" json", func() string {
		j, err := json.Marshal(a)
		if err != nil {
			return "err " + err.Error()
		}
		var c T
		err = json.Unmarshal(j, &c)
		k, err2 := json.MarshalIndent(c, ">", " ")
		return fmt.Sprintf("%s | %v | %+v | %s %v", j, err, c, k, err2)
	})
}
'''
open(D+'/types.go','w').write('package main\n\n'+('import "fmt"\n\n' if any('fmt.' in x for x in decl) else '')+'\n\n'.join(decl)+'\n')
body=[]
for n in names:
    vs=[v for v in R.sample(VERBS,6) if v!='%*v']+['%v','%+v','%#v']
    body.append('func t%s() {\n\tone[%s]("%s", %s, %s, []string{%s})\n}'%(n,n,n,val(('n',n)),val(('n',n)),', '.join('"%s"'%v for v in vs)))
open(D+'/main.go','w').write(H+'\n'+'\n\n'.join(body)+'\n\nfunc main() {\n'+''.join('\tt%s()\n'%n for n in names)+'}\n')

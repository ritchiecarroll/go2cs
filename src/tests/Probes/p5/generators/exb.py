# exb.py SEED N DIR : N random types BUILT by reflect (PointerTo, SliceOf, MapOf, ArrayOf, ChanOf, FuncOf, StructOf) beside the same types written out;
# every reflect and fmt answer on a line of its own, a panic is a line too.
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed)
decl=[]; names=[]; cmpn={}
B=['int','int8','uint8','int32','uint64','float64','string','bool','rune','error','any','uintptr']
def T(d):
    r=R.random()
    if d<=0 or r<.22:
        if names and R.random()<.45: return R.choice(names)
        return R.choice(B)
    if r<.50: return '[%d]%s'%(R.choice([0,0,1,2,3]),T(d-1))
    if r<.60: return '[]'+T(d-1)
    if r<.68:
        k=K(d-1); return 'map[%s]%s'%(k,T(d-1))
    if r<.78: return '*'+T(d-1)
    if r<.84: return R.choice(['chan ','<-chan ','chan<- '])+'('+T(d-1)+')' 
    if r<.91: return 'func(%s) %s'%(T(d-1),R.choice(['','('+T(d-1)+')']))
    fs=[]
    for i in range(R.randint(0,3)): fs.append('%s %s'%('F%d'%i if R.random()<.8 else 'u%d'%i,T(d-1)))
    return 'struct{ '+'; '.join(fs)+' }'
def K(d):
    r=R.random()
    ck=[n for n in names if cmpn[n]]
    if ck and r<.3: return R.choice(ck)
    if d>0 and r<.6: return '[%d]%s'%(R.choice([0,1,2,3]),K(d-1))
    if r<.7: return '*'+T(d-1) if d>0 else 'string'
    return R.choice(['int','string','bool','int8','rune','float64'])
use=[]
for i in range(N):
    n='N%d'%i
    if R.random()<.25:
        e=T(1); f='type G%d[T any] %s\n'%(i,R.choice(['struct{ V T; W [2]T }','[]T','[2]T','[0]T','map[string]T','struct{ P *T; S []T }','func(T) T','[3][0]T']))
        decl.append(f); t='G%d[%s]'%(i,T(1)); 
        use.append((n,t)); continue
    keyable=R.random()<.3
    t=K(2) if keyable else T(3)
    if R.random()<.55 and not t.startswith('*') :
        decl.append('type %s %s\n'%(n,t)); 
        if R.random()<.6 : decl.append('func (x %s) M%d() string { return "m" }\n'%(n,i)) if not t in('error','any') and not (t in names) else None
        names.append(n); cmpn[n]=keyable; use.append((n,n))
    else: use.append((n,t))
body=''.join('\tshow[%s]("%s")\n'%(t,n) for n,t in use)
src='''package main

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

'''+''.join(decl)+'''
var addr = regexp.MustCompile(`0x[0-9a-f]{6,}`)

var seq, start = 0, func() int { n, _ := strconv.Atoi(os.Getenv("EXO_START")); return n }()

func p(name string, f func() any) {
	seq++
	if seq <= start {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.ReplaceAll(fmt.Sprint(r), "\\n", " "))
		}
	}()
	s := addr.ReplaceAllString(fmt.Sprint(f()), "0x")
	fmt.Println(name, strings.ReplaceAll(s, "\\n", " "))
}

func show[T any](n string) {
	var z T
	v := z
	t := reflect.TypeOf(v)
	if t == nil {
		return
	}
	pt := reflect.TypeOf((*T)(nil))
	p(n+" elem", func() any { return fmt.Sprint(pt.Elem() == t, reflect.TypeOf(&v).Elem() == t, reflect.TypeOf(&v) == pt) })
	p(n+" ptrto", func() any { return fmt.Sprint(reflect.PointerTo(t) == pt, reflect.New(t).Type() == pt, reflect.PointerTo(pt) == reflect.TypeOf((**T)(nil))) })
	p(n+" slice", func() any { return fmt.Sprint(reflect.SliceOf(t) == reflect.TypeOf([]T(nil)), reflect.SliceOf(t) == reflect.TypeOf([]T{v}), reflect.SliceOf(pt) == reflect.TypeOf([]*T{&v})) })
	p(n+" array", func() any { return fmt.Sprint(reflect.ArrayOf(3, t) == reflect.TypeOf([3]T{}), reflect.ArrayOf(0, t).Len(), reflect.ArrayOf(3, t).Elem() == t) })
	p(n+" chan", func() any { return fmt.Sprint(reflect.ChanOf(reflect.BothDir, t) == reflect.TypeOf((chan T)(nil)), reflect.ChanOf(reflect.RecvDir, t) == reflect.TypeOf((<-chan T)(nil)), reflect.ChanOf(reflect.BothDir, t) == reflect.TypeOf(make(chan T))) })
	p(n+" map", func() any { return fmt.Sprint(reflect.MapOf(reflect.TypeOf(""), t) == reflect.TypeOf(map[string]T{}), reflect.MapOf(reflect.TypeOf(""), t) == reflect.TypeOf(map[string]T(nil)), reflect.MapOf(reflect.TypeOf(""), t).Elem() == t) })
	p(n+" func", func() any { ft := reflect.FuncOf([]reflect.Type{t}, []reflect.Type{pt}, false); return fmt.Sprint(ft == reflect.TypeOf(func(T) *T { return nil }), ft.In(0) == t, ft.Out(0) == pt) })
	p(n+" struct", func() any { return fmt.Sprint(reflect.TypeOf(struct{ A T }{}).Field(0).Type == t, reflect.TypeOf(struct{ A *T }{}).Field(0).Type == pt, reflect.TypeOf(struct{ A []T }{}).Field(0).Type.Elem() == t) })
	p(n+" conv", func() any { return fmt.Sprint(t.AssignableTo(t), pt.Elem().AssignableTo(t), t.ConvertibleTo(pt.Elem()), reflect.PointerTo(t).AssignableTo(pt), reflect.PointerTo(t).ConvertibleTo(pt)) })
	p(n+" set", func() any {
		var d struct {
			A T
			P *T
			L []T
			M map[string]T
			I any
		}
		r := reflect.ValueOf(&d).Elem()
		r.Field(0).Set(reflect.Zero(t))
		q := reflect.New(t)
		q.Elem().Set(reflect.ValueOf(v))
		r.Field(1).Set(q)
		r.Field(2).Set(reflect.Append(r.Field(2), reflect.ValueOf(v), q.Elem()))
		r.Field(3).Set(reflect.MakeMap(r.Field(3).Type()))
		r.Field(3).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(v))
		r.Field(4).Set(reflect.ValueOf(v))
		_, ok := d.I.(T)
		return fmt.Sprint(d.P != nil, len(d.L), len(d.M), ok, reflect.DeepEqual(d.L[0], v), reflect.DeepEqual(d.M["k"], *d.P))
	})
	p(n+" makeslice", func() any { s := reflect.MakeSlice(reflect.SliceOf(t), 2, 3); _, ok := s.Interface().([]T); return fmt.Sprint(ok, s.Len(), reflect.DeepEqual(s.Index(1).Interface(), reflect.Zero(t).Interface())) })
	p(n+" makemap", func() any { m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(0), t)); m.SetMapIndex(reflect.ValueOf(7), reflect.ValueOf(v)); x, ok := m.Interface().(map[int]T); return fmt.Sprint(ok, len(x)) })
	p(n+" makechan", func() any { c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1); c.Send(reflect.ValueOf(v)); w, ok := c.Recv(); _, ok2 := c.Interface().(chan T); return fmt.Sprint(ok, ok2, w.Type() == t) })
	p(n+" call", func() any { f := func(a T, b ...T) (T, int) { return a, len(b) }; o := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(v), reflect.ValueOf(v), reflect.ValueOf(v)}); return fmt.Sprint(o[0].Type() == t, o[1].Int(), reflect.DeepEqual(o[0].Interface(), v)) })
	p(n+" makefunc", func() any { f := reflect.MakeFunc(reflect.TypeOf(func(T) T { return z }), func(in []reflect.Value) []reflect.Value { return in }); g := f.Interface().(func(T) T); return fmt.Sprint(reflect.DeepEqual(g(v), v), f.Type().In(0) == t) })
	p(n+" reg", func() any { reg := map[reflect.Type]int{t: 1, pt: 2, reflect.TypeOf([]T{v}): 3}; return fmt.Sprint(reg[reflect.TypeOf(v)], reg[reflect.TypeOf(&v)], reg[reflect.PointerTo(t)], reg[reflect.SliceOf(t)], reg[reflect.TypeOf([]T(nil))]) })
	p(n+" switch", func() any {
		s := ""
		for _, x := range []any{v, &v, []T{v}, map[string]T{"a": v}, [2]T{v, v}, func() T { return v }} {
			switch x.(type) {
			case T:
				s += "T"
			case *T:
				s += "P"
			case []T:
				s += "L"
			case map[string]T:
				s += "M"
			case [2]T:
				s += "A"
			case func() T:
				s += "F"
			}
		}
		return s
	})
	p(n+" index", func() any {
		w := reflect.ValueOf([]T{v, v}).Slice(1, 2)
		a := reflect.ValueOf(&[2]T{v, v}).Elem()
		return fmt.Sprint(w.Index(0).Type() == t, a.Index(1).Type() == t, a.Slice(0, 1).Type() == reflect.TypeOf([]T{v}), a.Index(0).Addr().Type() == pt, w.Index(0).Addr().Type() == pt)
	})
}


func main() {
'''+body+'}\n'
open(D+'/main.go','w').write(src)

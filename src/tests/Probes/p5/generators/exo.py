# exo.py SEED N DIR : N random type shapes (arrays of any length, 0 too, slices, maps, chans, funcs, pointers, structs, named types, generic types);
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
	"encoding/json"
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

func walk(t reflect.Type, d int) string {
	s := t.Kind().String()
	if t.Name() != "" {
		s += ":" + t.Name()
	}
	if d == 0 {
		return s
	}
	switch t.Kind() {
	case reflect.Array:
		return fmt.Sprint(s, t.Len(), "(", walk(t.Elem(), d-1), ")")
	case reflect.Slice, reflect.Pointer:
		return fmt.Sprint(s, "(", walk(t.Elem(), d-1), ")")
	case reflect.Chan:
		return fmt.Sprint(s, t.ChanDir(), "(", walk(t.Elem(), d-1), ")")
	case reflect.Map:
		return fmt.Sprint(s, "(", walk(t.Key(), d-1), ",", walk(t.Elem(), d-1), ")")
	case reflect.Func:
		s += "("
		for i := range t.NumIn() {
			s += walk(t.In(i), d-1) + ","
		}
		for i := range t.NumOut() {
			s += "->" + walk(t.Out(i), d-1)
		}
		return s + ")"
	case reflect.Struct:
		s += "{"
		for i := range t.NumField() {
			s += t.Field(i).Name + " " + walk(t.Field(i).Type, d-1) + ";"
		}
		return s + "}"
	}
	return s
}

func fill(v reflect.Value, d int) {
	if d == 0 || !v.CanSet() {
		return
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int32:
		v.SetInt(int64(d))
	case reflect.Uint8, reflect.Uint64, reflect.Uintptr:
		v.SetUint(uint64(d))
	case reflect.String:
		v.SetString("s")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i), d-1)
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 3))
		fill(v.Index(1), d-1)
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fill(k, d-1)
		fill(e, d-1)
		v.SetMapIndex(k, e)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), d-1)
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), d-1)
		}
	case reflect.Chan:
		if v.Type().ChanDir() == reflect.BothDir {
			v.Set(reflect.MakeChan(v.Type(), 1))
		}
	}
}

func show[T any](n string) {
	var z T
	pt := reflect.TypeFor[T]()
	p(n+" for", func() any { return pt })
	p(n+" walk", func() any { return walk(pt, 5) })
	p(n+" size", func() any { return fmt.Sprint(pt.Size(), pt.Align(), pt.Comparable(), pt.NumMethod()) })
	p(n+" T", func() any { return fmt.Sprintf("%T %T %T %T", z, &z, []T{z}, [2]T{}) })
	p(n+" v", func() any { return fmt.Sprintf("%v %+v", z, z) })
	p(n+" #v", func() any { return fmt.Sprintf("%#v", z) })
	p(n+" json", func() any { b, err := json.Marshal(z); return fmt.Sprint(string(b), err) })
	if pt.Kind() == reflect.Interface {
		return
	}
	p(n+" same", func() any { return reflect.TypeOf(z) == pt })
	p(n+" ptr", func() any { return fmt.Sprint(reflect.TypeOf(&z), reflect.TypeOf(&z).Elem() == pt, reflect.PointerTo(pt) == reflect.TypeOf(&z)) })
	p(n+" zero", func() any { return fmt.Sprint(reflect.ValueOf(z).IsZero(), reflect.DeepEqual(z, reflect.Zero(pt).Interface())) })
	p(n+" of", func() any { return fmt.Sprint(reflect.SliceOf(pt) == reflect.TypeFor[[]T](), reflect.ArrayOf(2, pt) == reflect.TypeFor[[2]T](), reflect.MapOf(reflect.TypeFor[string](), pt)) })
	p(n+" fill", func() any {
		v := reflect.New(pt).Elem()
		fill(v, 4)
		return fmt.Sprintf("%v %+v", v.Interface(), walk(v.Type(), 4))
	})
	p(n+" fill#", func() any { v := reflect.New(pt).Elem(); fill(v, 4); return fmt.Sprintf("%#v", v.Interface()) })
	p(n+" filled", func() any {
		v := reflect.New(pt).Elem()
		fill(v, 4)
		w := v.Interface().(T)
		return fmt.Sprint(reflect.DeepEqual(any(w), v.Interface()), v.IsZero())
	})
	p(n+" jsonf", func() any {
		v := reflect.New(pt).Elem()
		fill(v, 4)
		b, err := json.Marshal(v.Interface())
		var back T
		e2 := json.Unmarshal(b, &back)
		return fmt.Sprint(string(b), err, e2, fmt.Sprint(back) == fmt.Sprint(v.Interface()))
	})
	p(n+" assert", func() any { var a any = z; _, ok := a.(T); _, ok2 := any(&z).(*T); _, ok3 := any([]T{}).([]T); return fmt.Sprint(ok, ok2, ok3) })
	if pt.Comparable() {
		p(n+" eq", func() any { return any(z) == any(reflect.Zero(pt).Interface()) })
		p(n+" key", func() any { m := map[any]int{z: 1}; m[reflect.Zero(pt).Interface()]++; return fmt.Sprint(len(m)) })
	}
}

func main() {
'''+body+'}\n'
open(D+'/main.go','w').write(src)

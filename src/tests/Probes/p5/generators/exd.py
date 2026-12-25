# exd.py SEED N DIR : N random defined types with channels of every direction, funcs, maps, slices, arrays, pointers, interfaces and
# generic structs; the values of each made in many ways (var, literal, new, reflect, named result, map miss, cleared, a copy) and set
# alike or not, through reflect.DeepEqual and == .
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); names=[]; cmpb={}; hasf={}
E=['int','string','struct{}','bool','error','any','float64']
def ch(e): return R.choice([f'<-chan {e}',f'chan<- {e}',f'chan {e}',f'chan (<-chan {e})',f'<-chan (<-chan {e})',f'chan<- (chan {e})'])
def ty(d):
    k=R.random()
    if k<.38: return ch(R.choice(E+names[:6]) if d>0 else R.choice(E))
    if d<=0 or k<.48: return R.choice(E)
    if k<.56: return '[]'+ty(d-1)
    if k<.63: return f'[{R.randint(1,3)}]'+ty(d-1)
    if k<.70: return f'map[{R.choice(["int","string"])}]'+ty(d-1)
    if k<.77: return '*'+ty(d-1)
    if k<.81: return 'func(<-chan int) error'
    if k<.86: return f'Box[{ty(d-1)}]'
    if names: return R.choice(names)
    return ch('int')
def isc(t):
    if t in cmpb: return cmpb[t]
    if t.startswith(('map[','[]','func(')): return False
    if t.startswith('Box['): return isc(t[4:-1])
    if t.startswith('['): return isc(t[t.index(']')+1:])
    return True
decl=[]; body=[]
for i in range(N):
    n=f'T{i}'
    if R.random()<.78:
        f=[ty(2) for _ in range(R.randint(1,4))]; em=[]
        if names and R.random()<.4:
            e=R.choice(names); em=[e] if e in structs else []
        decl.append(f'type {n} struct {{ '+'; '.join(em+[f'F{i}_{j} {x}' for j,x in enumerate(f)])+' }'); cmpb[n]=all(map(isc,f+em)); structs=globals().get('structs',set())|{n}
        lit=f'{n}{{}}'
    else:
        t=ty(1)
        while t in names or t.startswith(('*','Box[','<-chan (<-chan')) or t in('error','any'): t=ch('int')
        decl.append(f'type {n} {t}'); cmpb[n]=isc(t); structs=globals().get('structs',set()); lit=f'*new({n})'
    names.append(n)
    body.append((n,lit,cmpb[n]))
o=['package main','import ("fmt"; "reflect"; "strings")','type Box[T any] struct { V T }',*decl,'''
func p(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", strings.ReplaceAll(fmt.Sprint(r), "\\n", " "))
		}
	}()
	fmt.Println(n, f())
}
var chans = map[string]reflect.Value{}
func res[T any]() (r T) { return }
// set fills every settable field of kind chan with c or a channel of its own, the others with a small value.
func set(v reflect.Value, k int, d int) {
	if d == 0 || !v.CanSet() {
		return
	}
	switch v.Kind() {
	case reflect.Int:
		v.SetInt(int64(k))
	case reflect.String:
		v.SetString(fmt.Sprint(k))
	case reflect.Chan:
		if k > 0 {
			key := fmt.Sprint(v.Type().Elem(), k)
			if _, ok := chans[key]; !ok {
				chans[key] = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, v.Type().Elem()), 0)
			}
			v.Set(chans[key])
		}
	case reflect.Struct:
		for i := range v.NumField() {
			set(v.Field(i), k, d-1)
		}
	case reflect.Array:
		for i := range v.Len() {
			set(v.Index(i), k, d-1)
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		set(v.Index(1), k, d-1)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		set(v.Elem(), k, d-1)
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		if v.Type().Key().Kind() == reflect.Int {
			v.SetMapIndex(reflect.ValueOf(1), reflect.Zero(v.Type().Elem()))
		}
	}
}
''']
for n,lit,c in body:
    b=[f'func u{n}() {{ var a {n}; b := {lit}; c := new({n}); d := res[{n}](); e := map[int]{n}{{}}[1]; s := make([]{n}, 2); var ar [2]{n}; bx := Box[{n}]{{}}',
       f'g := reflect.New(reflect.TypeOf(a)).Elem().Interface().({n}); h := reflect.Zero(reflect.TypeOf(a)).Interface().({n}); x := {lit}; y := x; *c = x; clear(s)',
       f'vs := []{n}{{a, b, *c, d, e, s[1], ar[0], bx.V, g, h, x, y}}; ps := []*{n}{{&a, &b, c, &d, &e, &s[0], &ar[1], &bx.V, &g, &h, &x, &y}}',
       f'p("{n} val", func() any {{ r := ""; for i := range vs {{ for j := range vs {{ r += fmt.Sprint(reflect.DeepEqual(vs[i], vs[j]))[:1] }}; r += " " }}; return r }})',
       f'p("{n} ptr", func() any {{ r := ""; for i := range ps {{ for j := range ps {{ r += fmt.Sprint(reflect.DeepEqual(ps[i], ps[j]))[:1] }}; r += " " }}; return r }})',
       f'p("{n} seq", func() any {{ return fmt.Sprint(reflect.DeepEqual(vs, make([]{n}, len(vs))), reflect.DeepEqual(map[int]{n}{{1: a}}, map[int]{n}{{1: b}}), reflect.DeepEqual([]any{{a}}, []any{{b}}), reflect.DeepEqual(struct{{ X any; Y {n} }}{{a, b}}, struct{{ X any; Y {n} }}{{b, a}}), reflect.DeepEqual(Box[{n}]{{a}}, Box[{n}]{{b}})) }})',
       f'p("{n} set", func() any {{ r := ""; for i := range ps {{ set(reflect.ValueOf(ps[i]).Elem(), i%3, 4) }}; for i := range ps {{ r += fmt.Sprint(reflect.DeepEqual(ps[i], ps[0]), reflect.DeepEqual(*ps[i], *ps[1]))+" " }}; return r }})']
    if c: b.append(f'p("{n} eq", func() any {{ r := ""; for i := range vs {{ r += fmt.Sprint(vs[0] == vs[i], any(vs[i]) == any(vs[1]))+" " }}; return r }})')
    o.append('\n'.join(b)+' }')
o.append('func main() {'); o+=[f'u{n}()' for n,_,_ in body]; o.append('}')
open(D+'/main.go','w').write('\n'.join(o)+'\n')

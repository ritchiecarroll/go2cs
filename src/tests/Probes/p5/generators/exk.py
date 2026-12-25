# exk.py SEED N DIR : N random defined types that hold maps with array keys and channels with a direction, at any depth; each through
# PointerTo, New, SliceOf, ChanOf, ArrayOf, MapOf, Elem and a registry keyed by reflect.Type, beside the same type written out.
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); names=[]; cmpb={}
def leaf(): return R.choice(['int','string','uint8','struct{}','bool','SX','error','any'])
def key():
    k=R.random(); n=R.randint(0,4)
    if k<.55: return f'[{n}]'+R.choice(['int','string','byte'])
    if k<.65: return f'[{n}][{R.randint(0,3)}]int'
    if k<.8:
        c=[x for x in names if cmpb[x]]
        if c: return R.choice(c)
    if k<.9: return f'SA{n}'
    return R.choice(['int','string','any'])
def ty(d):
    k=R.random()
    if d<=0:
        if names and k<.3: return R.choice(names)
        return leaf()
    if k<.27: return f'map[{key()}]{ty(d-1)}'
    if k<.40: return '<-chan ('+ty(d-1)+')'
    if k<.50: return 'chan<- ('+ty(d-1)+')'
    if k<.56:
        return 'chan ('+ty(d-1)+')'
    if k<.70: return '*'+ty(d-1)
    if k<.84: return '[]'+ty(d-1)
    if k<.92: return f'[{R.randint(1,3)}]'+ty(d-1)
    if names: return R.choice(names)
    return leaf()
def isc(t):
    if t in cmpb: return cmpb[t]
    if t.startswith(('map[','[]')): return False
    if t.startswith('['): return isc(t[t.index(']')+1:])
    return True
decl=[]; gen=[]
for i in range(N):
    n=f'K{i}'
    r=R.random()
    if r<.8: t=ty(R.randint(1,4)); decl.append(f'type {n} {t}'); cmpb[n]=isc(t); names.append(n)
    else:
        f=[ty(R.randint(0,3)) for _ in range(R.randint(1,3))]; decl.append(f'type {n} struct{{ '+'; '.join(f'F{j} {x}' for j,x in enumerate(f))+' }'); cmpb[n]=all(map(isc,f)); names.append(n)
    if '*' == decl[-1].split(' ',2)[2][0]: pass
    elif R.random()<.4 and not decl[-1].split(' ',2)[2] in names: decl.append(f'func ({n}) M{i}() {{}}') if not any(decl[-1].split(' ',2)[2]==m for m in names) else None
# a defined type over a pointer or another defined pointer can not have methods: Go's own vet decides, so keep only what is safe
us=[]
for i in range(N):
    us.append((f'K{i}',f'K{i}'))
for i in range(N): us.append((f'L{i}',ty(R.randint(1,3))))
o=['package main','import ("fmt"; "reflect"; "strings")','type SX struct { X int; Y string }',*[f'type SA{n} struct {{ A [{n}]int; S string }}' for n in range(5)],*decl,'''
var reg = map[reflect.Type]string{}
func p(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", strings.ReplaceAll(fmt.Sprint(r), "\\n", " "))
		}
	}()
	fmt.Println(n, f())
}
func desc(t reflect.Type, d int) string {
	s := t.Kind().String() + " " + t.Name()
	if d == 0 {
		return s
	}
	switch t.Kind() {
	case reflect.Array:
		s += fmt.Sprint("[", t.Len(), "](", desc(t.Elem(), d-1), ")")
	case reflect.Slice, reflect.Pointer:
		s += "(" + desc(t.Elem(), d-1) + ")"
	case reflect.Chan:
		s += t.ChanDir().String() + "(" + desc(t.Elem(), d-1) + ")"
	case reflect.Map:
		s += "[" + desc(t.Key(), d-1) + "](" + desc(t.Elem(), d-1) + ")"
	case reflect.Struct:
		for i := range t.NumField() {
			s += t.Field(i).Name + ":" + desc(t.Field(i).Type, d-1) + ";"
		}
	}
	return s
}
func show[T any](n string, z T, pz *T, sz []T, cz chan T, rz <-chan T, az [2]T, mz map[string]T, ppz **T) {
	t := reflect.TypeOf(pz).Elem()
	p(n+" type", func() any { return t })
	p(n+" desc", func() any { return desc(t, 6) })
	p(n+" verbs", func() any { return fmt.Sprintf("%T %T %T %T %T %T %T %T", z, pz, sz, cz, rz, az, mz, ppz) })
	p(n+" vals", func() any { return fmt.Sprintf("%#v %v", z, sz) })
	if v := reflect.TypeOf(z); v != nil {
		p(n+" same", func() any { return v == t })
		p(n+" ptrto", func() any { return fmt.Sprint(reflect.PointerTo(v) == reflect.TypeOf(pz), reflect.PointerTo(t) == reflect.TypeOf(&z), reflect.PointerTo(reflect.PointerTo(v)) == reflect.TypeOf(ppz)) })
		p(n+" new", func() any { return fmt.Sprint(reflect.New(v).Type() == reflect.TypeOf(pz), reflect.New(v).Elem().Type() == v, reflect.Zero(v).Type() == v) })
		p(n+" back", func() any { return fmt.Sprint(reflect.PointerTo(v).Elem() == v, reflect.SliceOf(v).Elem() == v, reflect.TypeOf(sz).Elem() == v, reflect.TypeOf(mz).Elem() == v, reflect.TypeOf(cz).Elem() == v) })
		p(n+" slice", func() any { return fmt.Sprint(reflect.SliceOf(v) == reflect.TypeOf(sz), reflect.MakeSlice(reflect.TypeOf(sz), 1, 2).Index(0).Type() == v, reflect.SliceOf(reflect.PointerTo(v)) == reflect.TypeOf([]*T(nil))) })
		p(n+" chan", func() any { return fmt.Sprint(reflect.ChanOf(reflect.BothDir, v) == reflect.TypeOf(cz), reflect.ChanOf(reflect.RecvDir, v) == reflect.TypeOf(rz)) })
		p(n+" array", func() any { return fmt.Sprint(reflect.ArrayOf(2, v) == reflect.TypeOf(az), reflect.ArrayOf(2, reflect.PointerTo(v)) == reflect.TypeOf([2]*T{})) })
		p(n+" map", func() any { return fmt.Sprint(reflect.MapOf(reflect.TypeOf(""), v) == reflect.TypeOf(mz), reflect.MapOf(reflect.TypeOf(""), reflect.PointerTo(v)) == reflect.TypeOf(map[string]*T(nil))) })
		p(n+" reg", func() any {
			reg[reflect.PointerTo(v)] = n
			reg[reflect.SliceOf(v)] = n + "s"
			return fmt.Sprint(reg[reflect.TypeOf(pz)] == n, reg[reflect.TypeOf(sz)] == n+"s", reg[reflect.TypeOf(&z)] == n)
		})
		p(n+" set", func() any {
			x := reflect.New(reflect.TypeOf(pz)).Elem()
			x.Set(reflect.New(v))
			q, ok := x.Interface().(*T)
			_, ok2 := reflect.New(v).Interface().(*T)
			return fmt.Sprint(ok, q != nil, ok2, reflect.TypeOf(pz).AssignableTo(reflect.PointerTo(v)), reflect.PointerTo(v).ConvertibleTo(reflect.TypeOf(pz)))
		})
		p(n+" names", func() any { return fmt.Sprint(reflect.PointerTo(v), " ", reflect.SliceOf(v), " ", reflect.New(v).Type(), " ", reflect.ChanOf(reflect.SendDir, v)) })
		p(n+" cmp", func() any { return fmt.Sprint(v.Comparable(), v.Size() == t.Size(), v.NumMethod() == t.NumMethod()) })
	}
	p(n+" eq", func() any { return fmt.Sprint(reflect.DeepEqual(pz, (*T)(nil)), reflect.DeepEqual(sz, []T(nil)), reflect.DeepEqual(&z, new(T))) })
}
''']
body=[]; 
for n,t in us:
    body.append(f'func u{n}() {{ var z {t}; show("{n}", z, nil, nil, nil, nil, [2]{t}{{}}, nil, nil)\n x := new({t}); show("{n}x", *x, x, make([]{t}, 1), make(chan ({t}), 1), make(<-chan ({t})), [2]{t}{{}}, map[string]{t}{{}}, &x) }}')
o+=body; o.append('func main() {'); o+=[f'u{n}()' for n,_ in us]; o.append('}')
open(D+'/main.go','w').write('\n'.join(o)+'\n')

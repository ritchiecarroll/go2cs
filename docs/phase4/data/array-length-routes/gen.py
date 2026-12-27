# Writes the probe program: python3 gen.py main.go
#
# T is the list of types, R the list of routes; every pair is one mark. A mark prints the route, the name of the type
# that the route answers, and whether it is the type that TypeFor[T]() written out answers, by == and as a map key.
# For the "inside" routes the second type is TypeFor[T]() in the same generic function.
import sys
# name, type, filled value, comparable
T=[
('arr','[3]int','[3]int{1,2,3}',1),
('arr0','[0]int','[0]int{}',1),
('bytes','[16]byte','[16]byte{1}',1),
('arrany','[2]any','[2]any{1,"a"}',1),
('arrarr','[2][3]int','[2][3]int{{1},{2}}',1),
('arr3','[2][3][4]int8','[2][3][4]int8{}',1),
('parr','*[3]string','&[3]string{"a"}',1),
('pparr','**[3]string','ptr(&[3]string{"a"})',1),
('parr0','*[0]int','&[0]int{}',1),
('arrparr','[2]*[3]string','[2]*[3]string{nil,{"a"}}',1),
('slarr','[][3]int','[][3]int{{1}}',0),
('slslarr','[][][3]int','[][][3]int{{{1}}}',0),
('slparr','[]*[3]string','[]*[3]string{nil,{"a"}}',0),
('pslarr','*[][3]int','&[][3]int{{1}}',1),
('charr','chan [3]string','make(chan [3]string,1)',1),
('sendarr','chan<- [3]string','make(chan<- [3]string,1)',1),
('recvarr','<-chan [3]string','make(<-chan [3]string,1)',1),
('chparr','chan *[3]string','make(chan *[3]string,1)',1),
('slsend','[]chan<- [3]string','[]chan<- [3]string{nil,make(chan<- [3]string)}',0),
('slrecv','[]<-chan [3]string','[]<-chan [3]string{nil,make(<-chan [3]string)}',0),
('mapval','map[string][3]int','map[string][3]int{"a":{1}}',0),
('mapkey','map[[3]int]string','map[[3]int]string{{1}:"a"}',0),
('mapboth','map[[2]int][3]int','map[[2]int][3]int{{1}:{2}}',0),
('mapparr','map[string]*[3]string','map[string]*[3]string{"a":nil,"b":{"b"}}',0),
('maprecv','map[string]<-chan [3]string','map[string]<-chan [3]string{"a":make(<-chan [3]string)}',0),
('mapmap','map[string]map[string][3]int','map[string]map[string][3]int{"a":{"b":{1}}}',0),
('slmap','[]map[string][3]int','[]map[string][3]int{{"b":{1}}}',0),
('mapslmap','map[string][]map[string][3]int','map[string][]map[string][3]int{"a":{{"b":{1}}}}',0),
('fnin','func([3]int)','func([3]int){}',0),
('fnout','func() [3]int','func() [3]int { return [3]int{1} }',0),
('fnptr','func(*[3]int) []([2]string)','func(*[3]int) [][2]string { return nil }',0),
('stc','struct{ A [3]int; P *[3]string }','struct{ A [3]int; P *[3]string }{A:[3]int{1}}',1),
('named','row','row{1}',1),
('namednest','table','table{{1}}',1),
('namedsl','rows','rows{{1}}',0),
('namedst','holder','holder{A:[3]int{1}}',0),
('gen','box[[3]int]','box[[3]int]{V:[3]int{1}}',1),
('genptr','*box[*[3]string]','&box[*[3]string]{}',1),
('plain','[]int','[]int{1}',0),
('plainptr','*holder','&holder{}',1),
]
out=[]
w=out.append
w('''package main

import (
	"fmt"
	"reflect"
)

type row [3]int
type table [2]row
type rows [][3]int
type holder struct {
	A [3]int
	P *[3]string
	M map[string][3]int
}
type box[T any] struct{ V T }

func (b box[T]) ofValue() reflect.Type  { return reflect.TypeOf(b.V) }
func (b box[T]) ofFor() reflect.Type    { return reflect.TypeFor[T]() }
func (b box[T]) ofSlice() reflect.Type  { return reflect.TypeOf([]T{b.V}).Elem() }
func (b box[T]) ofPointer() reflect.Type { return reflect.TypeOf(&b.V).Elem() }
func (b box[T]) ofField() reflect.Type  { return reflect.TypeOf(b).Field(0).Type }

func ptr[T any](v T) *T { return &v }

func gFor[T any]() reflect.Type          { return reflect.TypeFor[T]() }
func gValue[T any](v T) reflect.Type     { return reflect.TypeOf(v) }
func gNilPtr[T any]() reflect.Type       { return reflect.TypeOf((*T)(nil)).Elem() }
func gSlice[T any](v T) reflect.Type     { return reflect.TypeOf([]T{v}).Elem() }
func gNilSlice[T any]() reflect.Type     { return reflect.TypeOf([]T(nil)).Elem() }
func gStruct[T any](v T) reflect.Type    { return reflect.TypeOf(struct{ F T }{v}).Field(0).Type }
func gFuncIn[T any]() reflect.Type       { return reflect.TypeOf(func(T) {}).In(0) }
func gFuncOut[T any]() reflect.Type      { return reflect.TypeOf((func() T)(nil)).Out(0) }
func gMapValue[T any](v T) reflect.Type  { return reflect.TypeOf(map[string]T{"a": v}).Elem() }
func gChan[T any]() reflect.Type         { return reflect.TypeOf(make(chan T)).Elem() }

// The same routes, each beside the TypeFor[T] of the same generic function.
func iValue[T any](v T) (reflect.Type, reflect.Type)  { return reflect.TypeOf(v), reflect.TypeFor[T]() }
func iPointer[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(&v).Elem(), reflect.TypeFor[T]() }
func iNilPtr[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf((*T)(nil)).Elem(), reflect.TypeFor[T]() }
func iSlice[T any](v T) (reflect.Type, reflect.Type)  { return reflect.TypeOf([]T{v}).Elem(), reflect.TypeFor[T]() }
func iNilSlice[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf([]T(nil)).Elem(), reflect.TypeFor[T]() }
func iStruct[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(struct{ F T }{v}).Field(0).Type, reflect.TypeFor[T]() }
func iFuncIn[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(func(T) {}).In(0), reflect.TypeFor[T]() }
func iFuncOut[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(func() T { return v }).Out(0), reflect.TypeFor[T]() }
func iMapValue[T any](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(map[string]T{"a": v}).Elem(), reflect.TypeFor[T]() }
func iMapKey[T comparable](v T) (reflect.Type, reflect.Type) { return reflect.TypeOf(map[T]bool{v: true}).Key(), reflect.TypeFor[T]() }
func iChan[T any](v T) (reflect.Type, reflect.Type)   { return reflect.TypeOf(make(chan T)).Elem(), reflect.TypeFor[T]() }
func iBox[T any](v T) (reflect.Type, reflect.Type)    { return reflect.TypeOf(box[T]{v}).Field(0).Type, reflect.TypeFor[T]() }

func inside(typ, route string, get func() (reflect.Type, reflect.Type)) {
	var ref reflect.Type
	func() {
		defer func() { recover() }()
		_, ref = get()
	}()
	mark(typ, route, ref, func() reflect.Type { t, _ := get(); return t })
}

var count, badText, badEqual int

func mark(typ, route, want string, ref reflect.Type, get func() reflect.Type) {
	text, equal, keyed := "panic", false, false
	func() {
		defer func() {
			if r := recover(); r != nil {
				text = fmt.Sprint("panic: ", r)
			}
		}()
		t := get()
		text = t.String()
		equal = t == ref
		_, keyed = map[reflect.Type]bool{ref: true}[t]
	}()
	count++
	fmt.Println(typ, "|", route, "|", text, "|", equal, keyed)
}
''')
R=[]
def r(name,expr,cmp=0): R.append((name,expr,cmp))
r('TypeOf(value)','reflect.TypeOf(v)')
r('TypeOf(zero value)','reflect.TypeOf(z)')
r('TypeOf(&value).Elem','reflect.TypeOf(&v).Elem()')
r('TypeOf((*T)(nil)).Elem','reflect.TypeOf((*{T})(nil)).Elem()')
r('nil slice Elem','reflect.TypeOf([]{T}(nil)).Elem()')
r('slice Elem','reflect.TypeOf([]{T}{v}).Elem()')
r('array Elem','reflect.TypeOf([1]{T}{v}).Elem()')
r('nil map Elem','reflect.TypeOf(map[string]{T}(nil)).Elem()')
r('map Elem','reflect.TypeOf(map[string]{T}{"a": v}).Elem()')
r('nil map Key','reflect.TypeOf(map[{T}]bool(nil)).Key()',1)
r('map Key','reflect.TypeOf(map[{T}]bool{v: true}).Key()',1)
r('chan Elem','reflect.TypeOf(make(chan {T})).Elem()')
r('nil chan<- Elem','reflect.TypeOf((chan<- {T})(nil)).Elem()')
r('struct Field','reflect.TypeOf(struct{ F {T} }{v}).Field(0).Type')
r('named struct Field','reflect.TypeOf(field_{n}{}).Field(0).Type')
r('func In','reflect.TypeOf(func({T}) {}).In(0)')
r('nil func In','reflect.TypeOf((func({T}))(nil)).In(0)')
r('func Out','reflect.TypeOf(func() {T} { return v }).Out(0)')
r('method In','reflect.TypeOf(field_{n}{}).Method(0).Type.In(1)')
r('interface method In','reflect.TypeFor[iface_{n}]().Method(0).Type.In(0)')
r('ValueOf(&value).Elem','reflect.ValueOf(&v).Elem().Type()')
r('Value.Field','reflect.ValueOf(field_{n}{v}).Field(0).Type()')
r('Value.Field zero','reflect.ValueOf(field_{n}{}).Field(0).Type()')
r('Value.Index','reflect.ValueOf([]{T}{v}).Index(0).Type()')
r('Value.MapIndex','reflect.ValueOf(map[string]{T}{"a": v}).MapIndex(reflect.ValueOf("a")).Type()')
r('Value.Interface of zero field','reflect.TypeOf(reflect.ValueOf(field_{n}{}).Field(0).Interface())')
r('Value.Call','reflect.ValueOf(func() {T} { return v }).Call(nil)[0].Type()')
r('Value.Call zero, Interface','reflect.TypeOf(reflect.ValueOf(func() {T} { return z }).Call(nil)[0].Interface())')
r('New(T).Elem','reflect.New(ref).Elem().Type()')
r('New(T).Interface','reflect.TypeOf(reflect.New(ref).Interface()).Elem()')
r('Zero(T).Interface','reflect.TypeOf(reflect.Zero(ref).Interface())')
r('SliceOf(T).Elem','reflect.SliceOf(ref).Elem()')
r('SliceOf(T) is []T','reflect.TypeOf(sameOr(reflect.SliceOf(ref), reflect.TypeFor[[]{T}](), z))')
r('PointerTo(T) is *T','reflect.TypeOf(sameOr(reflect.PointerTo(ref), reflect.TypeFor[*{T}](), z))')
r('generic TypeFor','gFor[{T}]()')
r('generic TypeOf(value)','gValue[{T}](v)')
r('generic TypeOf(zero)','gValue[{T}](z)')
r('generic (*T)(nil)','gNilPtr[{T}]()')
r('generic slice','gSlice[{T}](v)')
r('generic nil slice','gNilSlice[{T}]()')
r('generic struct Field','gStruct[{T}](v)')
r('generic func In','gFuncIn[{T}]()')
r('generic nil func Out','gFuncOut[{T}]()')
r('generic map Elem','gMapValue[{T}](v)')
r('generic chan Elem','gChan[{T}]()')
r('generic type, value','box[{T}]{v}.ofValue()')
r('generic type, zero','box[{T}]{}.ofValue()')
r('generic type, TypeFor','box[{T}]{v}.ofFor()')
r('generic type, slice','box[{T}]{v}.ofSlice()')
r('generic type, pointer','box[{T}]{v}.ofPointer()')
r('generic type, Field','box[{T}]{v}.ofField()')
for i in 'Value Pointer NilPtr Slice NilSlice Struct FuncIn FuncOut MapValue MapKey Chan Box'.split(): r('inside '+i,'i'+i+'[{T}](v)', 1 if i=='MapKey' else 0)
w('''
// sameOr is zero where the two types are one, and an int where they are not.
func sameOr(a, b reflect.Type, zero any) any {
	if a == b {
		return zero
	}
	return 0
}
''')
for n,t,v,c in T:
    w(f'type field_{n} struct{{ F {t} }}\n\nfunc (field_{n}) M(p {t}) {{}}\n\ntype iface_{n} interface{{ M(p {t}) }}\n')
    w(f'func probe_{n}() {{\n\tvar z {t}\n\tvar v {t} = {v}\n\tref := reflect.TypeFor[{t}]()\n\t_, _ = z, v')
    w(f'\tfmt.Println("{n} | TypeFor |", ref, "|", ref == reflect.TypeFor[{t}](), true)')
    for name,e,cc in R:
        if cc and not c: continue
        # the zero value of an interface-free type only
        if name.startswith('inside'):
            w(f'\tinside("{n}", "{name}", func() (reflect.Type, reflect.Type) {{ return {e.replace("{T}",t)} }})'); continue
        w(f'\tmark("{n}", "{name}", "", ref, func() reflect.Type {{ return {e.replace("[{T}]","["+t+"]").replace("{T}","("+t+")" if n in ("fnin","recvarr") else t).replace("{n}",n)} }})')
    w('}\n')
w('func main() {'); 
for n,*_ in T: w(f'\tprobe_{n}()')
w('}')
s='\n'.join(out).replace('var count, badText, badEqual int','var count int').replace('route, want string','route string').replace(', "", ref',', ref')
open(sys.argv[1],'w').write(s)

# gen3.py containers EXCL OUTDIR NAME : container x element x how the type is declared x how the value is reached x every built-in form
import sys,re,os; sys.path.insert(0,__import__('os').path.dirname(__import__('os').path.abspath(__file__))); import lib; from lib import *
want,ex,out,name=sys.argv[1].split(','),excluded(sys.argv[2]),sys.argv[3],sys.argv[4]
IMPS=['fmt','reflect','strings','sort','errors','slices','maps','bytes','encoding/json','unsafe','cmp','strconv','iter','math']
# element: type in main, type in package one, five values, v, w, ordered, comparable, printable by address
EL={
 'int':('int','int',['1','2','3','4','5'],'77','78',1,1),
 'byte':('byte','byte',["'a'","'b'","'c'","'d'","'e'"],"'y'","'z'",1,1),
 'str':('string','string',['"a"','"b"','"c"','"d"','"e"'],'"y"','"z"',1,1),
 'rune':('rune','rune',["'a'","'é'","'c'","'d'","'e'"],"'y'","'z'",1,1),
 'any':('any','any',['1','"b"','nil','4.5','true'],'"y"','78',0,1),
 'dn':('D','one.D',['1','2','3','4','5'],'77','78',1,1),
 'st':('P','one.P',['{1, 2}','{3, 4}','{5, 6}','{7, 8}','{9, 10}'],'@E{70, 71}','@E{80, 81}',0,1),
 'arr':('[2]int','[2]int',['{1, 2}','{3, 4}','{5, 6}','{7, 8}','{9, 10}'],'@E{70, 71}','@E{80, 81}',0,1),
 'sl':('[]int','[]int',['{1}','{2, 3}','nil','{}','{4}'],'@E{70, 71}','@E{80, 81}',0,0),
 'ds':('I','one.I',['{1}','{2, 3}','nil','{}','{4}'],'@E{70, 71}','@E{80, 81}',0,0),
}
CLAIM=['Append','Available','Capacity','Clone','High','IsNil','Length','Low','Make','Slice','Source','ToSpan','Wrap','Get','Set','Add','Remove','Contains','Count','Keys','Values','Len','Cap','Send','Receive','Close','Copy','Clear','Range','Swap','Less','Val','Value','Of','Equal','Index','Reslice']
SL='''get: O(@s[1])
seti: @s[1] = @v; O(b)
addr: p := &@s[1]; *p = @v; O(b, *p)
swap: @s[0], @s[1] = @s[1], @s[0]; O(b)
sl0: r := @s[:]; r[0] = @v; O(r, b, cap(r))
sl1: r := @s[1:]; r[0] = @v; O(r, b, cap(r))
sl2: r := @s[:3]; r[0] = @v; O(r, b, cap(r))
sl3: r := @s[1:3]; r[0] = @v; O(r, b, cap(r))
sl4: r := @s[1:3:4]; r[0] = @v; O(r, b, cap(r))
sl5: r := @s[:2:3]; r[0] = @v; O(r, b, cap(r))
sl6: i, j, k := 1, 3, 4; r := @s[i:j:k]; r[0] = @v; O(r, b, cap(r))
sl7: i, j, k := uint8(1), uint64(3), int64(4); r := @s[i:j:k]; r[0] = @v; O(r, b, cap(r))
sl8: i, j := uint8(1), int64(3); r := @s[i:j]; r[0] = @v; O(r, b, cap(r), @s[uint64(4):], @s[:i])
slapp: r := append(@s[1:2:2], @v); r[0] = @w; O(r, b)
slapp2: r := append(@s[1:2:3], @v); r[0] = @w; O(r, b)
slapp3: r := append(@s[1:2:3], @v, @w); r[0] = @w; O(r, b)
slemp: r := @s[5:]; O(r, len(r), cap(r), r == nil, @s[2:2:2] == nil, @T(nil)[0:0] == nil, @T(nil)[0:0:0] == nil)
slpan: i := 9; O(@s[i:])
slpan3: i := 9; O(@s[:3:i])
slpan2: i, j := 3, 2; O(@s[i:j])
slpan4: i, j := 4, 3; O(@s[1:i:j])
idpan: i := 9; O(@s[i])
idpan2: i := -1; O(@s[i])
idu: i, j, k := uint8(1), uint64(2), int8(3); O(@s[i], @s[j], @s[k])
slch: r := @s[1:][1:4][:1:2]; r[0] = @v; O(r, b, cap(r))
rng0: n := 0; for range @s { n++ }; O(n)
rng1: n := 0; for i := range @s { n += i }; O(n)
rng2: for i, x := range @s { @s[4-i] = x }; O(b)
rng3: var all []any; for _, x := range @s { all = append(all, x) }; O(all...)
rng4: var x @E; for _, x = range @s { }; O(x)
rng5: var fs []func() @E; for _, x := range @s { fs = append(fs, func() @E { return x }) }; O(fs[0](), fs[4]())
rngsl: n := 0; for i, x := range @s[1:3:3] { n += i; O(x) }; O(n)
lc: O(len(@s), cap(@s), len(@s[1:3]), cap(@s[1:3]))
app0: r := append(@s); r[0] = @v; O(r, b)
app1: r := append(@s, @v); r[0] = @w; O(r, b)
app2: r := append(@s, @v, @w); r[0] = @w; O(r, b)
app3: r := append(@s, b[1:3]...); O(r, len(r))
app4: r := append(@s, @s...); O(r, len(r))
app5: r := append(@s[:2], @v); O(r, b)
app6: r := append([]@E(nil), @s...); r[0] = @v; O(r, b)
app7: r := append(@T(nil), @s...); r[0] = @v; O(r, b)
app8: r := append(b[:1], @s[3:]...); O(r, b)
app9: r := append(@s[:1], @s[2:]...); O(r, b)
app10: r := append(@T(nil), @T{}...); O(r == nil, append(@T{}, @T(nil)...) == nil, append(@s, nil...))
app11: c := []@E(@s); c = append(c, @T(b)[:1]...); O(c)
cp1: c := []@E{@v, @w}; n := copy(@s, c); O(n, b)
cp2: c := make([]@E, 3); n := copy(c, @s); O(n, c)
cp3: n := copy(@s[1:], @s); O(n, b)
cp4: n := copy(@s, @s[2:]); O(n, b)
cp5: copy(@s[3:], @s); O(b)
cp6: c := @T{@v, @w}; n := copy(@s[1:4:4], c); O(n, b)
clr: clear(@s); O(b)
clr2: clear(@s[1:2]); O(b)
clr3: clear(@s[1:3:3]); O(b)
cnv1: r := []@E(@s); r[0] = @v; O(r, b)
cnv2: r := @T(b[1:2:3]); r[0] = @v; O(r, b, cap(r))
cnv3: r := [2]@E(@s); r[0] = @v; O(r, b)
cnv4: r := (*[2]@E)(@s); r[0] = @v; O(*r, b, r[:1:2])
cnv5: r := @U(@s); r[0] = @v; O(r, b)
cnv6: i := 9; O(len([9]@E(@s)), i)
cnv7: r := [0]@E(@s); O(r, (*[0]@E)(@T(nil)) == nil)
asg1: var c []@E = @s; c[0] = @v; O(c, b)
asg2: var c @T = b; c[0] = @v; O(c, b)
asg3: f := func(c []@E) { c[0] = @v }; f(@s); O(b)
asg4: f := func(c @T) { c[0] = @v }; f(b); f(@s); O(b)
asg5: f := func() []@E { return @s }; r := f(); r[0] = @v; O(r, b)
asg6: m := map[string][]@E{"k": @s}; m["k"][0] = @v; O(m, b)
asg7: c := [][]@E{@s}; c[0][0] = @v; c = append(c, @s); O(c, b)
asg8: c := make(chan []@E, 1); c <- @s; r := <-c; r[0] = @v; O(r, b)
any1: var a any = @s; a.(@T)[0] = @v; _, ok := a.([]@E); O(a, b, ok)
any2: var a any = @s; switch x := a.(type) { case []@E: O("plain", x); case @T: x[0] = @v; O("defined", x, b) }
any3: a := []any{@s, b}; a[0].(@T)[1] = @v; O(a...)
nil1: O(@s == nil, @T(nil) == nil, @s[:0] == nil, @T{} == nil, nil == @s)
nil2: var z @T; O(z, len(z), cap(z), z == nil); for range z { O("no") }; z = append(z, @v); O(z)
mk1: r := make(@T, 2); r[1] = @v; O(r, len(r), cap(r))
mk2: r := make(@T, 2, 5); O(r[:4], len(r), cap(r))
mk3: n := int64(3); r := make(@T, n, uint8(4)); O(len(r), cap(r))
mk4: n := -1; O(make(@T, n))
lit1: r := @T{@v, @w}; O(r, len(r))
lit2: r := @T{2: @v}; O(r, len(r))
lit3: r := &@T{@v}; (*r)[0] = @w; *r = append(*r, @v); O(*r)
new1: r := new(@T); *r = append(*r, @v); O(*r, len(*r))
var1: f := func(xs ...@E) int { xs[0] = @v; return len(xs) }; n := f(@s...); O(n, b)
var2: f := func(xs ...@E) []@E { return xs }; r := f(@s[1:3:4]...); r[0] = @v; O(r, b, cap(r))
var3: f := func(xs ...any) int { return len(xs) }; O(f(@s), f(@s, b))
var4: f := func(xs ...@E) bool { return xs == nil }; O(f(@T(nil)...), f(@s...), f())
prn1: O(fmt.Sprintf("%v %+v %T", @s, @s, @s))
prn2: O(fmt.Sprintf("%#v", @s))
prn3: O(fmt.Sprintf("%d %x %s %q", @s, @s, @s, @s))
prn4: O(fmt.Sprint(@s), fmt.Sprintln(@s, @s[:1]))
refl1: v := reflect.ValueOf(@s); r := v.Slice(1, 3); r.Index(0).Set(reflect.ValueOf(&b[4]).Elem()); O(r.Interface(), b, v.Len(), v.Cap(), r.Cap())
refl2: r := reflect.ValueOf(@s).Slice3(1, 3, 4); O(r.Interface(), r.Cap())
refl3: r := reflect.Append(reflect.ValueOf(@s), reflect.ValueOf(&b[1]).Elem()); O(r.Interface(), r.Len())
refl4: n := reflect.Copy(reflect.ValueOf(@s), reflect.ValueOf(b[2:])); O(n, b)
refl5: O(reflect.DeepEqual(@s, @T(b)), reflect.DeepEqual(@s, b), reflect.DeepEqual(any(@s), any(@s[:2])))
refl6: r := reflect.ValueOf(@s).Convert(reflect.TypeOf(b)).Interface().([]@E); r[0] = @v; O(r, b)
refl7: r := reflect.MakeSlice(reflect.TypeOf(@s), 2, 3).Interface().(@T); r[0] = @v; O(r, len(r), cap(r))
refl8: q := @s; v := reflect.ValueOf(&q).Elem(); v.SetLen(2); v.Set(reflect.ValueOf(@T(b[1:]))); O(q, b)
refl9: O(reflect.TypeOf(@s).ConvertibleTo(reflect.TypeOf(b)), reflect.TypeOf(@s).AssignableTo(reflect.TypeOf(b)), reflect.TypeOf(@s).Elem())
std1: r := slices.Clone(@s); r[0] = @v; O(r, b)
std2: slices.Reverse(@s); O(b)
std3: r := slices.Insert(@s[:2:2], 1, @v, @w); O(r, b)
std4: r := slices.Delete(@s, 1, 3); O(r, b)
std5: r := slices.Grow(@s, 9); O(len(r), cap(r) >= 14); r = slices.Clip(r[:2]); O(r, cap(r))
std6: r := slices.Concat(@s, @s[:1]); O(r)
std7: r := slices.Replace(@s, 0, 2, @v); O(r, b)
std8: r := slices.Repeat(@s[:2], 2); O(r)
std9: var all []any; for i, x := range slices.All(@s) { all = append(all, i, x) }; for x := range slices.Values(@s) { all = append(all, x) }; for i, x := range slices.Backward(@s) { all = append(all, i, x) }; O(all...)
std10: var all []any; for c := range slices.Chunk(@s, 2) { all = append(all, c) }; O(all...)
std11: O(slices.Collect(slices.Values(@s)), slices.AppendSeq(@s[:1:1], slices.Values(@s)))
std12: sort.Slice(@s, func(i, j int) bool { return i > j }); O(len(b))
std13: j, err := json.Marshal(@s); O(string(j), err); var q @T; err = json.Unmarshal(j, &q); O(q, err)
std14: O(slices.IndexFunc(@s, func(x @E) bool { return false }), slices.ContainsFunc(@s, func(x @E) bool { return true }), slices.DeleteFunc(@s, func(x @E) bool { return true }), b)
tp1: r := gs1(@s); r[0] = @v; O(r, b, cap(r))
tp2: O(gs2(@s, @v), b)
tp3: O(gs3(@s, @v), b)
tp4: O(ge1(@s, @v), b)
tp5: gs4(@s, @v); O(b)
tp6: n, r := gs5(@s); O(n, r, b)
tp7: O(gs6(@s, @v), b)
tp8: O(gs7[@T](b[:2], @s), b)
tp9: gs8(@s, @s[2:], @v); O(b)
dfr: func() { defer func(x []@E) { x[0] = @v }(@s) }(); O(b)
gor: d := make(chan bool); go func(x []@E) { x[0] = @v; d <- true }(@s); <-d; O(b)
clo: f := func() @T { return @s[1:3:3] }; f()[0] = @v; O(f(), b)
ret2: f := func() ([]@E, @T) { return @s, b }; x, y := f(); x[0] = @v; O(x, y, b)
fldl: h := @H{F: b[:2]}; h.F = append(h.F, @v); h.F[0] = @w; O(h.F, b); h.F = h.F[1:2:2]; O(h.F, cap(h.F))
fldp: h := &@H{F: @s}; h.F[1] = @v; h.F = h.F[1:]; clear(h.F[1:2]); O(h.F, b)
mpv: m := map[string]@T{"k": @s}; m["k"][1] = @v; m["k"] = append(m["k"][:1], m["k"][2:]...); O(m, b)
usd: O(unsafe.SliceData(@s) == &b[0], *unsafe.SliceData(@s[2:]), unsafe.Slice(&@s[1], 2))
ite: f := iter.Seq[@E](func(y func(@E) bool) { for _, x := range @s { if !y(x) { return } } }); for x := range f { O(x); break }
lab: n := 0
L:
for i := range @s { for range @s { n++; if n > 3 { break L }; continue L }; n += i }; O(n)'''
# only addressable operands
SLA='''self: @s = append(@s, @v); @s = @s[1:]; O(@s, b)
self2: @s = @s[:2:2]; @s = append(@s, @v); @s[0] = @w; O(@s, b)
self3: p := &@s; (*p)[1] = @v; *p = (*p)[1:3:4]; O(*p, len(*p), cap(*p), b)
self4: @s = nil; O(@s == nil, len(@s))
self5: @s = b[1:]; @s, b = @s[:1], @s[2:]; O(@s, b)
self6: slices.Sort(gx); f := func(p *@T) { *p = append((*p)[:1], (*p)[2:]...) }; f(&@s); O(@s, b)
self7: for len(@s) > 0 { @s = @s[1:] }; O(len(@s), cap(@s))'''
SLO='''ord1: slices.Reverse(b); slices.Sort(@s); O(b)
ord2: i, ok := slices.BinarySearch(@s, @v); O(i, ok, slices.Max(@s), slices.Min(@s), slices.IsSorted(@s), slices.Sorted(slices.Values(@s)))
ord3: slices.SortFunc(@s, func(x, y @E) int { return cmp.Compare(y, x) }); O(b, slices.Compare(@s, @s[1:]))
ord4: O(min(@s[0], @s[1]), max(@s[0], @s[1], @v)); @s[0] += @s[1]; O(b)'''
SLC='''cmp1: O(slices.Index(@s, @s[1]), slices.Contains(@s, @v), slices.Equal(@s, @T(b)), slices.Compact(@s), b)
cmp2: O(@s[0] == @s[1], @s[1] == b[1]); switch @s[1] { case @s[0]: O("0"); case @s[1]: O("1") }'''
BY='''by1: O(string(@s), string(@s[1:3]), string(@s) == "abcde", string(@s) < "b")
by2: n := copy(@s, "xy"); O(n, b)
by3: r := append(@s[:1], "xy"...); O(r, b)
by4: r := @T("xyz"); O(r, len(r)); s2 := "pq"; O(@T(s2))
by5: switch string(@s) { case "abcde": O("yes"); default: O("no") }
by6: m := map[string]int{"abcde": 7}; O(m[string(@s)]); m[string(@s[:1])]++; O(m)
by7: O(bytes.Equal(@s, b), bytes.Index(@s, []byte("cd")), bytes.TrimPrefix(@s, []byte("a")), bytes.ToUpper(@s))
by8: n := 0; for i, r := range string(@s) { n += i * int(r) }; O(n); for i, c := range []byte(string(@s)) { n += i * int(c) }; O(n)
by9: y := MyS("xy"); n := copy(@s, y); r := append(@s[:3], y...); O(n, r, b, @T(y))
by10: r := bytes.TrimPrefix(@s, []byte("a")); r[0] = 'Q'; O(b); w := new(bytes.Buffer); w.Write(@s); fmt.Fprintf(w, "%s|%x|%X|%q", @s, @s, @s, @s); O(w.String())
by11: O(string(@s)+"!", "<"+string(@s[1:3:3])+">", strings.Repeat(string(@s), 2), strconv.Itoa(len(string(@s))))
by12: @s[0] ^= 1; @s[1] |= 0x80; @s[2] <<= 1; @s[3]++; @s[4] -= 'a'; O(b); O([]rune(string(@s[:1])), unsafe.String(&@s[0], 1))'''
RU='''ru1: O(string(@s), string(@s[1:3]), string(@s[1]))
ru2: r := @T("xéz"); O(r, len(r)); y := MyS("pé"); O(@T(y), []rune(y))
ru3: O(string(@s) == "aécde", len(string(@s)), []byte(string(@s)))'''
NU='''nu1: @s[0]++; @s[1] += 5; @s[2] *= 2; @s[3] -= @s[0]; @s[4] <<= 2; O(b)
nu2: t := @s[0]; for _, x := range @s { t += x }; O(t, -t, t%3, t/2, t&3, ^t)'''
AR='''get: O(@s[1], @a[1])
seti: @s[1] = @v; O(@s, b)
addr: p := &@s[1]; *p = @v; O(@s, *p)
swap: @s[0], @s[1] = @s[1], @s[0]; O(@s)
sl0: r := @s[:]; r[0] = @v; O(r, @s, cap(r))
sl1: r := @s[1:]; r[0] = @v; O(r, @s, cap(r))
sl2: r := @s[:3]; r[0] = @v; O(r, @s, cap(r))
sl3: r := @s[1:3]; r[0] = @v; O(r, @s, cap(r))
sl4: r := @s[1:3:4]; r[0] = @v; O(r, @s, cap(r))
sl5: r := @s[:2:3]; r[0] = @v; O(r, @s, cap(r))
sl7: i, j, k := uint8(1), uint64(3), int64(4); r := @s[i:j:k]; r[0] = @v; O(r, @s, cap(r))
slapp: r := append(@s[1:2:3], @v); r[0] = @w; O(r, @s)
slapp2: r := append(@s[:], @v); r[0] = @w; O(r, @s)
slpan: i := 9; O(@s[i:])
slpan3: i := 9; O(@s[:3:i])
idpan: i := 9; O(@s[i])
idu: i, j, k := uint8(1), uint64(2), int8(3); O(@s[i], @s[j], @s[k]); @s[i] = @v; O(@s)
rng0: n := 0; for range @s { n++ }; for i := range @s { n += i }; O(n)
rng2: for i, x := range @s { @s[4-i] = x }; O(@s)
rng3: for i, x := range &@s { @s[4-i] = x }; O(@s)
rng4: for i := range &@s { @s[i] = @v }; O(@s)
rng5: var all []any; for _, x := range @s[1:3:4] { all = append(all, x) }; O(all...)
lc: const n = len(@T{}); O(len(@s), cap(@s), n, len(&@s), cap(&@s))
cpy: c := @s; c[0] = @v; O(c, @s)
cpy2: f := func(c @T) @T { c[0] = @v; return c }; O(f(@s), @s, f(@a), @a)
cpy3: f := func(c *@T) { c[0] = @v; c[1], c[2] = c[2], c[1] }; f(&@s); O(@s)
cpy4: var a any = @s; c := a.(@T); c[0] = @v; O(a, c, @s); _, ok := a.([5]@E); O(ok)
cpy5: c := []@T{@s, @s}; c[0][0] = @v; d := append(c, c[0]); d[2][1] = @w; O(c, d, @s)
cpy6: m := map[string]@T{"k": @s}; c := m["k"]; c[0] = @v; O(m, c, m["k"][1])
cpy7: h := @H{F: @s}; g := h; g.F[0] = @v; O(g.F, h.F, @s); q := &h; q.F[1] = @w; O(h.F)
cpy8: c := make(chan @T, 1); c <- @s; @s[0] = @v; r := <-c; O(r, @s)
cpy9: f := func() @T { return @s }; r := f(); r[0] = @v; O(r, @s, f()[1])
cpy10: p := new(@T); *p = @s; p[0] = @v; O(*p, @s); *p, @s = @s, *p; O(*p, @s)
cpy11: func() { c := @s; defer func(x @T) { O(x, c) }(@s); @s[0] = @v; c[1] = @w }(); O(@s)
cpy12: r := (func() @T { return @s })()[2]; O(r)
app: r := append([]@E(nil), @s[:]...); r[0] = @v; O(r, @s)
cp1: n := copy(@s[:], []@E{@v, @w}); c := make([]@E, 3); O(n, @s, copy(c, @s[1:]), c); copy(@s[1:], @s[:]); O(@s)
clr: clear(@s[1:3]); O(@s); @s = @T{}; O(@s)
cnv1: r := [5]@E(@s); r[0] = @v; O(r, @s); @s = r; O(@s)
cnv2: r := @U(@s); r[0] = @v; O(r, @s); p := (*@U)(&@s); p[1] = @w; O(@s)
cnv3: r := @T(b); r[0] = @v; O(r, b); p := (*@T)(b); p[1] = @w; O(b, *p)
asg1: var c [5]@E = @s; c[0] = @v; O(c, @s); f := func(c [5]@E) { c[1] = @w }; f(@s); O(@s)
prn: O(fmt.Sprintf("%v %+v %T", @s, @s, @s), fmt.Sprintf("%#v", @s), fmt.Sprintf("%d %s", @s, @s), fmt.Sprint(&@s))
lit: r := @T{@v, @w}; q := @T{3: @v}; O(r, q, len(r)); t := &@T{1: @w}; O(*t, t[1], len(t)); for i := range t { _ = i }; O(t[1:3:3])
refl1: v := reflect.ValueOf(&@s).Elem(); v.Index(0).Set(v.Index(1)); O(@s, v.Len(), v.Slice(1, 3).Interface(), v.Slice3(1, 2, 3).Cap())
refl2: O(reflect.DeepEqual(@s, @T(b)), reflect.DeepEqual(@s, [5]@E(@s)), reflect.TypeOf(@s).Len(), reflect.TypeOf(@s).Elem())
refl3: r := reflect.ValueOf(@s).Convert(reflect.TypeFor[[5]@E]()).Interface().([5]@E); r[0] = @v; O(r, @s); O(reflect.New(reflect.TypeOf(@s)).Elem().Interface())
std1: r := slices.Clone(@s[:]); slices.Reverse(@s[:]); O(r, @s); j, err := json.Marshal(@s); O(string(j), err); var q @T; O(json.Unmarshal(j, &q), q)
tp1: r := ga1(@s, @v); O(r, @s)
tp2: O(ga2(&@s, @v), @s)
tp3: O(gs6(@s[1:3:4], @v), @s)
zero: var z @T; O(z, len(z), len(z[2:]), cap(z[:1]))
zero2: type h struct { a, b @T }; var x h; x.a[1] = @v; y := x; y.b[0] = @w; O(x, y); z := [2]@T{1: @s}; w := z; w[1][0] = @v; O(z, w)
usd: O(unsafe.Slice(&@s[1], 2), len(@s[1:]), unsafe.SliceData(@s[:]) == &@s[0])
clo: f := func() { @s[0] = @v }; f(); O(@s); g := func() *@T { return &@s }; g()[1] = @w; O(g()[1:2:2], *g())
opsl: p := &@s; O(p[1], len(p), p[:2], p[1:], p[1:3], p[1:3:4]); for i, x := range p { p[4-i] = x }; O(@s)'''
ARC='''cmp1: c := @s; O(c == @s, @s != @a, @s == [5]@E(@s)); c[0] = @v; O(c == @s, c != @s, any(c) == any(@s), any(@s) == any(@s))
cmp2: m := map[@T]int{@s: 1}; m[@s]++; c := @s; c[0] = @v; m[c] = 5; O(m[@s], m[c], len(m)); switch @s { case c: O("c"); case @s: O("s") }
cmp3: h := map[any]int{@s: 1, [5]@E(@s): 2}; O(len(h), h[@s], h[[5]@E(@s)]); O(@H{F: @s} == @H{F: @s})'''
MP='''get: O(@s[@k], @s[@l]); x, ok := @s[@k]; O(x, ok); y, ok := @s[@l]; O(y, ok); _, ok = @s[@k]; O(ok)
set: @s[@l] = @v; O(b, len(@s))
del: delete(@s, @k); delete(@s, @l); O(b, len(@s))
clr: clear(@s); O(b, len(b), @s == nil)
rng0: n := 0; for range @s { n++ }; O(n)
rng1: var ks []string; for k := range @s { ks = append(ks, fmt.Sprint(k)) }; sort.Strings(ks); O(ks)
rng2: var ks []string; for k, x := range @s { ks = append(ks, fmt.Sprint(k, x)) }; sort.Strings(ks); O(ks)
rng3: for k := range @s { delete(@s, k) }; O(b)
rng4: for k := range @s { @s[k] = @v }; O(b)
cnv1: r := map[@K]@E(@s); r[@l] = @v; O(r, b); q := @U(@s); q[@k] = @w; O(q, b)
cnv2: r := @T(b); r[@l] = @v; O(r, b); var c map[@K]@E = @s; c[@k] = @w; O(c, b)
asg: f := func(c map[@K]@E) { c[@k] = @v }; f(@s); g := func(c @T) { c[@l] = @w }; g(b); O(b)
any1: var a any = @s; a.(@T)[@k] = @v; _, ok := a.(map[@K]@E); O(a, b, ok); switch x := a.(type) { case map[@K]@E: O("plain"); case @T: O("defined", len(x)) }
nil1: O(@s == nil, @T(nil) == nil, @T{} == nil, nil != @s); var z @T; O(z, len(z), z[@k], z == nil); delete(z, @k); for range z { O("no") }; clear(z); O(fmt.Sprintf("%#v", z))
nil2: var z @T; z[@k] = @v; O("no panic")
mk: r := make(@T); r[@k] = @v; q := make(@T, 10); q[@l] = @w; O(r, q); t := @T{@k: @v, @l: @w}; O(t, len(t)); u := new(@T); *u = @T{}; (*u)[@k] = @v; O(*u)
prn: O(fmt.Sprintf("%v %+v %T", @s, @s, @s), fmt.Sprintf("%#v", @s), fmt.Sprint(@s), fmt.Sprintf("%d %s", @s, @s))
refl1: v := reflect.ValueOf(@s); O(v.Len(), v.MapIndex(reflect.ValueOf(@s).MapKeys()[0]).Interface(), v.Type().Key(), v.Type().Elem()); n := 0; for it := v.MapRange(); it.Next(); { n++ }; O(n); v.SetMapIndex(v.MapKeys()[0], reflect.Value{}); O(len(b))
refl2: O(reflect.DeepEqual(@s, @T(b)), reflect.DeepEqual(@s, b)); r := reflect.ValueOf(@s).Convert(reflect.TypeOf(b)).Interface().(map[@K]@E); r[@k] = @v; O(b); q := reflect.MakeMap(reflect.TypeOf(@s)).Interface().(@T); q[@k] = @v; O(q)
std1: r := maps.Clone(@s); r[@k] = @v; O(r, b); maps.Copy(r, @s); O(r); maps.DeleteFunc(r, func(k @K, x @E) bool { return k == @k }); O(r); maps.Copy(@s, map[@K]@E{@l: @w}); O(b)
std2: n := 0; for range maps.Keys(@s) { n++ }; for range maps.Values(@s) { n++ }; for k, x := range maps.All(@s) { _, _ = k, x; n++ }; O(n, maps.Collect(maps.All(@s))); maps.Insert(@s, maps.All(@T{@l: @v})); O(b)
std3: O(maps.EqualFunc(@s, b, func(x, y @E) bool { return true })); var q @T; j, err := json.Marshal(@s); O(string(j), err); O(json.Unmarshal(j, &q), len(q))
tp1: O(gm1(@s, @k, @v), b); O(len(gm2(@s)), gm3[@T](@k, @v))
fld: h := @H{F: @s}; h.F[@l] = @v; O(b, len(h.F)); g := &h; g.F = @T{}; g.F[@k] = @w; O(h.F, b); delete(h.F, @k); O(h.F)
nst: m := map[string]@T{"k": @s}; m["k"][@l] = @v; O(b, m["x"][@k], len(m["x"])); c := []@T{@s, nil}; c[0][@k] = @w; O(b, c[1] == nil); for k := range c[0] { delete(c[0], k) }; O(len(b))
clo: f := func() @T { return @s }; f()[@l] = @v; O(b, len(f())); func() { defer delete(@s, @k); defer func(x map[@K]@E) { x[@l] = @w }(@s) }(); O(b); d := make(chan map[@K]@E, 1); d <- @s; (<-d)[@k] = @v; O(b)
par: x, y := @s[@k], @s[@l]; @s[@k], @s[@l] = y, x; O(b)
sw: if x, ok := @s[@k]; ok { O(x) }; if _, ok := @s[@l]; !ok { O("none") }; var ok bool; var x @E; x, ok = @s[@k]; O(x, ok); h := struct{ x @E; ok bool }{}; h.x, h.ok = @s[@l]; O(h.ok)'''
MPN='''inc: @s[@k]++; @s[@l]++; @s[@k] += 5; @s[@l] -= 2; @s[@k] *= 2; @s[@l] |= 8; @s[@k] <<= 1; @s[@k] /= 3; @s[@l] %= 7; O(b)
eq: O(maps.Equal(@s, b), slices.Sorted(maps.Values(@s)))'''
MPS='''app: @s[@k] = append(@s[@k], 9); @s[@l] = append(@s[@l], 8, 7); O(b); @s[@k][0] = 5; O(b, len(@s[@k][1:]), @s[@l][0:1:1])'''
MPT='''cat: @s[@k] += "!"; @s[@l] += "?"; O(b, @s[@k][0], len(@s[@k]), @s[@k][1:])'''
CH='''sr: @s <- @v; @s <- @w; O(len(@s), cap(@s)); x := <-@s; O(x, len(b)); y, ok := <-@s; O(y, ok, len(b))
rng: @s <- @v; @s <- @w; close(@s); for x := range @s { O(x) }; x, ok := <-@s; O(x, ok); for range @s { O("no") }
sel: select { case x := <-@s: O(x); default: O("empty") }; select { case @s <- @v: O("sent"); default: O("full") }; select { case x, ok := <-@s: O(x, ok); default: O("empty") }
sel2: var x @E; var ok bool; @s <- @v; select { case x = <-@s: O(x) }; @s <- @w; select { case x, ok = <-@s: O(x, ok) }; c := make([]@E, 1); @s <- @v; select { case c[0] = <-@s: O(c) }; @s <- @v; select { case <-@s: O("got") }
sel3: var z @T; select { case z <- @v: O("no"); case <-z: O("no"); default: O("nil") }; O(z == nil, len(z), cap(z), @s == nil, nil != @s)
cnv: r := (<-chan @E)(@s); w := (chan<- @E)(@s); w <- @v; O(<-r, len(w), cap(r)); q := (chan @E)(@s); q <- @w; O(<-@s); u := @U(@s); u <- @v; O(<-b)
asg: var r <-chan @E = @s; var w chan<- @E = @s; var c chan @E = @s; w <- @v; O(<-r, c == b, c == @s, @s == b); var d @T = b; d <- @w; O(<-c)
asg2: f := func(c <-chan @E) @E { return <-c }; g := func(c chan<- @E, x @E) { c <- x }; g(@s, @v); O(f(@s)); g(b, @w); O(<-@s)
any1: var a any = @s; a.(@T) <- @v; _, ok := a.(chan @E); O(ok, <-b, a == any(@s), a == any(b)); switch x := a.(type) { case chan @E: O("plain"); case @T: O("defined", cap(x)) }
mk: r := make(@T); O(len(r), cap(r)); q := make(@T, 3); q <- @v; O(len(q), cap(q), <-q); n := int64(2); O(cap(make(@T, n)))
prn: O(fmt.Sprintf("%T", @s), reflect.TypeOf(@s).ChanDir(), reflect.TypeOf(@s).Elem())
refl: v := reflect.ValueOf(@s); v.Send(reflect.ValueOf(&[]@E{@v}[0]).Elem()); O(v.Len(), v.Cap()); x, ok := v.Recv(); O(x.Interface(), ok); _, ok = v.TryRecv(); O(ok); v.Close(); _, ok = <-b; O(ok)
map: m := map[@T]int{@s: 3}; O(m[@s], m[b]); k := map[chan @E]int{b: 4}; O(k[@s]); h := @H{F: @s}; h.F <- @v; O(<-h.F, h == @H{F: b})
cls: close(@s); defer func() { O(recover()) }(); close(@s)
cls2: close(@s); defer func() { O(recover()) }(); @s <- @v
tp1: gc3(@s, @w); O(<-b)
gor: d := make(chan @E); go func(c @T) { d <- <-c }(@s); @s <- @v; O(<-d); go func(c <-chan @E) { d <- <-c }(@s); b <- @w; O(<-d)
dfr: func() { defer close(@s); @s <- @v }(); O(<-b); _, ok := <-b; O(ok)
opsl: c := []@T{@s, b}; c[0] <- @v; O(<-c[1]); f := func() @T { return @s }; f() <- @w; O(<-f()); x := []@E{<-func() @T { close(@s); return @s }()}; O(x)'''
ST='''idx: O(@s[1], @s[len(@s)-1], len(@s))
sl: O(@s[:], @s[1:], @s[:3], @s[1:3], @s[1:][1:]); i, j := uint8(1), int64(4); O(@s[i:j], @s[i:], @s[:j])
pan: i := 99; O(@s[i])
pan2: i := 99; O(@s[i:])
rng: n := 0; for i, r := range @s { O(i, r) }; for i := range @s { n += i }; for range @s { n++ }; O(n)
cat: r := @s + "x"; r += @s; r += "y"; O(r, "z"+@s, @s+@s+@s, len(r)); const c @T = "con"; O(c+"st", c+@s)
cmp: O(@s == "héllo", @s != "a", @s < "i", @s <= @s, @s > @s[1:], "a" < @s, string(@s) == "héllo")
sw: switch @s { case "a": O(1); case "héllo": O(2) }; switch { case @s > "z": O(3); default: O(4) }
cnv: O([]byte(@s), []rune(@s), string(@s), @T([]byte{65, 66}), @T([]rune{65, 233}), @T(rune(233)), @U(@s)); r := []byte(@s); r[0] = 'H'; O(@T(r), @s)
app: O(append([]byte("a"), @s...)); c := make([]byte, 3); O(copy(c, @s), c); type bs []byte; O(append(bs("q"), @s...), bs(@s), copy(bs(c), @s[1:]), c)
mk: var z @T; O(z, len(z), z == ""); m := map[@T]int{@s: 1, "a": 2}; m[@s]++; m["b"]++; O(m, m["héllo"]); k := map[string]int{"héllo": 5}; O(k[string(@s)])
any1: var a any = @s; _, ok := a.(string); O(a, ok, a == any("héllo"), a == any(@s), a.(@T)); switch x := a.(type) { case string: O("plain"); case @T: O("defined", len(x), x[0]) }
prn: O(fmt.Sprintf("%v %s %q %x %T %#v %10s|%-10s|%.2s", @s, @s, @s, @s, @s, @s, @s, @s, @s), fmt.Sprint(@s, @s), fmt.Sprintln(@s))
std: O(strings.ToUpper(string(@s)), strings.Split(string(@s), "l"), strings.Contains(string(@s), "ll")); r := []@T{"b", "a", @s}; slices.Sort(r); O(r, slices.Max(r), min(@s, "a"), max("a", @s, "z")); j, err := json.Marshal(@s); O(string(j), err); j, err = json.Marshal(map[@T]int{@s: 1}); O(string(j), err)
refl: v := reflect.ValueOf(@s); O(v.String(), v.Len(), v.Index(0).Interface(), v.Slice(1, 3).Interface(), v.Kind()); O(v.Convert(reflect.TypeFor[string]()).Interface(), v.Convert(reflect.TypeFor[[]byte]()).Interface()); p := new(@T); reflect.ValueOf(p).Elem().SetString("set"); O(*p)
tp: n, r, c := gt2(@s); O(gt1(@s), n, r, c, gt3(@s, "a"), gt4[@T]("ab"), cmp.Compare(@s, "a"))
lit: h := @H{F: "lit"}; h.F += "x"; h.F = h.F[1:]; O(h.F, h.F[0]); c := []@T{"a", @s}; c[0] += c[1]; O(c); for _, x := range c { O(x[1:], len(x)) }; f := func(xs ...@T) int { return len(xs) }; O(f(@s, "b"), f(c...))
usd: O(unsafe.String(unsafe.StringData(string(@s)), 1), errors.New(string(@s)))
dfr: func() { defer func(x string) { O(x) }(string(@s)); defer func(x @T) { O(x[0]) }(@s) }(); d := make(chan @T, 1); d <- @s; O(<-d); x, y := @s, @s[1:]; x, y = y, x; O(x, y)'''
NM='''ari: a, z := @s, @T(3); O(a+z, a-z, a*z, a/z, -a, +a, a+1, 2*a, 7-a); a += z; a -= 1; a *= 2; a /= 3; a++; a--; O(a)
cmp: a, z := @s, @T(3); O(a == z, a < z, a >= z, a != 100, 5 > a, min(a, z), max(a, z, 4), min(a, 2), cmp.Compare(a, z)); switch a { case 3: O("3"); case 100: O("100") }
cnv: a := @s; O(int(a), int64(a), uint8(a), float64(a), @T(int(a)), @T(uint16(7)), @U(a), float32(a), uint64(a)); f := 2.5; O(@T(f)); var x @T = 5; O(x)
any1: var a any = @s; _, ok := a.(@E); O(a, ok, a == any(@s), a == any(@E(100)), a.(@T)+1); switch x := a.(type) { case @E: O("plain"); case @T: O("defined", x*2) }
prn: O(fmt.Sprintf("%v %T %#v %6v|%-6v|%+v", @s, @s, @s, @s, @s, @s), fmt.Sprint(@s, @s)); j, err := json.Marshal(@s); O(string(j), err); var q @T; O(json.Unmarshal([]byte("7"), &q), q); O(json.Unmarshal([]byte("{\\"7\\":1}"), &map[string]@T{}))
mk: c := []@T{@s, 2, 3: 4}; c[0]++; c[1] += c[0]; c = append(c, @s, 9); O(c, slices.Max(c), slices.Index(c, 9)); slices.Sort(c); O(c); m := map[@T]string{@s: "x", 3: "y"}; m[@s] += "z"; O(m, m[100]); k := map[string]@T{}; k["a"]++; k["a"] *= @s; O(k); var g [3]@T; g[1] = @s; h := g; h[1]--; O(g, h, g == h)
refl: v := reflect.ValueOf(@s); O(v.Kind(), v.Type(), v.Interface(), v.Convert(reflect.TypeFor[int]()).Interface(), v.Convert(reflect.TypeFor[float64]()).Interface()); p := new(@T); reflect.ValueOf(p).Elem().Set(v); O(*p, reflect.DeepEqual(@s, @T(100)), reflect.Zero(v.Type()).Interface())
tp: n, f, r := gn3(@s); O(gn1(@s, 3), gn2([]@T{@s, 2}...), n, f, r, gn4[@T](7))
ptr: q := @s; p := &q; *p += 2; *p++; O(q, *p); h := @H{F: @s}; h.F++; g := &h; g.F -= 3; O(h.F, h == @H{F: 98}); f := func(xs ...@T) (r @T) { for _, x := range xs { r += x }; return }; O(f(@s, 2, 3)); d := make(chan @T, 1); d <- 5; O(<-d+1)
dfr: func() { defer func(x @T) { O(x) }(@s); defer func(x any) { O(x) }(@s) }(); const c @T = 9; O(c+@s, c*2); x, y := @s, @T(1); x, y = y, x+y; O(x, y)'''
NMI='''int: a, z := @s, @T(3); O(a%z, a&z, a|z, a^z, a&^z, a<<1, a>>1, ^a, a<<z, 1<<z, int64(1)<<z); a %= 7; a &= 6; a |= 8; a ^= 5; a &^= 1; a <<= 2; a >>= 1; a <<= z; O(a)
idx: b := []byte("abcdefgh"); n := @T(2); O(b[n], b[n:], b[:n], b[n:n+3], b[n:n+1:n+2], string(b)[n], string(b)[n:n+1]); b[n]++; b[n], b[0] = b[0], b[n]; O(b); r := [4]int{1, 2, 3, 4}; r[n] = 9; O(r, r[n], r[n:n+1:4]); m := make([]int, n, n+3); O(len(m), cap(m)); O(make([]byte, n), cap(make(chan int, n)), len(make(map[int]int, n)))
rng: for i := range @T(3) { O(i) }; n := 0; for range @s { n++ }; O(n); for i := @T(0); i < 3; i++ { n += int(i) }; O(n); a := @s; for i := range a { if i == 2 { O(i); break } }
div: a, z := @s, @T(0); O(a / z)
rem: a, z := @s, @T(0); O(a % z)
idpan: b := []byte("abc"); n := @T(9); O(b[n])
wrap: a := @T(0); a--; O(a); a = @s; a *= a; a *= a; a *= a; O(a, a<<63, a>>70)
str: O(string(rune(@s)), strings.Repeat("a", int(@T(3))), fmt.Sprintf("%d %x %o %b %c %q %U %08d", @s, @s, @s, @s, @s, @s, @s, @s))'''
NMF='''flt: a := @s; O(a/8, math.Sqrt(float64(a)), int(a/3), fmt.Sprintf("%.2f %g %e", a/3, a, a)); z := a - a; O(z/z == z/z, a/z, -1/(a/z)); a /= 8; O(a, a*0.1, 0.1+a)'''
NMB='''bo: a := @s; O(!a, a && !a, a || false, a == true, bool(a), @T(1 < 2), fmt.Sprintf("%v %t %T", a, a, a)); if a { O("yes") }; if a && 1 < 2 { O("both") }; for a { a = false }; O(a); var i any = @s; _, ok := i.(bool); O(ok, i == any(true)); m := map[@T]int{a: 1}; m[!a]++; O(len(m)); var z @T = 3 > 2; z = !z; O(z); switch z { case true: O(1); case false: O(0) }; j, err := json.Marshal(@s); O(string(j), err)'''
PT='''ptr: @s.X = 7; O(t, @s.X, *@s, @s == &t, @s != nil, (*P)(@s) == &t); @s.Y++; @s.Y += 2; O(t); q := @s; q.X = 8; O(t, q == @s); *@s = P{5, 6}; O(t); y := *@s; y.X = 0; O(t, y)
cnv: r := (*P)(@s); r.X = 9; O(t); var c *P = @s; c.Y = 3; f := func(p *P) { p.X++ }; f(@s); O(t); g := func(p @T) { p.X++ }; g(&t); O(t); r2 := @U(@s); r2.X = 1; O(t)
any1: var a any = @s; _, ok := a.(*P); O(ok, a.(@T).X, a == any(@s), a == any(&t), fmt.Sprintf("%T %v %+v", a, a, a)); var z @T; O(z == nil, any(z) == nil)
map: m := map[@T]int{@s: 1}; m[@s]++; O(m[&t], len(m)); h := @H{F: @s}; h.F.X = 4; O(t, h == @H{F: &t}); c := []@T{@s, nil}; c[0].Y = 5; O(t, c[1] == nil); d := make(chan @T, 1); d <- @s; (<-d).X = 6; O(t)
nilp: var z @T; O(z.X)
refl: v := reflect.ValueOf(@s); v.Elem().Field(0).SetInt(44); O(t, v.Type(), v.Kind(), v.Type().Elem()); p := &@s.X; *p = 3; O(t, *p)'''
PA='''idx: @s[1] = 7; O(t, @s[1], len(@s), cap(@s)); p := &@s[2]; *p = 9; O(t); @s[0]++; O(t); i := uint8(3); @s[i] = 1; O(t, @s[i])
sl: r := @s[:]; r[0] = 70; O(r, t); O(@s[1:], @s[:2], @s[1:3], cap(@s[1:3])); q := @s[1:3:4]; q[0] = 71; O(q, cap(q), t, @s[:2:2])
rng: n := 0; for i := range @s { n += i }; for range @s { n++ }; O(n); for i, x := range @s { @s[4-i] = x }; O(t)
drf: c := *@s; c[0] = 50; O(c, t); *@s = [5]int{9}; O(t); O(append([]int(nil), @s[:]...)); clear(@s[:1]); O(t); copy(@s[1:], []int{4, 5}); O(t)
cnv: r := (*[5]int)(@s); r[0] = 3; O(t); var c *[5]int = @s; O(c == &t, @s == c, @s == &t); f := func(p *[5]int) { p[1]++ }; f(@s); O(t); u := @U(@s); u[2] = 6; O(t); b := make([]int, 5); w := @T(b); w[0] = 8; O(b)
nilp: var z @T; O(len(z), cap(z), z == nil); for i := range z { _ = i }; O(z[1])
any1: var a any = @s; a.(@T)[0] = 5; _, ok := a.(*[5]int); O(ok, t, fmt.Sprintf("%T %v", a, a)); v := reflect.ValueOf(@s).Elem(); v.Index(1).SetInt(33); O(t, v.Len(), v.Slice(1, 3).Interface(), slices.Max(@s[:]))'''
PS='''sl: (*@s)[0] = 7; O(t, len(*@s), cap(*@s)); *@s = append(*@s, 9); O(t); *@s = (*@s)[1:3:4]; O(t, cap(t)); for i, x := range *@s { (*@s)[i] = x + 1 }; O(t); clear(*@s); O(t); *@s = nil; O(t == nil)
cnv: r := (*[]int)(@s); *r = append(*r, 4); O(t); f := func(p *[]int) { *p = (*p)[:1] }; f(@s); O(t, len(*@s)); O(copy(*@s, []int{8}), t)'''
GEN='''
type D int

type P struct{ X, Y int }

type I []int

type MyS string

var gx = []int{2, 1}

func gs1[S ~[]E, E any](s S) S { return s[1:3:4] }

func gs2[S ~[]E, E any](s S, v E) S { s = append(s[:1:1], v); s[0] = v; return s }

func gs3[S ~[]E, E any](s S, v E) []E { r := []E(s); r[0] = v; return append(r[:2:3], v) }

func ge1[E any](s []E, v E) []E { s[0] = v; return s[1:2:3] }

func gs4[S ~[]E, E any](s S, v E) { for i := range s[1:3] { s[i] = v }; copy(s[3:], s); p := &s[2]; *p = s[4] }

func gs5[S ~[]E, E any](s S) (n int, r S) { for i, x := range s { n += i; r = append(r, x) }; clear(s[:1]); n += len(s)*100 + cap(s)*10; return n, r }

func gs6[S ~[]E, E any](s S, v E) string { r := make(S, 1, 3); r[0] = v; q := S{v, v}; var z S; z = append(z, s...); q = append(q, r...); a := any(s); _, ok := a.(S); s[0] = v; return fmt.Sprintf("%v %v %v %T %v %v", r, q, z, s, ok, z == nil) }

func gs7[S ~[]E, E any](b []E, s S) S { r := S(b); r[0] = s[4]; return append(r[:1:1], s[1:3:3]...) }

func gs8[S ~[]E, E any](a, b S, v E) { a[0], b[0] = b[0], a[0]; h := struct{ f S }{a[1:2:2]}; h.f = append(h.f, v); h.f[0] = v; func() { defer func(x S) { x[4] = v }(a) }() }

func ga1[A ~[5]E, E any](a A, v E) A { a[1] = v; n := 0; for i := range a { n += i }; a[n-10+len(a)-3] = v; return a }

func ga2[A ~[5]E, E any](p *A, v E) A { r := *p; r[0] = v; s := (*p)[1:3:4]; s[0] = v; return r }

func gm1[M ~map[K]E, K comparable, E any](m M, k K, v E) int { m[k] = v; n := 0; for range m { n++ }; x, ok := m[k]; _, _ = x, ok; delete(m, k); return n*10 + len(m) }

func gm2[M ~map[K]E, K comparable, E any](m M) M { r := make(M); for k, x := range m { r[k] = x }; clear(m); return r }

func gm3[M ~map[K]E, K comparable, E any](k K, v E) M { m := make(M); m[k] = v; return m }

func gc3[E any](c chan<- E, v E) { c <- v }

func gt1[S ~string](s S) string { r := string(s[1:]) + string(s); for i := range s { r += fmt.Sprint(i) }; return r }

func gt2[S ~string | ~[]byte](s S) (int, S, byte) { return len(s), s[1:3], s[0] }

func gt3[S ~string](a, b S) S { if a > b { return a + b }; return b }

func gt4[S ~string](s string) S { return S(s) + S([]byte(s)) }

type num interface{ ~int | ~int8 | ~uint8 | ~int32 | ~int64 | ~uint64 | ~float64 | ~float32 }

func gn1[N num](a, b N) N { a += b; a++; if a > b { return a * 2 }; return b }

func gn2[N num](xs ...N) (r N) { for _, x := range xs { r += x }; return min(r, 100) }

func gn3[N num](a N) (int, float64, string) { return int(a), float64(a), fmt.Sprintf("%T %v", a, a) }

func gn4[N num](a int) N { return N(a) / 2 }
'''
multi={'tp1:gc':0}
WH=['plain','def','def2','lib','gen','libg','clm']
CK={'sl':'S','ar':'A','mp':'M','ch':'C','st':'T','nm':'N','pt':'Q','pa':'R','ps':'W'}
RE=['loc','fld','ptr','call','idx']
def ops(txt): 
  r=[]; 
  for l in re.split(r'\n(?=[a-z]+[a-z0-9]*: )',txt): o,_,b=l.partition(': '); r.append((o,b))
  return r
def split(body):
  """'; ' at depth 0 becomes a new line; the rest is gofmt's work"""
  return body
chunks=[];calls=[];subs=[]
def types(w,i,c,U_main,U_lib,K=''):
  """declares the type; gives (T, second type, holder, declarations)"""
  t=[];L=CK[c]; n=f'{L}{i}'
  meth=''
  if w=='plain': T=U_main if not U_main.startswith(('*','chan')) else f'({U_main})'
  elif w=='def': T=n; t.append(f'type {n} {U_main}')
  elif w=='def2': T=n; t.append(f'type {n}z {U_main}\n\ntype {n} {n}z')
  elif w=='lib': T='one.'+n; subs.append(f'type {n} {U_lib}')
  elif w=='gen': T=f'{n}[@E]'; t.append(f'type {n}[X any] '+{'sl':'[]X','ar':'[5]X','mp':f'map[{K}]X','ch':'chan X'}.get(c,U_main))
  elif w=='libg': T=f'one.{n}[@E]'; subs.append(f'type {n}[X any] '+{'sl':'[]X','ar':'[5]X','mp':f'map[{K.replace("one.","")}]X','ch':'chan X'}.get(c,U_lib))
  elif w=='clm':
    T=n; t.append(f'type {n} {U_main}'); t+= [f'func (r {n}) {m}() string {{ return "{m}" }}' for m in CLAIM]
  t.append(f'type U{i} {U_main}'); t.append(f'type H{i} struct{{ F {T} }}')
  return T,f'U{i}',f'H{i}',t
def emit(kc,c,elem,w,re_,U_main,U_lib,setup,oplist,sub):
  global k
  k+=1; i=f'{k:04d}'
  if i in ex: return
  K=sub.get('@K','')
  T,U,H,t=types(w,i,c,U_main,U_lib,K); E=sub['@E']
  key=f'{i}.{c}.{elem}.{w}{re_}'; 
  s={'loc':('s := @@; _ = s','s'),'fld':(f'hx := {H}{{F: @@}}; _ = hx','hx.F'),'ptr':('s := @@; p_ := &s; _ = p_','(*p_)'),'call':(f'f_ := func() {T} {{ return @@ }}; _ = f_','f_()'),'idx':(f'm_ := []{T}{{@@}}; _ = m_','m_[0]')}[re_]
  if w=='clm' and c not in('pt','pa','ps'): oplist=oplist+[('own','O('+', '.join(f'@s.{m}()' for m in CLAIM)+')')]
  body=['\n\n'.join(t)]
  for o,b in oplist:
    if i+o in ex: continue
    if re_=='call' and re.search(r'(^|; |\{ )@s(, @s)? = |&@s\b(?!\[)|&@s;|\(&@s\)',b): continue
    if w=='plain': b=re.sub(r'case [^;:]*: O\("plain"[^;]*?\); ','',b)
    b=split(b); b=re.sub(r'\bO\(',f'show("{key}.{o}", ',b).replace(f'show("{key}.{o}", )',f'show("{key}.{o}")')
    st=setup.replace('@INIT',s[0].replace('@@',sub.get('@mk','@T(b)')))
    b=(st+'; '+b)
    for a,z in list(sub.items())+[('@v',sub.get('@v','')),('@s',s[1]),('@T',T),('@U',U),('@H',H),('@E',E),('@K',K)]:
      b=b.replace(a,z)
    b=b.replace('@E',E)
    body.append(f'func u{i}{o}() {{\n\t'+b.replace('; ','\n\t')+'\n}')
    calls.append((f'{key}.{o}',f'u{i}{o}'))
  chunks.append(f'// {key}\n'+'\n\n'.join(body).replace('@E',E)+'\n')
k=0
for c in want:
  els={'sl':['int','byte','str','rune','any','dn','st','arr','sl','ds'],'ar':['int','byte','str','any','dn','st','arr','sl','ds'],'mp':['int','str','st','arr','sl','ds','any'],'ch':['int','str','st','arr','ds','any']}.get(c)
  if els:
    for w in WH:
      for e in els:
        if w in('def2','gen','libg','clm') and c in('sl','ar') and e not in('int','byte','st','ds'): continue
        em,el,vals,v,x,o_,c_=EL[e]
        E=el if w in('lib','libg') else em; Ein=el.replace('one.','') 
        for r in RE:
          if r!='loc' and not (e in('int','st') and w in('def','lib','plain')) : continue
          full=[x_ if e in('int','byte','str','rune','any','dn') or x_=='nil' else x_ for x_ in vals]
          if c=='sl':
            U=f'[]{E}'; ol=ops(SL)+(ops(SLA) if r!='call' else [])+(ops(SLO) if o_ else [])+(ops(SLC) if c_ else [])+(ops(BY) if e=='byte' else [])+(ops(RU) if e=='rune' else [])+(ops(NU) if e in('int','dn') else [])
            emit(k,c,e,w,r,U,f'[]{Ein}',f'b := []{E}{{'+', '.join(full)+'}; @INIT',ol,{'@E':E,'@v':v,'@w':x})
          elif c=='ar':
            if r=='call': continue
            U=f'[5]{E}'; ol=ops(AR)+(ops(ARC) if c_ else [])
            emit(k,c,e,w,r,U,f'[5]{Ein}',f'b := []{E}{{'+', '.join(full)+'}; _ = b; a_ := @T{1: b[3]}; _ = a_; @INIT',ol,{'@a':'a_','@E':E,'@v':v,'@w':x,'@mk':'@T{'+', '.join(full)+'}'})
          elif c=='mp':
            for K,k1,k2 in ((('string','"k"','"l"'),('int','1','2')) if e=='int' and r=='loc' else (('string','"k"','"l"'),)) + ((('D' if w not in('lib','libg') else 'one.D','1','2'),('[2]int','[2]int{1}','[2]int{2}')) if e=='str' else ()):
              ol=ops(MP)+(ops(MPN) if e in('int',) else [])+(ops(MPS) if e in('sl','ds') else [])+(ops(MPT) if e=='str' else [])
              if K=='[2]int': ol=[q for q in ol if q[0]!='std3']
              if w=='gen' or w=='libg': pass
              kl=K.replace('one.','')
              T0=types
              emit(k,c,e+{'string':'','int':'i','D':'d','one.D':'d','[2]int':'a'}[K],w,r,f'map[{K}]{E}',f'map[{kl}]{Ein}',f'b := map[{K}]{E}{{{k1}: {full[0]}}}; @INIT',ol,{'@E':E,'@K':K if w!='libg' else K,'@k':k1,'@l':k2,'@v':v,'@w':x})
          else:
            emit(k,c,e,w,r,f'chan {E}',f'chan {Ein}',f'b := make(chan {E}, 4); @INIT',ops(CH),{'@E':E,'@v':v,'@w':x})
  elif c=='st':
    for w in ('plain','def','def2','lib','clm'):
      for r in RE: emit(k,c,'str',w,r,'string','string','@INIT',ops(ST),{'@E':'string','@mk':'@T("héllo")'})
  elif c=='nm':
    for w in ('plain','def','def2','lib','clm'):
      for e in ('int','int8','uint8','int32','int64','uint64','float64','float32','bool'):
        for r in RE:
          if r!='loc' and not(e in('int','uint8','float64') and w in('def','lib')): continue
          ol=ops(NMB) if e=='bool' else ops(NM)+(ops(NMF) if e.startswith('fl') else ops(NMI))
          if e=='int8': ol=[(o,b.replace('100','100')) for o,b in ol]
          emit(k,c,e,w,r,e,e,'@INIT',ol,{'@E':e,'@mk':'@T(true)' if e=='bool' else '@T(100)'})
  else:
    for w in ('plain','def','def2','lib'):
      for r in RE:
        if c=='pt': emit(k,c,'st',w,r,'*P','*P','t := P{1, 2}; @INIT',ops(PT),{'@E':'P','@mk':'@T(&t)'}) if w!='lib' else None
        elif c=='pa': emit(k,c,'int',w,r,'*[5]int','*[5]int','t := [5]int{1, 2, 3, 4, 5}; @INIT',ops(PA),{'@E':'int','@mk':'@T(&t)'})
        else: emit(k,c,'int',w,r,'*[]int','*[]int','t := []int{1, 2, 3}; @INIT',ops(PS),{'@E':'int','@mk':'@T(&t)'})
write(out,name,chunks,calls)
open(f'{out}/gen.go','w').write('package main\n\nimport "fmt"\n'+GEN)
os.makedirs(f'{out}/one',exist_ok=True); open(f'{out}/one/one.go','w').write('package one\n\ntype D int\n\ntype P struct{ X, Y int }\n\ntype I []int\n\n'+'\n\n'.join(subs)+'\n')
for f in os.listdir(out):
  if re.match(r'c\d+\.go',f):
    s=open(f'{out}/{f}').read(); s=re.sub(r'^package main\n\n(import \(.*?\n\)\n)?','',s,flags=re.S)
    code=re.sub(r'"[^"\n]*"','""',s); imp=[p for p in IMPS if re.search(rf'(?<![\w.]){p.split("/")[-1]}\.[A-Z]',code)]+([f'example.com/{name}/one'] if re.search(r'(?<![\w.])one\.',code) else [])
    open(f'{out}/{f}','w').write('package main\n\nimport (\n'+''.join(f'\t"{p}"\n' for p in imp)+')\n\n'+s)
print(name,'sets',len(chunks),'uses',len(calls))

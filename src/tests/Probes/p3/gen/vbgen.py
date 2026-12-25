names = """abstract as base bool byte catch char checked class decimal delegate do double enum event explicit extern
false finally fixed float foreach implicit in int internal is lock long namespace new null object operator out override
params private protected public readonly ref sbyte sealed short sizeof stackalloc static string this throw true try typeof
uint ulong unchecked unsafe ushort using virtual void volatile while
value dynamic async await nint nuint args get set add remove where yield record file required scoped global partial nameof
when and or not with init managed unmanaged field notnull
slice array channel builtin main nil len append make cap copy any error iota rune uintptr float64 complex128
total Meta sum line rec T self result ch""".split()
out = ['package main', '', 'import "fmt"', '', 'type Meta struct{ N int }', '', 'var total = 100', '',
       'func sum(xs ...int) int {', '\tt := 0', '\tfor _, x := range xs {', '\t\tt += x', '\t}', '\treturn t', '}', '',
       'func line(vs ...any) { fmt.Println(vs...) }', '',
       'type W struct{ n int }', '', 'func (w W) add(add ...int) int { return w.n + sum(add...) }', '',
       'func (w *W) grow(grow ...int) []int {', '\tgrow = append(grow, w.n)', '\tw.n = len(grow)', '\treturn grow', '}', '',
       'func rec(rec ...int) int {', '\tif len(rec) == 0 {', '\t\treturn 0', '\t}', '\treturn rec[0] + sum(rec[1:]...)', '}', '',
       'func metas(Meta ...Meta) int {', '\tt := 0', '\tfor _, m := range Meta {', '\t\tt += m.N', '\t}', '\treturn t', '}', '',
       'func blank(_ ...int) int { return 1 }', '',
       'func shadow(xs ...int) int {', '\tt := 0', '\tfor _, xs := range xs {', '\t\tt += xs', '\t}', '\tif xs := len(xs); xs > 1 {', '\t\tt += xs', '\t}', '\treturn t', '}', '',
       'func gen[T any](t T, T2 ...T) (T, int) { return t, len(T2) }', '']
calls = []
for n in names:
    if n in ('sum', 'line', 'rec', 'T', 'Meta', 'total'):
        f = 'x' + n
    else:
        f = n
    out += ['func r_%s(%s ...int) int {' % (f, n), '\tt := 0', '\tfor _, x := range %s {' % n, '\t\tt += x', '\t}']
    if n != 'len':
        out += ['\tif len(%s) > 1 {' % n, '\t\tt += %s[1]' % n, '\t}']
    out += ['\treturn t', '}', '']
    if n != 'sum':
        out += ['func f_%s(%s ...int) int { return sum(%s...) }' % (f, n, n), '']
    else:
        out += ['func f_%s(%s ...int) int { return r_xsum(%s...) }' % (f, n, n), '']
    if n not in ('append',):
        out += ['func a_%s(%s ...int) []int {' % (f, n), '\t%s = append(%s, 7)' % (n, n), '\tg := func() { %s[0]++ }' % n, '\tg()', '\tp := &%s[0]' % n, '\t*p += 10', '\treturn %s' % n, '}', '']
        calls.append('\tline("%s", r_%s(1, 2, 3), f_%s(1, 2), a_%s(1), r_%s(), a_%s())' % (n, f, f, f, f, f))
    else:
        calls.append('\tline("%s", r_%s(1, 2, 3), f_%s(1, 2), r_%s())' % (n, f, f, f))
out += ['func main() {'] + calls + [
    '\tw := W{n: 5}', '\ta1 := w.add(1, 2)', '\tg1 := w.grow(1, 2)', '\tn1 := w.n', '\ta2 := W.add(w, 3)', '\tg2 := (&w).grow()', '\tline("method", a1, g1, n1, a2, g2, w.n)',
    '\tline("rec", rec(1, 2, 3), rec(), metas(Meta{1}, Meta{2}), blank(1, 2), shadow(4, 5), total)',
    '\tline(gen("g", "a", "b"))', '}']
print('\n'.join(out))

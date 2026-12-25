import sys
mode = sys.argv[1]
reserved = "char object lock event base this params namespace class checked decimal double float long short void virtual static sealed readonly public private protected internal override operator typeof sizeof stackalloc unchecked unsafe using while do try catch finally throw fixed foreach abstract enum explicit extern implicit delegate is as in out ref null volatile ulong ushort sbyte".split()
contextual = "value field record dynamic async await yield when where global partial get set file scoped required nameof managed unmanaged notnull and or not with add remove alias ascending by descending equals from group into join let on orderby args allows extension".split()
names = reserved if mode == 'r' else contextual
out = ['package main', '', 'import "fmt"', '', 'type rule struct {', '\tname  string', '\tcodes []int', '\tsub   *rule', '}', '']
special = {'char': 'ptr', 'this': 'struct', 'event': 'addr', 'params': 'reads', 'lock': 'map', 'checked': 'mut', 'value': 'ptr', 'field': 'addr', 'record': 'struct', 'get': 'reads', 'set': 'map', 'init2': ''}
lines = []
for i, n in enumerate(names):
    k = special.get(n, 'slice')
    first = names[0]
    if k == 'ptr':
        out.append('var %s = &rule{name: "%s", codes: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}, sub: &rule{name: "inner", codes: []int{13, 14, 15, 16, 17, 18}}}' % (n, n))
        lines.append('fmt.Println("%s", %s.name, len(%s.codes), %s.sub.name, %s.sub.codes[5])' % (n, n, n, n, n))
    elif k == 'struct':
        out.append('var %s = rule{name: "%s", codes: []int{21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40}}' % (n, n))
        lines.append('fmt.Println("%s", %s.name, %s.codes[19], %s.sub == nil)' % (n, n, n, n))
    elif k == 'addr':
        out.append('var %s = rule{name: "%s", codes: []int{41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60}}' % (n, n))
        lines.append('p%d := &%s' % (i, n)); lines.append('p%d.name = "changed"' % i); lines.append('q%d := &%s' % (i, n))
        lines.append('fmt.Println("%s", %s.name, p%d == q%d, len(q%d.codes))' % (n, n, i, i, i))
    elif k == 'reads':
        out.append('var %s = []*rule{%s, %s, {name: "x", codes: []int{1, 2, 3, 4, 5, 6, 7, 8}}, {name: "y", codes: []int{9, 10, 11, 12, 13, 14, 15, 16}}}' % (n, first, first))
        lines.append('fmt.Println("%s", len(%s), %s[0] == %s, %s[1].name, %s[3].codes[7])' % (n, n, n, first, n, n))
    elif k == 'map':
        out.append('var %s = map[string]int{%s}' % (n, ', '.join('"k%d": %d' % (j, j * 3) for j in range(14))))
        lines.append('%s["z"] = 99' % n); lines.append('fmt.Println("%s", len(%s), %s["k13"], %s["z"])' % (n, n, n, n))
    elif k == 'mut':
        out.append('var %s = []int{%s}' % (n, ', '.join(str(i * 100 + j) for j in range(24))))
        lines.append('%s = append(%s, 7)' % (n, n)); lines.append('fmt.Println("%s", len(%s), %s[24])' % (n, n, n))
    else:
        out.append('var %s = []int{%s}' % (n, ', '.join(str(i * 100 + j) for j in range(24))))
        lines.append('fmt.Println("%s", len(%s), %s[0], %s[23])' % (n, n, n, n))
out += ['', 'func main() {'] + ['\t' + l for l in lines] + ['}']
print('\n'.join(out))

#!/usr/bin/env python3
"""strgen.py <first> <count> [checks]: a string made from a byte slice, whose memory is written while the string is still in use.
Writes spg<seed> to the folder OUT names. Each check is a function of its own, c<n>: where the bytes come from, how the string
is made, how the memory is written and how the string is used after that; before, between and after in loops, branches and calls."""
import os, random, sys
LIB = '''package lib

type Buf struct{ B []byte }
type Str string

func (b *Buf) Text() string        { return string(b.B) }
func (b *Buf) Reset(s string)      { b.B = append(b.B[:0], s...) }
func Make(b []byte) string         { s := string(b); return s }
func Write(b []byte)               { b[0] = 'L' }
func Both(b []byte) string         { s := string(b); b[0] = 'B'; return s }
func Use(s string, f func()) string { f(); return s }
'''
DECL = '''type Str string
type Bytes []byte
type rec struct {
	name string
	n    int
}
type holder struct{ b []byte }
type arrh struct{ a [4]byte }

func (h *holder) write(c byte)     { h.b[0] = c }
func (h holder) text() string      { return string(h.b) }
func (b Bytes) put(c byte)         { b[0] = c }
func (b Bytes) str() string        { return string(b) }

var pkg = []byte("pkgb")
var pkgs string

func set(b []byte, c byte) string       { b[0] = c; return "-" }
func setn(b []byte, c byte) int         { b[len(b)-1] = c; return 1 }
func two(s string, _ string) string     { return s }
func twoi(s string, _ int) string       { return s }
func id[T any](x T) T                   { return x }
func conv[B ~[]byte](b B) string        { s := string(b); b[0] = 'G'; return s }
func convs[S ~string, B ~[]byte](b B) S { s := S(b); b[1] = 'H'; return s }
func grow(b []byte, s string) []byte    { return append(b[:0], s...) }
func keep(s string) func() string       { return func() string { return s } }
func named(b []byte) (s string)         { s = string(b); defer func() { b[0] = 'N' }(); return }
func namedw(b []byte) (s string)        { defer func() { b[0] = 'N'; s += "!" }(); s = string(b); return s }
func chk(name string, f func(func(...any))) {
	n := 0
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f(func(xs ...any) { n++; fmt.Println(append([]any{fmt.Sprint(name, ".", n)}, xs...)...) })
}
'''
# where the bytes come from: statements that leave a slice b of at least 4 bytes, and its type
SRC = {'lit': "b := []byte{'a', 'b', 'c', 'd'}", 'conv': 'b := []byte("abcd")', 'make': 'b := make([]byte, 4, 16)\ncopy(b, "abcd")', 'sub': 'whole := []byte("xxabcdxx")\nb := whole[2:6]', 'arr': "arr := [4]byte{'a', 'b', 'c', 'd'}\nb := arr[:]", 'parr': "parr := &[6]byte{'a', 'b', 'c', 'd', 'e', 'f'}\nb := parr[:4]",
  'field': 'h := &holder{[]byte("abcd")}\nb := h.b', 'arrf': "ah := arrh{[4]byte{'a', 'b', 'c', 'd'}}\nb := ah.a[:]", 'buf': 'var bb bytes.Buffer\nbb.WriteString("abcd")\nb := bb.Bytes()', 'append': 'var b []byte\nb = append(b, "ab"...)\nb = append(b, \'c\', \'d\')', 'clone': 'b := bytes.Clone([]byte("abcd"))', 'named': 'b := Bytes("abcd")', 'cap3': 'b := []byte("abcdefgh")[:4:5]', 'pkg': 'copy(pkg, "abcd")\nb := pkg', 'pool': 'pool := sync.Pool{New: func() any { return new([]byte) }}\nbp := pool.Get().(*[]byte)\n*bp = append((*bp)[:0], "abcd"...)\nb := *bp', 'elem': 'bs := [][]byte{[]byte("abcd"), []byte("efgh")}\nb := bs[0]', 'map': 'mb := map[int][]byte{1: []byte("abcd")}\nb := mb[1]', 'fn': 'b := func() []byte { return []byte("abcd") }()', 'chan': 'cb := make(chan []byte, 1)\ncb <- []byte("abcd")\nb := <-cb', 'long': 'b := bytes.Repeat([]byte("abcd"), 40)', 'strip': 'b := bytes.TrimSpace([]byte("  abcd  "))', 'split': 'b := bytes.Split([]byte("abcd,efgh"), []byte(","))[0]', 'utf': 'b := []byte("aéb世")'}
# how the string is made: statements, and the expression that reads it; {e} is b or a part of it
MK = {'var': ('s{k} := string({e})', 's{k}'), 'vardecl': ('var s{k} string = string({e})', 's{k}'), 'assign': ('var s{k} string\ns{k} = string({e})', 's{k}'), 'str': ('s{k} := Str({e})', 'string(s{k})'), 'strvar': ('var s{k} Str\ns{k} = Str({e})', 'string(s{k})'), 'copyvar': ('t{k} := string({e})\ns{k} := t{k}', 's{k}'), 'part': ('s{k} := string({e})[1:]', 's{k}'), 'part2': ('t{k} := string({e})\ns{k} := t{k}[:2]', 's{k}'), 'paren': ('s{k} := (string)(({e}))', 's{k}'),
  'field': ('r{k} := rec{{name: string({e}), n: 1}}', 'r{k}.name'), 'fieldset': ('var r{k} rec\nr{k}.name = string({e})', 'r{k}.name'), 'pfield': ('r{k} := &rec{{string({e}), 1}}', 'r{k}.name'), 'slice': ('l{k} := []string{{string({e}), "z"}}', 'l{k}[0]'), 'append': ('var l{k} []string\nl{k} = append(l{k}, string({e}))', 'l{k}[0]'), 'arr': ('l{k} := [2]string{{1: string({e})}}', 'l{k}[1]'), 'elem': ('l{k} := make([]string, 1)\nl{k}[0] = string({e})', 'l{k}[0]'), 'key': ('m{k} := map[string]int{{string({e}): 1}}', 'func() (r string) {{\n\tfor r = range m{k} {{\n\t}}\n\treturn\n}}()'), 'keyset': ('m{k} := map[string]int{{}}\nm{k}[string({e})]++', 'func() string {{\n\tfor r := range m{k} {{\n\t\treturn r\n\t}}\n\treturn "none"\n}}()'), 'keystr': ('m{k} := map[Str]int{{}}\nm{k}[Str({e})] = 1', 'func() string {{\n\tfor r := range m{k} {{\n\t\treturn string(r)\n\t}}\n\treturn "none"\n}}()'), 'keystruct': ('m{k} := map[rec]int{{{{string({e}), 1}}: 1}}', 'func() string {{\n\tfor r := range m{k} {{\n\t\treturn r.name\n\t}}\n\treturn "none"\n}}()'), 'val': ('m{k} := map[int]string{{1: string({e})}}', 'm{k}[1]'), 'any': ('var i{k} any = string({e})', 'i{k}.(string)'), 'anystr': ('var i{k} any = Str({e})', 'string(i{k}.(Str))'), 'anykey': ('m{k} := map[any]int{{string({e}): 1}}', 'func() string {{\n\tfor r := range m{k} {{\n\t\treturn r.(string)\n\t}}\n\treturn "none"\n}}()'), 'anys': ('i{k} := []any{{string({e})}}', 'i{k}[0].(string)'),
  'clos': ('s{k} := string({e})\nf{k} := func() string {{ return s{k} }}', 'f{k}()'), 'keep': ('f{k} := keep(string({e}))', 'f{k}()'), 'chan': ('c{k} := make(chan string, 1)\nc{k} <- string({e})', 'func() string {{ v := <-c{k}; c{k} <- v; return v }}()'), 'iife': ('s{k} := func() string {{ return string({e}) }}()', 's{k}'), 'iife2': ('s{k} := func(x []byte) string {{ r := string(x); return r }}({e})', 's{k}'), 'ptr': ('p{k} := new(string)\n*p{k} = string({e})', '(*p{k})'), 'ptr2': ('t{k} := string({e})\np{k} := &t{k}', '(*p{k})'), 'id': ('s{k} := id(string({e}))', 's{k}'), 'conv': ('s{k} := conv({e})', 's{k}'), 'convs': ('s{k} := convs[Str]({e})', 'string(s{k})'), 'libmake': ('s{k} := lib.Make({e})', 's{k}'), 'libboth': ('s{k} := lib.Both({e})', 's{k}'), 'libtext': ('lb{k} := lib.Buf{{B: {e}}}\ns{k} := lb{k}.Text()', 's{k}'), 'method': ('s{k} := holder{{{e}}}.text()', 's{k}'), 'named': ('s{k} := named({e})', 's{k}'), 'namedw': ('s{k} := namedw({e})', 's{k}'), 'tuple': ('s{k}, n{k} := string({e}), len({e})\n_ = n{k}', 's{k}'), 'cond': ('s{k} := "x"\nif len({e}) > 0 {{\n\ts{k} = string({e})\n}}', 's{k}'), 'init': ('var s{k} string\nif t := string({e}); t != "" {{\n\ts{k} = t\n}}', 's{k}'), 'switch': ('var s{k} string\nswitch t := string({e}); t {{\ncase "q":\ndefault:\n\ts{k} = t\n}}', 's{k}'), 'pkg': ('pkgs = string({e})', 'pkgs'), 'cat0': ('s{k} := "" + string({e})', 's{k}'), 'cat': ('s{k} := "<" + string({e})', 's{k}'), 'catset': ('s{k} := string({e})\ns{k} += ""', 's{k}'), 'trim': ('s{k} := strings.TrimSpace(string({e}))', 's{k}'), 'cut': ('s{k}, _, _ := strings.Cut(string({e}), "|")', 's{k}'), 'fields': ('l{k} := strings.Fields(string({e}))', 'l{k}[0]'), 'split': ('l{k} := strings.Split(string({e}), "|")', 'l{k}[0]'), 'lower': ('s{k} := strings.ToLower(string({e}))', 's{k}'), 'replace': ('s{k} := strings.ReplaceAll(string({e}), "|", "")', 's{k}'), 'valid': ('s{k} := strings.ToValidUTF8(string({e}), "?")', 's{k}'), 'builder': ('var w{k} strings.Builder\nw{k}.Write({e})', 'w{k}.String()'), 'buffer': ('w{k} := bytes.NewBuffer({e})\ns{k} := w{k}.String()', 's{k}'), 'sprint': ('s{k} := fmt.Sprint(string({e}))', 's{k}'), 'reader': ('w{k} := strings.NewReader(string({e}))', 'func() string {{ w{k}.Seek(0, 0); r, _ := io.ReadAll(w{k}); return string(r) }}()'), 'err': ('e{k} := errors.New(string({e}))', 'e{k}.Error()'), 'max': ('s{k} := max(string({e}), "")', 's{k}'), 'refl': ('s{k} := reflect.ValueOf({e}).Convert(reflect.TypeFor[string]()).String()', 's{k}'), 'refls': ('v{k} := reflect.ValueOf(string({e}))', 'v{k}.String()'), 'atom': ('var a{k} atomic.Value\na{k}.Store(string({e}))', 'a{k}.Load().(string)'), 'smap': ('var q{k} sync.Map\nq{k}.Store(string({e}), 1)', 'func() (r string) {{ q{k}.Range(func(a, _ any) bool {{ r = a.(string); return true }}); return }}()'), 'uniq': ('u{k} := unique.Make(string({e}))', 'u{k}.Value()'), 'join': ('s{k} := strings.Join([]string{{string({e})}}, ",")', 's{k}'), 'named2': ('x{k} := Bytes({e})\ns{k} := x{k}.str()', 's{k}'), 'swap': ('s{k}, t{k} := "x", string({e})\ns{k}, t{k} = t{k}, s{k}\n_ = t{k}', 's{k}')}
# how the memory is written; {c} a fresh letter
WR = {'idx': "b[0] = '{c}'", 'idx1': "b[1] = '{c}'", 'last': "b[len(b)-1] = '{c}'", 'op': 'b[1] ^= 0x20', 'inc': 'b[0]++', 'copy': 'copy(b, "{c}{c}")', 'copys': "copy(b[1:], []byte{{'{c}', '{c}'}})", 'copyself': 'copy(b, b[1:])', 'append0': 'b = append(b[:0], "{c}{c}{c}{c}"...)', 'append1': "b = append(b[:1], '{c}', '{c}')", 'appendx': "_ = append(b[:2], '{c}')", 'append0b': "b = append(b[:0], []byte(\"{c}{c}\")...)\nb = b[:4]", 'clear': 'clear(b)', 'swap': 'b[0], b[1] = b[1], b[0]', 'loop': "for i := range b {{\n\tb[i] = '{c}'\n}}", 'loop3': "for i := 0; i < len(b); i++ {{\n\tb[i]--\n}}", 'ptr': "pw{k} := &b[0]\n*pw{k} = '{c}'", 'alias': "al{k} := b[1:]\nal{k}[0] = '{c}'", 'fn': "set(b, '{c}')", 'fnp': "func(x []byte) {{ x[1] = '{c}' }}(b)", 'clos': "fw{k} := func() {{ b[0] = '{c}' }}\nfw{k}()", 'meth': "Bytes(b).put('{c}')", 'hold': "hw{k} := holder{{b}}\nhw{k}.write('{c}')", 'lib': 'lib.Write(b)', 'libreset': 'lw{k} := lib.Buf{{B: b}}\nlw{k}.Reset("{c}{c}{c}")', 'go': "dw{k} := make(chan bool)\ngo func() {{ b[0] = '{c}'; close(dw{k}) }}()\n<-dw{k}", 'defer': "func() {{\n\tdefer func() {{ b[1] = '{c}' }}()\n}}()", 'defcall': "func() {{ defer set(b, '{c}') }}()", 'readfull': 'io.ReadFull(strings.NewReader("{c}{c}{c}{c}"), b[:4])', 'read': 'strings.NewReader("{c}{c}").Read(b)', 'binary': "binary.BigEndian.PutUint16(b, 0x4142)", 'strconv': 'strconv.AppendInt(b[:0], 77, 10)', 'hex': "hex.Encode(b[:4], []byte(\"{c}{c}\"))", 'rune': "utf8.EncodeRune(b[:4], 'é')", 'arune': "utf8.AppendRune(b[:0], 'é')", 'reverse': 'slices.Reverse(b)', 'sort': 'slices.SortFunc(b, func(x, y byte) int {{ return int(y) - int(x) }})', 'refl': "reflect.ValueOf(b).Index(0).SetUint('{c}')", 'reflcopy': 'reflect.Copy(reflect.ValueOf(b), reflect.ValueOf([]byte("{c}{c}")))', 'fmt': 'fmt.Appendf(b[:0], "%s", "{c}{c}{c}")', 'buf': 'bw{k} := bytes.NewBuffer(b[:0])\nbw{k}.WriteString("{c}{c}")', 'bufio': 'bufio.NewReader(strings.NewReader("{c}{c}{c}")).Read(b)', 'arr': "ap{k} := (*[2]byte)(b)\nap{k}[1] = '{c}'", 'arrw': "ap{k} := (*[2]byte)(b)\n*ap{k} = [2]byte{{'{c}', '{c}'}}", 'insert': "slices.Insert(b[:2], 1, '{c}')", 'delete': 'slices.Delete(b, 0, 1)', 'replace': "slices.Replace(b, 0, 1, '{c}')", 'if': "if len(b) > 0 {{\n\tb[0] = '{c}'\n}}", 'switch': "switch {{\ncase len(b) > 1:\n\tb[1] = '{c}'\n}}", 'select': "select {{\ndefault:\n\tb[0] = '{c}'\n}}", 'range2': "for i, x := range b {{\n\tb[i] = x + 1\n}}", 'tuple': "b[0], b[1] = '{c}', '{c}'", 'copyret': "if n := copy(b, \"{c}\"); n > 0 {{\n\t_ = n\n}}", 'unsafe': "*(*byte)(unsafe.Pointer(&b[0])) = '{c}'", 'usl': "unsafe.Slice(&b[0], 2)[1] = '{c}'", 'any': "var aw{k} any = b\nswitch x := aw{k}.(type) {{\ncase []byte:\n\tx[0] = '{c}'\ncase Bytes:\n\tx[0] = '{c}'\n}}", 'grow': "b = slices.Grow(b[:0], 2)[:4]\nb[0] = '{c}'", 'rdr': 'bytes.NewReader([]byte("{c}{c}")).Read(b)', 'chan': "cw{k} := make(chan []byte, 1)\ncw{k} <- b\n(<-cw{k})[0] = '{c}'", 'label': "L{k}:\n\tfor {{\n\t\tb[0] = '{c}'\n\t\tbreak L{k}\n\t}}"}
WSRC = {'arr': ["arr[0] = '{c}'", "arr = [4]byte{{'{c}', '{c}', '{c}', '{c}'}}", "arr[1]++", "pa{k} := &arr\npa{k}[1] = '{c}'"], 'parr': ["parr[1] = '{c}'", "*parr = [6]byte{{'{c}', '{c}'}}"], 'sub': ["whole[2] = '{c}'", 'copy(whole, "{c}{c}{c}{c}")', 'clear(whole)'], 'field': ["h.b[0] = '{c}'", "h.write('{c}')", 'h.b = append(h.b[:0], "{c}{c}"...)'], 'arrf': ["ah.a[0] = '{c}'", "ah = arrh{{}}", "ah.a = [4]byte{{'{c}'}}", "ph{k} := &ah\nph{k}.a[1] = '{c}'"], 'buf': ['bb.Reset()\nbb.WriteString("{c}{c}")', 'bb.Truncate(1)\nbb.WriteByte(\'{c}\')'], 'pkg': ["pkg[0] = '{c}'", 'func() {{ copy(pkg[1:], "{c}{c}") }}()'], 'elem': ["bs[0][0] = '{c}'", 'for _, x := range bs {{\n\tx[1] = \'{c}\'\n}}'], 'map': ["mb[1][0] = '{c}'"], 'pool': ['*bp = append((*bp)[:0], "{c}{c}"...)', 'pool.Put(bp)\nbq{k} := pool.Get().(*[]byte)\n*bq{k} = append((*bq{k})[:0], "{c}{c}{c}"...)']}
# how it is used after the write
US = ['say({r})', 'say(len({r}), {r}[0])', 'say({r} == "abcd", {r})', 'say("[" + {r} + "]")', 'for i, c := range {r} {{\n\tsay(i, string(c))\n\tbreak\n}}', 'say([]byte({r})[:2])', 'say(strings.ToUpper({r}))', 'say(map[string]int{{"abcd": 1, "bcd": 2, "ab": 3}}[{r}], {r})', 'func(x string) {{ say(x) }}({r})', 'if {r} > "b" {{\n\tsay("gt", {r})\n}} else {{\n\tsay("le", {r})\n}}', 'switch {r} {{\ncase "abcd", "bcd", "ab":\n\tsay("as made")\ndefault:\n\tsay("other", {r})\n}}', 'say({r}[1:], {r}[:1])', 'say(strings.Contains({r}, "b"), strings.IndexByte({r}, \'a\'), {r})', 'say(fmt.Sprintf("%q", {r}))', 'u{k} := {r}\nsay(u{k})', 'say([]rune({r})[0], {r})', 'var z{k} any = {r}\nsay(z{k})', 'defer say("deferred", {r})', 'defer func() {{ say("late", {r}) }}()']
# checks where making, writing and using stand in one statement or a loop
ONE = ['''say(two(string(b), set(b, '{c}')), string(b))''', '''say(twoi(string(b[:2]), setn(b[:2], '{c}')))''', '''say(string(b) + set(b, '{c}') + string(b))''', '''say(string(b), set(b, '{c}'), string(b))''', '''x := []string{{string(b), set(b, '{c}'), string(b)}}\nsay(x)''', '''m := map[string]int{{}}\nm[string(b)] = setn(b, '{c}')\nsay(m, m["abcd"])''', '''m := map[string]string{{string(b): set(b, '{c}')}}\nsay(m)''', '''say(string(b) == "abcd" && set(b, '{c}') == "-" && string(b) != "abcd")''', '''s, t := string(b), set(b, '{c}')\nsay(s, t)''', '''r := rec{{string(b), setn(b, '{c}')}}\nsay(r, string(b))''', '''say(lib.Use(string(b), func() {{ b[0] = '{c}' }}), string(b))''', '''func() {{\n\tdefer say("d", string(b))\n\tb[0] = '{c}'\n}}()''', '''func() {{\n\ts := string(b)\n\tdefer func() {{ say("d", s) }}()\n\tb[0] = '{c}'\n}}()''', '''d := make(chan bool)\nw := make(chan bool)\ngo func(s string) {{ <-w; say("go", s); close(d) }}(string(b))\nb[0] = '{c}'\nclose(w)\n<-d''',
 '''var out []string\nfor i := 0; i < 3; i++ {{\n\tb[0] = byte('p' + i)\n\tout = append(out, string(b))\n}}\nsay(out)''', '''var prev string\nfor i := 0; i < 3; i++ {{\n\tif i > 0 {{\n\t\tsay(i, prev)\n\t}}\n\tb[0] = byte('p' + i)\n\tprev = string(b)\n}}\nb[0] = '{c}'\nsay(prev)''', '''for i := 0; i < 3; i++ {{\n\ts := string(b)\n\tb[i] = '{c}'\n\tif s == "abcd" {{\n\t\tsay("first", i)\n\t\tcontinue\n\t}}\n\tsay(s)\n}}''', '''seen := map[string]int{{}}\nfor _, x := range []byte("xyx") {{\n\tb[0] = x\n\tseen[string(b)]++\n}}\nsay(seen)''', '''sc := bufio.NewScanner(strings.NewReader("one two six\\nten"))\nsc.Split(bufio.ScanWords)\nvar ws []string\nfor sc.Scan() {{\n\tws = append(ws, string(sc.Bytes()))\n}}\nsay(ws)''', '''for i, c := range string(b) {{\n\tb[len(b)-1] = '{c}'\n\tb[1] = 'y'\n\tsay(i, c)\n\tif i > 2 {{\n\t\tbreak\n\t}}\n}}''', '''switch string(b) {{\ncase set(b, '{c}'):\n\tsay("dash")\ncase "abcd":\n\tsay("abcd still", string(b))\ndefault:\n\tsay("other")\n}}''', '''s := string(b)\nfor {{\n\tif s != string(b) {{\n\t\tsay("moved", s)\n\t\tbreak\n\t}}\n\tb[0] = '{c}'\n}}''', '''s := string(b)\ni := 0\nagain:\nif i > 0 {{\n\tsay(s)\n}}\nb[0]++\nif i++; i < 3 {{\n\tgoto again\n}}''', '''var a, z string\nif len(b) > 3 {{\n\ta = string(b)\n\tb[0] = '{c}'\n}}\nz = string(b)\nb[0] = 'w'\nsay(a, z)''', '''s := string(b)\nfunc() {{\n\tdefer func() {{ recover(); say(s) }}()\n\tb[0] = '{c}'\n\tpanic("x")\n}}()''', '''i := strings.IndexByte(string(b), 'b')\nb[1] = '{c}'\nsay(i, strings.HasPrefix(string(b), "a"))''', '''p := &rec{{}}\np.name, b[0] = string(b), '{c}'\nsay(*p)''', '''b[0], b[1] = string(b)[1], string(b)[0]\nsay(string(b))''', '''s := string(b)\nt := string(b)\nb[0] = '{c}'\nu := string(b)\nsay(s, t, u, s == t, s == u)''', '''s := string(b)\nc := strings.Clone(s)\nb[0] = '{c}'\nsay(s, c, s == c)''', '''n := copy(b, string(b)[1:])\nsay(n, string(b))''', '''b = append(b, string(b)...)\nsay(string(b))''', '''b = append(b[:1], string(b)...)\nsay(string(b))''', '''b = append(b[:2], strings.ToUpper(string(b[:2]))...)\nsay(string(b))''', '''k := string(b)\ndel := map[string]bool{{k: true}}\nb[0] = '{c}'\ndelete(del, k)\nsay(len(del), k)''', '''s := string(b)\nit := func(y func(string) bool) {{ y(s); b[0] = '{c}'; y(s) }}\nfor x := range it {{\n\tsay(x)\n}}''', '''next := func() string {{ b[0]++; return string(b) }}\nx, y := next(), next()\nsay(x, y)''', '''next := func() string {{ b[0]++; return string(b) }}\nsay(next(), next(), next() + next())''', '''e := fmt.Errorf("bad %s", string(b))\nb[0] = '{c}'\nsay(e)''', '''n, err := strconv.Atoi(string(b))\nb[0] = '{c}'\nsay(n, err)''', '''var ne *strconv.NumError\n_, err := strconv.ParseInt(string(b), 10, 64)\nb[0], b[1] = '{c}', '{c}'\nsay(errors.As(err, &ne), ne.Num)''']
LET = 'qrtuvwxyzQRTUVW'

def ind(s): return '\n'.join('\t' + l if l else l for l in s.split('\n'))

def check(r, n):
    c = lambda: r.choice(LET)
    src = r.choice(list(SRC)); out = [SRC[src], '_ = b']
    if r.random() < .25:
        o = r.randrange(len(ONE)); return f'// {src}: one{o}\nfunc c{n}(say func(...any)) {{\n' + ind('\n'.join(out) + '\n' + ONE[o].format(c=c())) + '\n}\n'
    hands, reads = [], []
    def make(k):
        m = r.choice(list(MK)); e = r.choice(['b', 'b', 'b', 'b[:4]', 'b[:]', 'b[0:3]']); hands.append(m); st, rd = MK[m]; out.append(st.format(k=k, e=e)); reads.append(rd.format(k=k))
    def write(k):
        if src in WSRC and r.random() < .35: w = r.choice(WSRC[src]); hands.append('w:' + src)
        else: w = r.choice(list(WR)); hands.append('w:' + w); w = WR[w]
        w = w.format(k=k, c=c()); mode = r.random()
        if mode < .12: w = f'if len(b) > {r.choice([0, 1, 200])} {{\n{ind(w)}\n}}'
        elif mode < .2: w = f'for range {r.choice([1, 2])} {{\n{ind(w)}\n}}'
        elif mode < .26: w = f'func() {{\n{ind(w)}\n}}()'
        out.append(w)
    make(0)
    if r.random() < .3: out.append(f'say({reads[0]})')
    write(0)
    if r.random() < .35: make(1); write(1)
    elif r.random() < .3: write(2)
    for k, rd in enumerate(reads): out.append(r.choice(US).format(r=rd, k=10 + k))
    if r.random() < .3: write(5); out.append(r.choice(US[:5]).format(r=reads[0], k=20))
    out.append('say(string(b))')
    return f'// {src}: {" ".join(hands)}\nfunc c{n}(say func(...any)) {{\n' + ind('\n'.join(out)) + '\n}\n'

IMPS = {'bufio': 'bufio.NewReader', 'bytes': 'bytes.Clone', 'encoding/binary': 'binary.BigEndian', 'encoding/hex': 'hex.Encode', 'errors': 'errors.New', 'io': 'io.ReadFull', 'reflect': 'reflect.Copy', 'slices': 'slices.Reverse[[]byte]', 'strconv': 'strconv.Itoa', 'strings': 'strings.Cut', 'sync': 'sync.OnceFunc', 'sync/atomic': 'atomic.AddInt32', 'unicode/utf8': 'utf8.EncodeRune', 'unique': 'unique.Make[string]', 'unsafe': None}
def main():
    first, count = int(sys.argv[1]), int(sys.argv[2]); N = int(sys.argv[3]) if len(sys.argv) > 3 else 30
    for seed in range(first, first + count):
        r = random.Random(seed); n = f'spg{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d + '/lib', exist_ok=True)
        open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n'); open(d + '/lib/lib.go', 'w').write(LIB)
        imps = sorted(list(IMPS) + ['fmt'])
        open(d + '/main.go', 'w').write('package main\n\nimport (\n' + ''.join(f'\t"{i}"\n' for i in imps) + f'\n\t"{n}/lib"\n)\n\n' + ''.join(f'var _ = {u}\n' for u in IMPS.values() if u) + 'var _ unsafe.Pointer\nvar _ lib.Str\n\n' + DECL + '\n' + '\n'.join(check(r, i) for i in range(N)) + '\nfunc main() {\n' + ''.join(f'\tchk("c{i}", c{i})\n' for i in range(N)) + '}\n')
if __name__ == '__main__': main()

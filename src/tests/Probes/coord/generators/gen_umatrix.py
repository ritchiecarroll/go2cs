# gen_umatrix.py OUTDIR SEED FUNCS: random string, []byte and []rune operations over valid and broken UTF-8, plain and defined types, generic and not
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
LIT = ['""', '"a"', '"abc"', '"héé"', '"日本語"', '"\\xff"', '"a\\xc3"', '"\\xed\\xa0\\x80"', '"\\U0001F600x"', '"\\x00z"', '"\\r\\n\\t"', '`r\\"aw\\n`', '"\\u00e9e\\u0301"', '"\\xf0\\x9f\\x98"', 'cs', 'cs + "é"', '"%"', '"\\ufffd"', '"\\u2028"']
RN = ["'a'", "'é'", "'日'", '0x1F600', '-1', '0xD800', '0x110000', '0', "'\\n'", "'\\xff'", 'utf8.RuneError', "'a' + 1", 'ri']
fn = []
for f in range(nf):
    L = []; S = ['s', 't', 'u']; ST = R.choice(['string', 'string', 'Str']); BT = R.choice(['[]byte', '[]byte', 'Bytes']); RT = R.choice(['[]rune', '[]rune', 'Runes'])
    L.append('var s, t %s = %s, %s' % (ST, R.choice(LIT), R.choice(LIT))); L.append('var u %s' % ST); L.append('var b %s = %s(%s)' % (BT, BT, R.choice(LIT))); L.append('var r %s' % RT); L.append('ri := %s' % R.choice(["'b'", "'ß'", "rune(0x10FFFF)", "rune(0xDFFF)"])); L.append('var sb strings.Builder'); L.append('_, _, _, _, _ = u, b, r, ri, &sb')
    sv = lambda: R.choice(S); lit = lambda: R.choice(LIT); rn = lambda: R.choice(RN)
    for k in range(R.randint(10, 22)):
        a, c = sv(), sv(); i, j = sorted((R.randint(0, 5), R.randint(0, 5))); o = R.randrange(40)
        if o < 3: t = '%s = %s + %s' % (a, c, R.choice([sv(), lit()]))
        elif o < 5: t = '%s += %s' % (a, R.choice([sv(), lit(), '%s(%s)' % (ST, rn() if R.random() < .5 else 'ri')]))
        elif o < 7: t = 'if len(%s) >= %d { %s = %s[%d:%d] }' % (c, j, a, c, i, j)
        elif o < 9: t = 'for i, c := range %s { o(%d, i, c, string(c)) }' % (R.choice([sv(), lit()]), k)
        elif o < 10: t = 'for i := range %s { o(%d, i) }' % (sv(), k)
        elif o < 11: t = 'for i := 0; i < len(%s); i++ { o(%d, %s[i], %s[i] == \'a\', %s[i:i+1]) }' % (c, k, c, c, c)
        elif o < 13: t = 'b = %s(%s)' % (BT, sv())
        elif o < 14: t = 'b = append(b, %s...)' % R.choice([sv(), lit(), 'b'])
        elif o < 15: t = 'b = append(b, \'x\', byte(%d), %s)' % (R.randint(0, 255), "'\\xc3'")
        elif o < 16: t = 'o(%d, copy(b, %s))' % (k, sv())
        elif o < 18: t = '%s = %s(b)' % (a, ST)
        elif o < 20: t = 'r = %s(%s)' % (RT, R.choice([sv(), lit()]))
        elif o < 21: t = '%s = %s(r)' % (a, ST)
        elif o < 22: t = 'r = append(r, %s, ri)' % rn()
        elif o < 23: t = '%s = %s(%s)' % (a, ST, R.choice(['rune(%s)' % x if x.lstrip('-').isalnum() and not x.startswith("'") else x for x in RN if x not in ('ri',)] + ['ri']))
        elif o < 25: t = 'o(%d, %s < %s, %s == %s, %s >= %s, %s != "")' % (k, a, c, a, c, a, lit(), c)
        elif o < 26: t = 'switch %s { case "a", "": o(%d, "one"); case %s: o(%d, "two"); default: o(%d, "none") }' % (a, k, c, k, k)
        elif o < 27: t = 'm := map[%s]int{%s: 1}; m[%s]++; o(%d, len(m), m[%s], m)' % (ST, a, c, k, a)
        elif o < 28: t = 'if len(b) > 0 { b[0] ^= 0x20; b[len(b)-1]++ }'
        elif o < 29: t = 'sb.WriteString(string(%s)); sb.WriteRune(%s); sb.WriteByte(\'!\'); o(%d, sb.String(), sb.Len())' % (sv(), rn(), k)
        elif o < 30: t = 'o(%d, utf8.RuneCountInString(string(%s)), utf8.ValidString(string(%s)), utf8.Valid(b), strings.ToUpper(string(%s)))' % (k, a, c, a)
        elif o < 31: t = 'o(%d, strings.Fields(string(%s)), strings.Split(string(%s), ""), strings.Contains(string(%s), %s))' % (k, a, c, a, lit())
        elif o < 32: t = 'o(%d, fmt.Sprintf("%%q|%%x|%%+q|%%U|%%5.2s|%%-5s|%%v", %s, %s, %s, r, %s, %s, b))' % (k, a, c, a, a, c)
        elif o < 33: t = 'o(%d, g(%s), g(b), g(%s[:len(%s)/2]))' % (k, a, a, a)
        elif o < 34: t = 'var a any = %s; _, x := a.(string); _, y := a.(%s); _, z := a.([]byte); o(%d, x, y, z, a == any(%s))' % (a, ST, k, c)
        elif o < 35: t = '%s, %s = %s, %s + "."' % (a, S[(S.index(a) + 1) % 3], S[(S.index(a) + 1) % 3], a)
        elif o < 36: t = 'o(%d, max(%s, %s), min(%s, %s), len(%s + %s))' % (k, a, c, a, lit(), a, c)
        elif o < 37: t = 'if len(%s) > %d { p := %s[%d]; q := &p; *q += 2; o(%d, p, string(rune(p)), %s) }' % (a, i, a, i, k, a)
        elif o < 38: t = 'o(%d, bytes.Equal(b, []byte(%s)), bytes.Contains(b, []byte(%s)), string(b) == string(%s))' % (k, a, lit(), c)
        elif o < 39: t = 'x := [...]string{0: string(%s), 2: %s}; o(%d, len(x), x)' % (a, lit(), k)
        else: t = 'func() { defer func() { o(%d, recover()) }(); n := %d; o(%d, %s[n:], %s[:n], %s[n]) }()' % (k, R.randint(0, 6), k, a, a, a)
        L.append('{ %s }' % t if ':=' in t and not t.startswith(('for', 'if', 'func', 'switch')) or t.startswith('var a any') else t); L.append('o(%d, s, len(t), t, u, b, r)' % k)
    fn.append('func f%d(o func(int, ...any)) {\n\t%s\n}' % (f, '\n\t'.join(L)))
SRC = '''package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

const cs = "cs\\xffé"

type Str string

type Bytes []byte

type Runes []rune

func g[T ~string | ~[]byte](v T) string {
	s, n := "", 0
	for i := range len(v) {
		n += i
	}
	for i := 0; i < len(v); i++ {
		s += fmt.Sprint(v[i], ",")
	}
	return fmt.Sprint(s, n, string(v), len([]byte(v)), len([]rune(string(v))))
}

func run(n int, f func(func(int, ...any))) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%d panic: %v\\n", n, r)
		}
	}()
	f(func(k int, vs ...any) {
		fmt.Printf("%d %d", n, k)
		for _, v := range vs {
			switch v := v.(type) {
			case string:
				fmt.Printf(" %q", v)
			case Str:
				fmt.Printf(" S%q", string(v))
			default:
				fmt.Printf(" %v", v)
			}
		}
		fmt.Println()
	})
}

var _ = bytes.Equal

'''
def write(fns):
    ks = [int(re.search(r'func f(\d+)\(', x).group(1)) for x in fns]; src = SRC + '\n\n'.join(fns) + '\n\nfunc main() {\n' + ''.join('\trun(%d, f%d)\n' % (k, k) for k in ks) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(9):
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:100] for l in e.split('\n') if 'main.go' in l})[:10]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func f(\d+)\(', l); cur = m.group(1) if m else cur; own[i] = cur
    bad = {own[i] for i in lines}; fn = [x for x in fn if re.search(r'func f(\d+)\(', x).group(1) not in bad]
print(len(fn), 'functions after', rnd + 1, 'rounds')

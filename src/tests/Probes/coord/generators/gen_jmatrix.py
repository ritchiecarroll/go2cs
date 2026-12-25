# gen_jmatrix.py OUTDIR SEED CASES: random types and values through json (both ways, indent, tags), gob, fmt's verbs and reflect.DeepEqual
import io, os, random, re, subprocess, sys
out, seed, nc = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
BASE = {'bool': ['true', 'false'], 'int': ['0', '5', '-3'], 'int8': ['0', '-8'], 'uint16': ['0', '65535'], 'int64': ['0', '1<<53'], 'uint8': ['0', '7'], 'float64': ['0', '1.5', '-2e30', '1e-7'], 'float32': ['0', '0.1'], 'string': ['""', '"a"', '"<é&\\n>"', '"\\xff"'], 'rune': ["'x'", '0'],
 'NStr': ['""', '"ns"'], 'NInt': ['0', '4'], 'NBool': ['true', 'false'], 'NFlt': ['2.5', '0'], 'Tx': ['Tx{}', 'Tx{3}'], 'Js': ['Js{}', 'Js{9}'], 'Px': ['Px{}', 'Px{4}'], 'time.Duration': ['0', '1500'], 'json.RawMessage': ['nil', 'json.RawMessage(`{"r":[1,2]}`)'], 'json.Number': ['"0"', '"12.50"'], '[]byte': ['nil', '[]byte("hi")', '[]byte{}'],
 'any': ['nil', '1', '"i"', '[]any{1, "x", nil}', 'map[string]any{"k": 1.5, "a": nil}', 'NInt(3)', 'true', 'Tx{1}'], 'time.Time': ['time.Time{}', 'time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)'], 'error': ['nil'], 'struct{}': ['struct{}{}']}
types = []; decls = []; cnt = [0]
def name(p): cnt[0] += 1; return '%s%d' % (p, cnt[0])
def typ(d):
    r = R.random()
    if d <= 0 or r < .34: return R.choice(list(BASE))
    if r < .46: return '[]' + typ(d - 1)
    if r < .53: return '[%d]%s' % (R.randint(0, 3), typ(d - 1))
    if r < .64: return 'map[%s]%s' % (R.choice(['string', 'string', 'int', 'NStr', 'NInt', 'Tx', 'uint8']), typ(d - 1))
    if r < .74: return '*' + typ(d - 1)
    if r < .80:
        e = typ(d - 1)
        while '[1]' in e or '[2]' in e or '[3]' in e or '[0]' in e: e = typ(d - 1)
        return 'Box[%s]' % e
    if r < .86: n = name('D'); u = R.choice([lambda: '[]' + typ(d - 1), lambda: 'map[string]' + typ(d - 1), lambda: '[2]' + typ(d - 1)])(); decls.append('type %s %s' % (n, u)); under[n] = u; return n
    if r < .92 and structs: return R.choice(list(structs))
    return struct(d - 1)
under, structs = {}, {}
def struct(d):
    n = name('S'); F = []; used = set()
    for i in range(R.randint(1, 5)):
        r = R.random(); fn = R.choice(['A', 'B', 'C', 'Dd', 'Ee', 'f', 'G', 'XMLName2', 'Über', 'Id'])
        if fn in used: continue
        used.add(fn)
        if r < .15 and structs:
            e = R.choice(list(structs))
            if e in used or n == e: continue
            used.add(e); p = R.choice(['', '*']); F.append((e, p + e, R.choice(['', '', '`json:"emb"`']), True)); continue
        tag = R.choice(['', '', '`json:"%s"`' % fn.lower(), '`json:",omitempty"`', '`json:"%s,omitempty"`' % R.choice(['x', 'y', 'a']), '`json:",omitzero"`', '`json:"-"`', '`json:"-,"`', '`json:",string"`', '`json:"q r"`', '`xml:"z"`'])
        F.append((fn, typ(d), tag, False))
    decls.append('type %s struct {\n%s\n}' % (n, '\n'.join('\t%s %s' % (t if e else f + ' ' + t, g) for f, t, g, e in F))); structs[n] = F; return n
def val(t, d=0):
    if t in BASE: return R.choice(BASE[t]) if t in ('any', 'error') or R.random() < .8 else {'bool': 'false', 'string': '""', 'NStr': '""', 'NBool': 'false'}.get(t, BASE[t][0])
    if t in under: v = val(under[t], d); return 'nil' if v == 'nil' else t + v[len(under[t]):] if v.startswith(under[t]) else v
    if t in structs: return t + '{' + ', '.join('%s: %s' % (f, val(ft, d + 1)) for f, ft, g, e in structs[t] if R.random() < .8) + '}'
    m = re.match(r'Box\[(.*)\]$', t)
    if m: return t + '{V: %s, N: %d}' % (val(m.group(1), d + 1), R.randint(0, 3))
    if t[0] == '*':
        if R.random() < .3 or d > 4: return 'nil'
        return 'ptr[%s](%s)' % (t[1:], val(t[1:], d + 1))
    if t.startswith('[]'): return R.choice(['nil', t + '{}']) if R.random() < .25 or d > 4 else t + '{' + ', '.join(val(t[2:], d + 1) for _ in range(R.randint(1, 3))) + '}'
    if t[0] == '[': k = int(t[1:t.index(']')]); e = t[t.index(']') + 1:]; return t + '{' + ', '.join(val(e, d + 1) for _ in range(R.randint(0, k))) + '}'
    if t.startswith('map['):
        i = t.index(']'); kt, e = t[4:i], t[i + 1:]
        if R.random() < .25 or d > 4: return R.choice(['nil', t + '{}'])
        ks = {'string': ['"b"', '"a"', '"é"'], 'int': ['10', '9', '-1'], 'NStr': ['"n"', '"m"'], 'NInt': ['3', '12'], 'Tx': ['Tx{1}', 'Tx{2}'], 'uint8': ['1', '200']}[kt]; return t + '{' + ', '.join('%s: %s' % (k, val(e, d + 1)) for k in R.sample(ks, R.randint(1, len(ks)))) + '}'
    raise Exception(t)
cases = []
for i in range(nc):
    t = R.choice([lambda: struct(3), lambda: struct(2), lambda: typ(4)])()
    while re.match(r'(\*|\[\]|map\[\w+\])*\[\d', t): t = typ(4)
    cases.append('func c%d() {\n\tvar v %s = %s\n\tcheck(%d, v)\n}' % (i, t, val(t), i))
SRC = '''package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
)

type NStr string
type NInt int
type NBool bool
type NFlt float64

func (n NInt) String() string { return fmt.Sprintf("NInt<%d>", int(n)) }

type Tx struct{ n int }

func (t Tx) MarshalText() ([]byte, error)  { return []byte(fmt.Sprintf("tx-%d", t.n)), nil }
func (t *Tx) UnmarshalText(b []byte) error { _, err := fmt.Sscanf(string(b), "tx-%d", &t.n); return err }

type Js struct{ n int }

func (j Js) MarshalJSON() ([]byte, error)  { return []byte(fmt.Sprintf(`{"js":%d}`, j.n)), nil }
func (j *Js) UnmarshalJSON(b []byte) error { _, err := fmt.Sscanf(string(b), `{"js":%d}`, &j.n); return err }

type Px struct{ N int }

func (p *Px) MarshalJSON() ([]byte, error) { return []byte(fmt.Sprintf(`"px%d"`, p.N)), nil }
func (p *Px) String() string               { return "Px*" }

type Box[T any] struct {
	V T
	N int `json:"n,omitempty"`
}

func ptr[T any](v T) *T { return &v }

var addr = regexp.MustCompile(`0x[0-9a-f]{6,}|0xc[0-9a-f]+`)

var bare = regexp.MustCompile(`\\b[0-9a-f]{10,}\\b`)

func clean(s string) string { return strings.ReplaceAll(addr.ReplaceAllString(s, "PTR"), "\\n", "~") }

func try(n int, what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, what, "panic:", clean(fmt.Sprint(r)))
		}
	}()
	f()
}

func check[T any](n int, v T) {
	try(n, "json", func() {
		b, err := json.Marshal(v)
		fmt.Println(n, "json", string(b), err)
		if err != nil {
			return
		}
		var w T
		err = json.Unmarshal(b, &w)
		fmt.Println(n, "back", err, reflect.DeepEqual(v, w), clean(fmt.Sprintf("%+v", w)))
		c, err := json.MarshalIndent(&w, ">", " ")
		fmt.Println(n, "indent", clean(string(c)), err)
		var a any
		fmt.Println(n, "any", json.Unmarshal(b, &a), a)
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		d.UseNumber()
		err = d.Decode(&w)
		fmt.Println(n, "twice", err, reflect.DeepEqual(v, w))
	})
	try(n, "gob", func() {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(v)
		var w T
		if err == nil {
			err = gob.NewDecoder(&buf).Decode(&w)
		}
		fmt.Println(n, "gob", err, reflect.DeepEqual(v, w), clean(fmt.Sprintf("%v", w)))
	})
	for _, f := range []string{"%v", "%+v", "%#v", "%T", "%d", "%s", "%q", "%x", "%8.2v", "%-6v|", "%06v", "%t", "%g", "% x"} {
		try(n, f, func() {
			s := clean(fmt.Sprintf(f, v))
			if strings.ContainsAny(f, "dxs") {
				s = bare.ReplaceAllString(s, "PTR")
			}
			fmt.Println(n, f, s)
		})
	}
	try(n, "ptr", func() { fmt.Println(n, "ptr", clean(fmt.Sprintf("%v %+v %#v %T", &v, &v, &v, &v))) })
	try(n, "refl", func() {
		t := reflect.TypeFor[T]()
		fmt.Println(n, "refl", t, t.Kind(), t.Comparable(), t.NumMethod(), reflect.ValueOf(&v).Elem().IsZero(), reflect.PointerTo(t).NumMethod())
		if t.Kind() == reflect.Struct {
			for _, f := range reflect.VisibleFields(t) {
				fmt.Println(n, "field", f.Name, f.Type, f.Tag, f.Index, f.Anonymous, f.IsExported())
			}
		}
	})
}

var _ time.Duration

'''
def write(cs):
    ks = [int(re.search(r'func c(\d+)\(', c).group(1)) for c in cs]; src = SRC + '\n\n'.join(decls) + '\n\n' + '\n\n'.join(cs) + '\n\nfunc main() {\n' + ''.join('\tc%d()\n' % k for k in ks) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(9):
    write(cases); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:110] for l in e.split('\n') if 'main.go' in l})[:8]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func c(\d+)\(', l); cur = m.group(1) if m else (None if l.startswith(('type', 'func main')) else cur); own[i] = cur
    bad = {own[i] for i in lines} - {None}
    if not bad: print('declarations refused'); break
    cases = [c for c in cases if re.search(r'func c(\d+)\(', c).group(1) not in bad]
print(len(cases), 'cases,', len(decls), 'types after', rnd + 1, 'rounds')

import random,sys
R=random; R.seed(int(sys.argv[1])); N=int(sys.argv[2])
# random types and values through fmt, encoding/json, encoding/gob, encoding/xml and reflect
B=['int','string','bool','float64','int8','uint8','uint16','int32','int64','uint64','float32','rune','byte','uint','complex128']
def lit(t):
    if t=='string': return R.choice(['"a b"','"<é&\\""','""','"\\x80z"','"line\\nX"','"世"'])
    if t=='bool': return R.choice(['true','false'])
    if t in('float64','float32'): return R.choice(['0','1.5','-2.25e-9','1e21','3','0.1','123456789'])
    if t=='complex128': return R.choice(['0','1+2i','-0.5i'])
    if t in('int8',): return str(R.choice([0,1,-128,127]))
    if t in('uint8','byte'): return str(R.choice([0,65,255]))
    if t=='uint16': return str(R.choice([0,7,65535]))
    if t in('int32','rune'): return str(R.choice([0,97,-5,2147483647]))
    if t in('int64','int'): return str(R.choice([0,1,-9,1<<53,-(1<<63)]))
    return str(R.choice([0,1,(1<<64)-1,42]))
decl=[]; T={}   # name -> (kind, data)
def newtype(i):
    k=R.random(); n=f'T{i}'; names=list(T)
    if k<.55 or i<3:
        F=[]; used=set()
        for j in range(R.randint(1,5)):
            t=ty(2); fn=R.choice(['A','B','C','D','Ee','F_1','g','h','Ünï'])+str(j)
            tag=R.choice(['','','',f'`json:"{fn.lower()}"`',f'`json:"x{j},omitempty"`','`json:"-"`',f'`json:",string"`' if t in B[:11] and t!='complex128' else '','`json:",omitzero" k:"v"`'])
            F.append((fn,t,tag))
        emb=None
        c=[x for x in names if T[x][0]=='struct']
        if c and R.random()<.45:
            emb=R.choice(c); ptr=R.random()<.35; F.insert(R.randint(0,len(F)),(emb,('*' if ptr else '')+emb,None))
        T[n]=('struct',F); decl.append(f'type {n} struct {{\n'+'\n'.join('\t'+(t if tag is None else f'{fn} {t} {tag}') for fn,t,tag in F)+'\n}')
    else:
        u=R.choice(['int','string','uint8','float64','bool','[]int','[]byte','map[string]int','[2]uint8','[3]string','int64'])if R.random()<.7 else ty(1)
        T[n]=('named',u); decl.append(f'type {n} {u}')
        r=R.random(); w=u
        while w in T and T[w][0]=='named': w=T[w][1]
        if w[0]=='*' or w=='any': r=1
        if u in B and r<.3: decl.append(f'func (x {n}) String() string {{ return "{n}!" + fmt.Sprint({u}(x)) }}')
        elif u in B and r<.45: decl.append(f'func (x {n}) MarshalText() ([]byte, error) {{ return []byte(fmt.Sprintf("t:%v", {u}(x))), nil }}')
        elif r<.55: decl.append(f'func (x {n}) GoString() string {{ return "{n}#" }}')
        elif r<.65: decl.append(f'func (x *{n}) String() string {{ return "p{n}" }}')
        elif r<.72: decl.append(f'func (x {n}) Error() string {{ return "e{n}" }}')
    if T[n][0]=='struct':
        r=R.random()
        if r<.12: decl.append(f'func (x {n}) String() string {{ return "S{n}" }}')
        elif r<.2: decl.append(f'func (x *{n}) String() string {{ return "SP{n}" }}')
        elif r<.26: decl.append(f'func (x {n}) MarshalJSON() ([]byte, error) {{ return []byte(`{{"m":"{n}"}}`), nil }}')
def ty(d):
    r=R.random(); names=list(T)
    if d<=0 or r<.35: return R.choice(B)
    if r<.62 and names: return R.choice(names)
    if r<.72: return '[]'+ty(d-1)
    if r<.78: return f'[{R.randint(0,3)}]'+ty(d-1)
    if r<.86: return f'map[{R.choice(["string","int","uint8","int64"])}]'+ty(d-1)
    if r<.93: return '*'+ty(d-1)
    if r<.96: return 'any'
    return 'struct{ X '+ty(d-1)+'; Y string }'
def val(t,d=3):
    if t in B: return f'{t}({lit(t)})'
    if t=='any': return R.choice(['nil','any(3.5)','any("s")','any([]any{1.0, "x", nil})','any(map[string]any{"k": true})','any(true)'])
    if d<=0 and (t[0]=='*' or t.startswith('[]') or t.startswith('map')): return f'({t})(nil)'
    if t.startswith('[]'): return R.choice([f'({t})(nil)']+[f'{t}{{'+', '.join(val(t[2:],d-1) for _ in range(R.randint(0,3)))+'}']*4)
    if t[0]=='[':
        e=t[t.index(']')+1:]; n=int(t[1:t.index(']')]); return f'{t}{{'+', '.join(val(e,d-1) for _ in range(R.randint(0,n)))+'}'
    if t.startswith('map['):
        k=t[4:t.index(']')]; e=t[t.index(']')+1:]
        ks=R.sample({'string':['"a"','"zé"','""','"B"'],'int':['1','-4','30'],'uint8':['0','9','200'],'int64':['5','-6']}[k],R.randint(0,2)); return f'{t}{{'+', '.join(f'{x}: {val(e,d-1)}' for x in ks)+'}'
    if t[0]=='*': return R.choice([f'({t})(nil)',f'ptr({val(t[1:],d-1)})',f'ptr({val(t[1:],d-1)})'])if t[1:]!='any' else 'ptr[any](nil)'
    if t.startswith('struct{'): return t+'{Y: "y"}'
    k,u=T[t]
    if k=='struct': return f'{t}{{'+', '.join(f'{fn}: {val(ft,d-1)}' for fn,ft,_ in u if R.random()<.8)+'}'
    return f'{t}({val(u,d-1)})'
for i in range(N): newtype(i)
print('''package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"encoding/gob"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

func ptr[T any](v T) *T { return &v }

var addr = regexp.MustCompile(`0x[0-9a-f]{5,}`)

func p(f string, a ...any) { fmt.Println(addr.ReplaceAllString(fmt.Sprintf(f, a...), "PTR")) }

func clip(s string) string { s = addr.ReplaceAllString(s, "PTR"); if len(s) > 400 { return s[:400] }; return s }

func typ(t reflect.Type, d int) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s|%s|%s|%v|%d|%v", t, t.Name(), t.PkgPath(), t.Kind(), t.NumMethod(), t.Comparable())
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			fmt.Fprintf(b, " {%s %s %q %v %v %v}", f.Name, f.Type, f.Tag, f.Index, f.Anonymous, f.IsExported())
		}
		for _, f := range reflect.VisibleFields(t) { fmt.Fprint(b, f.Name, f.Index, " ") }
	}
	for i := 0; i < t.NumMethod(); i++ { fmt.Fprint(b, " ", t.Method(i).Name, t.Method(i).Type) }
	if d > 0 { switch t.Kind() { case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map: b.WriteString(" > " + typ(t.Elem(), d-1)) } }
	return b.String()
}

func hasPtr(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer: return true
	case reflect.Slice, reflect.Array, reflect.Map: return hasPtr(t.Elem())
	case reflect.Struct: for i := range t.NumField() { if hasPtr(t.Field(i).Type) { return true } }
	}
	return false
}

func test[T any](name string, v, w T) {
	defer func() { if e := recover(); e != nil { p("%s PANIC %v", name, e) } }()
	p("%s v %v", name, clip(fmt.Sprintf("%v", v)))
	p("%s + %v", name, clip(fmt.Sprintf("%+v", v)))
	p("%s # %v", name, clip(fmt.Sprintf("%#v", v)))
	if !hasPtr(reflect.TypeOf(v)) { p("%s s %v", name, clip(fmt.Sprintf("%s|%d|%x|%q|%6.2v", v, v, v, v, v))) }
	p("%s p %v", name, clip(fmt.Sprintf("%v %+v", &v, &w)))
	p("%s t %s", name, typ(reflect.TypeOf(v), 2))
	p("%s eq %v %v %v", name, reflect.DeepEqual(v, w), reflect.DeepEqual(v, v), reflect.ValueOf(v).IsZero())
	if t := reflect.TypeOf(v); t.Comparable() {
		func() {
			defer func() { if e := recover(); e != nil { p("%s cmp %v", name, e) } }()
			m := map[any]int{v: 1}; m[w]++; m[v]++; p("%s map %d %v", name, len(m), any(v) == any(w))
		}()
	}
	j, err := json.Marshal(v)
	p("%s j %s %v", name, clip(string(j)), err)
	if err == nil {
		x := w
		err = json.Unmarshal(j, &x)
		p("%s u %v %v", name, clip(fmt.Sprintf("%+v", x)), err)
		var y T
		err = json.Unmarshal(j, &y)
		k, _ := json.MarshalIndent(y, "", " ")
		p("%s r %s %v", name, clip(string(k)), err)
	}
	var g bytes.Buffer
	err = gob.NewEncoder(&g).Encode(v)
	p("%s g %d %v", name, g.Len(), err)
	if err == nil { var y T; err = gob.NewDecoder(&g).Decode(&y); p("%s d %v %v", name, clip(fmt.Sprintf("%+v", y)), err) }
	h, err := xml.Marshal(v)
	p("%s x %s %v", name, clip(string(h)), err)
}
''')
print('\n\n'.join(decl)); print('\nfunc main() {')
for n in T:
    print(f'\ttest[{n}]("{n}", {val(n)}, {val(n)})')
print('}')

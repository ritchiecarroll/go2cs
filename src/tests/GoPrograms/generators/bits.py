import random,sys,os
r=random.Random(int(sys.argv[1])); n=int(sys.argv[2]); name=sys.argv[3]
T=['int','int8','int16','int32','int64','uint','uint8','uint16','uint32','uint64','uintptr','float64','float32','D','rune','byte']
def lit(): return r.choice([str(r.randint(0,60)),str(r.randint(0,7)),hex(r.randint(0,40)),"'a'","'\\x03'",'six','six','seven','big'] if r.random()<.35 else [str(r.randint(0,60)),str(r.randint(1,9)),hex(r.randint(1,99))])
def k(d):
    x=r.random()
    if d==0 or x<.2: return lit()
    if x<.75: return f"({k(d-1)} {r.choice(['&','|','^','&^'])} {k(d-1)})"
    if x<.85: return f"({k(d-1)} {r.choice(['+','-','*'])} {k(d-1)})"
    if x<.95: return r.choice(['-','+','^','-'])+f"({k(d-1)} {r.choice(['&','|','^','&^'])} {k(d-1)})"
    return f"({k(d-1)} << {r.randint(1,4)})"
out=['package main','','import "fmt"','','type D int32','','const (','	six = 6','	seven = 7','	big = 1 << 33',')','','func sh(n int, v ...any) {','	for _, x := range v {','		fmt.Printf("%d %T %v|", n, x, x)','	}','	fmt.Println()','}','','func g[P any](p P) string { return fmt.Sprintf("%T", p) }','']
body=[]
for i in range(n):
    t=r.choice(T); fl=t.startswith('float'); c=k(r.randint(1,3)); v=f"v{t}"; op=r.choice(['+','-','*','+','/'] if fl else ['+','-','*','&','|','^','&^'])
    e=f"{c} {op} {v}" if r.random()<.5 else f"{v} {op} {c}"
    if op=='/' : e=f"{c} / {v}"
    x=r.random()
    if x<.12: e=c
    s=[]
    f=r.random()
    if f<.35: s=[f"x := {e}",f"sh({i}, x)"]
    elif f<.5: s=[f"sh({i}, {e})"]
    elif f<.6: s=[f"sh({i}, g({e}))"]
    elif f<.7: s=[f"x := []any{{{e}, 1}}",f"sh({i}, x...)"]
    elif f<.8: s=[f"x, y := {e}, {k(1)}",f"sh({i}, x, y)"]
    elif f<.9: s=[f"var x any = {e}",f"sh({i}, x)"]
    else: s=[f"if x := {e}; x == {v} || x != {v} {{" if x>=.12 else f"if x := {e}; x < 5 || x >= 5 {{",f"\tsh({i}, x)","}"]
    body.append((i,s))
vals={'int':21,'int8':9,'int16':300,'int32':-70,'int64':25,'uint':9,'uint8':17,'uint16':500,'uint32':80,'uint64':90,'uintptr':64,'float64':2.5,'float32':1.5,'D':25,'rune':98,'byte':200}
def prog(keep):
    o=list(out)
    for i,s in body:
        if i in keep: o.append(f"func t{i}() {{\n\t"+"\n\t".join(s)+"\n}\n")
    o+=['var (']+[f'	v{t} {t} = {vals[t]}' for t in T]+[')','','func main() {']+[f'	t{i}()' for i,_ in body if i in keep]+['}']
    return "\n".join(o)+"\n"
d="./"+name; os.makedirs(d,exist_ok=True); open(d+"/go.mod","w").write(f"module example.com/{name}\n\ngo 1.26\n")
import subprocess,re
keep={i for i,_ in body}
for _ in range(40):
    src=prog(keep); open(d+"/main.go","w").write(src); p=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True)
    if p.returncode==0: break
    L=src.split('\n'); bad=set()
    for m in re.finditer(r'main\.go:(\d+):',p.stderr):
        j=int(m[1])-1
        while j>=0 and not L[j].startswith('func t'): j-=1
        q=re.match(r'func t(\d+)\(',L[j]) if j>=0 else None
        if q: bad.add(int(q[1]))
    if not bad: print(p.stderr[:400]); break
    keep-=bad
print(name,len(keep),'functions')

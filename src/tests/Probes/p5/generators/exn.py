# exn.py SEED OUT NCASES : random structs with an ordinary field named as a type (alias or not) or of an unnamed type; prints who answers
import random,sys,os,subprocess,re
PL=os.environ.get('PLAIN')
seed=int(sys.argv[1]);out=sys.argv[2];N=int(sys.argv[3]);r=random.Random(seed)
os.makedirs(out+'/lib',exist_ok=True)
M=[('Who','string'),('What','int')]
lib=['package lib','','type Whoer interface{ Who() string }','type Whater interface{ What() int }',
'type Both interface { Who() string; What() int }',
'func CallWho(w Whoer) string { return w.Who() }','func CallWhat(w Whater) int { return w.What() }',
'func Ask(x any) string {','\ts := ""','\tif w, ok := x.(Whoer); ok { s += "who=" + w.Who() } else { s += "nowho" }',
'\tif w, ok := x.(Whater); ok { s += " what=" + itoa(w.What()) } else { s += " nowhat" }','\treturn s','}',
'func itoa(n int) string { if n == 0 { return "0" }; s := ""; for n > 0 { s = string(rune(\'0\'+n%10)) + s; n /= 10 }; return s }']
main=[]
cnt=[0]
def nid(): cnt[0]+=1; return cnt[0]
# a pool type: dict(name, pkg, kind, expr value, ptr ok, iface)
types=[]
def meths(recv,q,which,tag,L):
    n=nid()
    for m,t in which:
        body='return "%s"'%tag if t=='string' else 'return %d'%n
        L.append('func (%s%s) %s() %s { %s }'%(q,recv,m,t,body))
def mk(pkg):
    L=lib if pkg=='lib' else main; n=nid(); nm='T%d'%n; k=r.choice(['struct','struct','int','iface','iface','string'] if PL else ['struct','struct','int','iface','iface','generic','func','string'])
    which=r.choice([M,M,M[:1],M[1:]]); q=r.choice(['','','*']); p='lib.' if pkg=='lib' else ''
    tag=(pkg+'.'+nm)
    if k=='struct': L.append('type %s struct{ N int }'%nm); meths(nm,q,which,tag,L); v='%s%s{%d}'%(p,nm,n)
    elif k=='int': L.append('type %s int'%nm); meths(nm,q,which,tag,L); v='%s%s(%d)'%(p,nm,n)
    elif k=='string': L.append('type %s string'%nm); meths(nm,q,which,tag,L); v='%s%s("s%d")'%(p,nm,n)
    elif k=='func': L.append('type %s func() int'%nm); q=''; meths(nm,q,which,tag,L); v='%s%s(func() int { return %d })'%(p,nm,n)
    elif k=='generic':
        L.append('type %s[T any] struct{ V T }'%nm); meths(nm+'[T]',q,which,tag,L); a=r.choice(['int','string']); 
        t='%s%s[%s]'%(p,nm,a); v=t+('{%d}'%n if a=='int' else '{"g%d"}'%n)
        types.append(dict(nm=nm,t=t,v=v,k=k,pkg=pkg,addr=True)); return
    else:
        L.append('type %s interface { %s }'%(nm,'; '.join('%s() %s'%x for x in which)))
        L.append('type Impl%s struct{ N int }'%nm); q=r.choice(['','*']); meths('Impl'+nm,q,M,pkg+'.Impl'+nm,L)
        v=('&' if q else '')+'%sImpl%s{%d}'%(p,nm,n)
    types.append(dict(nm=nm,t=p+nm,v=v,k=k,pkg=pkg,addr=k in('struct',)))
for _ in range(5): mk('lib')
for _ in range(7): mk('main')
# aliases: name differs from target, or the same name as the target of another package
al=[]
def mkalias():
    b=r.choice(types); n=nid(); s=r.random()
    if s<.25 and b['pkg']=='lib' and b['k']!='generic' and not any(x['nm']==b['nm'] and x['t']==b['nm'] for x in al): nm=b['nm']   # type T1 = lib.T1
    else: nm='A%d'%n
    inlib=b['pkg']=='lib' and r.random()<.4 and nm!=b['nm']
    if inlib: lib.append('type %s = %s'%(nm,b['t'][4:])); t='lib.'+nm
    else: main.append('type %s = %s'%(nm,b['t'])); t=nm
    al.append(dict(b,nm=nm,t=t,base=b))
for _ in range(9): mkalias()
# aliases of unnamed types
un=[]
for _ in range(4):
    n=nid(); w=r.choice([M,M[:1],M[1:]]); I=[t for t in types if t['k']=='struct']
    c=r.randrange(3); nm='U%d'%n
    if c==0: main.append('type %s = interface { %s }'%(nm,'; '.join('%s() %s'%x for x in w))); main.append('type Impl%s int'%nm); meths('Impl'+nm,'',M,'main.Impl'+nm,main); v='Impl%s(%d)'%(nm,n); k='iface'
    elif I:
        e=r.choice(I); main.append('type %s = struct { %s; Z int }'%(nm,e['t'])); v='%s{%s: %s, Z: %d}'%(nm,e['nm'],e['v'],n); k='struct'
    else: continue
    un.append(dict(nm=nm,t=nm,v=v,k=k,pkg='main',addr=k=='struct'))
pool=types+al+un
outs=[]
def field(o,used,emb):
    t=r.choice(pool) if not emb else r.choice([x for x in pool])
    if emb:
        nm=t['nm']; ptr=t['k'] not in('iface',) and r.random()<.3
        if ptr and not t['addr']: ptr=False
        if nm in used: return None
        used.add(nm); return (nm,('*' if ptr else '')+t['t'],('&' if ptr else '')+t['v'],True)
    c=r.random()
    if c<.72:     # field named as its type, or as the alias, or as the alias's target
        nm=r.choice([t['nm'],t['nm'],t.get('base',t)['nm']]); ptr=t['addr'] and r.random()<.25
        ty=('*' if ptr else '')+t['t']; v=('&' if ptr else '')+t['v']
    elif c<.82:   # named as one type, of another type
        u=r.choice(pool); nm=u['nm']; ty=t['t']; v=t['v']
    elif c<.92:   # named as a type, unnamed interface type
        u=r.choice(pool); w=r.choice([M,M[:1],M[1:]]); I=[x for x in pool if x['k']=='iface' and x['pkg']=='main' and x['v'].startswith(('Impl','&Impl'))]
        if not I: return None
        nm=u['nm']; ty='interface { %s }'%'; '.join('%s() %s'%x for x in w); v=r.choice(I)['v']
    else:
        u=r.choice(pool); I=[x for x in types if x['k']=='struct']
        if not I: return None
        e=r.choice(I); nm=u['nm']; ty='struct { %s; Q int }'%e['t']; v='%s{%s: %s, Q: 1}'%(ty,e['nm'],e['v'])
    if nm in used: return None
    used.add(nm); return (nm,ty,v,False)
body=[]
for i in range(N):
    used=set(); F=[]
    for e in [False]*r.choice([1,1,2])+[True]*r.choice([0,1,1,2]):
        f=field(i,used,e)
        if f: F.append(f)
    if outs and r.random()<.35:   # one level more
        o=r.choice(outs); p=o['ptrok'] and r.random()<.3
        if o['nm'] not in used and o['named']: used.add(o['nm']); F.append((o['nm'],('*' if p else '')+o['t'],('&' if p else '')+o['v'],True))
    if not F: continue
    r.shuffle(F); nm='S%d'%i
    st='struct { '+'; '.join((ty if em else n+' '+ty) for n,ty,v,em in F)+' }'
    vals=', '.join('%s: %s'%(n,v) for n,ty,v,em in F); c=r.random(); ptrok=True; named=True
    if c<.6: main.append('type %s %s'%(nm,st)); t=nm
    elif c<.72: main.append('type %s = %s'%(nm,st)); t=nm
    elif c<.82 and not PL: main.append('type %s[T any] %s'%(nm,st[:-1]+'; G T }')); t=nm+'[int]'
    elif c<.91: t=st; named=False
    else: body.append('\ttype %s %s'%(nm,st)); t=nm; named=False
    v=t+'{'+vals+'}'
    if c>=.91: loc=True
    if named: outs.append(dict(nm=nm,t=t,v=v,ptrok=True,named=True))
    x='v%d'%i
    body.append('\t%s := %s'%(x,v))
    P=lambda l,e: body.append('\tpr("%d %s", %s)'%(i,l,e))
    P('any v','lib.Ask(%s)'%x); P('any p','lib.Ask(&%s)'%x)
    P('who v','lib.CallWho(%s)'%x); P('who p','lib.CallWho(&%s)'%x); P('what v','lib.CallWhat(%s)'%x); P('what p','lib.CallWhat(&%s)'%x)
    P('dir who','%s.Who()'%x); P('dir what','%s.What()'%x)
    P('both','both(%s)'%x); 
    if 0: P('gen','gen(&%s)'%x)
    P('eq','any(%s) == any(%s)'%(x,x) if False else '1')
    body.append('\t{ var w lib.Whoer = %s; pr("%d var", w.Who()) }'%(x,i))
    body.append('\t{ var w lib.Whoer = &%s; pr("%d varp", w.Who()) }'%(x,i))
    if 0 and (named and not t.endswith(']')) and c>=.91: P('mx','(%s).Who(%s)'%(t,x))
body=[b for b in body if ' eq"' not in b]
open(out+'/lib/lib.go','w').write('\n'.join(lib)+'\n')
open(out+'/go.mod','w').write('module nf%d\n\ngo 1.26\n'%seed)
def write():
    open(out+'/main.go','w').write('package main\n\nimport (\n\t"fmt"\n\t"nf%d/lib"\n)\n\nfunc pr(s string, a any) { fmt.Println(s, a) }\nfunc call(f func() string) string { return f() }\nfunc both(b interface { lib.Whoer; lib.Whater }) string { return b.Who() + fmt.Sprint(b.What()) }\nfunc gen[T lib.Whoer](t T) string { return t.Who() }\n\n'%seed+'\n'.join(main)+'\n\nfunc main() {\n'+'\n'.join(body)+'\n\t_ = lib.Ask\n}\n')
for k in range(30):
    write(); p=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=out,capture_output=True,text=True)
    if p.returncode==0: break
    src=open(out+'/main.go').read().split('\n'); bad={int(m) for m in re.findall(r'main\.go:(\d+):\d+: ',p.stderr)}
    drop={src[b-1] for b in bad}
    if '-v' in sys.argv: print(k,len(bad),p.stderr[:600])
    dv={l.strip() for l in drop}; body=[b for b in body if b not in drop]
    # a type that cannot be declared goes with its uses
    for l in drop:
        m=re.match(r'type (S\d+)',l)
        if m:
            s=m.group(1); main[:]=[x for x in main if not re.search(r'\b%s\b'%s,x)]; body=[b for b in body if not re.search(r'\b%s\b'%s,b) and not re.search(r'\bv%s\b'%s[1:],b)]
    if not bad: print('STUCK',p.stderr[:500]); break
print(seed,k,p.returncode,len(body))

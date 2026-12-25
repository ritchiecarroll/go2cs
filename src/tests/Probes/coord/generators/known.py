# known.py OURS GO N: differing lines, case by case, outside the cases that print a [?]T (an unnamed array type argument, January)
import io,re,sys,collections,difflib; sys.stdout.reconfigure(encoding='utf-8')
def rd(x):
    d=collections.OrderedDict(); cur=None
    for l in io.open(x,encoding='utf-8',errors='replace').read().replace('\r','').split('\n'):
        m=re.match(r'(\d+) ',l); cur=m[1] if m else cur; d.setdefault(cur,[]).append(l)
    return d
a,b=rd(sys.argv[1]),rd(sys.argv[2]); known={k for k,v in a.items() if any('[?]' in l for l in v)}; print(len(a),len(b),'cases; known',len(known)); n=0
for k in b:
    if a.get(k)!=b[k] and k not in known:
        for l in difflib.unified_diff(a.get(k,[]),b[k],'ours','Go',lineterm='',n=0):
            if l[0] in '+-' and not l.startswith(('---','+++')):
                n+=1
                if n<=int(sys.argv[3]): print({'-':' ours ','+':' Go   '}[l[0]]+l[1:260])
print(n,'lines in other cases')

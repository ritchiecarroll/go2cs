# twopath.py SEED N NAME: many struct declarations over the same few embeds, reached twice by different paths; errors are counted per type
import random,sys,os,subprocess,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice
d=f'./{name}'; os.makedirs(d+'/lib',exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
open(d+'/lib/l.go','w').write('package lib\n\nimport (\n\t"fmt"\n\t"io/fs"\n)\n\ntype X struct {\n\tfs.FileInfo\n\tK int\n}\ntype FileInfo struct {\n\tfs.FileInfo\n\tK int\n}\ntype Y struct{ X }\ntype Z struct{ *FileInfo }\ntype S struct{ fmt.Stringer }\ntype W struct {\n\tS\n\tX\n}\ntype D X\n')
base=['lib.X','*lib.X','lib.FileInfo','*lib.FileInfo','lib.Y','*lib.Y','lib.Z','lib.S','lib.W','lib.D','fmt.Stringer','fs.FileInfo','error','Al','*Al','Ax','x']
def nm(e): return e.lstrip('*').split('.')[-1]
decl=['type Al = lib.FileInfo','type Ax = lib.X','type x struct{ fs.FileInfo }']; T=[]
for i in range(N):
    pool=base+[t for t in T[-12:]]*2+['*'+t for t in T[-12:]]; k=random.randint(1,3); es=[]
    while len(es)<k:
        e=R(pool)
        if nm(e) not in [nm(q) for q in es]: es.append(e)
    f=[]
    if random.random()<.2 and 'FileInfo' not in [nm(e) for e in es]: f=['FileInfo int']
    t=f'T{i}'; decl.append(f'type {t} struct {{\n\t'+'\n\t'.join(es+f)+'\n}'+(f'\n\nfunc ({t}) Name() string {{ return "own" }}' if random.random()<.25 else '')); T.append(t)
open(d+'/main.go','w').write('package main\n\nimport (\n\t"fmt"\n\t"io/fs"\n\t'+f'"example.com/{name}/lib"\n)\n\nvar _ fmt.Stringer\nvar _ fs.FileInfo\nvar _ lib.X\n\n'+'\n'.join(decl)+'\n\nfunc main() {\n'+'\n'.join(f'\t_ = {t}{{}}' for t in T)+'\n\tprintln("ok")\n}\n')

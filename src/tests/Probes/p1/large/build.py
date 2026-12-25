# build.py ROOT: writes ROOT/build.proj from ROOT/order.txt (order.py). It builds the projects level by level in one MSBuild
# process, each without its references, so the project files are read once and no two builds write one project.
import re,os,sys
os.chdir(sys.argv[1]); sys.setrecursionlimit(20000)
todo=open('order.txt').read().split(); wanted=set(todo); memo={}; levels={}
def direct(p):
    s=open(p,encoding='utf-8-sig').read() if os.path.exists(p) else ''; d=os.path.dirname(p)
    return {os.path.normpath(os.path.join(d,x.replace('\\','/'))) for x in re.findall(r'<ProjectReference Include="([^"]+)"',s) if '$(' not in x}
def level(p):
    if p not in memo: memo[p]=max([level(r) for r in direct(p)]+[0])+(p in wanted)
    return memo[p]
for p in todo: levels.setdefault(level(p),[]).append(p)
with open('build.proj','w') as f:
    f.write('<Project>\n  <Target Name="Build">\n')
    for l in sorted(levels): f.write('    <MSBuild Projects="%s" Targets="Build" Properties="BuildProjectReferences=false" BuildInParallel="true" />\n'%';'.join(levels[l]))
    f.write('  </Target>\n</Project>\n')
print(len(todo),'projects in',len(levels),'levels')

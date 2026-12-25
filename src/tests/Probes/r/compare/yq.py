# yq-cmp.py <go exe> <C# dll> <examples dir> <work dir>: the same command lines with both, each in its own copy of the examples; output, exit code and files compared
import sys,os,re,shutil,subprocess
from concurrent.futures import ThreadPoolExecutor
sys.stdout.reconfigure(encoding='utf-8')
go,dll,ex,W=map(os.path.abspath,sys.argv[1:5])
ext={'.yaml':'yaml','.yml':'yaml','.json':'json','.xml':'xml','.properties':'props','.csv':'csv','.tsv':'tsv','.toml':'toml','.ini':'ini','.hcl':'hcl','.tf':'hcl','.lua':'lua','.kyaml':'kyaml','.txt':'base64'}
files=sorted(f for f in os.listdir(ex) if os.path.isfile(os.path.join(ex,f)) and os.path.splitext(f)[1] in ext)
C=[]
for f in files:
    p=ext[os.path.splitext(f)[1]]
    for o in ('yaml','json','props','xml','csv','toml','lua','shell','ini'): C.append(['-p',p,'-o',o,'.',f])
    C+= [['-p',p,e,f] for e in ('.. | tag','keys','length','[..] | length','to_entries','... comments=""','explode(.)','sort_keys(..)','.. | path | join(".")','[.. | select(tag == "!!str")] | unique','.. |= (select(tag == "!!int") | . + 1)','del(.. | select(tag == "!!map") | .name)','with_entries(.key |= "x_" + .)')]
Y='sample.yaml'
for e in ['.a = 1','.a.b.c = "x"','now | type','"2026-12-25T01:02:03Z" | from_unix','1735000000 | from_unix','1735000000 | from_unix | tz("Europe/Berlin")','"a,b" | split(",")','"abc" | test("b")','"abc abd" | [match("ab(.)";"g")]','"abc" | sub("b","X")','"x" | @base64','"eA==" | @base64d','{"a":[1,2]} | @json','{"a":1} | @yaml','"a b&c" | @uri','[3,1,2] | sort','[3,1,2] | sort | reverse | .[0]','[{"a":2},{"a":1}] | sort_by(.a)','[1,1,2] | group_by(.)','[1,[2,[3]]] | flatten','{"a":1} * {"b":{"c":2}}','{"a":[1]} *+ {"a":[2]}','1.5 + 2','7 % 4','10 / 4','0x1F + 1','1e3','"a" * 3','[1,2,3] | .[1:]','[1,2] - [2]','{"a":1} | has("a")','[1,2] | any','[true,false] | all','{"a":null} | .a // "d"','"X" | downcase','"x" | upcase','" x " | trim','[1,2] | @csv','[[1,2],[3,4]] | @tsv','[1,2] | contains([1])','{"a":1,"b":2} | pick(["b"])','{"a":1,"b":2} | omit(["b"])','[1,5,3] | max','[1,5,3] | min','[1,2,3] | map(. * 2)','{"a":1} | map_values(. + 1)','reduce .[] as $i (0; . + $i)','[1,2] as $x | $x | length','{"a":{"b":1}} | [paths]','{"a":{"b":1}} | getpath(["a","b"])','{"a":1} | setpath(["b"];2)','"a" | error','.[','1 +','foo(1)','env(NOPE)','strenv(YQV)','env(YQV)','"${YQV} x" | envsubst','{"b":1,"a":2} | sort_keys(.)','[1,2,3] | shuffle | length','"2026-12-25" | format_datetime("Monday, 02-Jan-06")','"2026-12-25T00:00:00Z" + "3h"','123456789012345678901234567890','.1 + .2','"é ü 😀" | length','"é" | @uri','{"a": "l1\\nl2\\n"}','null','[]','{}','{"a":[]}']: C.append(['-n',e]); C.append(['-n','-o','json',e])
C+= [['--help'],['--version'],['shell-completion','bash'],['shell-completion','powershell'],['nope'],['.','nofile.yaml'],['-i','.zz = 3','data1.yaml'],['-i','-P','sort_keys(..)','data2.yaml'],['-s','.a','multiple_docs.yaml'],['ea','. as $i ireduce ({}; . * $i)','data1.yaml','data2.yaml'],['ea','[.]','data1.yaml','data2.yaml','data3.yaml'],['ea','select(fi==1)','data1.yaml','data2.yaml'],['-e','.nokey',Y],['-r','.',Y],['-N','.','multiple_docs.yaml'],['-0','.. | select(kind=="scalar")',Y],['-j','.',Y],['-I','4','.',Y],['-C','.',Y],['-M','.',Y],['--front-matter=extract','.','front-matter.yaml'],['--front-matter=process','.q=1','front-matter.yaml'],['load("data1.yaml")',Y],['.x = load_str("sample.json")',Y],['--xml-attribute-prefix','@','-p','xml','.','mike.xml'],['--xml-keep-namespace=false','-p','xml','.','mike2.xml'],['-v','.a',Y]]
def mask(b): return re.sub(rb'time=\S+',b'time=T',b)
def run(cmd,d,a):
    env=dict(os.environ,YQV='v 1',TZ='UTC',NO_COLOR=''); env.pop('NO_COLOR')
    try: p=subprocess.run(cmd+a,cwd=d,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=90); return p.returncode,mask(p.stdout),mask(p.stderr)
    except subprocess.TimeoutExpired: return 'TIMEOUT',b'',b''
def one(t):
    i,a=t; r=[]
    for n,cmd in (('go',[go]),('cs',['dotnet',dll])):
        d=os.path.join(W,f'{i:04}',n); os.makedirs(os.path.dirname(d),exist_ok=True); shutil.copytree(ex,d); r.append(run(cmd,d,a))
    g,c=(os.path.join(W,f'{i:04}',n) for n in('go','cs'))
    def tree(d): return {os.path.relpath(os.path.join(p,f),d):open(os.path.join(p,f),'rb').read() for p,_,F in os.walk(d) for f in F}
    k=[n for n,x,y in (('code',r[0][0],r[1][0]),('out',r[0][1],r[1][1]),('err',r[0][2],r[1][2]),('files',tree(g),tree(c))) if x!=y]
    if not k: shutil.rmtree(os.path.join(W,f'{i:04}'))
    return i,a,k,r
shutil.rmtree(W,ignore_errors=True); os.makedirs(W)
with ThreadPoolExecutor(6) as p: R=list(p.map(one,enumerate(C)))
bad=[x for x in R if x[2]]; print(len(R),'command lines;',len(R)-len(bad),'same;',sum(1 for x in R if x[3][0][0]==0),'with exit 0 in Go;',len(bad),'differ')
for i,a,k,r in bad: print(f'{i:04}',k,a,'| codes',r[0][0],r[1][0]); 
for i,a,k,r in bad[:12]:
    print('=====',a)
    for w in (1,2):
        if r[0][w]!=r[1][w]: print('go:',r[0][w].decode('utf-8','replace')[:500]); print('cs:',r[1][w].decode('utf-8','replace')[:500])

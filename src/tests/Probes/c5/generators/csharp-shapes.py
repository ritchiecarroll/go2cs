# csharp-shapes.py VERSION... [few] : types a C# programmer writes with the attribute GoType, each shape (S) in each place it can
# stand (P: a namespace, a class, a class named like a Go package, the file's top level). One project for each, built with the
# go.* packages of each VERSION and run; a line for each shape and place, with a column for each version.
# PROBE_OUT is the folder for the projects. A version that is not on nuget.org needs its folder of packages as a NuGet source.
import subprocess,os,sys,concurrent.futures as cf
W=os.environ['PROBE_OUT']+'/'
S={ # shape: (declaration, use, expected)
'iface':('[GoType] public partial interface T { @string Error(); }','object v = errors.New("boom"); var (e, ok) = v._<Q.T>(ᐧ); Console.WriteLine(ok);'),
'fields':('[GoType] public partial struct T { public nint A; public @string B; }','var t = new Q.T { A = 3 }; var u = t; u.A++; Console.WriteLine($"{t.A} {u.A} {t.Equals(u)}");'),
'empty':('[GoType] public partial struct T { }','var t = new Q.T(); Console.WriteLine($"{t.Equals(new Q.T())} {fmt.Sprint(t)}");'),
'num':('[GoType("num:nint")] public partial struct T;','Q.T t = (Q.T)3; t++; Console.WriteLine(fmt.Sprint(t));'),
'slice':('[GoType("[]nint")] public partial struct T;','Q.T t = new nint[] { 1, 2, 3 }.slice(); Console.WriteLine($"{len(t)} {t[1]} {fmt.Sprint(t)}");'),
'map':('[GoType("map[@string, nint]")] public partial struct T;','Q.T t = new map<@string, nint> { ["a"] = 1 }; Console.WriteLine($"{t["a"]} {fmt.Sprint(t)}");'),
'array':('[GoType("[3]nint")] public partial struct T;','Q.T t = new array<nint>(3); t[1] = 5; Console.WriteLine($"{t[1]} {fmt.Sprint(t)}");'),
'chan':('[GoType("chan nint")] public partial struct T;','Q.T t = new channel<nint>(1); Console.WriteLine(t.GetType().Name);'),
'string':('[GoType("@string")] public partial struct T;','Q.T t = (Q.T)(@string)"abc"; Console.WriteLine($"{fmt.Sprint(t)}");')}
for k,d in dict(slice='[]nint',map='map[@string, nint]',array='[3]nint',chan='chan nint',string='@string').items(): S[k+'0']=('[GoType("%s")] public partial struct T;'%d,'var t = new Q.T(); object o = t; Console.WriteLine($"{o is Q.T} {o.Equals(new Q.T())}");')
S['num0']=('[GoType("num:nint")] public partial struct T;','var t = new Q.T(); Console.WriteLine($"{t.GetType().Name} {fmt.Sprint(t)}");')
if sys.argv[-1]=='few': sys.argv.pop(); S={k:v for k,v in S.items() if k[-1]=='0' or k=='num'}
P={'ns':('MyApp','namespace MyApp { %s }'),'class':('MyApp.Types','namespace MyApp { public static partial class Types { %s } }'),
'pkgless':('my_package','public static partial class my_package { %s }'),'nested':('MyApp.Program2.my_package','namespace MyApp { public static partial class Program2 { public static partial class my_package { %s } } }'),
'none':('','%s'),'right':('MyApp.my_package','namespace MyApp { public static partial class my_package { %s } }')}
E=dict(os.environ)
OLD='''<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType><TargetFramework>net10.0</TargetFramework><Nullable>annotations</Nullable><ImplicitUsings>enable</ImplicitUsings></PropertyGroup><ItemGroup><PackageReference Include="go.fmt" Version="1.26.11.1" /><PackageReference Include="go.errors" Version="1.26.11.1" />%s<Using Include="System.SByte" Alias="int8" /> <Using Include="System.Int16" Alias="int16" /> <Using Include="System.Int32" Alias="int32" /> <Using Include="System.Int64" Alias="int64" /> <Using Include="System.Byte" Alias="uint8" /> <Using Include="System.UInt16" Alias="uint16" /> <Using Include="System.UInt32" Alias="uint32" /> <Using Include="System.UInt64" Alias="uint64" /> <Using Include="System.Single" Alias="float32" /> <Using Include="System.Double" Alias="float64" /> <Using Include="System.Numerics.Complex" Alias="complex128" /></ItemGroup>%s</Project>'''
G='<PackageReference Include="go.gen" Version="1.26.11.1" PrivateAssets="all" />'
def cell(a):
    g,s,p=a; d=f'{W}{g}/{s}-{p}'; os.makedirs(d,exist_ok=True); q,wrap=P[p]; decl,use=S[s]
    use=use.replace('Q.T',(q+'.' if q else '')+'T')
    open(d+'/x.csproj','w').write((OLD%(G,'')).replace('1.26.11.1',g))
    open(d+'/Program.cs','w').write('using go; using static go.builtin; using errors = go.errors_package; using fmt = go.fmt_package;\n'+use+'\n'+wrap%decl+'\n')
    b=subprocess.run(['dotnet','build','-v','q'],cwd=d,env=E,capture_output=True,text=True,timeout=300)
    import re
    w='warn ' if 'warning GO2CS0023' in b.stdout else ''
    if b.returncode: r=' '.join(sorted(set(re.findall(r'error (\w+):',b.stdout))))
    else:
        x=subprocess.run(['dotnet','run','--no-build'],cwd=d,env=E,capture_output=True,text=True,timeout=60); r='"'+x.stdout.strip()+'"'+('' if x.returncode==0 else ' rc%d'%x.returncode)
    return a,w+r
c=[(g,s,p) for g in sys.argv[1:] for s in S for p in P]
with cf.ThreadPoolExecutor(2) as ex: R=dict(ex.map(cell,c))
for s in S:
    for p in P: print(f'{s:7}{p:8}',' | '.join(R[g,s,p][:70] for g in sys.argv[1:]))

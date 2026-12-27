"""Writes the two pages of a conversion repository: README.md, its main page, and package-README.md, the page in its NuGet package.

    python3 pages.py --repos DIR --out DIR [--ran 2026-12-27] [--listed uuid-cs,...] [name ...]

What it reads, for each repository NAME (all of it is in a kit's conversion/ folder):
  DIR/NAME/README.md          the old main page: the sections "Provenance", "Building", "What is here", "NuGet", "License" and
                              "For the module's maintainers", and the line "| Sum |" of its table. They go into the new page as
                              they are. A page that already has the new form does not have them: give it the old one.
  DIR/NAME/**/nuget/README.md the package's page (git ls-files finds it, outside pkg/): its title is the package's ID; the generated
                              block gives the badges, the module, its version, its authors, the package's version, the license and
                              the go2cs release; the text after the block is the About section.
  DIR/NAME/VALIDATION.md      the line "**Total: N matched, M disclosed**". Without one the page says that the module has no Go tests.
  DIR/NAME/*.md               the proof pages, for the date in "*Validated ...*".
Beside this file:
  examples/NAME/program.txt   the example, and output.txt, what it printed. A web server's request and answer stand in WEB, below.
  the tables R (one line a repository: where the Go source is, and what it is), ALT, LIM and TEST, below.

--ran is the day the examples were run; --listed names the repositories whose example was run with the package from nuget.org.
What it does not do: run anything. The example and the recipe must have been run before the page says so.
"""
import argparse,re,os,subprocess,textwrap
A=argparse.ArgumentParser(); A.add_argument('--repos',required=True); A.add_argument('--out',required=True); A.add_argument('--ran',default='2026-12-27'); A.add_argument('--listed',default=''); A.add_argument('names',nargs='*')
A=A.parse_args(); S=A.repos.rstrip('/')+'/'; X=os.path.join(os.path.dirname(os.path.abspath(__file__)),'examples','')
OUT=A.out; only=A.names; RAN=A.ran; LISTED=A.listed.split(',')
rd=lambda p:open(p,encoding='utf-8').read().replace('\r\n','\n')
R='''uuid-cs|https://github.com/google/uuid|Google's Go package for creating, parsing and formatting UUIDs
jwt-cs|https://github.com/golang-jwt/jwt|a Go library that signs, reads and checks JSON Web Tokens
hashset-cs|https://github.com/ritchiecarroll/hashset|a small generic set type for Go
cobra-cs|https://github.com/spf13/cobra|a Go library for command-line programs with commands, flags and help
pflag-cs|https://github.com/spf13/pflag|command-line flags for Go in the POSIX and GNU style
mousetrap-cs|https://github.com/inconshreveable/mousetrap|a Go package that tells whether a Windows program was started from File Explorer
sync-cs|https://github.com/golang/sync|the Go project's module of additional tools for goroutines that work together
gojq-cs|https://github.com/itchyny/gojq|the jq query language as a Go library
timefmt-go-cs|https://github.com/itchyny/timefmt-go|a Go package that formats and parses times with directives such as %Y-%m-%d
objx-cs|https://github.com/stretchr/objx|a Go package that reads values out of nested maps and JSON by a path
go-yaml-v3-cs|https://github.com/yaml/go-yaml|a Go library that reads and writes YAML
multierr-cs|https://github.com/uber-go/multierr|a Go package that joins several errors into one
edwards25519-cs|https://github.com/FiloSottile/edwards25519|the arithmetic of the curve under Ed25519, in Go
testify-cs|https://github.com/stretchr/testify|assertions, mocks and test suites for Go tests
pkg-errors-cs|https://github.com/pkg/errors|Go errors that keep their cause and a stack trace
gopkg-yaml-v3-cs|https://github.com/go-yaml/yaml|a Go library that reads and writes YAML, under its old address
godotenv-cs|https://github.com/joho/godotenv|a Go package that loads settings from a .env file
gorilla-mux-cs|https://github.com/gorilla/mux|a request router for Go's web server
time-cs|https://github.com/golang/time|the Go project's rate limiter
toml-cs|https://github.com/BurntSushi/toml|a Go library that reads and writes TOML
cors-cs|https://github.com/rs/cors|a Go handler that answers cross-origin requests of browsers
zap-cs|https://github.com/uber-go/zap|a structured logger for Go
gorilla-websocket-cs|https://github.com/gorilla/websocket|a WebSocket client and server for Go
pq-cs|https://github.com/lib/pq|a PostgreSQL driver for Go's database/sql'''
# .NET's own type for the same work: built-in, looked up and compiled. None where the framework has none.
ALT={'gorilla-websocket-cs':'New C# code has `System.Net.WebSockets`.','pq-cs':'New C# code has Npgsql.',
'uuid-cs':'New C# code has `System.Guid`, which makes version 4 and version 7 identifiers.',
'hashset-cs':'New C# code has `HashSet<T>`.','sync-cs':'New C# code has `Task.WhenAll` and `SemaphoreSlim`.',
'multierr-cs':'New C# code has `AggregateException`.','pkg-errors-cs':'New C# code has exceptions, with their `InnerException`.',
'objx-cs':'New C# code has `System.Text.Json.Nodes`.','gorilla-mux-cs':'New C# services have the routing of ASP.NET Core.',
'cors-cs':'New C# services have the CORS support of ASP.NET Core.','zap-cs':'New C# code has Microsoft.Extensions.Logging.',
'testify-cs':'New C# tests have xUnit, NUnit or MSTest.'}
LIM={
'gorilla-websocket-cs':['The example programs of the module are in this repository and not in the NuGet package.'],
'pq-cs':['The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("postgres", ...)`, gets the error `unknown driver "postgres" (forgotten import?)`. In the example, the line that makes a `pq.Driver` does what `import _ "github.com/lib/pq"` does in Go.','One test differs: it compares a type that only the test declares.'],
'uuid-cs':['`TestVersion6` fails in some runs. In uuid v1.6.0 two version 6 identifiers made right after each other can read as if time ran backwards, in Go as well; in C# it happens more often. Use version 7 when the order matters.'],
'jwt-cs':['A signing method is passed in a wrapper, as in the example: `new jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256)`.'],
'cobra-cs':['The module\'s package `doc`, which writes manual pages, is in this repository and not in the NuGet package.'],
'mousetrap-cs':['On every other system than Windows the answer is always `false`, as in Go.'],
'sync-cs':['One test of `semaphore`, `TestWeightedAcquire`, differs: it allows 10 ms for a call, and the first call takes longer in .NET, because .NET compiles the code then.'],
'gojq-cs':['The package holds the library. The command `gojq` is in this repository and not in the NuGet package.'],
'edwards25519-cs':['The Go original is written to run in constant time. The C# has not been measured for that: do not use it where the time an operation takes could show a secret.','Two tests differ: they ask for no memory allocation at all, and the C# allocates. The results of the calculations are equal.'],
'testify-cs':['With the `go.*` packages of 1.26.12.1, `assert.NotEqual` on two `*testing.T` reports a failure that Go does not. The cause is in the package `go.testing`; four of the tests that differ come from it.','The fifth test differs in its name alone: the name holds the time of the run.'],
'toml-cs':['One test differs in its name alone: Go names it after a type that reflection in C# names differently. It passes in both.','The module\'s command-line tools are in this repository and not in the NuGet package.'],
'pkg-errors-cs':['13 of the 44 tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one looks for a function name that Go 1.26 writes in another form.'],
'gopkg-yaml-v3-cs':['The library is now maintained as `go.yaml.in/yaml/v3`, converted in [go-yaml-v3-cs](https://github.com/ritchiecarroll/go-yaml-v3-cs). The two are separate packages with separate types.'],
'go-yaml-v3-cs':['Most Go programs still import the library under its old address, converted in [gopkg-yaml-v3-cs](https://github.com/ritchiecarroll/gopkg-yaml-v3-cs). The two are separate packages with separate types.'],
'godotenv-cs':['The module\'s command-line tool is in this repository and not in the NuGet package.'],
}
TEST={'gorilla-websocket-cs':'2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing: both dial through a proxy.','pq-cs':'The tests that need a server ran beside PostgreSQL 18.7, with Go and as C#.',
'gopkg-yaml-v3-cs':'The count is 1 because one Go test runs a whole suite of 46.',
'testify-cs':'28 of the matched tests fail in Go too: 26 are made to, to check what a failing suite reports, and 2 write into a folder that was read-only in the run.'}
WEB={'gorilla-mux-cs':('http://127.0.0.1:8080/books/dune','curl http://127.0.0.1:8080/books/dune','You asked for dune'),
'cors-cs':('','curl -i -H "Origin: https://example.com" http://127.0.0.1:8080/','HTTP/1.1 200 OK\nAccess-Control-Allow-Origin: https://example.com\nVary: Origin\n...\n\nhello')}
def wrap(s,w=118,ind='',sub=''):
    return textwrap.fill(' '.join(s.split()),w,initial_indent=ind,subsequent_indent=sub or ind,break_long_words=False,break_on_hyphens=False)
def sec(s,h):
    m=re.search(r'^## '+re.escape(h)+r'\n(.*?)(?=^## |\Z)',s,re.S|re.M); return m[1].strip('\n') if m else ''
for line in R.split('\n'):
    r,up,what=line.split('|')
    if only and r not in only: continue
    old=rd(S+r+'/README.md'); f=[p for p in subprocess.run(['git','-C',S+r,'ls-files','*nuget/README.md'],capture_output=True,text=True).stdout.split() if not p.startswith('pkg/')][0]
    pk=rd(S+r+'/'+f); block=re.search(r'\[//\]: # \(nugetgo:generated:begin\)\n.*?\[//\]: # \(nugetgo:generated:end\)',pk,re.S)[0]
    pid=re.match(r'# (\S+)',pk)[1]; about=pk.split(block)[1].strip('\n'); ah,ab=about.split('\n',1); ab=ab.strip('\n')
    badges='\n'.join(l for l in block.split('\n') if l.startswith('[!['))
    badges=badges.replace(')\\\n[!',')\n[!')
    desc=re.search(r'^> (.*)$',block,re.M)[1]; plain=re.sub(r'\[([^\]]*)\]\([^)]*\)',r'\1',desc)
    mod,ver=re.search(r'conversion of (\S+) (v[\d.]+)',plain).groups(); m=re.search(r'endorsed by (.*?) or the Go project',plain); auth=m[1] if m else None
    pv=re.search(r'C%23_Source-@([\d.]+)',block)[1]; spdx=re.search(r'licensed under (.*?) —',block)[1]; tag='nuget-'+pv
    rel=re.search(r'release (1\.26\.12\.\d)',block)[1]
    val=rd(S+r+'/VALIDATION.md'); t=re.search(r'\*\*Total: ([\d,]+) matched · ([\d,]+) disclosed\*\*',val)
    dates=sorted({d for p in os.listdir(S+r) if p.endswith('.md') for d in re.findall(r'^\*Validated (\S+)\*',rd(S+r+'/'+p),re.M)})
    onnuget=r in LISTED
    prog=rd(X+r+'/program.txt').strip('\n'); 
    if r in WEB: _,cmd,out=WEB[r]; shown='Ask it from another terminal:\n\n```\n'+cmd+'\n```\n\n```text\n'+out+'\n```'
    else: out=rd(X+r+'/output.txt').strip('\n'); shown='It prints:\n\n```text\n'+out+'\n```'
    if r=='pq-cs': shown=shown.replace('It prints:','It needs a PostgreSQL server at the address in `sql.Open`, and prints the server\'s version last. Without a server it prints:')
    inst=f'```\ndotnet add package {pid}\n```\n\n'+wrap(f'The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.')
    use=wrap(f'A C# program that calls the package. ' + ('In a new console project, replace `Program.cs` with it.'))
    # differences, common ones first by how soon they are met
    pt='.Value' in prog or 'Ꮡ' in prog
    diffs=['The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.',
           'It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.',
           f'It is compiled against the `go.*` packages of go2cs {rel}. A later release can need a rebuild of this package.',
           'The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it before any use in production.']
    own=LIM.get(r,[]); lim='\n'.join(wrap(d,118,'- ','  ') for d in own+diffs)
    more='[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#, and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.'
    if t:
        n,d=t[1],t[2]
        rows=re.findall(r'^\| `([^`]+)` \| ([\d,]+) \| ([\d,]+) \|',val,re.M)
        tests=wrap(f"Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on {dates[-1]}, with go2cs {rel+' (commit `857cb56361` for the comparison, which is newer)' if r in('testify-cs','toml-cs') else rel}: **{n} matched, {d} disclosed**. A disclosed test is one that differs from Go for a known reason, which its proof page gives.")
        if r in TEST: tests+='\n\n'+wrap(TEST[r])
        if r=='uuid-cs': tests+='\n\n'+wrap('The disclosed test, `TestVersion6`, depends on the clock: it passes in some runs and fails in others.')
        tests+='\n\n'+wrap('[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go\'s runnable examples are not run. The tests have not been compared on Windows or macOS.')
        ptests=wrap("Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.",10000)
        if r in TEST: ptests+='\n\n'+TEST[r]
    else:
        tests=wrap(f'The module has no Go tests. Instead, one sample program was run with `go run` and, converted, with `dotnet`, on Windows, and on Linux and macOS with both processor architectures (x64 and arm64), with go2cs {rel}. The output was the same, byte for byte, on all five. [VALIDATION.md](VALIDATION.md) has the runs.')
        ptests='The module has no Go tests. Instead, one sample program was run with go run and, converted, with dotnet, on Windows, and on Linux and macOS with both processor architectures. The output was the same, byte for byte, on all five. The Tests badge above leads to the report.'
    clone=up.rsplit('/',1)[1]; initm='\ngo mod init github.com/pkg/errors' if r=='pkg-errors-cs' else ''
    conv=f'```\ndotnet tool install -g go2cs --version {rel}\ngit clone --branch {ver} {up}\ncd {clone}{initm}\ngo2cs -recurse=nuget . ../{clone}-converted\n```'
    ex=(f'with the package {pv} from nuget.org' if onnuget else 'with the source in this repository'); rshown=shown.replace('It prints:',f'It prints (run on Linux on {RAN}, {ex}):').replace('Without a server it prints:',f'Without a server it prints\n(run on Linux on {RAN}, {ex}):').replace('```\n\n```text',f'```\n\nIt answers (run on Linux on {RAN}, {ex}):\n\n```text'); shown=shown.replace('```\n\n```text','```\n\nIt answers:\n\n```text')
    lic=sec(old,'License')
    title=re.match(r'# (.*)',old)[1]; name=r
    unoff=(f'This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by {auth} or the Go project. Go programs should use the original.' if auth else 'It is published by the author of the module, and is not affiliated with or endorsed by the Go project. Go programs should use the original.')
    alt=(' '+ALT[r]) if r in ALT else ''
    prov=sec(old,'Provenance')
    if r=='uuid-cs':
        prov=prov.replace('54 matched, 0 disclosed','53 matched, 1 disclosed'); i=prov.index('A run reads 53 + 1'); prov=wrap(prov[:prov.index('\n\n')])+'\n\n'+wrap(prov[prov.index('\n\n'):i]+'A run reads 53 matched and 1 disclosed when the converted test fails, as this one did, and 54 and 0 when it passes.')
    bld=sec(old,'Building'); here=sec(old,'What is here').replace('its About section is written by hand, and the nugetgo pack rewrites only its generated block','the nugetgo pack rewrites its generated block, and the rest is written by hand'); nug=sec(old,'NuGet').split('unofficial go2cs')[0].strip()
    maint=sec(old,"For the module's maintainers")
    sumv=re.search(r'\| Sum \| (.*?) \|',old)
    credit=(f'The library is the work of {auth}{'' if 'ontributors' in auth or 'Authors' in auth else ' and the contributors'}: [{mod}]({up}). Thank you.' if auth else f'The Go original is [{mod}]({up}).')
    T=[f'# {name}',badges,
       wrap(f'[{mod}]({up}), {what}, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as [{pid}](https://www.nuget.org/packages/{pid}).'),
       wrap(unoff),
       wrap(f'It is for Go code that was converted to C# and uses this module.{alt}' if alt else 'It is for Go code that was converted to C# and uses this module, and C# code can call it too.'),
       '## Install',inst,'## Example',use,'```csharp\n'+prog+'\n```',rshown,
       '## What was tested',tests,
       '## Versions',f'| | |\n|:--|:--|\n| Go module | `{mod}` {ver} |\n'+(f'| Checksum | {sumv[1]} |\n' if sumv else '')+f'| NuGet package | {pv}, from the tag [{tag}](https://github.com/ritchiecarroll/{r}/tree/{tag}) |\n| go2cs | {rel} |\n| Go standard library | Go 1.26.12 |',nug and wrap(re.sub(r'^Published as .*?`nuget-[\d.]+`\.\s*','',' '.join(nug.split()))),
       '## Differences and limits',lim,wrap(more),
       '## Convert it yourself',wrap('You need Go 1.26 and the .NET 10 SDK.'),conv,wrap((f'The C# projects are then under `src/{mod}` in the output folder, one in the folder of each Go package, and `dotnet build` builds each.' if r in('sync-cs','time-cs') else f'The C# project is then under `src/{mod}` in the output folder, and `dotnet build` builds it.')+' It can differ from this repository in small things, such as the first lines of each file, which name the version of the module.')+('\n\n'+wrap('The module has no `go.mod` file, so the recipe writes one.') if initm else ''),
       '## What is here',here,'### Build this source',bld,'### How it was made',prov,
       '## License and thanks',lic if lic else wrap('The conversion carries the license of the module: [LICENSE](LICENSE) (MIT).'),wrap(credit)]
    if maint: T+=["## For the module's maintainers",maint]
    d=f'{OUT}/{r}'; os.makedirs(d,exist_ok=True)
    open(d+'/README.md','w',encoding='utf-8').write('\n\n'.join(x for x in T if x)+'\n')
    un=lambda s:' '.join(s.split())
    P=[f'# {pid}',block,ah,ab,'## Install',f'```\ndotnet add package {pid}\n```','The package needs .NET 10. It brings the parts of the Go standard library it uses.',
       '## Example','A C# program that calls the package:','```csharp\n'+prog+'\n```',shown,
       '## What was tested',ptests,'## Differences and limits','\n'.join('- '+un(x) for x in own+diffs[:2]),more,
       '## Convert it yourself','With Go 1.26 and the .NET 10 SDK:',conv.replace(f' --version {rel}',''),'## License and thanks',f'The conversion carries the license of the module, {spdx}. {credit}']
    s='\n\n'.join(P)+'\n'
    open(d+'/package-README.md','w',encoding='utf-8').write(s)
    print(r,len(open(d+'/README.md').read().split('\n')),len(s.split('\n')),onnuget)

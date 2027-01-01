#!/usr/bin/env python3
"""Runs Go's own test programs ($GOROOT/test) with Go and converted by go2cs, and holds each to its state in states.tsv.

usage: python run.py --converter GO2CS --tree TREE --out DIR [--shard I/N] [--jobs N] [--all] [NAME ...]

  --converter  go2cs, built from the commit under test
  --tree       a checkout of the same commit: golib, the generators and the standard library come from its src folder
  --out        a folder for the work and the results; a second start with the same folder takes up where the first stopped
  --tests      Go's test folder (default: that of `go env GOROOT`)
  --states     another states.tsv
  --shard I/N  only part I of N, each part a fair sample of the folders
  --all        the programs that are out of scope too; their results are written and never counted
  NAME         a program (typeparam/nested) or a folder (ken); none means all

`go` and `dotnet` come from the PATH. The programs are those Go's own runner builds and runs as they stand: `// run` and
`// rundir`. As there, each keeps its file's name, runs in the test folder (a copy of it), and finds the standard library's
files in STDLIB_IMPORTCFG. Flags for Go's compiler are left out. Compared are the exit status, standard output, and standard
error up to the first goroutine.

states.tsv has one line for each program: name, state, result, reason.
  go      as in Go
  known   a difference in go2cs, with its entry in docs/KnownIssues.md (#anchor), its J number or its cause
  out     out of scope, with the reason: it tests Go's own compiler, linker or runtime, or starts the go command
A name may end in @windows, @linux or @darwin, which wins on that system over the line without.

The result of a known program is how it differs, and has to stay so too:
  differs       it ends with Go's status and prints other text
  stops         it ends with another status
  no-end        it does not end
  no-build      the C# does not compile
  build-no-end  the C# compiler does not end
  refused       the converter stops with a message
  varies        it ends with Go's status, and Go prints another text each time, so there is no text to compare
  not-here      Go does not build or run it on this system: nothing to compare, whatever its state
  go-died       Go's own program died of golang/go#81238, a fault of Go on some Windows machines, and died again when it was
                built with a larger stack reserve. Nothing was compared, so the run is red, but it is no difference

Writes DIR/results.tsv (name, result, state, detail) and keeps both outputs of every program that is not as in Go in
DIR/kept. Exit code: 0 when every program is in its state, 1 when one has changed, for better or worse, or has no line, 2 when
the run itself failed."""
import argparse, json, os, re, shutil, signal, subprocess, sys, time
from concurrent.futures import ThreadPoolExecutor
from xml.sax.saxutils import escape

sys.stdout.reconfigure(encoding='utf-8')
HERE = os.path.dirname(os.path.abspath(__file__))
WINDOWS = os.name == 'nt'
EXE = '.exe' if WINDOWS else ''
SYSTEM = {'win32': 'windows', 'darwin': 'darwin'}.get(sys.platform, 'linux')
GO_LIMIT, CS_LIMIT, CONVERT_LIMIT, BATCH_LIMIT, ALONE_LIMIT = 90, 180, 300, 3600, 300

ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
ap.add_argument('--converter', required=True)
ap.add_argument('--tree', required=True)
ap.add_argument('--out', required=True)
ap.add_argument('--tests')
ap.add_argument('--states', default=os.path.join(HERE, 'states.tsv'))
ap.add_argument('--shard', default='1/1')
ap.add_argument('--jobs', type=int, default=max(1, (os.cpu_count() or 2) // 2))
ap.add_argument('--batch', type=int, default=120)
ap.add_argument('--all', action='store_true')
ap.add_argument('names', nargs='*')
opt = ap.parse_args()

goroot, goos, goarch = subprocess.run(['go', 'env', 'GOROOT', 'GOOS', 'GOARCH'], capture_output=True, text=True, check=True).stdout.split('\n')[:3]
tests = os.path.abspath(opt.tests or os.path.join(goroot, 'test'))
out, src, converter = os.path.abspath(opt.out), os.path.join(os.path.abspath(opt.tree), 'src'), os.path.abspath(opt.converter)
work, kept, journal = os.path.join(out, 'work'), os.path.join(out, 'kept'), os.path.join(out, 'results.jsonl')
temp = os.path.join(out, 'tmp')
env = dict(os.environ, CGO_ENABLED='0', GOFLAGS='-mod=mod', GOWORK='off', GOPROXY='off', GOTOOLCHAIN='local', TMP=temp, TEMP=temp, TMPDIR=temp,
           DOTNET_DbgEnableMiniDump='0', DOTNET_CLI_TELEMETRY_OPTOUT='1', DOTNET_NOLOGO='1')
place, importcfg = os.path.join(out, 'test'), os.path.join(out, 'importcfg')  # where the programs run
program_env = dict(env, GOROOT=goroot, GOFLAGS='', GOENV='off', PWD=place, STDLIB_IMPORTCFG=importcfg,
                   DOTNET_GCHeapHardLimit='0x140000000')  # 5 GB: a program that runs away ends before the machine does


def stop_run(why):
    print('STOP:', why, flush=True)
    sys.exit(2)


def run(command, folder, seconds, environment=env, log=None):
    """The exit status (None after the limit), standard output and standard error; the process's whole tree ends with it."""
    sink = open(log, 'wb') if log else None
    process = subprocess.Popen(command, cwd=folder, env=environment, stdin=subprocess.DEVNULL, stdout=sink or subprocess.PIPE,
                               stderr=subprocess.STDOUT if sink else subprocess.PIPE, start_new_session=not WINDOWS)
    try:
        output, errors = process.communicate(timeout=seconds)
        return process.returncode, output, errors
    except subprocess.TimeoutExpired:
        if WINDOWS:
            subprocess.run(['taskkill', '/F', '/T', '/PID', str(process.pid)], capture_output=True)
        else:
            os.killpg(process.pid, signal.SIGKILL)
        output, errors = process.communicate()
        return None, output, errors
    finally:
        if sink:
            sink.close()


def remove(folder):
    for _ in range(5):
        shutil.rmtree(folder, ignore_errors=True)
        if not os.path.exists(folder):
            return
        time.sleep(1)


class Program:
    def __init__(self, name, kind, arguments):
        self.name, self.kind = name, kind
        words = arguments.split()
        self.flags = [w for w in words if w.startswith('-')]
        self.more = [w for w in words if w.endswith('.go')]
        self.argv = [w for w in words if w not in self.more] if not self.flags else []
        self.id = 't' + re.sub(r'\W', '_', name).lower()
        self.module = self.id  # of a rundir program that names itself `test`, as Go's runner does: `test`
        self.folder = os.path.join(work, self.id)
        self.go, self.cs = os.path.join(self.folder, 'go'), os.path.join(self.folder, 'cs')
        self.binary = os.path.join(self.folder, 'go-program' + EXE)
        self.want = self.got = self.project = None
        self.result, self.detail = None, ''

    def ends(self, result, detail=''):
        self.result, self.detail = result, re.sub(r'\s+', ' ', detail).strip()[:400]


def read(path):
    with open(path, encoding='utf-8', errors='surrogateescape') as file:
        return file.read()


def list_programs():
    """Every `// run` and `// rundir` program, by name. The directive is the first comment that is no build constraint."""
    found = []
    for folder, _, files in os.walk(tests):
        if '.dir' in os.path.relpath(folder, tests):
            continue
        for file in files:
            if not file.endswith('.go'):
                continue
            lines = read(os.path.join(folder, file)).split('\n')
            comments = [line.rstrip() for line in lines if line.startswith('// ') and not line.startswith('// +build')]
            match = re.match(r'// ?(run|rundir)(?: (.*))?$', lines[0].rstrip()) or comments and re.match(r'// (run|rundir)(?: (.*))?$', comments[0])
            if match:
                name = os.path.relpath(os.path.join(folder, file), tests)[:-3].replace(os.sep, '/')
                found.append(Program(name, match[1], match[2] or ''))
    return sorted(found, key=lambda p: p.name)


def copy_sources(p):
    """One module for each program. A rundir program has one package for each package clause, imported by its first file's name."""
    def write(path, text):
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, 'w', encoding='utf-8', errors='surrogateescape', newline='') as file:
            file.write(text)

    def text(path):
        with open(path, encoding='utf-8', errors='surrogateescape', newline='') as file:
            return file.read()

    path = os.path.join(tests, *p.name.split('/'))
    if p.kind == 'run':
        write(os.path.join(p.go, os.path.basename(path) + '.go'), text(path + '.go'))
        for file in p.more:
            write(os.path.join(p.go, file), text(os.path.join(os.path.dirname(path), file)))
    else:
        packages = {}
        for file in sorted(f for f in os.listdir(path + '.dir') if f.endswith('.go')):
            content = text(os.path.join(path + '.dir', file))
            packages.setdefault(re.search(r'^package\s+(\w+)', content, re.M)[1], []).append((file, content))
        where = {file[:-3]: '' if name == 'main' else files[0][0][:-3] for name, files in packages.items() for file, _ in files}
        if any(re.search(r'"test/|^//go:linkname .* test/', content, re.M) for files in packages.values() for _, content in files):
            p.module = 'test'
        for name, files in packages.items():
            for file, content in files:
                content = re.sub(r'"(?:\./|test/)([\w.\-]+)"', lambda m: f'"{p.module}/{where.get(m[1], m[1])}"', content)
                file = re.sub(r'_test\.go$', '_test_.go', file)  # the go command would take it for a test
                write(os.path.join(p.go, '' if name == 'main' else files[0][0][:-3], file), content)
    write(os.path.join(p.go, 'go.mod'), f'module {p.module}\n\ngo 1.26\n')


def go_died(answer):
    message = b'fatal error: exception dispatched below goroutine stack bottom'  # src/tests/Behavioral has the whole story: GoHostFatal.cs
    return WINDOWS and answer[0] is not None and (answer[0] == 4 and answer[2].startswith(message) or b'exit 4: ' + message in answer[1])


def larger_reserve():
    """The go build arguments that give Go's runtime a larger reserve below each goroutine's stack."""
    stack, reserve = os.path.join(goroot, 'src', 'runtime', 'stack.go'), 'goos.IsWindows*4096'
    text = read(stack)
    if text.count(reserve) != 1:
        stop_run(f'{stack} does not have {reserve} exactly once')
    changed_stack, listing = os.path.join(out, 'stack.go.overlay'), os.path.join(out, 'overlay.json')
    with open(changed_stack, 'w', encoding='utf-8', newline='\n') as file:
        file.write(text.replace(reserve, 'goos.IsWindows*32768'))
    with open(listing, 'w', encoding='utf-8') as file:
        json.dump({'Replace': {stack: changed_stack}}, file)
    return ['-overlay', listing]


rebuilt = []


def with_go(p):
    remove(p.folder)
    os.makedirs(p.go)
    copy_sources(p)
    status, _, errors = run(['go', 'build', '-o', p.binary, '.'], p.go, 300)
    if status != 0:
        p.ends('not-here', 'Go does not build it: ' + errors.decode(errors='replace'))
        return
    p.want = run([p.binary] + p.argv, place, GO_LIMIT, program_env)
    if p.want[0] is None:
        p.ends('not-here', 'Go does not end')
    elif go_died(p.want):
        rebuilt.append(p.name)
        status, _, errors = run(['go', 'build'] + overlay + ['-o', p.binary, '.'], p.go, 600)
        p.want = run([p.binary] + p.argv, place, GO_LIMIT, program_env)
        if status != 0 or p.want[0] is None or go_died(p.want):
            p.ends('go-died', errors.decode(errors='replace'))


def convert(p):
    log = os.path.join(p.folder, 'convert-log.txt')
    status, _, _ = run([converter, '-recurse', '-platforms', f'{goos}/{goarch}', '-go2cspath', src, p.go, p.cs], p.go, CONVERT_LIMIT, log=log)
    found = [os.path.join(folder, file) for folder, _, files in os.walk(p.cs) for file in files
             if file == p.module + '.csproj' and os.path.basename(folder) == p.module]
    if status != 0 or len(found) != 1:
        lines = [line for line in read(log).split('\n') if re.search(r'error|GO2CS\d|panic:|efus', line)]
        p.ends('refused', ' | '.join(lines[:3]) or f'exit status {status}, {len(found)} projects')
        return
    p.project = found[0]


def prepare(batch):
    """Go's half in parallel, then the conversions one after another: two at a time are not safe."""
    with ThreadPoolExecutor(opt.jobs) as pool:
        list(pool.map(with_go, batch))
    for p in batch:
        if p.result is None:
            convert(p)
    return batch


properties = [f'-p:go2csPath={src}{os.sep}', '-p:Configuration=Release', f'-p:GoTargetOS={goos}', f'-p:GoTargetArch={goarch}',
              '-p:UseSharedCompilation=false', '-p:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true',
              '-p:CreateHardLinksForCopyAdditionalFilesIfPossible=true', '-p:CreateHardLinksForCopyLocalIfPossible=true']


def build(programs, name, limit):
    """Builds the programs' projects together and goes on after an error. Answers each project's first errors, and whether it ended."""
    everything = os.path.join(out, f'{name}.proj')
    with open(everything, 'w', encoding='utf-8', newline='\n') as file:
        file.write('<Project>\n  <ItemGroup>\n' + ''.join(f'    <Program Include="{escape(p.project)}" />\n' for p in programs) + '''  </ItemGroup>
  <Target Name="Restore">
    <MSBuild Projects="@(Program)" Targets="Restore" Properties="MSBuildRestoreSessionId=$([System.Guid]::NewGuid())" ContinueOnError="true" />
  </Target>
  <Target Name="Build">
    <MSBuild Projects="@(Program)" Targets="Build" BuildInParallel="true" ContinueOnError="true" />
  </Target>
</Project>
''')
    log = os.path.join(out, f'{name}-log.txt')
    run(['dotnet', 'msbuild', everything, '-t:Restore', '-m:1', '-nodeReuse:false', '-nologo', '-v:q'] + properties, out, limit, log=os.path.join(out, f'{name}-restore-log.txt'))
    status, _, _ = run(['dotnet', 'msbuild', everything, '-t:Build', f'-m:{opt.jobs}', '-nodeReuse:false', '-nologo', '-v:m'] + properties, out, limit, log=log)
    errors = {}
    for line in read(log).split('\n'):
        match = re.search(r'([^\\/]+?\.\w+\(\d+,\d+\): error \w+: .*?)\s*\[(.*?)\]\s*$', line) or re.search(r'(error \w+: .*?)\s*\[(.*?)\]\s*$', line)
        if match:
            seen = errors.setdefault(os.path.normcase(os.path.normpath(match[2].split('::')[0])), [])
            if match[1] not in seen:
                seen.append(match[1])
    return errors, status is not None


def built_program(p):
    for folder, folders, files in os.walk(p.cs):
        folders[:] = [f for f in folders if f != 'obj']
        if p.module + '.runtimeconfig.json' in files and p.module + '.dll' in files:
            return os.path.join(folder, p.module + '.dll')


def settle(p, errors):
    """Gives a program its build's result, where that is already one."""
    own = [e for project, found in errors.items() if project.startswith(os.path.normcase(p.cs)) for e in found]
    p.program = built_program(p)
    if own:
        p.ends('no-build', ' | '.join(own[:4]))
    elif not p.program:
        p.ends('no-build', 'no program after the build')


def head(text):
    """Standard error up to the first goroutine's or .NET's trace."""
    lines = []
    for line in text.decode(errors='replace').replace('\r\n', '\n').split('\n'):
        if line.startswith(('goroutine ', '[signal', '   at ')):
            break
        lines.append(line)
    return '\n'.join(lines).strip()


def same_text(a, b):
    return a[1].replace(b'\r\n', b'\n') == b[1].replace(b'\r\n', b'\n') and head(a[2]) == head(b[2])


def with_cs(p):
    p.got = run(['dotnet', p.program] + p.argv, place, CS_LIMIT, program_env)


def judge(p):
    if p.got[0] is None:
        p.ends('no-end', f'Go ends with {p.want[0]}')
    elif p.got[0] != p.want[0]:
        p.ends('stops', f'{p.got[0]}, in Go {p.want[0]}: ' + head(p.got[2])[-300:])
    elif not same_text(p.got, p.want):
        which = 'standard output' if p.got[1].replace(b'\r\n', b'\n') != p.want[1].replace(b'\r\n', b'\n') else 'standard error'
        p.ends('differs', which)
    else:
        p.ends('go')


def keep(p):
    folder = os.path.join(kept, p.id)
    remove(folder)
    os.makedirs(folder)
    for name, answer in (('go', p.want), ('cs', p.got)):
        if answer:
            for kind, text in (('out', answer[1]), ('err', answer[2])):
                with open(os.path.join(folder, f'{name}-{kind}.txt'), 'wb') as file:
                    file.write(text[:200000])
    log = os.path.join(p.folder, 'convert-log.txt')
    if os.path.exists(log):
        shutil.copy(log, folder)


def finish(batch, number):
    """Builds and runs what was converted, and writes the batch down."""
    ready = [p for p in batch if p.result is None]
    alone = [p for p in ready if state_of(p)[1] == 'build-no-end']
    together = [p for p in ready if p not in alone]
    if together:
        errors, ended = build(together, f'batch-{number}', BATCH_LIMIT)
        for p in together:
            settle(p, errors)
        if not ended:
            for p in together:
                if not p.program:
                    p.result = None
                    alone.append(p)
    for p in alone:
        errors, ended = build([p], 'alone', ALONE_LIMIT)
        settle(p, errors)
        if not ended and not p.program:
            p.ends('build-no-end', f'over {ALONE_LIMIT} s')
    ready = [p for p in ready if p.result is None]
    with ThreadPoolExecutor(opt.jobs) as pool:
        list(pool.map(with_cs, ready))
    for p in ready:
        judge(p)
        if p.result != 'go':
            # Once more, by itself: a busy machine must not decide, and neither must a program of which Go prints something new each time.
            first = p.result, p.detail
            again = run([p.binary] + p.argv, place, GO_LIMIT, program_env)
            if again[0] == p.want[0] and not same_text(again, p.want) and p.got[0] == p.want[0]:
                p.ends('varies')
                continue
            p.want = again
            with_cs(p)
            judge(p)
            if p.result == 'go':
                p.detail = f'the first time {first[0]}: {first[1]}'
    with open(journal, 'a', encoding='utf-8', newline='\n') as file:
        for p in batch:
            if p.result != 'go':
                keep(p)
            file.write(json.dumps([p.name, p.result, p.detail]) + '\n')
    for p in batch:
        remove(p.folder)


states = {}
for line in read(opt.states).split('\n') if os.path.exists(opt.states) else []:
    if line.strip() and line[0] != '#':
        name, state, *rest = line.split('\t')
        states[name] = (state, rest[0] if rest else '', rest[1] if len(rest) > 1 else '')


def state_of(p):
    return states.get(f'{p.name}@{SYSTEM}') or states.get(p.name) or ('none', '', '')


programs = list_programs()
if not programs:
    stop_run(f'no programs in {tests}')
taken = [p for p in programs if not opt.names or p.name in opt.names or any(p.name.startswith(n + '/') for n in opt.names)]
unknown = [n for n in opt.names if not any(p.name == n or p.name.startswith(n + '/') for p in programs)]
if unknown:
    stop_run(f'no such program: {unknown}')
part, parts = map(int, opt.shard.split('/'))
taken = [p for p in taken if opt.all or state_of(p)[0] != 'out'][part - 1::parts]
os.makedirs(temp, exist_ok=True)
done = {}
if os.path.exists(journal):
    done = {name: (result, detail) for name, result, detail in map(json.loads, read(journal).splitlines())}
left = [p for p in taken if p.name not in done]
print(f'{len(programs)} programs, {len(taken)} taken here, {len(left)} to do', flush=True)

if left:
    remove(place)
    shutil.copytree(tests, place)
    overlay = larger_reserve() if WINDOWS else []
    with open(importcfg, 'w', encoding='utf-8', newline='\n') as file:
        file.write(subprocess.run(['go', 'list', '-export', '-f', '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}', 'std'],
                                  env=dict(env, GOFLAGS='', GOENV='off'), stdout=subprocess.PIPE, text=True, check=True).stdout)

batches = [left[i:i + opt.batch] for i in range(0, len(left), opt.batch)]
started = time.time()
with ThreadPoolExecutor(1) as background:
    # The next batch is converted while this one builds: one conversion and one build at a time.
    ahead = background.submit(prepare, batches[0]) if batches else None
    for i in range(len(batches)):
        batch = ahead.result()
        ahead = background.submit(prepare, batches[i + 1]) if i + 1 < len(batches) else None
        finish(batch, i + 1)
        done.update({p.name: (p.result, p.detail) for p in batch})
        print(f'batch {i + 1} of {len(batches)}: {sum(p.result == "go" for p in batch)} of {len(batch)} as in Go, {int(time.time() - started)} s', flush=True)

count, changed = {}, []
with open(os.path.join(out, 'results.tsv'), 'w', encoding='utf-8', errors='replace', newline='\n') as file:
    for p in taken:
        (result, detail), (state, expected, reason) = done[p.name], state_of(p)
        file.write(f'{p.name}\t{result}\t{state}\t{detail}\n')
        count[result] = count.get(result, 0) + 1
        if state == 'out' or result == 'not-here':
            continue
        if result != ('go' if state == 'go' else expected):
            changed.append(f'{p.name}: {result} {detail}, and states.tsv says {state} {expected} {reason}'.rstrip())
if not opt.names and opt.shard == '1/1':
    names = {p.name for p in programs}
    changed += [f'{n}: a line in states.tsv and no such program' for n in states if n.split('@')[0] not in names]
    issues = read(os.path.join(src, '..', 'docs', 'KnownIssues.md'))
    changed += [f'{n}: docs/KnownIssues.md has no entry {reason}' for n, (_, _, reason) in states.items()
                if reason.startswith('#') and f'<a id="{reason[1:]}">' not in issues]
print(', '.join(f'{n} {result}' for result, n in sorted(count.items())))
if rebuilt:
    print(f'{len(rebuilt)} compared with a Go program built with a larger stack reserve (golang/go#81238): {" ".join(sorted(rebuilt))}')
by_state = {s: sum(state_of(p)[0] == s for p in programs) for s in ('go', 'known', 'out', 'none')}
print(f'states.tsv: {by_state["go"]} as in Go, {by_state["known"]} known, {by_state["out"]} out of scope, {by_state["none"]} without a line')
for line in changed:
    print('CHANGED', line)
sys.exit(1 if changed else 0)

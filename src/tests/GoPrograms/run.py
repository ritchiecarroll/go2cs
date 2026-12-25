#!/usr/bin/env python3
"""run.py: convert Go programs, build and run them, and compare what they do with Go.

    run.py --converter GO2CS --tree CHECKOUT --work FOLDER [options] [NAME...]
    run.py --converter GO2CS --packages VERSION [--feed FOLDER] --work FOLDER [options] [NAME...]

NAME is a program (gotest/typeparam/cons, random/swapgen/260001) or the beginning of names (gotest, random/swapgen). None means
all of Go's test programs and the fixed seeds of every generator. README.md says what the lists beside this file hold.

A program is green when it equals Go, or differs as its line in known.tsv says, line for line. Everything else is red: worse than
its line, better than its line, not explained, not measured. The exit code is 0 when nothing is red.
"""
import sys

if sys.version_info < (3, 9):
    sys.exit(f'STOP: python 3.9 or later is needed, and this is {sys.version.split()[0]}')

import argparse, concurrent.futures, difflib, glob, json, os, re, shutil, signal, subprocess, tarfile, time, urllib.request, zlib

HERE = os.path.dirname(os.path.abspath(__file__))
SEPARATOR = '--- standard error'

# How many programs the test folder of a Go release holds whose first line says `// run` or `// rundir`. A release that is not here,
# or a folder with another number, stops the run: a list that lost its programs would read as green.
GOTEST_PROGRAMS = {'go1.26.12': 1168}

parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
parser.add_argument('--converter', required=True, help='go2cs, built from the commit under test')
library = parser.add_mutually_exclusive_group(required=True)
library.add_argument('--tree', help='the checkout whose library the programs are built with')
library.add_argument('--packages', help='the version of the go.* NuGet packages to build with')
parser.add_argument('--feed', help='a folder that holds the packages, when they are not on nuget.org')
parser.add_argument('--work', required=True, help='a scratch folder; a run started again there leaves out what it has read')
parser.add_argument('--tests', help="Go's test folder; without it the release's archive is fetched")
parser.add_argument('--shard', default='1/1', help='I/N: the programs whose name falls to part I of N')
parser.add_argument('--seed', type=int, action='append', help='run the generators at this seed, not at their fixed ones')
parser.add_argument('--mn', action='store_true', help='run the C# on the scheduler (GO2CS_MN=1)')
parser.add_argument('--beside', help='an older version of the packages, for the programs that do not equal Go')
parser.add_argument('--beside-converter', help='the converter of that version')
parser.add_argument('--group', type=int, default=24, help='how many programs one build holds')
parser.add_argument('--seconds', type=int, default=120, help='the time limit of one converted program')
parser.add_argument('--write', action='store_true', help='write what was read into known.tsv and masked.tsv; a new line has ? for its reason')
parser.add_argument('names', nargs='*')
opt = parser.parse_args()

work = os.path.abspath(opt.work)
part, parts = map(int, opt.shard.split('/'))
windows = os.name == 'nt'
exe = '.exe' if windows else ''


def stop(text):
    sys.exit(f'STOP: {text}')


def say(text):
    print(time.strftime('%H:%M:%S', time.gmtime()), text, flush=True)


for tool in ('go', 'dotnet'):
    if not shutil.which(tool):
        stop(f'{tool} is not on the path')
if not 1 <= part <= parts:
    stop(f'--shard {opt.shard} names no part')
if opt.beside and not opt.beside_converter:
    stop('--beside needs --beside-converter')

base = dict(os.environ, GOWORK='off', GOTOOLCHAIN='local', GOFLAGS='-mod=mod', PYTHONUTF8='1', OUT='.',
            DOTNET_CLI_TELEMETRY_OPTOUT='1', DOTNET_NOLOGO='1')
release, goos, goarch = subprocess.check_output(['go', 'env', 'GOVERSION', 'GOOS', 'GOARCH'], text=True, env=base).split()
system = f'{goos} mn' if opt.mn else goos


def environment(tree, packages):
    env = {k: v for k, v in base.items() if k not in ('go2csPath', 'GoStdLibVersion')}
    env.update(GoTargetOS=goos, GoTargetArch=goarch)
    if tree:
        env['go2csPath'] = os.path.join(os.path.abspath(tree), 'src') + os.sep
    else:
        env.update(GoStdLibVersion=packages, NUGET_PACKAGES=os.path.join(work, 'packages'))
    return env


def run(command, folder, seconds, env):
    """The exit code (or 'timeout'), standard output and standard error."""
    more = {} if windows else dict(start_new_session=True)
    process = subprocess.Popen(command, cwd=folder, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, **more)
    try:
        out, err = process.communicate(timeout=seconds)
        code = process.returncode
    except subprocess.TimeoutExpired:
        if windows:
            subprocess.run(['taskkill', '/F', '/T', '/PID', str(process.pid)], capture_output=True)
        else:
            os.killpg(process.pid, signal.SIGKILL)
        out, err = process.communicate()
        code = 'timeout'
    return (code, *(text.decode(errors='backslashreplace').replace('\r\n', '\n') for text in (out, err)))


def lines_of(result):
    """What is compared: standard output, and standard error up to the first goroutine or .NET trace."""
    kept = []
    for line in result[2].split('\n'):
        if line.startswith(('goroutine ', '[signal', '   at ')):
            break
        kept.append(line)
    err = '\n'.join(kept).strip()
    return result[1].split('\n') + ([SEPARATOR] + err.split('\n') if err else [])


def table(name, columns):
    """The rows of a list beside this file: a tab between two columns, and a line that starts with # is a remark."""
    path = os.path.join(HERE, name)
    if not os.path.exists(path):
        return []
    rows = [line.rstrip('\n').split('\t') for line in open(path, encoding='utf-8') if line.strip() and not line.startswith('#')]
    for row in rows:
        if len(row) != columns:
            stop(f'{name}: {len(row)} columns and not {columns}: {row}')
    return rows


# ---- The lists.

known = {(program, where): (state, count, detail, reason) for program, where, state, count, detail, reason in table('known.tsv', 6)}
skipped = dict(table('skipped.tsv', 2))
masks = {name: (re.compile(cs), go) for name, cs, go, _ in table('masks.tsv', 4)}
masked = {(program, where, mask): int(count) for program, where, mask, count in table('masked.tsv', 4)}
generators = {name: dict(command=command, seeds=[int(s) for s in seeds.split()], flags=flags.split()) for name, command, seeds, flags, _ in table('generators.tsv', 5)}


# ---- The programs. Each has a name, a function that writes its source into a folder, arguments, and flags for go build.

class Program:
    def __init__(self, name, write, arguments=(), flags=(), place=None):
        self.place = place  # the folder both runs start in; None is the program's own
        self.name, self.write, self.arguments = name, write, list(arguments)
        self.settings = dict(flag.split('=', 1) for flag in flags if not flag.startswith('-'))  # NAME=VALUE for both runs
        self.flags = [flag for flag in flags if flag.startswith('-')]                           # and the others for go build
        self.module = re.sub(r'\W', '_', name).lower()


def tests_folder():
    if opt.tests:
        return opt.tests
    folder = os.path.join(work, release)
    if not os.path.exists(folder + '/.complete'):
        say(f'fetching the test folder of {release}')
        with urllib.request.urlopen(f'https://codeload.github.com/golang/go/tar.gz/refs/tags/{release}') as answer, tarfile.open(fileobj=answer, mode='r|gz') as archive:
            for member in archive:
                top, _, rest = member.name.partition('/')
                if rest.startswith('test/') and member.isfile() and '..' not in rest.split('/'):
                    path = os.path.join(folder, *rest.split('/')[1:])
                    os.makedirs(os.path.dirname(path), exist_ok=True)
                    with open(path, 'wb') as file:
                        shutil.copyfileobj(archive.extractfile(member), file)
        open(folder + '/.complete', 'w').close()
    return folder


def write_files(path, *more):
    def write(folder, module):
        shutil.copy(path, folder + '/main.go')
        for name in more:
            shutil.copy(os.path.join(os.path.dirname(path), name), folder)
    return write


def write_packages(source):
    """A rundir program: one package for each package clause, imported by the name of its first file."""
    def write(folder, module):
        packages = {}
        for path in sorted(glob.glob(glob.escape(source) + '/*.go')):
            clause = re.search(r'^package\s+(\w+)', open(path, encoding='utf-8', errors='replace').read(), re.M)[1]
            packages.setdefault(clause, []).append(path)
        stem = lambda path: os.path.basename(path)[:-3]
        place = {stem(path): '' if name == 'main' else stem(paths[0]) for name, paths in packages.items() for path in paths}
        for name, paths in packages.items():
            into = folder if name == 'main' else os.path.join(folder, stem(paths[0]))
            os.makedirs(into, exist_ok=True)
            for path in paths:
                text = open(path, encoding='utf-8', errors='surrogateescape', newline='').read()
                text = re.sub(r'"(?:\./|test/)([\w.\-]+)"', lambda m: f'"{module}/{place.get(m[1], m[1])}"', text)
                open(os.path.join(into, os.path.basename(path)), 'w', encoding='utf-8', errors='surrogateescape', newline='').write(text)
    return write


def import_configuration():
    """The file that Go's own test runner names in STDLIB_IMPORTCFG, for the programs that call the compiler themselves."""
    path = os.path.join(work, 'importcfg')
    if not os.path.exists(path):
        code, out, err = run(['go', 'list', '-export', '-f', '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}', 'std'], work, 600, base)
        if code:
            stop(f'go list -export std: {err.strip()[-300:]}')
        open(path, 'w', encoding='utf-8').write(out)
    return path


def gotest_programs():
    folder, found = tests_folder(), []
    settings = [f'STDLIB_IMPORTCFG={import_configuration()}']
    for path in sorted(glob.glob(glob.escape(folder) + '/**/*.go', recursive=True)):
        name = os.path.relpath(path, folder).replace(os.sep, '/')[:-3]
        if '.dir/' in name:
            continue
        lines = open(path, encoding='utf-8', errors='replace').read().split('\n')
        action = next((line for line in lines if line.startswith('// ') and not line.startswith('// +build')), '')
        match = re.match(r'// ?(run|rundir)(?: (.*))?$', lines[0]) or re.match(r'// (run|rundir)(?: (.*))?$', action)
        if match:
            arguments = (match[2] or '').split()
            more = [a for a in arguments if a.endswith('.go')]                                  # // run cmplxdivide1.go
            arguments = [a for a in arguments if not a.endswith('.go') and not a.startswith('-')]  # flags for go run
            write = write_files(path, *more) if match[1] == 'run' else write_packages(path[:-3] + '.dir')
            found.append(Program('gotest/' + name, write, arguments, settings, os.path.abspath(folder)))
    if len(found) != GOTEST_PROGRAMS.get(release):
        stop(f'the test folder has {len(found)} programs, and GOTEST_PROGRAMS says {GOTEST_PROGRAMS.get(release)} for {release}')
    return found


def write_generated(generator, seed):
    def write(folder, module):
        name = os.path.basename(folder)
        script, *arguments = generators[generator]['command'].format(seed=seed, name=name).split()
        path = os.path.join(HERE, 'generators', script)
        command = ['go', 'run', '.'] if os.path.isdir(path) else [sys.executable, path]
        if os.path.isdir(path):
            arguments = [folder if a == name else a for a in arguments]
        code, out, err = run(command + arguments, path if os.path.isdir(path) else os.path.dirname(folder), 300, base)
        if code:
            raise RuntimeError(f'{script} at seed {seed} ends with {code}: {err.strip()[-300:]}')
    return write


def random_programs():
    return [Program(f'random/{name}/{seed}', write_generated(name, seed), flags=row['flags']) for name, row in generators.items() for seed in opt.seed or row['seeds']]


# Two programs of the runner's own, in every shard. The first prints another line in C# and has to read as different; the second gets a
# broken C# file and must not build. If one of them reads as anything else, the runner cannot tell green from red.
def write_text(text):
    def write(folder, module):
        open(folder + '/main.go', 'w', encoding='utf-8').write(text)
    return write


SIDE = 'package main\n\nimport (\n\t"fmt"\n\t"os"\n)\n\nfunc main() {\n\tfmt.Println("one")\n\tfmt.Println(os.Getenv("GOPROGRAMS_SIDE"))\n\tfmt.Println("three")\n}\n'
OWN = {'own/differs': ('differs', 1), 'own/does-not-build': ('no-build', 0)}
own_programs = [Program('own/differs', write_text(SIDE)), Program('own/does-not-build', write_text(SIDE))]


# ---- One reading: write, build and run with Go, convert, build in a group, run, compare.

def digest(text, stamped=False):
    """A detail for known.tsv: one line, without the scratch folder's path and the converter's time stamp."""
    text = text.replace(work, '~').replace(work.replace(os.sep, '/'), '~').replace('~/group/', '~/').replace('~/alone/', '~/')
    text = re.sub(r'^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d ', '', text) if stamped else text
    return re.sub(r'\s+', ' ', text).strip()[:200].strip()


def same_detail(listed, read):
    """Whether a detail is the listed one, where a # stands for a number that is another one in each run and a lone * for anything."""
    return listed == '*' or bool(re.fullmatch(r'(?:#|-?\d+)'.join(map(re.escape, listed.split('#'))), read))


def go_varies(one, two, cs):
    """Whether a line of the C# has what both runs of Go have, word for word, and only the words that Go itself changes are others."""
    split = lambda line: re.split(r'([\s,\[\]{}()&:=]+)', line)
    a, b, c = split(one), split(two), split(cs)
    return one != two and len(a) == len(b) == len(c) and all(x != y or x == z for x, y, z in zip(a, b, c))


def explained_by(cs, go):
    """The mask that makes a line of the C# equal Go's, or None. Only what the mask names may differ, and only where the C# has it."""
    for name in masks:
        pattern, theirs = masks[name]
        pieces, at = [], 0
        for match in pattern.finditer(cs):
            pieces += [re.escape(cs[at:match.start()]), re.sub(r'\{(\d)\}', lambda m: re.escape(match[int(m[1])]), theirs)]
            at = match.end()
        if at and re.fullmatch(''.join(pieces) + re.escape(cs[at:]), go):
            return name
    return None


def pairs(a, b):
    """Which line stands beside which, None where there is none. Outputs of the same length go line by line; of others, a line that is
    missing or too many must not make every line after it another one, so they are aligned, with their numbers left out."""
    if len(a) == len(b):
        return [(n, n) for n in range(len(a))]
    plain = lambda lines: [re.sub(r'\b(?:0x)?[0-9a-f]*\d[0-9a-f]*\b', '#', line) for line in lines]
    found = []
    for _, i, k, j, m in difflib.SequenceMatcher(None, plain(a), plain(b)).get_opcodes():
        found += [(i + n if i + n < k else None, j + n if j + n < m else None) for n in range(max(k - i, m - j))]
    return found


def compare(want, again, got):
    """A row: state, count of the lines that differ, detail, count of the lines each mask explains."""
    a, b, twice, touched, varies = lines_of(want), lines_of(got), lines_of(again), {}, 0
    if got[0] == 'timeout':
        return dict(state='not-measured', count=0, detail='the time limit')
    differ = []
    for i, j in pairs(a, b):
        go, cs = None if i is None else a[i], None if j is None else b[j]
        if go == cs:
            continue
        mask = None if go is None or cs is None else explained_by(cs, go)
        if go is not None and cs is not None and go_varies(go, twice[i], cs):
            varies += 1
        elif mask:
            touched[mask] = touched.get(mask, 0) + 1
        else:
            differ.append((i, go or '', cs or ''))
    count = len(differ)
    if want[0] == got[0] and not differ:
        return dict(state='equal', count=0, detail='', masks=touched, varies=varies)
    said = [d for d in differ if SEPARATOR not in d[1:]] or differ or [(None, '', '')]
    number, go, cs = next((d for d in said if d[2]), said[0])
    first = cs or (f'(no line for: {go})' if differ else '')
    whole = f'line {"-" if number is None else number + 1}\n  Go: {go or "(no line)"}\n  C#: {cs or "(no line)"}' if differ else ''
    if want[0] != got[0]:
        return dict(state='exits', count=count, detail=digest(f'{got[0]} for {want[0]}: {first}'), whole=f'exit code {got[0]} for {want[0]}, {whole}', masks=touched, varies=varies)
    return dict(state='differs', count=count, detail=digest(first), whole=whole, masks=touched, varies=varies)


def prepare(program, folder, converter, tree, feed, env):
    source, converted = os.path.join(folder, program.module), os.path.join(folder, program.module + '-cs')
    os.makedirs(source)
    open(source + '/go.mod', 'w').write(f'module {program.module}\n\ngo 1.26\n')
    try:
        program.write(source, program.module)
    except RuntimeError as error:
        return dict(state='no-go', count=0, detail='the generator stops', whole=str(error))
    binary = os.path.join(folder, program.module + '.go' + (exe or '.bin'))
    code, out, err = run(['go', 'build', *program.flags, '-o', binary, '.'], source, 300, base)
    if code:
        return dict(state='not-measured' if code == 'timeout' else 'no-go', count=0, detail='go does not build it', whole=(out + err)[:600])
    go_env = dict(base, GOPROGRAMS_SIDE='go', **program.settings)
    want, again = (run([binary, *program.arguments], program.place or source, 60, go_env) for _ in range(2))
    os.remove(binary)
    if want[0] == 'timeout':
        return dict(state='no-go', count=0, detail='it does not end in go')
    if want[0] != again[0] or len(lines_of(want)) != len(lines_of(again)):
        return dict(state='unstable', count=0, detail='go differs from itself')
    mode = ['-recurse=module', '-go2cspath', os.path.join(os.path.abspath(tree), 'src')] if tree else ['-recurse=nuget'] + ['-nuget-map', 'off'] * bool(feed)
    code, out, err = run([os.path.abspath(converter), *mode, source, converted], source, 300, env)
    if code == 'timeout':
        return dict(state='not-measured', count=0, detail='the time limit of the converter')
    projects = [p for p in glob.glob(glob.escape(converted) + '/src/**/*.csproj', recursive=True) if '<OutputType>Exe' in open(p, encoding='utf-8-sig').read()]
    if code or not projects:
        text = [line for line in (out + err).split('\n') if re.search(r'GO2CS\d+|error|panic|efus|unresolved', line)]
        text = text or [line for line in (out + err).strip().split('\n')[-1:] if line] or [f'exit code {code}']
        codes = ' '.join(sorted(set(re.findall(r'GO2CS\d+', out + err))))
        return dict(state='refused', count=0, detail=codes or digest(text[0], stamped=True), whole='\n'.join(text[:4])[:900])
    if program.name == 'own/does-not-build':
        open(os.path.join(os.path.dirname(projects[0]), 'broken.cs'), 'w').write('this is no C#\n')
    return want, again, projects[0]


def read_group(programs, folder, converter, tree, packages, feed):
    """The rows of some programs, by name."""
    shutil.rmtree(folder, ignore_errors=True)
    os.makedirs(folder)
    env, rows, ready = environment(tree, packages), {}, {}
    if feed:
        open(folder + '/nuget.config', 'w').write(f'<configuration><packageSources><clear /><add key="feed" value="{os.path.abspath(feed)}" />'
            '<add key="nuget.org" value="https://api.nuget.org/v3/index.json" protocolVersion="3" /></packageSources></configuration>')
    with concurrent.futures.ThreadPoolExecutor(max(1, (os.cpu_count() or 2) - 1)) as pool:
        answers = pool.map(lambda p: prepare(p, folder, converter, tree, feed, env), programs)
        for program, answer in zip(programs, answers):
            (ready if isinstance(answer, tuple) else rows)[program.name] = answer
    if not ready:
        return rows
    items = ''.join(f'<P Include="{project}" />' for *_, project in ready.values())
    settings = f'Configuration=Release;GoTargetOS={goos};GoTargetArch={goarch}'
    open(folder + '/group.proj', 'w', encoding='utf-8').write(f'''<Project><ItemGroup>{items}</ItemGroup><Target Name="Build">
<MSBuild Projects="@(P)" Targets="Restore" Properties="{settings};MSBuildRestoreSessionId={time.time()}" ContinueOnError="true" />
<MSBuild Projects="@(P)" Targets="Build" Properties="{settings}" BuildInParallel="true" ContinueOnError="true" /></Target></Project>''')
    code, out, err = run(['dotnet', 'build', f'-m:{os.cpu_count() or 2}', '-v', 'q', '-c', 'Release', folder + '/group.proj'], folder, 3600, env)
    log = [line for line in (out + err).split('\n') if ': error' in line]
    for program in programs:
        if program.name not in ready:
            continue
        converted = os.path.join(folder, program.module + '-cs')
        hosts = [p for pattern in ('/**/*.runtimeconfig.json', '/.artifacts/bin/**/*.runtimeconfig.json')
                 for p in glob.glob(glob.escape(converted) + pattern, recursive=True) if f'{os.sep}obj{os.sep}' not in p]
        if not hosts:
            mine = sorted({re.sub(r'\s*\[[^\]]*proj\]', '', line).replace(converted + os.sep, '').strip() for line in log if converted + os.sep in line})
            codes = ' '.join(sorted({c for line in mine for c in re.findall(r'\b(?:CS|GO2CS|NU|MSB|IL)\d+', line)}))
            rows[program.name] = dict(state='not-measured' if code == 'timeout' else 'no-build', count=0, detail=codes or 'no error names it', whole='\n'.join(mine[:4])[:1200])
            continue
        run_env = dict(env, GOPROGRAMS_SIDE='cs', DOTNET_GCHeapHardLimit='0x140000000', **({'GO2CS_MN': '1'} if opt.mn else {}), **program.settings)
        got = run([hosts[0][:-len('.runtimeconfig.json')] + exe, *program.arguments], program.place or os.path.join(folder, program.module), opt.seconds, run_env)
        rows[program.name] = dict(compare(*ready[program.name][:2], got), go=ready[program.name][0][0])
    return rows


# ---- The verdict on a row.

def line_of(name):
    return known.get((name, system)) or known.get((name, '*'))


def mask_verdict(name, row, fixed):
    """Red when a mask explains another number of lines than masked.tsv says: more could be a new fault behind an old reason."""
    if not fixed or row['state'] not in ('equal', 'differs', 'exits'):
        return None
    read = row.get('masks', {})
    for mask in {m for p, where, m in masked if p == name and where in (system, '*')} | set(read):
        was = masked.get((name, system, mask), masked.get((name, '*', mask), 0))
        if read.get(mask, 0) != was:
            return f'the mask {mask} explains {read.get(mask, 0)} lines, and {was} in masked.tsv'
    return None


def verdict(name, row):
    """None when the row is what the lists say, else why it is red."""
    line, state = line_of(name), row['state']
    fixed = not opt.seed or not name.startswith('random/')
    if state == 'no-go' and not fixed:
        return None
    if line is None:
        return mask_verdict(name, row, fixed) if state == 'equal' else f'{state}, and known.tsv has no line for it'
    was, count, detail, reason = line
    if reason.strip() in ('', '?'):
        return 'its line in known.tsv has no reason'
    if state == 'equal':
        return f'equal to Go now, and known.tsv says {was}: take the line out'
    if was != '*' and state != was:
        return f'{state}, and known.tsv says {was}'
    if count != '*' and int(count) != row['count']:
        return f'{row["count"]} lines differ, and {count} in known.tsv'
    if not same_detail(detail, row['detail']):
        return f'another first difference: {row["detail"]}, and in known.tsv {detail}'
    return mask_verdict(name, row, fixed)


# ---- The run.

os.makedirs(work, exist_ok=True)
results = os.path.join(work, 'results.jsonl')
wanted = lambda name: not opt.names or any(name == n or name.startswith(n.rstrip('/') + '/') for n in opt.names)
programs = (gotest_programs() if wanted('gotest') or any(n.startswith('gotest') for n in opt.names) else []) + random_programs()
names = {p.name for p in programs}
stale = [] if opt.names or opt.seed else sorted({f'{name} in {file}' for file, listed in (('known.tsv', known), ('masked.tsv', masked), ('skipped.tsv', skipped))
                                                 for name in (key if isinstance(key, str) else key[0] for key in listed) if name not in names})
programs = [p for p in programs if wanted(p.name) and zlib.crc32(p.name.encode()) % parts == part - 1]
for name in skipped:
    if any(name == program for program, _ in known):
        stop(f'{name} is in known.tsv and in skipped.tsv')
left_out = [p for p in programs if p.name in skipped]
programs = [p for p in programs if p.name not in skipped]
if not programs:
    stop('no program has such a name in this shard')

head = dict(converter=opt.converter, library=opt.tree or opt.packages, system=system, release=release)
rows = {}
if os.path.exists(results):
    first, *rest = map(json.loads, open(results, encoding='utf-8'))
    if first != head:
        stop(f'{results} is of another run: {first}')
    rows = {row.pop('name'): row for row in rest}
else:
    open(results, 'w', encoding='utf-8').write(json.dumps(head) + '\n')


def keep(name, row):
    rows[name] = row
    open(results, 'a', encoding='utf-8').write(json.dumps(dict(row, name=name)) + '\n')


todo = [p for p in own_programs + programs if p.name not in rows]
say(f'{len(programs)} programs, {len(left_out)} left out by skipped.tsv, {len(programs) + len(own_programs) - len(todo)} read before')
for start in range(0, len(todo), opt.group):
    group, began = todo[start:start + opt.group], time.time()
    answers = read_group(group, os.path.join(work, 'group'), opt.converter, opt.tree, opt.packages, opt.feed)
    for name, row in answers.items():
        # What is red is read once more, alone: a machine that was busy is no difference.
        if name not in OWN and not opt.write and verdict(name, row):
            row = read_group([p for p in group if p.name == name], os.path.join(work, 'alone'), opt.converter, opt.tree, opt.packages, opt.feed)[name]
        keep(name, row)
    red = sum(bool(verdict(name, rows[name])) for name in answers if name not in OWN)
    say(f'{start + len(group)} of {len(todo)}, {red} red in this group, {time.time() - began:.0f} s')
for folder in ('group', 'alone'):
    shutil.rmtree(os.path.join(work, folder), ignore_errors=True)

reds = {p.name: why for p in programs if (why := verdict(p.name, rows[p.name]))}
broken = [f'{name}: {rows[name]["state"]}, {rows[name]["count"]} lines, and it has to be {state}, {count}' for name, (state, count) in OWN.items()
          if (rows[name]['state'], rows[name]['count']) != (state, count)]

if opt.beside:
    other = [p for p in programs if rows[p.name]['state'] not in ('equal', 'no-go', 'unstable')]
    say(f'{len(other)} programs beside {opt.beside}')
    older = {}
    for start in range(0, len(other), opt.group):
        older.update(read_group(other[start:start + opt.group], os.path.join(work, 'beside'), opt.beside_converter, None, opt.beside, None))
    shutil.rmtree(os.path.join(work, 'beside'), ignore_errors=True)
    counted = [row['state'] for row in older.values()]
    print(f'\n-- Beside {opt.beside}: ' + ', '.join(f'{state} {counted.count(state)}' for state in sorted(set(counted))) + '. Right there and not here:')
    for name, row in older.items():
        if row['state'] == 'equal':
            print(f'{name}: {rows[name]["state"]} here. {line_of(name)[3] if line_of(name) else "No reason yet"}')

if opt.write:
    for p in programs:
        row = rows[p.name]
        if opt.seed and p.name.startswith('random/') or row['state'] == 'not-measured':
            continue
        old = line_of(p.name)
        where = system if (p.name, system) in known else '*'
        known.pop((p.name, where), None)
        if row['state'] != 'equal':
            steady = old and old[0] in ('*', row['state'])
            known[p.name, where] = (old[0] if steady else row['state'], '*' if steady and old[1] == '*' else str(row['count']),
                                    old[2] if steady and same_detail(old[2], row['detail']) else row['detail'], old[3] if steady else '?')
        for key in [k for k in masked if k[0] == p.name and k[1] in (system, '*')]:
            del masked[key]
        for mask, count in row.get('masks', {}).items():
            masked[p.name, '*', mask] = count
    for name, lines in (('known.tsv', ['\t'.join((*key, *map(str, line))) for key, line in sorted(known.items())]),
                        ('masked.tsv', ['\t'.join((*key, str(count))) for key, count in sorted(masked.items())])):
        path = os.path.join(HERE, name)
        remarks = [line.rstrip('\n') for line in open(path, encoding='utf-8') if line.startswith('#')] if os.path.exists(path) else []
        open(path, 'w', encoding='utf-8', newline='\n').write('\n'.join(remarks + lines) + '\n')
    say('known.tsv and masked.tsv are written')

states = {}
for p in programs:
    states[rows[p.name]['state']] = states.get(rows[p.name]['state'], 0) + 1
touched = {}
for p in programs:
    for mask, count in rows[p.name].get('masks', {}).items():
        touched[mask] = touched.get(mask, 0) + count
print(f'\n{release} {system}, shard {opt.shard}: {len(programs)} programs read, {len(left_out)} left out')
print('   '.join(f'{state} {count}' for state, count in sorted(states.items(), key=lambda x: -x[1])))
for mask, count in sorted(touched.items()):
    print(f'the mask {mask} explains {count} lines')
if any(rows[p.name].get('varies') for p in programs):
    print(f'{sum(rows[p.name].get("varies", 0) for p in programs)} lines have a word that Go itself changes from run to run')
fails = [p.name for p in programs if rows[p.name]['state'] == 'equal' and rows[p.name].get('go')]
if fails:
    print(f'{len(fails)} programs end with an error in Go too, and equal it in that: {" ".join(fails[:12])}{" ..." if len(fails) > 12 else ""}')
if broken:
    print('\nRED: the runner does not see what it has to see\n' + '\n'.join(broken))
if stale:
    print('\nRED: a line for a program that there is not\n' + '\n'.join(stale))
if reds:
    print(f'\nRED: {len(reds)}')
    for name, why in reds.items():
        print(f'\n{name}: {why}')
        if rows[name].get('whole'):
            print('  ' + rows[name]['whole'].replace('\n', '\n  '))
elif not broken and not stale:
    print('\nGREEN')
sys.exit(1 if reds or broken or stale else 0)

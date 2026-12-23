#!/usr/bin/env python3
"""Runs the programs of Go's own test folder ($GOROOT/test) through go2cs and compares each with Go.

    run.py -tests <GOROOT>/test -converter <go2cs> -repo <go2cs checkout> -work <scratch folder> [-results FILE] [NAME...]
    run.py -reading FILE > reading.txt

The second form writes a results file as reading.txt, one line per program, `<name> <result>`. The programs are read in the
order of their names. -converter is a go2cs built from the checkout. Needs go (the release of the tests) and dotnet on PATH,
and go2csPath=<checkout>/src/, GoTargetOS=linux and GoTargetArch=amd64 in the environment.

A program is one whose first line is `// run` or `// rundir`. Each is built and run by Go, converted, built and run as C#,
and the exit code, standard output and standard error (up to the first goroutine trace) are compared. One line of JSON per
program goes to the results file; a second run takes up where the first stopped. No file of Go's is kept.

Results: ok; text-out, text-err (another text, the same exit code); stops (another exit code); stops-timeout; build (the C#
does not build); convert (the conversion fails or refuses); unstable (Go's own output changes between runs); skip-exec (the
program starts the go command); skip-config (cgo, the race detector, an experiment); skip-gobuild, skip-gotimeout (Go itself).
"""
import argparse, glob, json, os, re, shutil, subprocess

ap = argparse.ArgumentParser()
for name in ('tests', 'converter', 'repo', 'work', 'results', 'reading'):
    ap.add_argument('-' + name)
ap.add_argument('names', nargs='*')
opt = ap.parse_args()
if opt.reading:
    for row in sorted(map(json.loads, open(opt.reading)), key=lambda row: row['p']):
        print(row['p'][:-3], row['c'])
    raise SystemExit
if not (opt.tests and opt.converter and opt.repo and opt.work):
    ap.error('-tests, -converter, -repo and -work are needed')
work = os.path.abspath(opt.work)
results = opt.results or os.path.join(work, 'results.jsonl')
env = dict(os.environ, GOFLAGS='-mod=mod', GOWORK='off', GOPROXY='off', DOTNET_GCHeapHardLimit='0x140000000')


def programs():
    for path in sorted(glob.glob(opt.tests + '/**/*.go', recursive=True)):
        rel = os.path.relpath(path, opt.tests)
        lines = open(path, errors='replace').read().split('\n')
        action = next((line for line in lines if line.startswith('// ') and not line.startswith('// +build')), '')
        found = re.match(r'// ?(run|rundir)(?: (.*))?$', lines[0]) or re.match(r'// (run|rundir)(?: (.*))?$', action)
        if found and '.dir/' not in rel:
            tags = ' '.join(line for line in lines[:12] if line.startswith('//go:build'))
            yield found[1], rel, found[2] or '', tags


def run(command, folder, seconds):
    process = subprocess.Popen(command, cwd=folder, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, env=env, start_new_session=True)
    try:
        out, err = process.communicate(timeout=seconds)
        return process.returncode, out, err
    except subprocess.TimeoutExpired:
        os.killpg(process.pid, 9)
        out, err = process.communicate()
        return 'timeout', out, err


def head(text):
    """Standard error up to the first goroutine or .NET trace."""
    kept = []
    for line in text.decode(errors='replace').split('\n'):
        if line.startswith(('goroutine ', '[signal', '   at ')):
            break
        kept.append(line)
    return '\n'.join(kept).strip()


def copy_packages(source, target, module):
    """A rundir program: one package per package clause, imported by the name of its first file."""
    packages = {}
    for path in sorted(glob.glob(source + '/*.go')):
        packages.setdefault(re.search(r'^package\s+(\w+)', open(path, errors='replace').read(), re.M)[1], []).append(path)
    base = lambda path: os.path.basename(path)[:-3]
    folder = {base(path): '' if name == 'main' else base(paths[0]) for name, paths in packages.items() for path in paths}
    for name, paths in packages.items():
        into = target if name == 'main' else os.path.join(target, base(paths[0]))
        os.makedirs(into, exist_ok=True)
        for path in paths:
            text = open(path, errors='surrogateescape').read()
            text = re.sub(r'"(?:\./|test/)([\w.\-]+)"', lambda m: '"%s/%s"' % (module, folder.get(m[1], m[1])), text)
            open(os.path.join(into, os.path.basename(path)), 'w', errors='surrogateescape').write(text)


def one(kind, rel, args, tags):
    row = dict(p=rel)
    module = 't' + re.sub(r'\W', '_', rel[:-3]).lower()
    source, converted = os.path.join(work, module), os.path.join(work, module + '-cs')
    for folder in (source, converted):
        shutil.rmtree(folder, ignore_errors=True)
    os.makedirs(source)
    if kind == 'run':
        shutil.copy(os.path.join(opt.tests, rel), source + '/main.go')
    else:
        copy_packages(os.path.join(opt.tests, rel[:-3] + '.dir'), source, module)
    text = ''.join(open(path, errors='replace').read() for path in glob.glob(source + '/**/*.go', recursive=True))
    if '"os/exec"' in text:
        return dict(row, c='skip-exec')
    if 'import "C"' in text or 'race' in tags or 'experiment' in args or '-race' in args:
        return dict(row, c='skip-config')
    open(source + '/go.mod', 'w').write(f'module {module}\n\ngo 1.26\n')
    argv = [] if args.startswith('-') or '.go' in args else args.split()
    binary = os.path.join(work, 'gobin')
    code, _, err = run(['go', 'build', '-o', binary, '.'], source, 120)
    if code:
        return dict(row, c='skip-gobuild', d=err.decode(errors='replace')[:300])
    want = run([binary] + argv, source, 60)
    if want[0] == 'timeout':
        return dict(row, c='skip-gotimeout')
    code, out, err = run([opt.converter] + ([] if kind == 'run' else ['-recurse=module']) +
                         ['-go2cspath', opt.repo + '/src', source, converted], source, 180)
    log = (out + err).decode(errors='replace')
    projects = glob.glob(converted + f'/**/{module}.csproj', recursive=True)
    if code or not projects:
        return dict(row, c='convert', d='\n'.join(line for line in log.split('\n') if re.search('error|GO2CS', line))[:900])
    code, out, err = run(['dotnet', 'build', '-c', 'Release', '-v', 'q', projects[0]], converted, 1200)
    if code:
        errors = sorted({re.sub(r'\[/.*?\]$', '', line.strip()).replace(converted + '/', '')
                         for line in (out + err).decode(errors='replace').split('\n') if ': error' in line})
        return dict(row, c='build', d='\n'.join(line[:300] for line in errors[:6]) or f'exit {code}')
    hosts = [path for path in glob.glob(converted + f'/**/{module}.runtimeconfig.json', recursive=True) +
             glob.glob(converted + f'/.artifacts/bin/**/{module}.runtimeconfig.json', recursive=True) if '/obj/' not in path]
    if not hosts:
        return dict(row, c='build', d='no program')
    got = run([hosts[0][:-len('.runtimeconfig.json')]] + argv, source, 120)
    if got[0] == want[0] and got[1] == want[1] and head(got[2]) == head(want[2]):
        return dict(row, c='ok')
    if want[0] == got[0] and run([binary] + argv, source, 60)[1] != want[1]:
        return dict(row, c='unstable')
    state = 'stops-timeout' if got[0] == 'timeout' else 'stops' if got[0] != want[0] else \
        'text-out' if got[1] != want[1] else 'text-err'
    return dict(row, c=state, go=head(want[2])[:300], cs=head(got[2])[:700])


os.makedirs(work, exist_ok=True)
done = set()
if not opt.names and os.path.exists(results):
    done = {json.loads(line)['p'] for line in open(results)}
for kind, rel, args, tags in programs():
    if opt.names and rel not in opt.names or rel in done:
        continue
    row = one(kind, rel, args, tags)
    for folder in glob.glob(work + '/t*'):
        if os.path.isdir(folder):
            shutil.rmtree(folder, ignore_errors=True)
    with open(results, 'a') as file:
        file.write(json.dumps(row) + '\n')
    print(rel, row['c'], flush=True)

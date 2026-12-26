"""Runs Go's own test/fixedbugs/issue*.go programs against go2cs and compares each with go run.

    python -I fixedbugs.py --goroot <GOROOT> --work <empty folder> list
    python -I fixedbugs.py --goroot <GOROOT> --work <folder> --src <clone>/src --go2cs <converter> <step> [FROM TO]

The steps, in order: go, conv, build, run, report. FROM and TO are positions in the list, so a machine with a small
disk can take the 458 programs in parts and remove each part's bin and obj between them. Build the converter
(`go build` in src/go2cs) and the library (`dotnet build go2cs-stdlib.slnx -c Release` in src) from the same commit
first: the build step does not build references. Spell GOROOT as `go env GOROOT` prints it.

A program is taken when its first directive is `// run`. It equals Go when it exits 0 with Go's stdout and stderr.
"""
import argparse
import collections
import json
import os
import re
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor

STEPS = ('list', 'go', 'conv', 'build', 'run', 'report')
# 100 nested slices: the C# compiler does not come back.
NEVER_BUILD = ('issue29264', 'issue29312')

parser = argparse.ArgumentParser()
parser.add_argument('--goroot', required=True)
parser.add_argument('--work', required=True)
parser.add_argument('--src')
parser.add_argument('--go2cs')
parser.add_argument('step', choices=STEPS)
parser.add_argument('first', type=int, nargs='?', default=0)
parser.add_argument('last', type=int, nargs='?', default=None)
options = parser.parse_args()

work = os.path.abspath(options.work)
exe = '.exe' if os.name == 'nt' else ''
go_tool = os.path.join(options.goroot, 'bin', 'go' + exe)
list_file, result_file = os.path.join(work, 'list.json'), os.path.join(work, 'results.json')
temp = os.path.join(work, 'tmp')
os.makedirs(temp, exist_ok=True)
environment = dict(os.environ, GOROOT=options.goroot, GOTOOLCHAIN='local', GOFLAGS='-mod=mod', TMP=temp, TEMP=temp,
                   TMPDIR=temp, DOTNET_CLI_TELEMETRY_OPTOUT='1', DOTNET_DbgEnableMiniDump='0')
environment['PATH'] = os.path.join(options.goroot, 'bin') + os.pathsep + environment['PATH']


def command(line, folder, seconds):
    start = time.time()
    process = subprocess.Popen(line, cwd=folder, env=environment, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE)
    try:
        out, err = process.communicate(timeout=seconds)
        code = process.returncode
    except subprocess.TimeoutExpired:
        if os.name == 'nt':
            subprocess.run(['taskkill', '/F', '/T', '/PID', str(process.pid)], capture_output=True)
        else:
            process.kill()
        out, err = process.communicate()
        code = 'TIMEOUT'
    return dict(rc=code, out=out.decode('utf-8', 'replace')[:200000], err=err.decode('utf-8', 'replace')[:200000],
                t=round(time.time() - start, 1))


def make_list():
    """Every issue*.go whose first directive is `// run`, by number, with its build constraint applied."""
    folder = os.path.join(options.goroot, 'test', 'fixedbugs')
    describe = json.loads(subprocess.run([go_tool, 'env', '-json', 'GOOS', 'GOARCH', 'GOVERSION'], env=environment,
                                         capture_output=True, check=True).stdout)
    minor = int(re.match(r'go1\.(\d+)', describe['GOVERSION']).group(1))
    tags = {describe['GOOS'], describe['GOARCH'], 'gc', 'cgo'} | {f'go1.{i}' for i in range(1, minor + 1)}
    if describe['GOOS'] != 'windows':
        tags.add('unix')

    def holds(constraint):
        text = re.sub(r'[A-Za-z_][\w.]*', lambda m: str(m.group(0) in tags), constraint)
        return eval(text.replace('&&', ' and ').replace('||', ' or ').replace('!', ' not '))

    programs = []
    for name in os.listdir(folder):
        match = re.match(r'issue(\d+)(\w*)\.go$', name)
        if not match:
            continue
        with open(os.path.join(folder, name), encoding='utf-8', errors='replace') as file:
            source = file.read()
        constraint = action = None
        for line in source.splitlines():
            if line.startswith('//go:build'):
                constraint = constraint or line[10:].strip()
            elif line.startswith('//') and action is None:
                action = line[2:].strip()
            elif line.startswith('package'):
                break
        if (action or 'none').split()[:1] != ['run']:
            continue
        programs.append(dict(n=int(match.group(1)), name=name[:-3], ok=constraint is None or bool(holds(constraint)),
                             src=source))
    programs.sort(key=lambda p: (p['n'], p['name']))
    with open(list_file, 'w') as file:
        json.dump(programs, file)
    print(len(programs), 'programs with `// run`,', sum(p['ok'] for p in programs), 'of them for this platform')


if options.step == 'list':
    make_list()
    sys.exit(0)

with open(list_file) as file:
    selected = [p for p in json.load(file)[options.first:options.last] if p['ok']]
results = {}
if os.path.exists(result_file):
    with open(result_file) as file:
        results = json.load(file)


def save():
    with open(result_file, 'w') as file:
        json.dump(results, file)


def folder_of(program):
    return os.path.join(work, 'programs', program['name'])


def run_go(program):
    folder = folder_of(program)
    os.makedirs(os.path.join(folder, 'gobin'), exist_ok=True)
    with open(os.path.join(folder, program['name'] + '.go'), 'w', encoding='utf-8', newline='') as file:
        file.write(program['src'])
    with open(os.path.join(folder, 'go.mod'), 'w', newline='') as file:
        file.write(f"module {program['name'].replace('_', '')}\n\ngo 1.26\n")
    binary = os.path.join(folder, 'gobin', 'prog' + exe)
    built = command([go_tool, 'build', '-o', binary, '.'], folder, 300)
    if built['rc'] != 0:
        return dict(built, stage='build')
    return dict(command([binary], folder, 120), stage='run')


def convert(program):
    return command([options.go2cs, '-go2cspath', options.src, folder_of(program)], work, 180)


def run_converted(program):
    folder = folder_of(program)
    projects = [f for f in os.listdir(folder) if f.endswith('.csproj')]
    if not projects:
        return None
    binary = os.path.join(folder, 'bin', 'Release', 'net10.0', projects[0][:-7] + exe)
    return command([binary], folder, 60) if os.path.exists(binary) else None


def build_all():
    projects = []
    for program in selected:
        if results.get(program['name'], {}).get('conv', {}).get('rc') != 0 or program['name'] in NEVER_BUILD:
            continue
        folder = folder_of(program)
        projects += [os.path.join(folder, f) for f in os.listdir(folder) if f.endswith('.csproj')]
    traversal = os.path.join(work, f'all{options.first}.proj')
    target = '<Target Name="{0}"><MSBuild Projects="@(P)" Targets="{0}" BuildInParallel="true" ContinueOnError="true"{1}/></Target>'
    with open(traversal, 'w') as file:
        file.write('<Project><ItemGroup>' + ''.join(f'<P Include="{p}"/>' for p in projects) + '</ItemGroup>' +
                   target.format('Restore', ' Properties="Restoring=1"') + target.format('Build', '') + '</Project>')
    source = os.path.join(os.path.abspath(options.src), '')
    for step in ('Restore', 'Build'):
        log = os.path.join(work, f'{step}{options.first}.log')
        # Restores that run side by side collide in NuGet's scratch folder.
        line = ['dotnet', 'msbuild', traversal, '-t:' + step, '-m:1' if step == 'Restore' else '-m:8', '-nr:false', '-v:q',
                '-p:Configuration=Release', f'-p:go2csPath={source}', '-nologo', '-clp:NoSummary', f'-flp:logfile={log};verbosity=quiet;errorsonly']
        if step == 'Build':
            line.append('-p:BuildProjectReferences=false')
        done = subprocess.run(line, env=environment, cwd=work, capture_output=True, timeout=1800)
        print(step, 'rc', done.returncode, len(projects), 'projects')
    with open(os.path.join(work, f'Build{options.first}.log'), encoding='utf-8-sig', errors='replace') as file:
        errors = file.read().splitlines()
    for program in selected:
        if program['name'] in results:
            marker = os.sep + program['name'] + os.sep
            results[program['name']]['build'] = sorted({e.strip() for e in errors if marker in e and 'error' in e})


def verdict(result):
    go = result.get('go')
    if not go:
        return 'not run'
    if go['stage'] == 'build':
        return 'go does not build it'
    if go['rc'] != 0:
        return 'go fails'
    if result.get('conv', {}).get('rc') != 0:
        return 'refused'
    if result.get('build') or not result.get('run'):
        return 'does not build'
    ours = result['run']
    if ours['rc'] == 'TIMEOUT':
        return 'hangs'
    if ours['rc'] != 0:
        return 'stops'
    clean = ours['err'].replace('\r', '') == go['err'].replace('\r', '')
    return 'equal' if clean and ours['out'] == go['out'] else 'differs'


if options.step in ('go', 'conv', 'run'):
    if options.step != 'go':
        selected = [p for p in selected if results.get(p['name'], {}).get('go', {}).get('stage') == 'run' and
                    results[p['name']]['go']['rc'] == 0]
    if options.step == 'run':
        selected = [p for p in selected if results[p['name']].get('conv', {}).get('rc') == 0]
    # One conversion at a time: two must never write below one output root.
    action, workers = {'go': (run_go, 6), 'conv': (convert, 1), 'run': (run_converted, 4)}[options.step]
    with ThreadPoolExecutor(workers) as pool:
        for program, result in zip(selected, pool.map(action, selected)):
            results.setdefault(program['name'], {})[options.step] = result
    save()
    print(options.step, len(selected), 'done')
elif options.step == 'build':
    build_all()
    save()
else:
    groups = collections.defaultdict(list)
    for program in selected:
        groups[verdict(results.get(program['name'], {}))].append(program['name'])
    for name, members in sorted(groups.items(), key=lambda g: -len(g[1])):
        print(f'{name}: {len(members)}', '' if name == 'equal' else ' '.join(members))

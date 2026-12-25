#!/usr/bin/env python3
"""Runs Go programs through go2cs and compares each with Go.

    run.py -converter <go2cs> -repo <go2cs checkout> -work <scratch folder> -results <file> [-group 14] [-noinline]
           [-packages VERSION [-feed FOLDER]] DIR...

Each DIR is a program (a folder with go.mod and package main) or a folder of such programs. Go builds it and runs it twice; then
it is converted with its own packages (and the modules its go.mod requires), a group of programs is built with one dotnet build,
and each is run. The exit code is compared, and the standard output and standard error together; of a crash only the lines before
the first goroutine trace. Needs go and dotnet on PATH, and go2csPath=<checkout>/src/,
GoTargetOS and GoTargetArch in the environment. -converter is a go2cs built from the checkout.

One line of JSON for each program: p its name, c the result, n the lines of Go's output, d the first difference or error. The
results: ok; differs (another output, d has the first line of each); stops (another exit code); build (the C# does not build);
convert (the converter refuses or fails); unstable (Go's own output changes between runs); go (Go does not build or end it).
-noinline builds the Go program without inlining: for the programs that print the names in a stack trace (frames*), since an
inlined function literal has another name there. -packages takes the standard library from the NuGet packages of VERSION and not
from the checkout; -feed is a folder that holds them, when they are not on nuget.org. A run that is started again with the same
results file leaves out what it holds.
"""
import argparse, glob, json, os, re, shutil, subprocess, sys

ap = argparse.ArgumentParser()
for name in ('converter', 'repo', 'work', 'results'):
    ap.add_argument('-' + name, required=True)
ap.add_argument('-group', type=int, default=14)
ap.add_argument('-noinline', action='store_true')
ap.add_argument('-packages')
ap.add_argument('-feed')
ap.add_argument('dirs', nargs='+')
opt = ap.parse_args()
env = dict(os.environ, GOWORK='off')
if opt.packages:
    env.pop('go2csPath', None)
    env.update(GoStdLibVersion=opt.packages, NUGET_PACKAGES=os.path.abspath(opt.work) + '-packages')

def run(cmd, cwd, limit):
    p = subprocess.Popen(cmd, cwd=cwd, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env=env, start_new_session=True)
    try:
        return p.communicate(timeout=limit)[0].decode(errors='replace'), p.returncode
    except subprocess.TimeoutExpired:
        os.killpg(p.pid, 9)
        return p.communicate()[0].decode(errors='replace'), 'timeout'

def head(text):
    return re.split(r'(?m)^(?:goroutine \d+ \[|\[signal |   at )', text)[0].rstrip()

programs = []
for d in opt.dirs:
    programs += [os.path.abspath(d)] if os.path.exists(d + '/go.mod') else sorted(os.path.dirname(f) for f in map(os.path.abspath, glob.glob(d + '/*/go.mod')))
done = {json.loads(line)['p'] for line in open(opt.results)} if os.path.exists(opt.results) else set()
programs = [d for d in programs if os.path.basename(d) not in done]

def report(name, result, **more):
    open(opt.results, 'a').write(json.dumps(dict(p=name, c=result, **more)) + '\n')
    print(name, result, flush=True)

for start in range(0, len(programs), opt.group):
    shutil.rmtree(opt.work, ignore_errors=True)
    os.makedirs(opt.work)
    if opt.feed:
        open(opt.work + '/nuget.config', 'w').write(f'<configuration><packageSources><clear /><add key="feed" value="{os.path.abspath(opt.feed)}" />'
            '<add key="nuget.org" value="https://api.nuget.org/v3/index.json" protocolVersion="3" /></packageSources></configuration>')
    ready = []
    for d in programs[start:start + opt.group]:
        name, out = os.path.basename(d), os.path.join(opt.work, os.path.basename(d))
        text, code = run(['go', 'build'] + ['-gcflags=-l'] * opt.noinline + ['-o', out + '.bin', '.'], d, 300)
        if code:
            report(name, 'go', d=text[:300]); continue
        want, again = run([out + '.bin'], opt.work, 60), run([out + '.bin'], opt.work, 60)
        if want[1] == 'timeout':
            report(name, 'go', d='does not end'); continue
        if (head(want[0]), want[1]) != (head(again[0]), again[1]):
            report(name, 'unstable'); continue
        recurse = '-recurse' if 'require' in open(d + '/go.mod').read() else '-recurse=module'
        library = ['-recurse=nuget'] + ['-nuget-map', 'off'] * bool(opt.feed) if opt.packages else [recurse, '-go2cspath', opt.repo + '/src']
        text, code = run([opt.converter, *library, d, out], d, 300)
        exe = [p for p in glob.glob(out + '/src/**/*.csproj', recursive=True) if '<OutputType>Exe' in open(p, encoding='utf-8-sig').read()]
        if code or not exe:
            errors = [l for l in text.split('\n') if re.search(r'error|GO2CS|panic', l)]
            report(name, 'convert', d='\n'.join(errors[:3])[:500]); continue
        ready.append((name, d, out, want, exe[0]))
    if not ready:
        continue
    items = ''.join(f'<P Include="{x[4]}" />' for x in ready)
    build = f'<MSBuild Projects="@(P)" Properties="Configuration=Release'
    open(opt.work + '/group.proj', 'w').write(f'''<Project><ItemGroup>{items}</ItemGroup><Target Name="Build">
{build};MSBuildRestoreSessionId={start}" Targets="Restore" ContinueOnError="true" />
{build}" Targets="Build" BuildInParallel="true" ContinueOnError="true" /></Target></Project>''')
    log, _ = run(['dotnet', 'build', '-m:4', '-v', 'q', '-c', 'Release', opt.work + '/group.proj'], opt.work, 2400)
    for name, d, out, want, project in ready:
        exe = [p for p in glob.glob(out + '/**/*.runtimeconfig.json', recursive=True) + glob.glob(out + '/.artifacts/bin/**/*.runtimeconfig.json', recursive=True) if '/obj/' not in p]
        if not exe:
            errors = sorted({re.sub(r'\s*\[[^\]]*csproj\]', '', l).replace(out + '/', '').strip() for l in log.split('\n') if ': error' in l and out + '/' in l})
            report(name, 'build', d='\n'.join(errors[:3])[:500]); continue
        got = run([exe[0][:-len('.runtimeconfig.json')]], opt.work, 120)
        a, b = head(want[0]).split('\n'), head(got[0]).split('\n')
        if a == b and want[1] == got[1]:
            report(name, 'ok', n=len(a)); continue
        i = next((i for i, (x, y) in enumerate(zip(a, b)) if x != y), min(len(a), len(b)))
        differ = sum(x != y for x, y in zip(a, b)) + abs(len(a) - len(b))
        report(name, 'differs' if want[1] == got[1] else 'stops', n=len(a), m=differ, d=f'line {i + 1}\nGo: {(a + [""])[min(i, len(a))][:200]}\nC#: {(b + [""])[min(i, len(b))][:200]}')
shutil.rmtree(opt.work, ignore_errors=True)

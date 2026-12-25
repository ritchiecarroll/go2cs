"""Run the case programs below cases/ with Go and converted by go2cs, and compare the two.

usage: python run.py --converter GO2CS --tree TREE --out DIR [--cases DIR] [--platform OS/ARCH] [--jobs N] [NAME ...]

  --converter  go2cs, built from the commit under test
  --tree       a checkout of the same commit: golib, the generators and the standard library come from its src folder
  --out        an empty or missing folder for the copies, the converted code and the results
  --cases      another folder of <group>/<case> modules, such as the output of a grid generator (default: cases)
  NAME         a group (pointers) or a case (pointers/findA-pR); none means all

`go` and `dotnet` come from the PATH. One conversion runs at a time and one MSBuild builds every case, because the
cases share the projects under TREE/src. Writes DIR/results.tsv: case, status, detail. The statuses:
  same      output and success or failure as in Go
  differs   DIR/<case>/go-out.txt and cs-out.txt show how
  no-build  the converted code does not compile; the detail is the first error
  refused   the converter reported an error
  no-go     Go does not build it here (another platform)
Exit code: 0 when every case has the status that known.tsv gives it (`same` when it is not listed), else 1."""
import argparse, os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
from xml.sax.saxutils import escape

sys.stdout.reconfigure(encoding='utf-8')
HERE = os.path.dirname(os.path.abspath(__file__))
ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
ap.add_argument('--converter', required=True)
ap.add_argument('--tree', required=True)
ap.add_argument('--out', required=True)
ap.add_argument('--cases', default=os.path.join(HERE, 'cases'))
ap.add_argument('--platform', default='')
ap.add_argument('--jobs', type=int, default=max(1, (os.cpu_count() or 2) // 2))
ap.add_argument('names', nargs='*')
a = ap.parse_args()
out, src, conv, CASES = (os.path.abspath(p) for p in (a.out, os.path.join(a.tree, 'src'), a.converter, a.cases))
if os.path.isdir(out) and os.listdir(out):
    sys.exit(f'{out} is not empty')
exe = '.exe' if os.name == 'nt' else ''
platform = a.platform or '/'.join(subprocess.run(['go', 'env', 'GOOS', 'GOARCH'], capture_output=True, text=True, check=True).stdout.split())

cases = [f'{g}/{n}' for g in sorted(os.listdir(CASES)) if os.path.isdir(os.path.join(CASES, g))
         for n in sorted(os.listdir(os.path.join(CASES, g))) if os.path.isdir(os.path.join(CASES, g, n))]
if a.names:
    unknown = [n for n in a.names if not any(c == n or c.startswith(n + '/') for c in cases)]
    if unknown:
        sys.exit(f'no such case: {unknown}')
    cases = [c for c in cases if any(c == n or c.startswith(n + '/') for n in a.names)]
result = {}

def run(cmd, cwd, log, timeout):
    """Runs cmd with its output in log; returns the exit code, or None after the timeout."""
    with open(log, 'wb') as f:
        try:
            return subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT if log.endswith('-log.txt') else subprocess.DEVNULL, stdin=subprocess.DEVNULL, timeout=timeout).returncode
        except subprocess.TimeoutExpired:
            return None

def with_go(c):
    d = os.path.join(out, c)
    shutil.copytree(os.path.join(CASES, c), os.path.join(d, 'go'))
    if run(['go', 'build', '-o', os.path.join(d, 'go-program' + exe), '.'], os.path.join(d, 'go'), os.path.join(d, 'go-build-log.txt'), 300) != 0:
        result[c] = ('no-go', '')
        return None
    return run([os.path.join(d, 'go-program' + exe)], d, os.path.join(d, 'go-out.txt'), 60)

with ThreadPoolExecutor(a.jobs) as ex:
    go_rc = dict(zip(cases, ex.map(with_go, cases)))
print(f'{len(cases)} cases, {len(result)} not built by Go', flush=True)

project = {}
for c in cases:
    if c in result:
        continue
    d = os.path.join(out, c)
    rc = run([conv, '-recurse', '-platforms', platform, '-go2cspath', src, os.path.join(d, 'go'), os.path.join(d, 'cs')], d, os.path.join(d, 'convert-log.txt'), 600)
    module = re.search(r'^module\s+(\S+)', open(os.path.join(d, 'go', 'go.mod'), encoding='utf-8').read(), re.M).group(1).strip('"')
    found = [os.path.join(r, f) for r, _, fs in os.walk(os.path.join(d, 'cs')) for f in fs
             if f.endswith('.csproj') and os.path.normpath(r).replace('\\', '/').endswith('/' + module)]
    if rc != 0 or len(found) != 1:
        result[c] = ('refused', f'exit code {rc}, {len(found)} projects')
        continue
    project[c] = found[0]
print(f'{len(project)} converted', flush=True)

# One project that names every case: restores one after another, builds them together, goes on after an error.
everything = os.path.join(out, 'all.proj')
with open(everything, 'w', encoding='utf-8', newline='\n') as f:
    f.write('<Project>\n  <ItemGroup>\n' + ''.join(f'    <Case Include="{escape(p)}" />\n' for p in project.values()) + '''  </ItemGroup>
  <Target Name="Restore">
    <MSBuild Projects="@(Case)" Targets="Restore" Properties="MSBuildRestoreSessionId=$([System.Guid]::NewGuid())" ContinueOnError="true" />
  </Target>
  <Target Name="Build">
    <MSBuild Projects="@(Case)" Targets="Build" BuildInParallel="true" ContinueOnError="true" />
  </Target>
</Project>
''')
goos, goarch = platform.split('/')
props = [f'-p:go2csPath={src}{os.sep}', '-p:Configuration=Release', f'-p:GoTargetOS={goos}', f'-p:GoTargetArch={goarch}',
         '-p:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true', '-p:CreateHardLinksForCopyAdditionalFilesIfPossible=true',
         '-p:CreateHardLinksForCopyLocalIfPossible=true']
if project:
    run(['dotnet', 'msbuild', everything, '-t:Restore', '-m:1', '-nologo', '-v:q', *props], out, os.path.join(out, 'restore-log.txt'), None)
    run(['dotnet', 'msbuild', everything, '-t:Build', f'-m:{a.jobs}', '-nologo', '-v:m', *props], out, os.path.join(out, 'build-log.txt'), None)
errors = {}
log = os.path.join(out, 'build-log.txt')
for line in open(log, encoding='utf-8', errors='replace') if os.path.exists(log) else []:
    m = re.search(r'([^\\/]+?\.\w+\(\d+,\d+\): error \w+: .*?)\s*\[(.*?)\]\s*$', line) or re.search(r'(error \w+: .*?)\s*\[(.*?)\]\s*$', line)
    if m:
        errors.setdefault(os.path.normcase(os.path.normpath(m.group(2).split('::')[0])), m.group(1))

def with_cs(c):
    d, p = os.path.join(out, c), project[c]
    error = next((e for q, e in errors.items() if q.startswith(os.path.normcase(os.path.join(d, 'cs')))), None)
    name = re.search(r'<AssemblyName>([^<$]+)</AssemblyName>', open(p, encoding='utf-8-sig').read())
    name = name.group(1) if name else os.path.splitext(os.path.basename(p))[0]
    program = [os.path.join(r, f) for r, _, fs in os.walk(os.path.join(d, 'cs')) for f in fs
               if f == name + exe and 'bin' in os.path.relpath(r, d).split(os.sep)]
    if error or not program:
        return 'no-build', error or 'no program after the build'
    rc = run(program[:1], d, os.path.join(d, 'cs-out.txt'), 120)
    text = [open(os.path.join(d, f), 'rb').read().replace(b'\r\n', b'\n').splitlines() for f in ('go-out.txt', 'cs-out.txt')]
    if text[0] == text[1] and (rc == 0) == (go_rc[c] == 0):
        return 'same', f'{len(text[0])} lines'
    n = sum(x != y for x, y in zip(*text)) + abs(len(text[0]) - len(text[1]))
    return 'differs', f'{n} of {len(text[0])} lines, exit code {go_rc[c]} in Go and {rc} here'

with ThreadPoolExecutor(a.jobs) as ex:
    result.update(zip(project, ex.map(with_cs, project)))
expected = dict(line.rstrip('\n').split('\t')[:2] for line in open(os.path.join(HERE, 'known.tsv'), encoding='utf-8') if line.strip() and line[0] != '#')
with open(os.path.join(out, 'results.tsv'), 'w', encoding='utf-8', newline='\n') as f:
    f.writelines(f'{c}\t{result[c][0]}\t{result[c][1]}\n' for c in cases)
count = {}
for s, _ in result.values():
    count[s] = count.get(s, 0) + 1
print(', '.join(f'{n} {s}' for s, n in sorted(count.items())))
surprise = [c for c in cases if result[c][0] != expected.get(c, 'same')]
for c in surprise:
    print(f'NOT AS EXPECTED {c}: {result[c][0]} {result[c][1]} (expected {expected.get(c, "same")})')
sys.exit(1 if surprise else 0)

"""Target Atlas classes, read from what go2cs itself said about a module rather than from signals guessed at.

go2cs reports every seam it knows with a diagnostic code: a refusal is an `error GO2CS2xxx` naming the site, a
function left without a body is `warning GO2CS2012`. Reflection and cgo through -cgo convert, so neither is a class
by itself. A row's class is the first that applies:

  not-measurable    the module cannot be measured from a module-cache copy: its go.mod replaces a module by a local
                    directory (`replaced by ./metric`), which the module zip does not hold -- not a converter result
  needs-newer-go    the module requires a Go newer than the release go2cs tracks
  refused           go2cs refused one or more packages by name (any error GO2CS code); needs -cgo is GO2CS2001
  unfinished        the per-module cap expired before go2cs or the build finished, with no refusal seen
  build-failed      packages failed to build with no C# error at all (an MSBuild node crash such as MSB4166, a
                    restore failure): not a converter result, so the row is re-measured, never counted
  converter-defect  nothing was refused, and C# the converter emitted does not compile in a package a dependent
                    can import: a converter bug to fix
  compiles; main or internal packages fail  every importable package compiles; C# in a main package or under an
                    internal/ path does not, so no dependent is blocked (fsnotify's cmd/fsnotify)
  compiles; needs -cgo                   compiles, but only through a cgo-off stub (go-sqlite3's static_mock.go
                                         returns "requires cgo"): convert with -cgo for the real package
  compiles; bodies missing (own)         compiles, and the module's OWN code has functions with no Go body
  compiles; bodies missing (dependency)  compiles, and only dependencies have them (they throw only if called)
  compiles          compiles, nothing refused, every function has a body

"compiles" means the module's packages compile; nothing is run.

usage: python3 -I classify.py <measured.tsv> <logs-dir> [predicted.tsv] > classes.tsv
  measured.tsv: measure.sh's rows (rank module version status ...); logs-dir/<rank>/{convert,build}.log
  predicted.tsv: scan's rows; its needs-cgo signal is the only input taken from it, because the converter does not
  report a cgo-off stub (the package converts and compiles, and does nothing)
"""
import collections, os, re, sys

ERROR = re.compile(r'([^\s(]+)\(\d+,\d+\): error (GO2CS\d{4})')
STUB = re.compile(r'([^\s(]+)\(\d+,\d+\): warning GO2CS2012')
REFUSED_PKGS = re.compile(r'conversion failed: (\d+) packages? refused')
LOCAL_REPLACE = re.compile(r'\(replaced by \.\.?/')
NEWER_GO = re.compile(r'requires go >= ([\d.]+)')
CS_LOCATED = re.compile(r'[^ ]+\.cs\(\d+,\d+\): error (CS\d+)')
CS_UNLOCATED = re.compile(r'^\s*CSC : error (CS\d+)')
MSB_ERROR = re.compile(r'error (MSB\d{4}|NETSDK\d{4}|NU\d{4})')


def cache_dir_of(module):
    # the module cache spells an upper-case letter as '!' and the lower-case letter
    return re.sub(r'[A-Z]', lambda m: '!' + m.group(0).lower(), module) + '@'


def read(path):
    try:
        with open(path, encoding='utf-8', errors='replace') as f:
            return f.read()
    except OSError:
        return ''


def classify(module, status, cs_codes, logs, needs_cgo=False):
    convert = read(os.path.join(logs, 'convert.log'))
    build = read(os.path.join(logs, 'build.log'))
    download = read(os.path.join(logs, 'download.err'))
    own = '/' + cache_dir_of(module)
    refusals = collections.Counter(code for _, code in ERROR.findall(convert))
    stubs_own = sum(1 for path in STUB.findall(convert) if own in path)
    stubs_dep = sum(1 for path in STUB.findall(convert) if own not in path)
    pkgs = REFUSED_PKGS.search(convert)
    newer = NEWER_GO.search(download + convert)
    cs = collections.Counter(CS_LOCATED.findall(build) + [m.group(1) for m in map(CS_UNLOCATED.match, build.splitlines()) if m])

    detail = []
    if refusals:
        detail.append('refusals ' + ','.join(f'{c}:{n}' for c, n in refusals.most_common()))
    if pkgs:
        detail.append(f'{pkgs.group(1)} packages refused')
    if stubs_own or stubs_dep:
        detail.append(f'no-body own:{stubs_own} dep:{stubs_dep}')
    if cs_codes not in ('', '-'):
        detail.append('C# ' + cs_codes)

    if status == 'not-measurable' or LOCAL_REPLACE.search(convert):
        cls = 'not-measurable'
    elif newer:
        cls = 'needs-newer-go'
        detail.insert(0, f'go >= {newer.group(1)}')
    elif refusals or pkgs:
        cls = 'refused'
    elif status == 'timed-out':
        cls = 'unfinished'
    elif status == 'build-failed' or (status == 'errors' and not cs and cs_codes in ('', '-')):
        cls = 'build-failed'
        msb = collections.Counter(MSB_ERROR.findall(build))
        detail.append(('MSBuild ' + ','.join(f'{c}:{n}' for c, n in msb.most_common())) if msb else 'no error code')
    elif status == 'errors-unimported':
        cls = 'compiles; main or internal packages fail'
    elif status in ('errors', 'convert-failed', 'no-packages', 'download-failed'):
        cls = 'converter-defect' if status in ('errors', 'convert-failed') else status
    elif needs_cgo:
        cls = 'compiles; needs -cgo'
    elif stubs_own:
        cls = 'compiles; bodies missing (own)'
    elif stubs_dep:
        cls = 'compiles; bodies missing (dependency)'
    else:
        cls = 'compiles'
    return cls, '; '.join(detail) or '-'


def main():
    measured, logs_dir = sys.argv[1], sys.argv[2]
    cgo = set()
    if len(sys.argv) > 3:
        with open(sys.argv[3], encoding='utf-8') as f:
            for line in f:
                col = line.rstrip('\n').split('\t')
                if not line.startswith('#') and len(col) > 11 and 'needs-cgo' in col[11]:
                    cgo.add(col[0])
    print('#rank\tmodule\tversion\tclass\tdetail')
    with open(measured, encoding='utf-8') as f:
        for line in f:
            if line.startswith('#') or not line.strip():
                continue
            col = line.rstrip('\n').split('\t')
            rank, module, version, status = col[0], col[1], col[2], col[3]
            cs_codes = col[8] if len(col) > 8 else '-'
            cls, detail = classify(module, status, cs_codes, os.path.join(logs_dir, rank), rank in cgo)
            print(f'{rank}\t{module}\t{version}\t{cls}\t{detail}')


if __name__ == '__main__':
    main()

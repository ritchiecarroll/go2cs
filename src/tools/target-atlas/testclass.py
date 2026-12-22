"""Target Atlas TEST classes: does a module that compiles also pass its own Go tests in C#?

Input is one `go2cs -recurse -tests -test-action all <module-dir> <out>` run (testrun.sh): every package of the module
that has tests leaves go2cs_test_comparison.json beside its converted sources, holding Go's verdict and the C#
verdict for every test row, and the run log holds `go test -json` output (Go's side of a failure). The reference is
always Go's own run on the same copy.

A module's class is the first that applies:

  unfinished        the run never reached phase B's end, so nothing it left is a verdict: testrun recorded neither exit 0
                    nor the driver's `-tests -recurse failed:` summary (a fatal inside one package, a panic, a kill);
                    `unfinished(disk)` is testrun's own row when it stopped the run under the free-disk floor
  not-measurable    the reference itself cannot be had here: conversion refused the module (cgo, ...), a package
                    needs a testing capability the host lacks, Go's own test binary does not build, or Go's own tests
                    fail on this box for 10% or more of the rows (a server, a network, a privilege the box lacks) --
                    the reason is printed
  tests-not-built   no package's converted test host ran (it did not compile, or produced no events)
  tests-pass        every Go verdict row has an identical C# verdict, a skip matched by a skip, in every package
  tests-close       90% or more of the rows match (rows where Go itself failed are set aside and counted)
  tests-fail        fewer than 90% match, or a package's test host did not run while others did

usage: python3 -I testclass.py <module> <out-root> <run-log> [--roots] [--vet-on <out-root> <run-log>]
  prints one TSV row: module class matched total go-fail not-built-pkgs detail
  --roots also prints the failing rows grouped by their first line of C# output (the LoE root census)
  --vet-on names the run before a -test-oracle-vet-off one: a package go2cs refuses that option for, since its vet
  passes, has its verdict there
"""
import collections, glob, json, os, re, sys

GO_FAIL_LIMIT = 0.10
CLOSE = 0.90


def read(path):
    try:
        with open(path, encoding='utf-8', errors='replace') as f:
            return f.read()
    except OSError:
        return ''


def load(path):
    try:
        with open(path, encoding='utf-8', errors='replace') as f:
            return json.load(f)
    except (OSError, ValueError):
        return None


def records(module, out):
    root = os.path.join(out, 'src', *module.split('/'))
    found = {}
    for path in glob.glob(os.path.join(root, '**', 'go2cs_test_comparison.json'), recursive=True):
        rel = os.path.relpath(os.path.dirname(path), root).replace(os.sep, '/')
        found['.' if rel == '.' else rel] = path
    return root, found


def first_line(text):
    for line in (text or '').splitlines():
        line = line.strip()
        if line and not line.startswith(('=== ', '--- ')):
            return re.sub(r'\s+', ' ', line)[:160]
    return ''


def cs_failures(pkgdir):
    """test name -> first line of the C# host's output for that test's failure."""
    data = load(os.path.join(pkgdir, 'go2cs_test_results.json')) or {}
    out = collections.defaultdict(str)
    for ev in data.get('events', []):
        if ev.get('test') and ev.get('output'):
            out[ev['test']] += ev['output'] + '\n'
    return {k: first_line(v) for k, v in out.items()}


def go_outputs(log):
    """test name -> first line of go test -json output, from the run log."""
    out = collections.defaultdict(str)
    try:
        with open(log, encoding='utf-8', errors='replace') as f:
            for line in f:
                if '"Action":"output"' not in line:
                    continue
                start = line.find('{"Time"')
                try:
                    ev = json.loads(line[start:]) if start >= 0 else None
                except ValueError:
                    ev = None
                if ev and ev.get('Test'):
                    out[ev['Test']] += ev.get('Output', '')
    except OSError:
        pass
    return {k: first_line(v) for k, v in out.items()}


GO_NOT_BUILT = re.compile(r'the Go side did not build \((.*?)\);')
FAILED_LINE = re.compile(r'^  (\S+): (.*)$')
FIRST_ERROR = re.compile(r'error ((?:CS|GO2CS)\d{4}): (.*?)(?: \[/|$)')


# A driver with the per-package outcome line (D2) already names the project and its codes; that line is the reason.
D2_OUTCOMES = ('not built: ', 'not converted: ', 'conversion failed: ', 'failing: ', 'failed: ')


def failed_packages(text, module):
    """rel package -> reason, from the driver's '-tests -recurse failed: ... N of M package(s) failed:' block. A package
    whose test host never built leaves no comparison record, so this block is the only place it is named. The reason is
    the package's first compiler error when one follows its line, else the driver's own text."""
    at = text.find('-tests -recurse failed')
    if at < 0:
        return {}
    found, cur = {}, None
    for line in text[at:].splitlines()[1:]:
        m = FAILED_LINE.match(line)
        if m and '/' in m.group(1) and not (m.group(1) == module or m.group(1).startswith(module + '/')):
            cur = None  # another module's package: its errors are not ours
            continue
        if m and (m.group(1) == module or m.group(1).startswith(module + '/')):
            rel = '.' if m.group(1) == module else m.group(1)[len(module) + 1:]
            cur = rel
            found[rel] = m.group(2)[:140]
            e = FIRST_ERROR.search(m.group(2))
            if e and not m.group(2).startswith(D2_OUTCOMES):
                found[rel] = '%s %s' % (e.group(1), e.group(2)[:120])
            continue
        e = FIRST_ERROR.search(line)
        if cur and e and not found[cur].startswith(('CS', 'GO2CS') + D2_OUTCOMES):
            found[cur] = '%s %s' % (e.group(1), e.group(2)[:120])
    return found


def failure_reason(text, module=''):
    """the first per-package reason in the driver's failed block, e.g. 'm: conversion: 2 unresolved dynamic type(s)'"""
    for rel, why in failed_packages(text, module).items():
        return '%s: %s' % (module if rel == '.' else module + '/' + rel, why)
    return ''


TESTRUN_RC = re.compile(r'^testrun rc=(\d+) ', re.M)
STARTED = re.compile(r'^-tests (\S+) -> ', re.M)
OUTCOME = re.compile(r'^-tests (\S+): ', re.M)
SUMMARY = '-tests -recurse failed:'


def unfinished(text):
    """'' when phase B reached its end, else why not. Phase B ends in one of two ways the log shows: the converter exits 0
    (every package passed; the driver prints no summary then), or main prints the driver's `-tests -recurse failed:`
    summary. Anything else -- a fatal inside one package, a panic, a kill, a log testrun never finished -- stopped the run
    before every package was recorded, so what it left is not a verdict."""
    rcs = TESTRUN_RC.findall(text)
    if (rcs and rcs[-1] == '0') or SUMMARY in text:
        return ''
    why = 'no phase-B summary (%s)' % ('rc=' + rcs[-1] if rcs else 'testrun recorded no exit')
    done = set(OUTCOME.findall(text))
    open_ = [p for p in STARTED.findall(text) if p not in done]
    if open_:
        why += '; stopped in ' + open_[-1]
    last = [l.strip() for l in text.splitlines() if l.strip() and not l.startswith('testrun')]
    if last:
        why += ': ' + re.sub(r'\s+', ' ', last[-1])[:140]
    return why


VET_PASSES = "-test-oracle-vet-off: go test's vet checks pass"


def merge_vet_on(module, recs, failed, vet_on):
    """Give each package the vet-off run refused the record and the reason of the run before it, in place."""
    _, before = records(module, vet_on[0])
    reasons = failed_packages(read(vet_on[1]), module)
    for rel in [r for r, why in failed.items() if VET_PASSES in why]:
        del failed[rel]
        recs.pop(rel, None)
        if rel in before:
            recs[rel] = before[rel]
        if rel in reasons:
            failed[rel] = reasons[rel]


def classify(module, out, log, vet_on=None):
    text = read(log)
    root, recs = records(module, out)
    failed = failed_packages(text, module)
    if vet_on:
        merge_vet_on(module, recs, failed, vet_on)
    why = unfinished(text)
    if why:
        return 'unfinished', 0, 0, 0, [], why, []
    if re.search(r'error GO2CS2\d{3}', text) and not recs:
        code = re.search(r'error (GO2CS2\d{3})', text).group(1)
        return 'not-measurable', 0, 0, 0, [], 'conversion refused (%s)' % code, []

    matched = total = gofail = 0
    not_built, blocked, fails, gofail_why = [], [], [], []
    for rel, path in sorted(recs.items()):
        rec = load(path) or {}
        status = rec.get('status', '')
        go, cs = rec.get('go') or {}, rec.get('csharp') or {}
        if status == 'not-applicable':
            continue
        if status == 'infrastructure-blocked':
            blocked.append('%s: %s' % (rel, '; '.join(rec.get('errors') or [])[:120]))
            continue
        if status == 'conversion-blocked' or not cs:
            not_built.append(rel)
        csout = cs_failures(os.path.dirname(path))
        for name, verdict in go.items():
            if verdict == 'fail':
                gofail += 1
                gofail_why.append((name, csout.get(name, '')))
                continue
            total += 1
            if cs.get(name) == verdict:
                matched += 1
            else:
                fails.append((rel, name, verdict, cs.get(name, ''), csout.get(name, '')))

    applicable = {r for r in recs if (load(recs[r]) or {}).get('status') != 'not-applicable'}
    for rel in sorted(failed):
        applicable.add(rel)
        if rel not in not_built and (rel not in recs or not (load(recs[rel]) or {}).get('csharp')):
            not_built.append(rel)
    why_unbuilt = ['%s: %s' % (r, failed.get(r, 'no test host ran')) for r in not_built]

    goout = go_outputs(log)
    rows = total + gofail
    if blocked:
        return 'not-measurable', matched, total, gofail, not_built, 'capability: ' + ' | '.join(blocked), fails
    if rows and gofail / rows >= GO_FAIL_LIMIT:
        # Go's own output when the log has it (a failing package prints it); otherwise the C# host's line for the
        # same test -- a row Go fails here is usually one both sides fail the same way (no server to dial).
        why = collections.Counter(re.sub(r'\b\d+\b', 'N', goout.get(n) or line or '?') for n, line in gofail_why)
        return 'not-measurable', matched, total, gofail, not_built, "Go's own tests fail here: " + '; '.join('%dx %s' % (c, w) for w, c in why.most_common(2)), fails
    if not_built and len(not_built) == len(applicable):
        return 'tests-not-built', matched, total, gofail, not_built, failure_reason(text, module) or 'no test host ran', fails
    go_unbuilt = GO_NOT_BUILT.search(text)
    if total == 0 and gofail == 0 and go_unbuilt:
        return 'not-measurable', 0, 0, 0, not_built, "Go's own test binary did not build here: " + go_unbuilt.group(1)[:140], fails
    if total == 0:
        return 'tests-not-built', 0, 0, gofail, not_built, failure_reason(text, module) or ('no comparison records' if not recs else 'no Go verdicts'), fails
    ratio = matched / total
    detail = '%.1f%%' % (100 * ratio) + (' go-fail %d set aside' % gofail if gofail else '') + (' not-built: ' + ' | '.join(why_unbuilt) if not_built else '')
    if ratio == 1 and not not_built:
        return 'tests-pass', matched, total, gofail, not_built, detail, fails
    if ratio >= CLOSE and not not_built:
        return 'tests-close', matched, total, gofail, not_built, detail, fails
    return 'tests-fail', matched, total, gofail, not_built, detail, fails


def roots(fails):
    """Group failing rows by the first line of C# output, a subtest falling under its parent's first line."""
    by_test = {}
    for rel, name, gov, csv, line in fails:
        by_test[(rel, name)] = (gov, csv, line)
    groups = collections.defaultdict(list)
    for (rel, name), (gov, csv, line) in sorted(by_test.items()):
        key = line
        if not key:
            parent = name.split('/')[0]
            key = by_test.get((rel, parent), ('', '', ''))[2] or ('C# %s where Go %s' % (csv or 'no verdict', gov))
        key = re.sub(r'0x[0-9a-f]+|\b\d+\b', 'N', key)
        groups[key].append('%s %s' % (rel, name))
    return sorted(groups.items(), key=lambda kv: -len(kv[1]))


def main(argv):
    module, out, log = argv[1], argv[2], argv[3]
    vet_on = argv[argv.index('--vet-on') + 1:][:2] if '--vet-on' in argv else None
    cls, m, t, gf, nb, detail, fails = classify(module, out, log, vet_on)
    print('\t'.join([module, cls, str(m), str(t), str(gf), str(len(nb)), detail]))
    if '--roots' in argv:
        why = failed_packages(read(log), module)
        if vet_on:
            merge_vet_on(module, {}, why, vet_on)
        for rel in nb:
            print('  pkg  test host did not run: %s   e.g. %s' % (re.sub(r'0x[0-9a-f]+|\b\d+\b', 'N', why.get(rel, '?')), rel))
        for key, tests in roots(fails):
            print('  %3d  %s   e.g. %s' % (len(tests), key, tests[0]))


if __name__ == '__main__':
    main(sys.argv)

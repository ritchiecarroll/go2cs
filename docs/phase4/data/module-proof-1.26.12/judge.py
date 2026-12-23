"""Say whether one module's run is worse than its baseline: prints verdict, baseline, now, detail (tab-separated).

usage: python3 -I judge.py <go2cs-tree> <module@version> <page|raw> <baseline> <records-dir> <run-rc> <testclass row>
SAME: every baseline package has the same matched and disclosed counts, or a disclosed test now passes.
WORSE: a baseline package is missing, or has fewer verdicts. CHANGED: anything else, for example a committed disclosure
that this run used and the baseline did not (uuid's TestVersion6 is one, by timing).
"""
import glob, os, re, sys

tree, mv, judge, base, keep, rc, raw = sys.argv[1:8]
ROW = re.compile(r'^\| `([^`]+)` \| (\d+) \| (\d+) \|', re.M)


def rows(path):
    with open(path, encoding='utf-8') as f:
        return {m[0]: (int(m[1]), int(m[2])) for m in ROW.findall(f.read())}


def text(counts):
    return ' '.join('%s=%d/%d' % (p.rsplit('/', 1)[-1], a, b) for p, (a, b) in sorted(counts.items())) or 'none'


def done(*fields):
    print('\t'.join(str(f) or '-' for f in fields))
    sys.exit(0)


cls = (raw.split('\t') + [''] * 7)[:7]
state = 'rc=%s, %s %s/%s, go-fail %s, not built %s: %s' % (rc, cls[1], cls[2], cls[3], cls[4], cls[5], cls[6])
if rc in ('124', '137') or cls[1].startswith('unfinished') or not cls[1]:
    done('NOT MEASURED', base, '-', state)
if judge == 'raw':
    want, total = map(int, base.split('/'))
    now = '%s/%s' % (cls[2], cls[3])
    if int(cls[2]) < want or int(cls[5] or 0) > 0:
        done('WORSE', base, now, state)
    done('SAME' if now == base else 'CHANGED', base, now, state)

want = rows(os.path.join(tree, 'docs', 'validation', 'modules', *mv.split('/'), 'MODULE.md'))
own = '/' + mv.rsplit('@', 1)[0] + '/MODULE.md'  # the run also writes a page for each module it had to convert on the way
pages = [p for p in glob.glob(os.path.join(keep, '**', 'MODULE.md'), recursive=True)
         if p.replace(os.sep, '/').endswith(own)]
have = rows(pages[0]) if pages else {}
if not want:
    done('NOT MEASURED', '-', text(have), 'no baseline rows were read')
if base != '-':  # packages that are not on the page: import-path=matched/disclosed, separated by commas
    for item in base.split(','):
        pkg, counts = item.split('=')
        want[pkg] = tuple(map(int, counts.split('/')))
worse, changed = [], []
for pkg, (matched, disclosed) in want.items():
    got = have.get(pkg)
    if got is None:
        worse.append(pkg + ' did not validate')
    elif sum(got) < matched + disclosed:
        worse.append('%s matched %d, was %d' % (pkg, got[0], matched))
    elif got != (matched, disclosed) and got != (matched + disclosed, 0):
        changed.append('%s (%d disclosed, was %d)' % (pkg, got[1], disclosed))
extra = {p: c for p, c in have.items() if p not in want}
detail = '; '.join(worse + ['changed ' + p for p in changed] + (['also validated ' + text(extra)] if extra else []) + [state])
done('WORSE' if worse else 'CHANGED' if changed else 'SAME', text(want), text({p: have[p] for p in have if p in want}), detail)

# D7 burst reader: download each finished shard's two Mac artifacts, ASSERT the flavour each leg swept, collect the
# evidence with docs/phase4/la64-s7/collect_darwin.py, and score every (row, RID) cell against the roster dump.
#   python3 -I d7read.py <kit dir> <tree>
# kit dir holds shards.tsv (shard, projected s, filter) and runs.tsv (shard, run id); writes art/, ev/, flavour.tsv,
# score.tsv. The flavour assert (COORD 20261127T230131Z, Q2): every row invocation in the osx-arm64 log prints
# "target OS darwin (flavor arch arm64)" and the osx-x64 log "(flavor arch amd64)"; one line per row, no other arch.
# A shard that fails it is REFUSED and none of its cells is scored.
import json, os, re, subprocess, sys

kit, tree = sys.argv[1], sys.argv[2]
REPO = 'ritchiecarroll/go2cs'
WANT = {'osx-arm64': 'arm64', 'osx-x64': 'amd64'}
HEADER = re.compile(r'target OS (\S+) \(flavor arch (\S+)\)')

shards = {}
for line in open(os.path.join(kit, 'shards.tsv')):
    k, proj, filt = line.rstrip('\n').split('\t')
    shards[k] = filt.split(';')[0].split(',')
runs = [l.rstrip('\n').split('\t')[:2] for l in open(os.path.join(kit, 'runs.tsv')) if l.strip()]

# Expected per RID from the roster dump (roster_dump.ps1, column 7: "E+D" or "E+D@RID|OTHER=E+D").
expect = {}
for line in open(os.path.join(kit, 'roster.tsv')):
    c = line.rstrip('\n').split('\t')
    cell = c[6]
    if cell in ('-', 'n/a'):
        continue
    m = re.match(r'^(\d+)\+(\d+)(?:@(osx-\w+)\|(osx-\w+)=(\d+)\+(\d+))?$', cell)
    if not m:
        sys.exit(f'{c[0]}: unreadable darwin cell {cell!r}')
    base = (int(m.group(1)), int(m.group(2)))
    e = {'osx-x64': base, 'osx-arm64': base}
    if m.group(3):
        e[m.group(3)] = base
        e[m.group(4)] = (int(m.group(5)), int(m.group(6)))
    expect[c[0]] = e

os.makedirs(os.path.join(kit, 'art'), exist_ok=True)
os.makedirs(os.path.join(kit, 'ev'), exist_ok=True)
flav, score = [], []
for shard, run in runs:
    st = json.loads(subprocess.run(['gh', 'run', 'view', run, '--repo', REPO, '--json', 'status,conclusion'],
                                   capture_output=True, text=True, check=True).stdout)
    if st['status'] != 'completed':
        flav.append([shard, run, '-', 'pending', st['status']])
        continue
    art = os.path.join(kit, 'art', shard)
    if not os.path.isdir(art):
        subprocess.run(['gh', 'run', 'download', run, '--repo', REPO, '-D', art], check=False)
    legs, ok = {}, True
    for rid, arch in WANT.items():
        d = os.path.join(art, f'os-matrix-sweep-shard-darwin-{rid}')
        logs = [f for f in os.listdir(d) if f.startswith('sweep-') and f.endswith('.log')] if os.path.isdir(d) else []
        if len(logs) != 1:
            flav.append([shard, run, rid, 'REFUSED', f'{len(logs)} sweep logs'])
            ok = False
            continue
        heads = [HEADER.search(l) for l in open(os.path.join(d, logs[0]), encoding='utf-8', errors='replace')]
        heads = [(h.group(1), h.group(2)) for h in heads if h]
        bad = [h for h in heads if h != ('darwin', arch)]
        n = len(shards[shard])
        if bad or len(heads) != n:
            flav.append([shard, run, rid, 'REFUSED', f'{len(heads)} header lines for {n} rows; off-flavour {sorted(set(bad))}'])
            ok = False
        else:
            flav.append([shard, run, rid, 'ok', f'{n}/{n} rows at darwin/{arch}'])
        legs[rid] = d
    if not ok:
        continue
    ev = os.path.join(kit, 'ev', f'{shard}.tsv')
    with open(ev, 'w') as f:
        rc = subprocess.run(['python3', '-I', os.path.join(tree, 'docs/phase4/la64-s7/collect_darwin.py'), shard, run,
                             legs['osx-x64'], legs['osx-arm64'], os.path.join(tree, 'docs/ValidatedTestPackages.md')],
                            stdout=f, stderr=subprocess.PIPE, text=True)
    if rc.stderr.strip():
        print(f'{shard}: collector said:\n{rc.stderr.strip()}', file=sys.stderr)
    rows = [l.rstrip('\n').split('\t') for l in open(ev)][1:]
    for r in rows:
        row, rid, matched, disclosed, new, status, wall = r[1], r[2], int(r[4]), r[5], r[7], r[8], r[15]
        e = expect.get(row, {}).get(rid)
        if e is None:
            verdict = 'NO-CELL'
        elif r[16] == 'no-record':
            verdict = 'NO-RECORD'
        elif matched == e[0] and new in ('0', '-'):
            verdict = 'AT'
        elif matched > e[0] and new in ('0', '-'):
            verdict = 'ABOVE'
        else:
            verdict = 'BELOW'
        score.append([shard, row, rid, f'{e[0]}+{e[1]}' if e else '-', str(matched), disclosed, new, status, wall, verdict])

with open(os.path.join(kit, 'flavour.tsv'), 'w') as f:
    f.write('shard\trun\tRID\tflavour\tdetail\n')
    for x in flav:
        f.write('\t'.join(x) + '\n')
with open(os.path.join(kit, 'score.tsv'), 'w') as f:
    f.write('shard\trow\tRID\texpected\tmatched\tdisclosed\tnew\tstatus\twall_s\tverdict\n')
    for x in score:
        f.write('\t'.join(x) + '\n')
for x in flav:
    print('FLAVOUR', *x)
tally = {}
for x in score:
    tally[(x[2], x[9])] = tally.get((x[2], x[9]), 0) + 1
print('TALLY', ' '.join(f'{k[0]}:{k[1]}={v}' for k, v in sorted(tally.items())))
for x in score:
    if x[9] not in ('AT',):
        print('CELL', *x)

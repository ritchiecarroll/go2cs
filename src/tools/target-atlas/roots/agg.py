"""agg.py modules.tsv classes.tsv assign.tsv... : root-grouped list ranked by dependents unblocked if that root alone
were fixed. A module counts only when classes.tsv (classify.py's output, several may be joined with a comma) classes it
converter-defect (a later file overrides an earlier one for the same rank): a module whose failures are all in main or internal packages blocks no dependent.
Columns: dependents unblocked alone (modules whose ONLY root this is), dependents of every module the root touches,
root, distinct errors, modules as rank:name(dependents, * = sole root), first error. stderr: greedy cumulative order."""
import sys, collections
mods = {}
for l in open(sys.argv[1]):
    if l.startswith('#'): continue
    r, m, v, d = l.rstrip('\n').split('\t')[:4]; mods[r] = (m, v, int(d))
roots = collections.defaultdict(set); first = {}; cnt = collections.Counter(); seen = set()
cls = {}
for cf in sys.argv[2].split(','):  # a later file re-measures a rank and overrides the earlier class
    for l in open(cf):
        c = l.rstrip('\n').split('\t')
        if not l.startswith('#') and len(c) > 3: cls[c[0]] = c[3]
defect = {r for r, c in cls.items() if c == 'converter-defect'}
for f in sys.argv[3:]:
    for l in open(f):
        r, rid, n, fl = l.rstrip('\n').split('\t', 3)
        if r not in defect: continue
        seen.add(r); roots[r].add(rid); cnt[rid] += int(n); first.setdefault(rid, fl)
by = collections.defaultdict(list)
for r, s in roots.items():
    for rid in s: by[rid].append(r)
rows = []
for rid, rs in by.items():
    sole = [r for r in rs if roots[r] == {rid}]
    rows.append((sum(mods[r][2] for r in sole), sum(mods[r][2] for r in rs), rid, rs, sole))
rows.sort(key=lambda x: (-x[0], -x[1], x[2]))
for un, tot, rid, rs, sole in rows:
    ms = ', '.join(f"{r}:{mods[r][0].split('/',1)[-1]}({mods[r][2]}{'*' if r in sole else ''})" for r in sorted(rs, key=int))
    print(f"{un}\t{tot}\t{rid}\t{cnt[rid]}\t{ms}\t{first[rid][first[rid].find('CS'):][:160]}")
print('#modules', len(seen), 'with roots:', ' '.join(f"{r}={len(roots[r])}" for r in sorted(seen, key=int)), file=sys.stderr)
# greedy: pick the root that newly unblocks the most dependents, given roots already picked
left = {r: set(s) for r, s in roots.items()}; done = set(); cum = 0; order = []
while True:
    best = None
    for rid in by:
        if rid in done: continue
        gain = sum(mods[r][2] for r in by[rid] if left[r] and left[r] <= done | {rid})
        if gain and (best is None or gain > best[0]): best = (gain, rid)
    if not best: break
    done.add(best[1]); cum += best[0]; order.append((best[1], best[0], cum))
print('#greedy', file=sys.stderr)
for rid, g, c in order: print(f'#  {rid}\t+{g}\t{c}', file=sys.stderr)

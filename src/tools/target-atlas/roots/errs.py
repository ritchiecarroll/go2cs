"""errs.py <build.log>...: distinct C# errors per log, path made relative to the conversion's src/ or pkg/ tree."""
import re, sys, collections
LOC = re.compile(r'(?:^|\s)(\S+?\.cs)\((\d+),\d+\): error (CS\d+): (.*?)(?: \[(\S+)\])?$')
UNL = re.compile(r'^\s*CSC : error (CS\d+): (.*?)(?: \[(\S+)\])?$')
def rel(p):
    m = re.search(r'/out/(?:src|pkg)/(.*)', p or '') or re.search(r'/go2cs-gen/(go2cs\.\w+/.*)', p or '')
    return m.group(1) if m else (p or '')
for log in sys.argv[1:]:
    seen = collections.OrderedDict()
    for line in open(log, encoding='utf-8', errors='replace'):
        line = line.rstrip()
        m = LOC.search(line)
        if m:
            seen.setdefault((rel(m.group(1)), int(m.group(2)), m.group(3)), m.group(4)); continue
        m = UNL.match(line)
        if m:
            seen.setdefault((rel(m.group(3)), 0, m.group(1)), m.group(2))
    print(f'== {log} distinct={len(seen)}')
    for (f, l, c), msg in seen.items():
        print(f'{f}({l}) {c}: {msg[:220]}')

# soak.py CONVERTER WORKERS FIRSTSEED [FAMILIES]   random programs of every generator, new seeds without end: Go, the new converter, and, where the new one is not as Go, the
# published 1.26.11.1 beside it. soak.log has one line a program; soak-alerts.txt only what is right in 1.26.11.1 and not in the new one. A file named soak.stop ends it.
import io, os, re, shutil, subprocess, sys, threading, time
R6 = '$WORK'; os.chdir(R6); MAIN = __name__ == '__main__'; X, W, S0 = (sys.argv[1], int(sys.argv[2]), int(sys.argv[3])) if MAIN else ('go2cs-last.exe', 0, 0)
FAM = {'a': ('amatrix', ['300']), 'b': ('bmatrix', ['70']), 'd': ('dmatrix', ['120']), 'gs': ('gsmatrix', ['60']), 'j': ('jmatrix', ['250']), 'k': ('kmatrix', ['60']), 'm': ('mmatrix', ['70']),
       'o': ('omatrix', ['300']), 'oo': ('o2matrix', ['400']), 'p': ('pmatrix', ['60']), 'r': ('rmatrix', ['150']), 's': ('smatrix', ['60']), 'u': ('umatrix', ['90']), 'v': ('vmatrix', ['30']),
       'cp': ('cpmatrix', ['100']), 'cq': ('cpmatrix', ['100']), 'cr': ('cpmatrix', ['100']), 'cs': ('cpmatrix', ['100']), 'ct': ('cqmatrix', ['100']), 'cu': ('cqmatrix', ['100']), 'cv': ('cqmatrix', ['100']), 'cw': ('cqmatrix', ['100']), 'w': ('wmatrix', ['120']), 'x': ('xmatrix', ['120']), 'y': ('ymatrix', ['60']), 'h': ('hmatrix', ['14', '60'])}
order = [f for f in FAM if not MAIN or len(sys.argv) < 5 or f in sys.argv[4].split(',')]
env = dict(os.environ, GOROOT='$GOROOT', GOTOOLCHAIN='local', PYTHONIOENCODING='utf-8'); env['PATH'] = '$GOROOT\\bin;' + env['PATH']
lock = threading.Lock(); state = {'i': 0}
BASH = 'C:/Program Files/Git/bin/bash.exe'
def say(f, t):
    with lock: io.open(f, 'a', encoding='utf-8', newline='\n').write(time.strftime('%d %H:%M ', time.gmtime()) + t + '\n')
def go(n):
    r = subprocess.run(['$GOROOT/bin/go.exe', 'build', '-o', 'x.exe', '.'], cwd=n, env=env, capture_output=True, text=True, encoding='utf-8', errors='replace')
    if r.returncode: return 'go build: ' + r.stdout[:200] + r.stderr[:300]
    outs = []
    for _ in range(2):
        try: p = subprocess.run([os.path.abspath(n + '/x.exe')], cwd=n, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
        except subprocess.TimeoutExpired: return 'go run: timeout'
        outs.append(p.stdout)
    if outs[0] != outs[1]: return 'go run: two runs differ'
    io.open('out/%s.go.txt' % n, 'wb').write(outs[0].replace(b'\r', b'')); return ''
def conv(n, v):
    exe = X if v == 'new' else 'go2cs-x.exe'
    for f in ('diff', 'err.txt', 'out.txt'):
        p = 'out/%s.%s.%s' % (n, v, f)
        if os.path.exists(p): os.remove(p)
    r = subprocess.run([BASH, 'run3.sh', n, exe, v], capture_output=True, text=True, encoding='utf-8', errors='replace', env=env)
    line = (r.stdout.strip().split('\n') or ['?'])[-1]
    return 'eq' if 'EQUAL TO GO' in line else 'err' if 'did not run' in line else 'diff', line
def sites(n, v):  # Go functions whose C# text has an error: name -> codes
    root = R6 if v == 'new' else '$WORKOLD'; out = {}
    try: errs = io.open('out/%s.%s.err.txt' % (n, v), encoding='utf-8-sig', errors='replace').read()
    except OSError: return None
    srcs = {}
    for m in re.finditer(r'([A-Za-z_]\w*)\.cs\((\d+),\d+\): error (\w+)', errs):
        f, l, c = m.group(1), int(m.group(2)), m.group(3)
        if f not in srcs:
            p = '%s/c-%s/src/example.com/%s/%s.cs' % (root, n, n, f); srcs[f] = io.open(p, encoding='utf-8').read().split('\n') if os.path.exists(p) else []
        name = '?' + f
        for i in range(min(l, len(srcs[f])) - 1, -1, -1):
            h = re.match(r'(?:\[.*?\]\s*)*(?:internal|public|private)\s+static\s+(?:async\s+|unsafe\s+|partial\s+)*.*?([A-Za-z_]\w*)\s*(?:<[^()]*>)?\(', srcs[f][i])
            if h: name = h.group(1); break
        out.setdefault(name, set()).add(c)
    return out
def drop(n, names):  # main.go without these functions and the lines that call them
    p = n + '/main.go'; s = io.open(p, encoding='utf-8').read(); a = s
    for f in names:
        s = re.sub(r'(?ms)^func (?:\([^)]*\) )?%s(?:\[[^\n]*?\])?\(.*?^}\n+' % re.escape(f), '', s); s = re.sub(r'(?m)^\t[^\n]*\b%s\b[^\n]*\n' % re.escape(f), '', s)
    io.open(p, 'w', encoding='utf-8', newline='\n').write(s); return s != a
def badids(n, v):
    try: d = io.open('out/%s.%s.diff' % (n, v), encoding='utf-8', errors='replace').read()
    except OSError: return set()
    return {m.group(1) for m in re.finditer(r'(?m)^[<>] (\S+(?: \d+)?)', d)}
def clean(n):
    assert re.fullmatch(r'q[a-z]+\d+', n)
    for d in (n, 'c-' + n, '../reh7/c-' + n): shutil.rmtree(d, ignore_errors=True)
    for v in ('new', 'old'):
        for f in ('diff', 'err.txt', 'out.txt', 'build.txt', 'conv.log', 'log'):
            p = 'out/%s.%s.%s' % (n, v, f)
            if os.path.exists(p): os.remove(p)
def one(fam, seed):
    g, a = FAM[fam]; n = 'q%s%d' % (fam, seed); t = time.time(); clean(n)
    r = subprocess.run([sys.executable, 'gen_%s.py' % g, n, str(seed)] + a, env=env, capture_output=True, text=True, encoding='utf-8', errors='replace')
    if r.returncode: say('soak.log', '%s generator: %s' % (n, r.stderr[-200:].replace('\n', ' '))); clean(n); return
    e = go(n)
    if e: say('soak.log', '%s %s' % (n, e.replace('\n', ' ')[:260])); clean(n); return
    dropped = []; oldsites = None
    for rnd in range(5):
        st, line = conv(n, 'new')
        if st != 'err': break
        s = sites(n, 'new')
        if oldsites is None: conv(n, 'old'); oldsites = sites(n, 'old') or {}
        if not s: say('soak-alerts.txt', '%s does not convert or build, no site: %s' % (n, line[:160])); return
        for f, c in s.items():
            dropped.append(f + ':' + '+'.join(sorted(c)))
            if f not in oldsites and '?' not in f: say('soak-alerts.txt', '%s %s %s: BUILDS IN 1.26.11.1, not here (old errors in %d functions)' % (n, f, sorted(c), len(oldsites)))
        if not drop(n, [f for f in s if '?' not in f]): say('soak-alerts.txt', '%s cannot drop %s' % (n, dropped[-3:])); return
        e = go(n)
        if e: say('soak.log', '%s after dropping %d: %s' % (n, len(dropped), e[:160].replace('\n', ' '))); return
    k = sum(1 for _ in io.open('out/%s.go.txt' % n, 'rb'))
    if st == 'diff':
        ids = badids(n, 'new'); so, lo = conv(n, 'old'); io_ = badids(n, 'old') if so == 'diff' else set()
        worse = ids if so == 'eq' else (ids - io_ if so == 'diff' else set())
        if worse: say('soak-alerts.txt', '%s RIGHT IN 1.26.11.1, not here: %s' % (n, ' '.join(sorted(worse)[:12])))
        say('soak.log', '%s DIFFERS at %d places (old: %s, %d places), %d lines, dropped %s, %d s' % (n, len(ids), so, len(io_), k, dropped[:6], time.time() - t)); return
    say('soak.log', '%s %s, %d lines, dropped %s, %d s' % (n, st, k, dropped[:8], time.time() - t))
    if st == 'eq': clean(n)
def worker():
    while not os.path.exists('soak.stop'):
        with lock: i = state['i']; state['i'] += 1
        fam = order[i % len(order)]
        try: one(fam, S0 + i // len(order))
        except Exception as e: say('soak.log', '%s%d DRIVER %r' % (fam, S0 + i // len(order), e))
if MAIN: ts = [threading.Thread(target=worker) for _ in range(W)]; [t.start() for t in ts]; [t.join() for t in ts]

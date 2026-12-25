import re, sys
def units(path, name):
    s = open(path, encoding='utf-8').read().replace(name, 'P3LA')
    out = {}
    cur = None; buf = []
    for line in s.split('\n'):
        m = re.match(r'\s*(?:internal|public|private) static void (u\d+)\(\)', line)
        if m:
            if cur: out[cur] = '\n'.join(buf)
            cur = m.group(1); buf = []
        if cur: buf.append(line)
    if cur: out[cur] = '\n'.join(buf)
    return out
if __name__ == '__main__':
    a = units(sys.argv[1], sys.argv[2]); b = units(sys.argv[3], sys.argv[4])
    moved = [u for u in sorted(a) if a[u] != b.get(u)]
    print(len(a), len(b), len(moved))
    open(sys.argv[5], 'w').write('\n'.join(moved) + '\n')
    for u in moved[:int(sys.argv[6]) if len(sys.argv) > 6 else 0]:
        print('---', u); print(a[u]); print('+++'); print(b[u])

import sys, re
src = open(sys.argv[1]).read().split('\n'); cuts = set(sys.argv[2].split(','))
out = []; skip = False
for line in src:
    m = re.match(r'^func (\w+)\(', line)
    if m and m.group(1) in cuts:
        skip = True
    if skip:
        if line == '}':
            skip = False
        continue
    if re.match(r'^\t(\w+)\(\)$', line) and line.strip()[:-2] in cuts:
        continue
    out.append(line)
if '\t"strings"' in src: out.append('var _, _ = io.EOF, strings.NewReader')
print('\n'.join(out))

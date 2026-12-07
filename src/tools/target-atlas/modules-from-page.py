"""Write the module list (rank, module, version, dependents) the atlas page publishes, as TSV, for measure.sh
and scan.go. The page's rows are themselves generated from the shape-of-go graph snapshot it names; this reads
them back so the measured and predicted arms run on exactly the published versions.

The page lowercases module paths, and the module proxy refuses a path whose case differs from the module's own
(github.com/burntsushi/toml is not github.com/BurntSushi/toml), so the spelling comes from the snapshot's
search.json. That file can hold one path in two casings as two separate nodes (github.com/Sirupsen/logrus with 365
dependents beside github.com/sirupsen/logrus with 96,502), so a row takes the casing whose dependents count equals
the page's. A row with no such entry keeps the page's spelling and is reported on stderr.
usage: python3 -I modules-from-page.py docs/TargetAtlas.html [search.json] > modules.tsv"""
import json, re, sys
html = open(sys.argv[1], encoding="utf-8").read()
spelling = {}
if len(sys.argv) > 2:
    for path, _, dependents in json.load(open(sys.argv[2], encoding="utf-8")):
        spelling[(path.lower(), dependents)] = path
print("#rank\tmodule\tversion\tdependents")
for row in re.findall(r'<tr data-tier="[A-D]" data-mod=".*?</tr>', html, re.S):
    mod = re.search(r'data-mod="([^"]+)"', row).group(1)
    rank = re.search(r'class="num rank">(\d+)<', row).group(1)
    ver = re.search(r'<div class="ver">([^ <]+)', row).group(1)
    deps = re.search(r'</div></td><td class="num">([\d,]+)</td>', row).group(1).replace(",", "")
    if spelling:
        cased = spelling.get((mod.lower(), int(deps)))
        if cased is None:
            print(f"rank {rank} {mod}: no search.json entry with {deps} dependents; page spelling kept", file=sys.stderr)
        else:
            mod = cased
    print(f"{rank}\t{mod}\t{ver}\t{deps}")

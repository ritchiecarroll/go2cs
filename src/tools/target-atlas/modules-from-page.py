"""Write the module list (rank, module, version, dependents) the atlas page publishes, as TSV, for measure.sh
and scan.go. The page's rows are themselves generated from the shape-of-go graph snapshot it names; this reads
them back so the measured and predicted arms run on exactly the published versions.
usage: python3 -I modules-from-page.py docs/TargetAtlas.html > modules.tsv"""
import re, sys
html = open(sys.argv[1], encoding="utf-8").read()
print("#rank\tmodule\tversion\tdependents")
for row in re.findall(r'<tr data-tier="[A-D]" data-mod=".*?</tr>', html, re.S):
    mod = re.search(r'data-mod="([^"]+)"', row).group(1)
    rank = re.search(r'class="num rank">(\d+)<', row).group(1)
    ver = re.search(r'<div class="ver">([^ <]+)', row).group(1)
    deps = re.search(r'</div></td><td class="num">([\d,]+)</td>', row).group(1).replace(",", "")
    print(f"{rank}\t{mod}\t{ver}\t{deps}")

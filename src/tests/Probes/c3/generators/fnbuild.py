#!/usr/bin/env python3
"""fnbuild.py <generator> <from> <to>: fnfuzz.py, fnone.py or fngen.py for each seed, without the lines that Go refuses.

The generators write calls that Go may not allow, since a method set can lack the method. Each such line ends with its
key (//key); this script builds the program, collects the keys of the refused lines and writes it again without them."""
import os, re, subprocess, sys, tempfile

here = os.path.dirname(os.path.abspath(__file__))
generator, first, last = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
out = os.environ.setdefault("OUT", "out")

for seed in range(first, last + 1):
    name = os.path.splitext(generator)[0][:3] + str(seed)
    keys = os.path.join(tempfile.gettempdir(), name + ".keys")
    open(keys, "w").close()

    for _ in range(4):
        subprocess.run([sys.executable, os.path.join(here, generator), str(seed), name, keys], check=True)
        folder = os.path.join(out, name)
        built = subprocess.run(["go", "build", "-gcflags=-e", "-o", os.devnull, "."], cwd=folder, capture_output=True, text=True)

        if built.returncode == 0:
            break

        source = open(os.path.join(folder, "main.go")).read().split("\n")
        with open(keys, "a") as file:
            for line in sorted({int(number) for number in re.findall(r"^\./main\.go:(\d+)", built.stderr, re.M)}):
                file.write((re.findall(r"//(\w+)$", source[line - 1]) or [""])[0] + "\n")
    else:
        print(name, "does not build", built.stderr.split("\n")[1])

    os.remove(keys)

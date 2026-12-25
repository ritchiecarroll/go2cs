#!/usr/bin/env python3
"""compare.py COMMANDS GO CS.dll [OUT] : runs each line of COMMANDS (helm.txt, kubectl.txt) with the Go program GO and
with the C# one, and compares the exit code, both outputs and the files each wrote below tmp/. No cluster is needed.

The two programs are the same main package, one built by go build and one by dotnet build from the converted code. What
differs is left in OUT (default: a new temporary folder), NUMBER.go.* beside NUMBER.cs.*. The exit code is the number of
lines that differ.
"""
import hashlib, os, pathlib, shlex, shutil, subprocess, sys, tempfile, time

here = pathlib.Path(__file__).resolve().parent
commands, go, cs = sys.argv[1], os.path.abspath(sys.argv[2]), os.path.abspath(sys.argv[3])
out = pathlib.Path(sys.argv[4] if len(sys.argv) > 4 else tempfile.mkdtemp())
work = pathlib.Path(tempfile.mkdtemp())
for d in ("chart", "k"):
    shutil.copytree(here / d, work / d)
tmp, keep = work / "tmp", work / "keep"
keep.mkdir()
env = dict(os.environ, KUBECONFIG="k/cfg", HELM_CACHE_HOME="tmp/hc", HELM_CONFIG_HOME="tmp/hf", HELM_DATA_HOME="tmp/hd", NO_PROXY="*", no_proxy="*")


def run(program, args):
    shutil.rmtree(tmp, ignore_errors=True)
    shutil.copytree(keep, tmp)
    r = subprocess.run(program + args, cwd=work, env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=300)
    files = [f"{hashlib.sha256(p.read_bytes()).hexdigest()} {p.relative_to(tmp)}\n" for p in sorted(tmp.rglob("*"))
             if p.is_file() and p.suffix != ".tgz"]  # a packed chart holds the time it was made
    return r.stdout + f"exit {r.returncode}\n".encode() + "".join(files).encode(), r.stderr


out.mkdir(parents=True, exist_ok=True)
lines = [l for l in open(here / commands) if l.strip()]
differ = 0
for n, line in enumerate(lines, 1):
    args = shlex.split(line)
    a = run([go], args)
    if args[0] == "package":  # the next lines read the chart that Go packed
        for p in tmp.glob("*.tgz"):
            shutil.copy(p, keep)
    start = time.monotonic()
    b = run(["dotnet", cs], args)
    ms = int((time.monotonic() - start) * 1000)
    what = " ".join(k for k, x, y in (("output", a[0], b[0]), ("stderr", a[1], b[1])) if x != y)
    if what:
        differ += 1
        for tag, r in (("go", a), ("cs", b)):
            (out / f"{n}.{tag}.out").write_bytes(r[0])
            (out / f"{n}.{tag}.err").write_bytes(r[1])
    print(f"{n} {'DIFF ' + what if what else 'EQUAL'} {ms}ms :: {line.strip()}", flush=True)
print(f"{len(lines) - differ} of {len(lines)} equal; what differs is in {out}")
sys.exit(min(differ, 100))

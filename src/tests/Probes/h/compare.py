#!/usr/bin/env python3
"""Runs every program below this folder with Go and with go2cs, one after the other, and compares the output.

    python compare.py --go2cs <converter> --out <empty work folder> [--configuration Release] [name ...]

The converter is one built from this repository (src/go2cs); the programs are built against this checkout's
src/core, or with --packages <version> [--feed <folder>] against the go.* packages of that version. A program's folder is its name; no name means all of them. The exit code is the number of programs
that differ or do not get as far as an output. Programs in WINDOWS are left out on other systems.
"""
import argparse, os, re, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
SRC = os.path.normpath(os.path.join(HERE, "..", "..", ".."))
WINDOWS = ("windows-",)


def main_package(root):
    """The one folder below root that holds package main."""
    for folder, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d != "vendor"]
        for name in files:
            if name.endswith(".go") and not name.endswith("_test.go"):
                with open(os.path.join(folder, name), encoding="utf-8") as f:
                    if re.search(r"^package main\b", f.read(), re.M):
                        return folder
    raise SystemExit("no package main below " + root)


def run(command, cwd, seconds, env=None):
    try:
        p = subprocess.run(command, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                           stderr=subprocess.STDOUT, timeout=seconds)
        return p.returncode, p.stdout.decode("utf-8", "replace").replace("\r\n", "\n")
    except subprocess.TimeoutExpired:
        return -1, "no end after %d s\n" % seconds


def compare(name, args):
    source, work = os.path.join(HERE, name), os.path.join(args.out, name)
    os.makedirs(work, exist_ok=True)
    package, exe = main_package(source), ".exe" if os.name == "nt" else ""
    env = dict(os.environ, GOFLAGS="")
    env.pop("GO2CSPATH", None)

    go = os.path.join(work, "go" + exe)
    rc, text = run(["go", "build", "-o", go, "."], package, 300, env)
    if rc:
        return "GO DOES NOT BUILD", text
    want = run([go], work, 60)

    tree = os.path.join(work, "cs")
    how = ["-recurse", "-go2cspath", SRC]
    if args.packages:
        how, env["GoStdLibVersion"] = ["-recurse=nuget", "-nuget-map", "off"], args.packages
    rc, text = run([args.go2cs, *how, package, tree], HERE, 1800, env)
    if rc:
        return "NOT CONVERTED", text
    if args.feed:
        with open(os.path.join(tree, "nuget.config"), "w", encoding="utf-8") as f:
            f.write('<configuration><packageSources><clear /><add key="feed" value="%s" /><add key="nuget.org" '
                    'value="https://api.nuget.org/v3/index.json" /></packageSources></configuration>' % args.feed)

    projects = []
    for folder, _, files in os.walk(os.path.join(tree, "src")):
        for f in files:
            if f.endswith(".csproj"):
                with open(os.path.join(folder, f), encoding="utf-8") as p:
                    text = p.read()
                    if "<OutputType>Exe" in text:
                        name = re.search("<AssemblyName>([^<]*)<", text)
                        projects.append((os.path.join(folder, f), name.group(1) if name else f[:-len(".csproj")]))
    if len(projects) != 1:
        return "NO PROGRAM", "%d executable projects" % len(projects)

    rc, text = run(["dotnet", "build", projects[0][0], "-c", args.configuration, "--nologo", "-o", os.path.join(work, "bin")],
                   work, 1800, env)
    if rc:
        return "DOES NOT BUILD", "\n".join(sorted({l.split(" [")[0] for l in text.splitlines() if ": error " in l}))

    program = os.path.join(work, "bin", projects[0][1] + exe)
    got = run([program], work, 120)
    if got == want:
        return "equal", ""
    return "DIFFERS", "Go, exit code %d:\n%s\nC#, exit code %d:\n%s" % (*want, *got)


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--go2cs", required=True)
    p.add_argument("--out", required=True)
    p.add_argument("--configuration", default="Debug")
    p.add_argument("--packages", metavar="VERSION")
    p.add_argument("--feed")
    p.add_argument("names", nargs="*")
    args = p.parse_args()
    args.go2cs, args.out = os.path.abspath(args.go2cs), os.path.abspath(args.out)
    names = args.names or sorted(n for n in os.listdir(HERE) if os.path.isfile(os.path.join(HERE, n, "go.mod")))
    bad = 0
    for name in names:
        if os.name != "nt" and name.startswith(WINDOWS):
            print("left out %s (Windows only)" % name)
            continue
        start = time.time()
        verdict, text = compare(name, args)
        print("%-18s %s (%d s)" % (verdict, name, time.time() - start), flush=True)
        if verdict != "equal":
            bad += 1
            with open(os.path.join(args.out, name + ".txt"), "w", encoding="utf-8") as f:
                f.write(verdict + "\n" + text)
    print("%d of %d not equal" % (bad, len(names)))
    return min(bad, 250)


if __name__ == "__main__":
    sys.exit(main())

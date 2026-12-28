#!/usr/bin/env python3
"""read.py <converter> <tree or release> <work> [--name PART] : the constraint table, converted, built, run and compared with go run.

  <converter>        the go2cs program to read
  <tree or release>  a checkout, whose src is referenced, or a released version such as 1.26.12.1, whose packages are used
  <work>             a scratch folder; a second start with the same arguments carries on where the first stopped
  --name PART        only the programs whose name has PART in it

Writes <work>/reading.txt, one line per program: its name and SAME, REFUSED:<code>, NOBUILD:<code>, DIFF, EXIT<status> or HANG. Then
it names every program that reads worse than in last-reading.txt beside this script, and ends with status 1 if there is one. Needs
go and dotnet on PATH, and about 5 GB free.
"""
import concurrent.futures as cf
import glob
import os
import re
import shutil
import subprocess
import sys
import time

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
sys.dont_write_bytecode = True
import table  # noqa: E402

BATCH = 40
# A silent difference is worse than a stop with a name, and that worse than nothing only beside SAME.
RANK = {"SAME": 0, "REFUSED": 1, "NOBUILD": 2, "EXIT": 3, "HANG": 3, "DIFF": 4}


def rank(state):
    return RANK[re.match("[A-Z]+", state)[0]]


def main():
    args = sys.argv[1:]
    part = ""
    if "--name" in args:
        at = args.index("--name")
        part = args[at + 1]
        del args[at:at + 2]
    if len(args) != 3:
        sys.exit(__doc__)

    converter, source, work = os.path.abspath(args[0]), args[1], os.path.abspath(args[2])
    released = re.fullmatch(r"\d+\.\d+\.\d+\.\d+", source) is not None
    env = dict(os.environ, GOTOOLCHAIN="local", DOTNET_CLI_TELEMETRY_OPTOUT="1", DOTNET_NOLOGO="1")
    env.pop("go2csPath", None)
    env.pop("GO2CS_MN", None)
    if released:
        env["GoStdLibVersion"] = source
        convert = [converter, "-recurse=nuget"]
    else:
        source = os.path.abspath(source)
        env["go2csPath"] = source + "/src/"
        convert = [converter, "-recurse=module", "-go2cspath", source + "/src"]

    programs = {table.name_of(c): table.program(c) for c in table.covering()}
    names = [n for n in programs if part in n]
    os.makedirs(work, exist_ok=True)
    path = f"{work}/reading.txt"
    reading = dict(line.split() for line in open(path)) if os.path.exists(path) else {}
    started = time.time()

    def gorun(name):
        folder = f"{work}/go/{name}"
        for file, text in programs[name].items():
            os.makedirs(os.path.dirname(f"{folder}/{file}"), exist_ok=True)
            with open(f"{folder}/{file}", "w") as f:
                f.write(text)
        r = subprocess.run(["go", "run", "."], cwd=folder, env=env, stdin=subprocess.DEVNULL, capture_output=True)
        if r.returncode:
            sys.exit(f"{name} is not a Go program that runs:\n{r.stderr.decode()}")
        return name, r.stdout

    def go2cs(name):
        out = f"{work}/cs/{name}"
        shutil.rmtree(out, ignore_errors=True)
        r = subprocess.run(convert + [f"{work}/go/{name}", out], cwd=f"{work}/go/{name}", env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=300)
        project = glob.glob(f"{out}/src/{name}/*.csproj")
        codes = sorted(set(re.findall(r"error (GO2CS\d+)", r.stdout.decode(errors="replace"))))
        return name, project[0] if r.returncode == 0 and project else None, "REFUSED:" + (",".join(codes) or str(r.returncode))

    def csrun(name):
        # os.walk and not glob: a program over packages is built below .artifacts, which ** passes over.
        built = [f"{at}/{name}.runtimeconfig.json" for at, _, files in os.walk(f"{work}/cs/{name}") if f"{name}.runtimeconfig.json" in files and "/obj/" not in at]
        if not built:
            return name, None
        try:
            r = subprocess.run(["dotnet", built[0].replace(".runtimeconfig.json", ".dll")], env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=60)
        except subprocess.TimeoutExpired:
            return name, "HANG"
        return name, f"EXIT{r.returncode}" if r.returncode else "SAME" if r.stdout == expected[name] else "DIFF"

    def build(projects):
        items = "".join(f'<P Include="{p}"/>' for p in projects)
        step = '<Target Name="%s"><MSBuild Projects="@(P)" Targets="%s" BuildInParallel="true" ContinueOnError="true"/></Target>'
        with open(f"{work}/batch.proj", "w") as f:
            f.write(f"<Project><ItemGroup>{items}</ItemGroup>{step % ('Restores', 'Restore')}{step % ('Builds', 'Build')}</Project>")
        text = ""
        for target in ("Restores", "Builds"):
            text += subprocess.run(["dotnet", "msbuild", f"{work}/batch.proj", "-t:" + target, "-m:3", "-v:q", "-nologo", "-nodeReuse:false", "-clp:ErrorsOnly",
                                    "-p:Configuration=Release"], env=env, stdin=subprocess.DEVNULL, capture_output=True).stdout.decode(errors="replace")
        return text

    owed = [n for n in names if n not in reading]
    for i in range(0, len(owed), BATCH):
        batch = owed[i:i + BATCH]
        with cf.ThreadPoolExecutor(4) as pool:
            expected = dict(pool.map(gorun, batch))
            converted = {name: (project, state) for name, project, state in pool.map(go2cs, batch)}
        errors = build([project for project, _ in converted.values() if project])
        with cf.ThreadPoolExecutor(3) as pool:
            ran = dict(pool.map(csrun, [n for n in batch if converted[n][0]]))
        with open(path, "a") as f:
            for name in batch:
                state = ran.get(name) if converted[name][0] else converted[name][1]
                if state is None:
                    codes = sorted({c for line in errors.splitlines() if f"/{name}/" in line for c in re.findall(r"error ([A-Z]+\d+)", line)})
                    state = "NOBUILD:" + (",".join(codes[:3]) or "?")
                reading[name] = state
                f.write(f"{name} {state}\n")
                shutil.rmtree(f"{work}/cs/{name}", ignore_errors=True)
        print(time.strftime("%T"), i + len(batch), "of", len(owed), f"{time.time() - started:.0f}s", flush=True)

    counts = {}
    for name in names:
        counts[reading[name]] = counts.get(reading[name], 0) + 1
    for state in sorted(counts, key=lambda s: (rank(s), s)):
        print(f"{counts[state]:5} {state}")

    last = f"{here}/last-reading.txt"
    before = dict(line.split() for line in open(last)) if os.path.exists(last) else {}
    worse = [n for n in names if n in before and rank(reading[n]) > rank(before[n])]
    better = [n for n in names if n in before and rank(reading[n]) < rank(before[n])]
    print(f"beside last-reading.txt: {len(better)} better, {len(worse)} worse, {sum(n not in before for n in names)} new")
    for name in worse:
        print("WORSE", name, before[name], "->", reading[name])
    sys.exit(1 if worse else 0)


if __name__ == "__main__":
    main()

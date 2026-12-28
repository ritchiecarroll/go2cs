#!/usr/bin/env python3
"""run.py: convert, build and run programs beside Go, and compare what they print.

    run.py --converter <go2cs> --tree <repository> [options] <folder>...
    run.py --converter <go2cs> --packages <version> [options] <folder>...

A folder holds one module with a go.mod. --tree takes the library from <repository>/src, --packages from the NuGet
packages of that version (NUGET_PACKAGES and a NuGet.Config as for any project). Needs go, dotnet and python 3.9 on the
path. Go runs first, so no reference output is kept. One line for each program:

    <name> <scheduler off> <scheduler on> [first difference or error]

SAME: the same output, errors and exit code. ERRTEXT: only the error output differs. DIFF: the output differs.
EXIT a/b: exit code a for Go's b. NOBUILD, REFUSED (by the converter), HANG, GOFAILS.
"""
import argparse, concurrent.futures, glob, os, re, shutil, subprocess, sys

parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
parser.add_argument("--converter", required=True)
where = parser.add_mutually_exclusive_group(required=True)
where.add_argument("--tree")
where.add_argument("--packages")
parser.add_argument("--out", default="out", help="folder for the converted programs, emptied for each program")
parser.add_argument("--jobs", type=int, default=2)
parser.add_argument("--batch", type=int, default=40, help="programs that one MSBuild call builds")
parser.add_argument("--seconds", type=int, default=60, help="time limit of one run")
parser.add_argument("--known", help="known.txt: print only the programs whose result is not the one listed there")
parser.add_argument("--save", help="folder for the outputs: go/<name>.out and cs/<name>.out, the scheduler off")
parser.add_argument("folders", nargs="+")
options = parser.parse_args()

out = os.path.abspath(options.out)
converter = os.path.abspath(options.converter)
environment = dict(os.environ, GOTOOLCHAIN="local", DOTNET_CLI_TELEMETRY_OPTOUT="1", DOTNET_NOLOGO="1")
goos, goarch = (subprocess.check_output(["go", "env", name], text=True).strip() for name in ("GOOS", "GOARCH"))
environment.update(GoTargetOS=goos, GoTargetArch=goarch)

if options.tree:
    source = os.path.join(os.path.abspath(options.tree), "src")
    environment["go2csPath"] = source + os.sep
else:
    environment.pop("go2csPath", None)
    environment["GoStdLibVersion"] = options.packages


def execute(command, folder, seconds, extra=None):
    """The exit code, output and error output of a command; None for the code where it ran out of time."""
    try:
        done = subprocess.run(command, cwd=folder, env=dict(environment, **(extra or {})), stdin=subprocess.DEVNULL,
                              stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=seconds)
    except subprocess.TimeoutExpired:
        return None, "", ""
    return done.returncode, done.stdout.decode(errors="replace"), done.stderr.decode(errors="replace")


class Program:
    def __init__(self, folder):
        self.folder, self.name = os.path.abspath(folder), os.path.basename(os.path.abspath(folder))
        self.module = re.search(r"^module\s+(\S+)", open(os.path.join(folder, "go.mod")).read(), re.M)[1]
        self.target, self.results, self.note, self.project = os.path.join(out, self.name), ["-", "-"], "", None

    def plain(self, text):
        """Without what no two runs share: the folder in a stack trace, and the offset behind a line."""
        return re.sub(r" \+0x[0-9a-f]+", "", text.replace(self.folder + os.sep, self.module + "/"))

    def prepare(self):
        shutil.rmtree(self.target, ignore_errors=True)
        os.makedirs(self.target)
        binary = os.path.join(self.target, "go.bin")
        code, _, errors = execute(["go", "build", "-o", binary, "."], self.folder, 600)

        if code != 0:
            self.results, self.note = ["GOFAILS"] * 2, errors
            return

        self.go = execute([binary], self.folder, options.seconds)
        os.remove(binary)

        if self.go[0] is None:
            self.results = ["GOFAILS"] * 2
            return

        foreign = "require" in open(os.path.join(self.folder, "go.mod")).read()
        mode = ["-recurse=nuget"] if options.packages else ["-recurse" if foreign else "-recurse=module", "-go2cspath", source]
        code, text, errors = execute([converter, *mode, self.folder, os.path.join(self.target, "cs")], self.folder, 900)
        projects = glob.glob(os.path.join(self.target, "cs", "src", *self.module.split("/"), "*.csproj"))

        if code != 0 or not projects:
            self.results, self.note = ["REFUSED"] * 2, errors + text
            return

        self.project = projects[0]

    def compare(self, on):
        wanted = os.path.splitext(os.path.basename(self.project))[0] + ".runtimeconfig.json"
        settings = [os.path.join(folder, wanted) for folder, _, files in os.walk(os.path.join(self.target, "cs"))
                    if wanted in files and f"{os.sep}obj{os.sep}" not in folder + os.sep]

        if not settings:
            self.results[on] = "NOBUILD"
            return

        assembly = settings[0][:-len(".runtimeconfig.json")] + ".dll"
        code, text, errors = execute(["dotnet", assembly], self.folder, options.seconds, {"GO2CS_MN": "1"} if on else None)
        if options.save and not on:
            for side, printed in (("go", self.go[1]), ("cs", text)):
                os.makedirs(os.path.join(options.save, side), exist_ok=True)
                with open(os.path.join(options.save, side, self.name + ".out"), "w", encoding="utf-8") as file:
                    file.write(printed)

        expected = [self.plain(value) for value in self.go[1:]]
        actual = [self.plain(value) for value in (text, errors)]

        if code is None:
            self.results[on] = "HANG"
        elif code != self.go[0]:
            self.results[on] = f"EXIT{code}/{self.go[0]}"
        else:
            self.results[on] = "DIFF" if expected[0] != actual[0] else "ERRTEXT" if expected[1] != actual[1] else "SAME"

        if self.results[on] not in ("SAME", "HANG") and not self.note:
            if self.results[on].startswith("EXIT") and errors:
                self.note = errors.splitlines()[0]
                return

            for wanted, got in zip(expected, actual):
                pairs = zip(wanted.splitlines() + [""] * 9999, got.splitlines() + [""])
                self.note = next((f"Go: {a} | C#: {b}" for a, b in pairs if a != b), "")
                if self.note:
                    break


known = {}

if options.known:
    for line in open(options.known, encoding="utf-8"):
        if line.strip() and not line.startswith("#"):
            known[line.split()[0]] = line.split()[1:3]

programs = [Program(folder) for folder in options.folders if os.path.exists(os.path.join(folder, "go.mod"))]
different = 0

for start in range(0, len(programs), options.batch):
    batch = programs[start:start + options.batch]

    with concurrent.futures.ThreadPoolExecutor(options.jobs) as pool:
        list(pool.map(Program.prepare, batch))

    ready = [program for program in batch if program.project]

    if ready:
        build = os.path.join(out, "build.proj")
        items = "".join(f'<Program Include="{program.project}" />' for program in ready)
        call = '<MSBuild Projects="@(Program)" Targets="{0}" BuildInParallel="true" ContinueOnError="true" />'
        with open(build, "w", encoding="utf-8") as file:
            file.write(f'<Project><ItemGroup>{items}</ItemGroup><Target Name="R">{call.format("Restore")}</Target>'
                       f'<Target Name="B">{call.format("Build")}</Target></Project>')

        log = ""
        for target in "RB":
            log += execute(["dotnet", "msbuild", build, "-t:" + target, f"-m:{options.jobs}", "-v:q", "-nologo", "-nodeReuse:false",
                            "-clp:ErrorsOnly", "-p:Configuration=Release"], out, 7200)[1]

        for program in ready:
            mine = [line for line in log.splitlines() if ": error " in line and program.target + os.sep in line]
            program.note = re.sub(r" \[.*", "", mine[0].split(": error ")[1]) if mine else ""

        with concurrent.futures.ThreadPoolExecutor(options.jobs) as pool:
            for on in (0, 1):
                list(pool.map(lambda program: program.compare(on), ready))

    for program in batch:
        expected = known.get(program.name, ["SAME", "SAME"])
        program.note = re.sub(r"\x1b\[[0-9;]*m|WARNING: Package license[^\n]*", "", program.note)
        note = " ".join(program.note.replace(program.folder, "").replace(out, "").split())[:200]

        if not options.known or program.results != expected:
            print(program.name, *program.results, "" if program.results == ["SAME", "SAME"] else note, flush=True)
            different += program.results != expected

        for folder in glob.glob(os.path.join(program.target, "**", "bin"), recursive=True) + glob.glob(os.path.join(program.target, "**", "obj"), recursive=True):
            shutil.rmtree(folder, ignore_errors=True)
        shutil.rmtree(os.path.join(program.target, "cs", ".artifacts"), ignore_errors=True)

print(f"# {len(programs)} programs, {different} not as expected", file=sys.stderr)

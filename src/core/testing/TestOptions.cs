// TestOptions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Runtime.InteropServices;
using System.Text;
using System.Text.Json;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;
using System.Xml.Linq;
using go.golib;

// go2cs HAND-OWNED (whole file) — part of the Phase-4 test host, a structural replacement for Go's
// testing package rather than a conversion of it (the rationale and the measured clobber are in
// testing.cs). No converted source emits at this path, so this marker declares ownership rather than
// resolving a collision; the mechanical guards are the -stdlib skip list (isNonConvertedStdLibPackage)
// and testConversion.go's -tests refusal (requireConvertibleTestTarget).
[module: go.GoManualConversion]

namespace go.testing_runtime;
/// <summary>
/// The <c>go test</c> command line, parsed — the flags this host understands, with Go's defaults.
/// </summary>
/// <remarks>
/// <para>
/// The flag names, their meanings and their defaults track <c>go test</c> deliberately, because the
/// Phase-4 comparison runs the SAME arguments against both sides. A flag that means something
/// slightly different here would make the two runs incomparable without any error being reported —
/// the run would simply be answering a different question.
/// </para>
/// <para>
/// <c>-run</c> is compiled to a regex ARRAY, one element per <c>/</c>-separated segment, because
/// Go's filter matches subtest paths segment by segment rather than the joined name.
/// <c>ParseDuration</c> accepts Go's duration syntax (<c>2m</c>, <c>500ms</c>, <c>1h30m</c>) rather
/// than .NET's, for the same reason.
/// </para>
/// </remarks>
internal sealed partial class TestOptions
{
    public bool Json { get; private set; }
    public bool Verbose { get; private set; }
    public bool Short { get; private set; }
    public int Count { get; private set; } = 1;
    // Go's -test.parallel default, runtime.GOMAXPROCS(0) when the flag is registered: a GOMAXPROCS in the
    // environment caps the parallel tests as it does under go test, and DOTNET_PROCESSOR_COUNT does not.
    public int Parallel { get; private set; } = (int)go.runtime_package.GOMAXPROCS(0);
    public int? ShuffleSeed { get; private set; }
    public TimeSpan Timeout { get; private set; } = TimeSpan.FromMinutes(10.0D);

    /// <summary>The defaults Go's testing.Init gives its flags: this host's own, but no timeout.</summary>
    internal static TestOptions GoDefaults() => new() { Timeout = TimeSpan.Zero };
    public string? ResultFile { get; private set; }
    public string? JUnitFile { get; private set; }

    /// <summary>Go 1.26's <c>-test.artifacts</c>: keep each test's ArtifactDir under the output directory.</summary>
    public bool Artifacts { get; private set; }

    /// <summary>Go's <c>-test.fullpath</c>: a log record's call site names the whole file, not its base name.</summary>
    public bool FullPath { get; private set; }

    /// <summary>Go's <c>-test.outputdir</c>: where profiles and, with <see cref="Artifacts"/>, artifacts go.</summary>
    public string? OutputDir { get; private set; }

    /// <summary>
    /// Go's <c>-test.testlogfile</c>: the test action log for cmd/go, written by M.Run through
    /// <see cref="TestLogBridge"/>. Not under <see cref="OutputDir"/>: Go's own note is "Not using toOutputDir".
    /// </summary>
    public string? TestLogFile { get; private set; }

    /// <summary>Environment variable the pipeline passes the result-file path in.</summary>
    public const string ResultFileEnvironmentVariable = "GO2CS_TEST_RESULT";

    /// <summary>Environment variable the pipeline passes the JUnit-file path in.</summary>
    public const string JUnitFileEnvironmentVariable = "GO2CS_TEST_JUNIT";

    /// <summary>
    /// The per-test deadline (DESIGN-object-lifetime-disclosure.md OQ-L3(b)): a top-level test still running
    /// this long after it started RUNNING is reported failed and abandoned, and the run goes on
    /// (<see cref="TestRunner.WaitBounded(TestExecution, Task)"/>). <see cref="TimeSpan.Zero"/>, the default, is no deadline.
    /// </summary>
    /// <remarks>
    /// Go's test binary has no such bound: a hung test holds it until <c>-timeout</c> panics the whole binary.
    /// That is why the deadline is the pipeline's setting, carried in the environment like the result file,
    /// and never a <c>-test.*</c> flag on the converted program's argv; the Go side of the comparison is
    /// unbounded.
    /// </remarks>
    public TimeSpan TestDeadline { get; private set; } = TimeSpan.Zero;

    /// <summary>Environment variable the pipeline passes the per-test deadline in, as a Go duration ("15m0s"); "0" is none.</summary>
    public const string TestDeadlineEnvironmentVariable = "GO2CS_TEST_DEADLINE";

    /// <summary>
    /// The three settings <see cref="Parse"/> takes from the environment, which no child this run starts
    /// may inherit. TestHost.Run clears them from the converted environment as well.
    /// </summary>
    public static readonly string[] PipelineEnvironmentVariables =
        [ResultFileEnvironmentVariable, JUnitFileEnvironmentVariable, TestDeadlineEnvironmentVariable];

    // Reads an environment variable and removes it from the CLR environment, which is what this host and a
    // CLR child read. A CONVERTED child reads syscall.envs, cleared by TestHost.Run after the parse.
    private static string? TakeEnvironmentVariable(string name)
    {
        string? value = Environment.GetEnvironmentVariable(name);

        if (value is not null)
            Environment.SetEnvironmentVariable(name, null);

        return string.IsNullOrWhiteSpace(value) ? null : value;
    }
    private Regex[]? Filters { get; set; }

    // -skip is -run's inverse and MUST compile identically: same `/` split, same per-segment regexes.
    // Go documents it as "run only those tests that do NOT match", "like for -run". If the two sides
    // compiled it differently the converted host would withdraw a different set than the `go test`
    // oracle handed the same string -- two runs answering different questions with nothing failing.
    private Regex[]? SkipFilters { get; set; }

    // The RAW text of -run and -shuffle, kept beside the compiled forms because TestFlagBridge
    // republishes this run's command line to the converted flag package and a converted test READS
    // it back: os/exec's TestMain gates on flag.Lookup("test.run").Value.String() being empty. A
    // Regex[] cannot answer that question — Regex.ToString() would report the first SEGMENT of a
    // `/`-split pattern — so the value the host was given is what gets carried.
    public string RunPattern { get; private set; } = "";
    public string SkipPattern { get; private set; } = "";
    public string ShuffleValue { get; private set; } = "off";

    /// <summary>
    /// The raw <c>-test.list</c> pattern, or empty when the flag is absent. Non-empty means LIST and exit:
    /// Go's M.Run prints the matching names and returns 0 without running a test (see
    /// <see cref="TestRunner.ListTests"/>). Kept raw for the reason -run is: TestFlagBridge republishes it.
    /// </summary>
    public string ListPattern { get; private set; } = "";

    /// <summary>
    /// The first flag name this host does not define, undashed, or <c>null</c> when the parse met
    /// none. Its verdict is deferred rather than decided here — see <see cref="Parse"/>.
    /// </summary>
    public string? UnrecognizedFlag { get; private set; }

    // The unprefixed flag names this parse read as flags (never a flag's value, and nothing after the flags end):
    // TestFlagBridge defines a bare spelling on flag.CommandLine only when it is here, as Go's testing defines
    // none.
    public IReadOnlySet<string> BareSpellings => m_bareSpellings;

    private readonly HashSet<string> m_bareSpellings = new(StringComparer.Ordinal);

    /// <summary>
    /// Go's <c>-test.*</c> flags that this host DEFINES but that <see cref="Parse"/> does not act on,
    /// each with whether it takes a value.
    /// </summary>
    /// <remarks>
    /// <see cref="TestFlagBridge.Register"/> defines them on the converted <c>flag.CommandLine</c>, flag
    /// for flag with Go's <c>testing.Init</c>, <c>initBenchmarkFlags</c> and <c>initFuzzFlags</c>, so
    /// <c>flag.Parse()</c> records each value exactly as before. What the host's own parse needs is
    /// only the ARITY, to step past one and keep reading. Go's binary never stops here, because its one
    /// flag set defines them all. Stopping at one lost every host flag after it: testing's
    /// <c>runTest</c> re-execs the binary as <c>-test.run=^X$ -test.bench=X -test.v ...</c>, the
    /// parse stopped at <c>-test.bench</c>, <c>-test.v</c> never took effect, and a passing child
    /// printed only "PASS" where TestAttrSet and the TestArtifactDir* parents read its
    /// <c>=== ATTR</c> and <c>=== ARTIFACTS</c> lines. A bool flag takes no separate value, as in Go.
    /// </remarks>
    internal static readonly IReadOnlyDictionary<string, bool> GoTestFlagsNotReadHere = new Dictionary<string, bool>
    {
        // testing.Init
        ["test.failfast"] = false,
        ["test.coverprofile"] = true,
        ["test.gocoverdir"] = true,
        ["test.memprofile"] = true,
        ["test.memprofilerate"] = true,
        ["test.cpuprofile"] = true,
        ["test.blockprofile"] = true,
        ["test.blockprofilerate"] = true,
        ["test.mutexprofile"] = true,
        ["test.mutexprofilefraction"] = true,
        ["test.paniconexit0"] = false,
        ["test.trace"] = true,
        ["test.cpu"] = true,
        // initBenchmarkFlags
        ["test.bench"] = true,
        ["test.benchmem"] = false,
        ["test.benchtime"] = true,
        // initFuzzFlags
        ["test.fuzz"] = true,
        ["test.fuzztime"] = true,
        ["test.fuzzminimizetime"] = true,
        ["test.fuzzcachedir"] = true,
        ["test.fuzzworker"] = false,
    };

    /// <summary>
    /// Parses the host's command line with Go's <c>flag</c> package semantics.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <b>Parsing STOPS at the first non-flag token</b>, which is <c>flag.(*FlagSet).parseOne</c>'s
    /// own rule and not a convenience: a Go test binary is a program in its own right, and its
    /// <c>TestMain</c> is free to take arguments. <c>os/exec</c> is the corpus's example and drives
    /// its entire helper protocol this way — it re-executes the test binary as
    /// <c>exec.Command(exePath(t), "cat")</c> and dispatches on <c>flag.Args()[0]</c>. Rejecting
    /// <c>cat</c> as an unknown host option killed every helper child at startup with exit 2 before
    /// <c>TestMain</c> was entered, and the parent then reported the DOWNSTREAM symptom (<c>echo:
    /// want "foo bar baz\n", got ""</c>), so one host defect read as twenty unrelated failures.
    /// </para>
    /// <para>
    /// Stopping is not the same as ignoring, and the difference is load-bearing: <c>exe cat -n</c>
    /// must leave <c>-n</c> to the child rather than parse it here. A lone <c>-</c> is a non-flag
    /// (Go's length test), and <c>--</c> terminates the flags and is itself consumed.
    /// </para>
    /// <para>
    /// <b>A flag name this host does not define STOPS the parse too, and its verdict is DEFERRED</b>
    /// to <see cref="UnrecognizedFlag"/> rather than raised here. Go's test binary never faces this
    /// question, because it reaches exactly ONE <c>flag.Parse()</c> — by which time
    /// <c>testing.Init()</c> has defined the <c>-test.*</c> set AND the package's own package-level
    /// <c>flag.Bool</c>/<c>flag.String</c> variables have initialized, so both vocabularies are
    /// present in a single flag set. This host's parse necessarily runs EARLIER than the package's
    /// initialization, so a name it does not recognize is not yet knowably wrong: it may be the
    /// package's. <c>crypto/tls</c> is the corpus's example — the BoGo runner re-executes the test
    /// binary as its own TLS shim (<c>-shim-path=os.Args[0] -shim-extra-flags=-bogo-mode</c>), and
    /// <c>-bogo-mode</c> is a package-level <c>flag.Bool</c> in <c>handshake_test.go</c>. Rejecting
    /// it here killed every BoGo case at startup before <c>TestMain</c> ran.
    /// </para>
    /// <para>
    /// The rejection is not dropped, only moved: <see cref="TestHost"/> initializes the package the
    /// way Go does — before main — and then asks the converted <c>flag.CommandLine</c> whether the
    /// name is defined, reporting this same wording and exit code when it is not. Stopping (rather
    /// than skipping and continuing) is what keeps the host out of a question it cannot answer:
    /// nothing here knows a foreign flag's ARITY, so <c>-port 5000</c>'s value is indistinguishable
    /// from a program argument. Everything from the unrecognized name onward is therefore the
    /// program's, exactly as after a non-flag token — which also means a HOST flag placed after a
    /// package flag is left to <c>flag.Parse()</c> rather than read here. The pipeline places the
    /// host's own flags first, and Go's single parse makes the ordering irrelevant on its side.
    /// </para>
    /// <para>
    /// What is left over is deliberately NOT recorded here. The program reads its own arguments the
    /// way any Go program does — through <c>os.Args</c>, which the converted <c>os</c> package fills
    /// from the real command line independently of this parser, or through <c>flag.Args()</c> after
    /// its own <c>flag.Parse()</c>. The host's whole obligation is to stop, and to leave them
    /// untouched on the way past.
    /// </para>
    /// </remarks>
    public static TestOptions Parse(string[] args)
    {
        TestOptions options = new();

        // The result and JUnit paths are the pipeline's, not the Go test binary's, so the pipeline
        // hands them over in the environment and keeps argv exactly the shape `go test` gives a
        // test binary: a package that reads its own os.Args (cobra's Execute with no SetArgs) then
        // sees only `-test.*` flags, which it skips as Go's would. Read once and CLEARED, so a test
        // that re-executes this host (os/exec's `exec.Command(os.Args[0], ...)`) does not hand the
        // child the parent's result file. An explicit --result / --junit below still wins: the
        // in-process tier passes them directly.
        options.ResultFile = TakeEnvironmentVariable(ResultFileEnvironmentVariable);
        options.JUnitFile = TakeEnvironmentVariable(JUnitFileEnvironmentVariable);

        // Cleared with the other two, so a test that re-executes this host runs its child unbounded.
        if (TakeEnvironmentVariable(TestDeadlineEnvironmentVariable) is string deadline)
            options.TestDeadline = deadline == "0" ? TimeSpan.Zero : ParseDuration(deadline);

        for (int index = 0; index < args.Length; index++)
        {
            string arg = args[index];

            // parseOne's stopping test, verbatim: a token shorter than two characters, or one that
            // does not open with '-', ends the flag section — it and everything after it are the
            // program's. This is what `-` alone is, too.
            if (arg.Length < 2 || arg[0] != '-')
                break;

            int dashes = 1;

            if (arg[1] == '-')
            {
                dashes = 2;

                // "--" terminates the flags and is itself consumed.
                if (arg.Length == 2)
                    break;
            }

            // Go strips one OR two leading dashes and matches on the NAME, so `--json` and `-json`
            // are one flag — the equivalence TestFlagBridge already relies on when it republishes
            // these same options to the converted flag.CommandLine under their undashed names.
            string name = arg[dashes..];

            if (name.Length == 0 || name[0] is '-' or '=')
                throw new ArgumentException($"bad flag syntax: {arg}");

            string? value = null;
            int equals = name.IndexOf('=');

            if (equals >= 0)
            {
                value = name[(equals + 1)..];
                name = name[..equals];
            }

            if (!name.StartsWith("test.", StringComparison.Ordinal))
                options.m_bareSpellings.Add(name);

            switch (name)
            {
                case "json":
                    options.Json = true;
                    // `go test -json` implies -v (cmd/go passes -test.v), so the Go side of the
                    // differential runs with testing.Verbose() == true; mirror it or tests that
                    // gate on Verbose() (sort's countOps) skip here while passing there.
                    options.Verbose = true;
                    break;
                case "v":
                case "test.v":
                    // `go test -json` hands its test binary `-test.v=test2json`: verbose output in the
                    // framing test2json reads. This host is that binary and test2json in one process,
                    // so the value means exactly what `--json` means.
                    if (value == "test2json")
                    {
                        options.Json = true;
                        options.Verbose = true;
                        break;
                    }

                    options.Verbose = value is null || bool.Parse(value);
                    break;
                case "test.fullpath":
                    // Go's callSite keeps a frame's whole file name instead of its base name (testing.go:1085).
                    options.FullPath = value is null || bool.Parse(value);
                    break;
                case "short":
                case "test.short":
                    // Backs testing.Short() in the shim; go test's default (flag absent) is false.
                    options.Short = value is null || bool.Parse(value);
                    break;
                case "artifacts":
                case "test.artifacts":
                    // Go 1.26 (testing.go:458): ArtifactDir keeps its directory under the output directory.
                    options.Artifacts = value is null || bool.Parse(value);
                    break;
                case "outputdir":
                case "test.outputdir":
                    options.OutputDir = value ?? NextValue(args, ref index, name);
                    break;
                case "test.testlogfile":
                    options.TestLogFile = value ?? NextValue(args, ref index, name);
                    break;
                case "run":
                case "test.run":
                    value ??= NextValue(args, ref index, name);
                    options.RunPattern = value;
                    options.Filters = value.Split('/').Select(part =>
                        new Regex(part, RegexOptions.CultureInvariant, TimeSpan.FromSeconds(1.0D))).ToArray();
                    break;
                case "test.list":
                    // Go's test binary defines only the qualified name; `go test -list` is cmd/go's spelling,
                    // translated before the binary sees it. Compiled where it is used, so an invalid pattern
                    // gets Go's message and status rather than this parse's.
                    value ??= NextValue(args, ref index, name);
                    options.ListPattern = value;
                    break;
                case "skip":
                case "test.skip":
                    value ??= NextValue(args, ref index, name);
                    options.SkipPattern = value;
                    options.SkipFilters = value.Split('/').Select(part =>
                        new Regex(part, RegexOptions.CultureInvariant, TimeSpan.FromSeconds(1.0D))).ToArray();
                    break;
                case "count":
                case "test.count":
                    value ??= NextValue(args, ref index, name);
                    options.Count = Math.Max(1, int.Parse(value, CultureInfo.InvariantCulture));
                    break;
                case "parallel":
                case "test.parallel":
                    // Caps simultaneously RUNNING parallel tests, like go test's -parallel flag
                    // (whose default is GOMAXPROCS — the processor count matches that default).
                    value ??= NextValue(args, ref index, name);
                    options.Parallel = Math.Max(1, int.Parse(value, CultureInfo.InvariantCulture));
                    break;
                case "shuffle":
                case "test.shuffle":
                    value ??= NextValue(args, ref index, name);
                    options.ShuffleValue = value;
                    options.ShuffleSeed = value == "on"
                        ? Random.Shared.Next()
                        : value == "off" ? null : int.Parse(value, CultureInfo.InvariantCulture);
                    break;
                case "timeout":
                case "test.timeout":
                    value ??= NextValue(args, ref index, name);
                    options.Timeout = ParseDuration(value);
                    break;
                case "result":
                    value ??= NextValue(args, ref index, name);
                    options.ResultFile = value;
                    break;
                case "junit":
                    value ??= NextValue(args, ref index, name);
                    options.JUnitFile = value;
                    break;
                default:
                    // One of Go's own -test.* flags that this parse does not act on: step past it and its
                    // value, as Go's one flag set does. See GoTestFlagsNotReadHere.
                    if (GoTestFlagsNotReadHere.TryGetValue(name, out bool takesValue))
                    {
                        if (takesValue && value is null)
                            NextValue(args, ref index, name);

                        break;
                    }

                    // Not this host's flag — and not yet knowably nobody's. Record it and stop; the
                    // package's own flag set does not exist until it initializes, and TestHost asks
                    // the question there. See the remarks.
                    options.UnrecognizedFlag = name;
                    return options;
            }
        }

        return options;
    }

    public void ResolveOutputPaths(string baseDirectory)
    {
        if (!string.IsNullOrWhiteSpace(ResultFile) && !Path.IsPathRooted(ResultFile))
            ResultFile = Path.GetFullPath(Path.Combine(baseDirectory, ResultFile));
        if (!string.IsNullOrWhiteSpace(JUnitFile) && !Path.IsPathRooted(JUnitFile))
            JUnitFile = Path.GetFullPath(Path.Combine(baseDirectory, JUnitFile));
    }

    public bool ShouldRun(string fullName) =>
        Matches(Filters, fullName) && !(SkipFilters is not null && Matches(SkipFilters, fullName));

    // testing.RunTests' selection: the same element walk, with each -run / -skip ELEMENT handed to the
    // CALLER's matchString, as Go's newMatcher(matchString, *match, "-test.run", *skip) does. A caller
    // whose matcher always answers true (testify's suite tests) runs its whole list whatever -run says.
    public bool ShouldRun(string fullName, Func<string, string, bool> matchString) =>
        Matches(RunPattern, fullName, matchString) && !(SkipPattern.Length > 0 && Matches(SkipPattern, fullName, matchString));

    private static bool Matches(string pattern, string fullName, Func<string, string, bool> matchString)
    {
        if (pattern.Length == 0)
            return true;

        string[] filters = pattern.Split('/');
        string[] nameParts = fullName.Split('/');
        int count = Math.Min(nameParts.Length, filters.Length);
        for (int i = 0; i < count; i++)
        {
            if (!matchString(filters[i], nameParts[i]))
                return false;
        }
        return true;
    }

    // ONE matcher for both directions on purpose. -run and -skip differ only in the SIGN of the
    // answer, so sharing the segment walk is what keeps them from drifting -- a -skip matching
    // subtests differently from -run would withdraw a different set on each side of the comparison.
    private static bool Matches(Regex[]? filters, string fullName)
    {
        if (filters is null)
            return true;

        string[] nameParts = fullName.Split('/');
        int count = Math.Min(nameParts.Length, filters.Length);
        for (int i = 0; i < count; i++)
        {
            if (!filters[i].IsMatch(nameParts[i]))
                return false;
        }
        return true;
    }

    // A non-boolean flag whose value did not arrive as `-name=value` takes the NEXT token, whatever
    // it looks like — Go's parseOne does the same, so `-run -v` makes "-v" the pattern rather than a
    // second flag, and the stopping rule never sees it.
    private static string NextValue(string[] args, ref int index, string option)
    {
        if (++index >= args.Length)
            throw new ArgumentException($"flag needs an argument: -{option}");
        return args[index];
    }

    // Go's duration syntax is a SEQUENCE of decimal-and-unit pairs ("30m0s", "1h30m", "1.5s") — which
    // is exactly what time.Duration.String() emits and what `go test -timeout` accepts. A single-pair
    // parser rejected the pipeline's own `-test-timeout` value the moment it was threaded through
    // (`-timeout 30m0s` -> "invalid Go-style duration", exit 2 before a single test ran), so parse the
    // real grammar. Units are Go's: ns, us (µs / μs), ms, s, m, h.
    private const string DurationUnits = "ns|us|\u00B5s|\u03BCs|ms|s|m|h";

    private static TimeSpan ParseDuration(string value)
    {
        if (!Regex.IsMatch(value, $@"^(?:\d+(?:\.\d+)?(?:{DurationUnits}))+$", RegexOptions.CultureInvariant))
            throw new ArgumentException($"invalid Go-style duration: {value}");

        TimeSpan total = TimeSpan.Zero;

        foreach (Match match in Regex.Matches(value, $@"(?<number>\d+(?:\.\d+)?)(?<unit>{DurationUnits})", RegexOptions.CultureInvariant))
        {
            double number = double.Parse(match.Groups["number"].Value, CultureInfo.InvariantCulture);

            total += match.Groups["unit"].Value switch
            {
                "ns" => TimeSpan.FromTicks((long)(number / 100.0D)),
                "us" or "\u00B5s" or "\u03BCs" => TimeSpan.FromMilliseconds(number / 1000.0D),
                "ms" => TimeSpan.FromMilliseconds(number),
                "s" => TimeSpan.FromSeconds(number),
                "m" => TimeSpan.FromMinutes(number),
                "h" => TimeSpan.FromHours(number),
                _ => throw new ArgumentException($"invalid duration unit: {value}")
            };
        }

        return total;
    }
}

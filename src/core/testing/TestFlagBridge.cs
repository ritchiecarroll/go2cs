// TestFlagBridge.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Globalization;
using System.Linq;
using System.Reflection;
using go.golib;
using any = System.Object;

// go2cs HAND-OWNED (whole file) — part of the Phase-4 test host, a structural replacement for Go's
// testing package rather than a conversion of it (the rationale and the measured clobber are in
// testing.cs). No converted source emits at this path, so this marker declares ownership rather than
// resolving a collision; the mechanical guards are the -stdlib skip list (isNonConvertedStdLibPackage)
// and testConversion.go's -tests refusal (requireConvertibleTestTarget).
[module: go.GoManualConversion]

namespace go.testing_runtime;

/// <summary>
/// Publishes the host's own command line to the converted <c>flag</c> package's
/// <c>CommandLine</c> set, so a converted <c>TestMain</c> that calls <c>flag.Parse()</c> parses the
/// arguments this host was started with instead of rejecting them.
/// </summary>
/// <remarks>
/// <para>
/// This mirrors <c>testing.Init()</c>, and it exists for the same reason Go has it. Go's test binary
/// is launched by <c>go test</c> with <c>-test.*</c> arguments on its command line, and a package's
/// own <c>TestMain</c> is free to call <c>flag.Parse()</c> — which parses that whole command line
/// through <c>flag.CommandLine</c>. That is legal only because <c>testing.Init()</c> DEFINED every
/// one of those flags on <c>flag.CommandLine</c> before <c>TestMain</c> ran. Nothing consumes or
/// hides the arguments; they are simply declared, so the parse recognizes them.
/// </para>
/// <para>
/// The go2cs host's arguments (<c>--json</c>, <c>-timeout</c>, <c>--result</c>, <c>--junit</c>, and
/// the rest of <see cref="TestOptions"/>'s vocabulary) are the exact analogue of <c>go test</c>'s
/// <c>-test.*</c>, and until this existed they were declared nowhere: every converted <c>TestMain</c>
/// calling <c>flag.Parse()</c> died on <c>flag provided but not defined: -json</c> before a single
/// test ran. <c>internal/fuzz</c>, <c>go/internal/srcimporter</c>, <c>os/exec</c> and
/// <c>crypto/tls</c> are the members of that class in the converted corpus.
/// </para>
/// <para>
/// The <c>-test.*</c> set is registered TOO, in full, with the values this run actually holds —
/// not merely the spellings the host was given. A converted test reads them: <c>os/exec</c>'s
/// <c>TestMain</c> gates on <c>flag.Lookup("test.run").Value.String() == ""</c> and
/// <c>flag.Lookup("test.list")</c>, and <c>runtime</c>'s gdb tests read
/// <c>flag.Lookup("test.parallel").Value.(flag.Getter).Get().(int)</c>. A missing definition is a nil
/// dereference there rather than a parse error, so registering only what appeared on the command
/// line would trade one failure shape for a quieter one. Registering the whole set is both what
/// <c>testing.Init()</c> does and what closes the class.
/// </para>
/// <para>
/// <b>Why the <c>flag</c> package is bound LATE rather than referenced.</b> Go's <c>testing</c>
/// imports <c>flag</c>, so a project reference is the obvious mirror — but it was measured and it
/// does not work here. The converter-generated test projects set
/// <c>DisableTransitiveProjectReferences=true</c>, which is load-bearing (a transitive reference
/// contributing a child <c>go.&lt;pkg&gt;</c> namespace collides with the emitted
/// <c>using</c> aliases, CS0576). So a <c>testing</c> → <c>flag</c> reference does NOT deploy
/// <c>flag.dll</c> beside a test host whose own package does not import <c>flag</c> — 124 of the
/// corpus's 141 test projects — and any unconditional use of it there would be a
/// <c>FileNotFoundException</c> in every one. It also cost every test project's build a measured
/// +33% (unicode/utf8: 7.5 s warm → 10.2 s) for a reference all but seventeen of them cannot use.
/// </para>
/// <para>
/// Late binding is not a workaround for that; it is the accurate statement of the dependency. The
/// converted <c>flag</c> package is present in a test compilation if and only if the package under
/// test imports it, which is exactly when a converted <c>flag.Parse()</c> can be reached and when
/// <c>flag.CommandLine</c> is observable at all. When it is absent there is nothing to register into
/// and nothing that could look; doing nothing is then correct rather than merely safe. The bound
/// surface is deliberately narrow — six static methods of one type — and every ARGUMENT type
/// (<c>@string</c>, <c>nint</c>, <c>nuint</c>, <c>time.Duration</c>) is a golib or <c>time</c> type
/// the host already references, so only the <c>flag</c> type itself is resolved by name.
/// </para>
/// <para>
/// A name the test package already defined is SKIPPED, because the converted
/// <c>flag.FlagSet.Var</c> panics on redefinition ("flag redefined") and the host must never turn a
/// package's own flag into a crash. The host's unprefixed spellings (<c>-v</c>, <c>-run</c>,
/// <c>-timeout</c>, …) are the only ones that could collide — Go's <c>-test.</c> prefix exists
/// precisely to make collision impossible — and across all of GOROOT's non-<c>cmd</c> test sources
/// exactly one such definition exists (<c>-v</c>, in <c>cmd/compile/internal/ssa</c>, which is not
/// converted). The guard is cheap and the package's own flag rightly wins. A test that defines one
/// while it RUNS is a different case the guard cannot see, so a bare spelling is defined only when the
/// host's own parse read it as a flag (<see cref="TestOptions.BareSpellings"/>): klog's calldepth-test
/// calls <c>klog.InitFlags(nil)</c> inside the test, which defines <c>v</c>, and the pipeline starts the
/// host with <c>-test.*</c> spellings alone.
/// </para>
/// </remarks>
internal static class TestFlagBridge
{
    // The converted flag package: type `go.flag_package` in assembly `flag` (flag.csproj's
    // AssemblyName). Resolved by name because the host must not reference it — see the remarks.
    private const string FlagPackageTypeName = "go.flag_package, go.flag";

    /// <summary>
    /// Go's <c>testing.chattyFlag</c> — the TRI-STATE value behind <c>-test.v</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <c>-test.v</c> is not a boolean in Go. <c>testing.go</c> declares a <c>chattyFlag</c> whose
    /// <c>Set</c> accepts <c>true</c>, <c>false</c> AND <c>test2json</c>, whose <c>IsBoolFlag()</c>
    /// is true (so a bare <c>-test.v</c> does not swallow the next token), and whose <c>Get()</c>
    /// answers a <c>bool</c> for the first two and the STRING <c>"test2json"</c> for the third.
    /// <c>testing</c>'s own <c>TestFlag</c> re-execs the binary and asserts exactly that through
    /// <c>flag.Lookup("test.v").Value</c>, in all three arms.
    /// </para>
    /// <para>
    /// The methods below are the Go ones, with Go's pointer receivers and Go's message. They are
    /// written on the <c>ж&lt;ChattyFlag&gt;</c> box directly rather than as a <c>[GoRecv] this ref</c>
    /// primary because the box form is the ONE the runtime binder takes
    /// (<see cref="AdapterBinder.ResolveReceiverMethods"/> skips a by-ref receiver outright: no
    /// delegate or reflective invoker can carry it), and because Go declares <c>chattyFlag</c>'s
    /// method set on <c>*chattyFlag</c> alone — so the two agree by construction rather than by
    /// the generator's twin.
    /// </para>
    /// </remarks>
    internal struct ChattyFlag
    {
        internal bool On;   // -test.v is set in some form
        internal bool Json; // -test.v=test2json is set
    }

    internal static bool IsBoolFlag(this ж<ChattyFlag> _) => true;

    internal static error Set(this ж<ChattyFlag> Ꮡf, @string arg)
    {
        ref ChattyFlag f = ref Ꮡf.Value;

        switch (arg.ToString())
        {
            case "true":
                f.On = true;
                f.Json = false;
                return default!;
            case "test2json":
                f.On = true;
                f.Json = true;
                return default!;
            case "false":
                f.On = false;
                f.Json = false;
                return default!;
            default:
                // Go's own text, so a failed parse reports what `go test` reports.
                return fmt_package.Errorf((@string)"invalid flag -test.v=%s", arg);
        }
    }

    internal static @string String(this ж<ChattyFlag> Ꮡf)
    {
        ref ChattyFlag f = ref Ꮡf.Value;

        if (f.Json)
            return (@string)"test2json";

        return (@string)(f.On ? "true" : "false");
    }

    internal static any Get(this ж<ChattyFlag> Ꮡf)
    {
        ref ChattyFlag f = ref Ꮡf.Value;

        if (f.Json)
            return (@string)"test2json";

        return f.On;
    }

    /// <summary>
    /// Declares this run's flags on the converted <c>flag.CommandLine</c>, if the package under test
    /// brought the converted <c>flag</c> package into the compilation. A no-op when it did not.
    /// </summary>
    public static void Register(TestOptions options)
    {
        // throwOnError:false — an absent flag.dll is the ordinary case (124 of 141 test projects),
        // not a fault.
        Type? flagPackage = Type.GetType(FlagPackageTypeName, throwOnError: false);

        if (flagPackage is null)
            return;

        Registrar registrar = new(flagPackage);

        // Go's testing.Init(), flag for flag, with this run's values where the host has one. The
        // usage strings are Go's own so that a TestMain which prints them — crypto/tls's installs a
        // flag.Usage that calls flag.PrintDefaults() — produces output comparable with `go test`.
        registrar.Bool("test.short", options.Short, "run smaller test suite to save time");
        registrar.Bool("test.failfast", false, "do not start new tests after the first test failure");
        registrar.String("test.outputdir", options.OutputDir ?? "", "write profiles to `dir`");
        // Go 1.26 (testing.go:458); the usage string is Go's own, typo included.
        registrar.Bool("test.artifacts", options.Artifacts, "store test artifacts in test.,outputdir");
        // The one flag of the set that is NOT a primitive in Go — see ChattyFlag. Bool is the
        // conservative belt (today's behaviour exactly) for a flag package whose Value interface
        // carries no runtime shells; the guard asserts the tri-state path is the one taken, so a
        // silent degradation goes red at the gate rather than in a row.
        if (!registrar.Chatty("test.v", options.Verbose, "verbose: print additional output"))
            registrar.Bool("test.v", options.Verbose, "verbose: print additional output");
        registrar.Uint("test.count", (nuint)options.Count, "run tests and benchmarks `n` times");
        registrar.String("test.coverprofile", "", "write a coverage profile to `file`");
        registrar.String("test.gocoverdir", "", "write coverage intermediate files to this directory");
        registrar.String("test.list", options.ListPattern, "list tests, examples, and benchmarks matching `regexp` then exit");
        registrar.String("test.run", options.RunPattern, "run only tests and examples matching `regexp`");
        registrar.String("test.skip", options.SkipPattern, "do not list or run tests matching `regexp`");
        registrar.String("test.memprofile", "", "write an allocation profile to `file`");
        registrar.Int("test.memprofilerate", 0, "set memory allocation profiling `rate` (see runtime.MemProfileRate)");
        registrar.String("test.cpuprofile", "", "write a cpu profile to `file`");
        registrar.String("test.blockprofile", "", "write a goroutine blocking profile to `file`");
        registrar.Int("test.blockprofilerate", 1, "set blocking profile `rate` (see runtime.SetBlockProfileRate)");
        registrar.String("test.mutexprofile", "", "write a mutex contention profile to the named file after execution");
        registrar.Int("test.mutexprofilefraction", 1, "if >= 0, calls runtime.SetMutexProfileFraction()");
        registrar.Bool("test.paniconexit0", false, "panic on call to os.Exit(0)");
        registrar.String("test.trace", "", "write an execution trace to `file`");
        registrar.Duration("test.timeout", options.Timeout, "panic test binary after duration `d` (default 0, timeout disabled)");
        registrar.String("test.cpu", "", "comma-separated `list` of cpu counts to run each test with");
        registrar.Int("test.parallel", options.Parallel, "run at most `n` tests in parallel");
        registrar.String("test.testlogfile", options.TestLogFile ?? "", "write test action log to `file` (for use only by cmd/go)");
        registrar.String("test.shuffle", options.ShuffleValue, "randomize the execution order of tests and benchmarks");
        registrar.Bool("test.fullpath", false, "show full file names in error messages");

        // initBenchmarkFlags(). benchtime is a flag.Var in Go (it also accepts an `Nx` iteration
        // count); a string carries every value it accepts and reports it the same way.
        registrar.String("test.bench", "", "run only benchmarks matching `regexp`");
        registrar.Bool("test.benchmem", false, "print memory allocations for benchmarks");
        registrar.String("test.benchtime", "1s", "run each benchmark for duration `d` or N times if `d` is of the form Nx");

        // initFuzzFlags(). fuzztime and fuzzminimizetime are flag.Vars in Go for the same reason.
        registrar.String("test.fuzz", "", "run the fuzz test matching `regexp`");
        registrar.String("test.fuzztime", "0s", "time to spend fuzzing; default is to run indefinitely");
        registrar.String("test.fuzzminimizetime", "1m0s", "time to spend minimizing a value after finding a failing input");
        registrar.String("test.fuzzcachedir", "", "directory where interesting fuzzing inputs are stored (for use only by cmd/go)");
        registrar.Bool("test.fuzzworker", false, "coordinate with the parent process to fuzz random values (for use only by cmd/go)");

        // The host's OWN spellings — the arguments this process was actually started with, which is
        // what flag.Parse() is about to read. TestOptions.Parse has already consumed them; these
        // definitions exist so the parse recognizes them, exactly as Go's -test.* definitions do.
        // Go's flag package strips one OR two leading dashes, so `--json` finds the name `json`.
        //
        // Each is defined ONLY when TestOptions.Parse read it as a flag (TestOptions.BareSpellings).
        // Go's testing defines no bare name at all, so a test is free to define one on
        // flag.CommandLine while it runs: klog's calldepth-test calls klog.InitFlags(nil) inside
        // TestCallDepth, which defines `v`, and a host that had defined every bare spelling at start
        // turned that into "flag redefined: v" before any check ran (2026-12-16). The pipeline starts a
        // host with -test.* spellings alone, so there it defines none; a person who types `-v` still
        // has it parsed. The set is the host parse's own, not re-derived from the command line, so it
        // agrees with what flag.Parse() reads: a value is never a spelling (`-skip -v`), and a value of
        // "--" does not end the flags (`-skip -- -v`).
        bool StartedWith(string name) => options.BareSpellings.Contains(name);

        if (StartedWith("json"))
            registrar.Bool("json", options.Json, "emit go test -json events on stdout");
        if (StartedWith("result"))
            registrar.String("result", options.ResultFile ?? "", "write the run's result JSON to `file`");
        if (StartedWith("junit"))
            registrar.String("junit", options.JUnitFile ?? "", "write the run's JUnit XML to `file`");
        if (StartedWith("v"))
            registrar.Bool("v", options.Verbose, "verbose: print additional output");
        if (StartedWith("short"))
            registrar.Bool("short", options.Short, "run smaller test suite to save time");
        if (StartedWith("run"))
            registrar.String("run", options.RunPattern, "run only tests and examples matching `regexp`");
        if (StartedWith("skip"))
            registrar.String("skip", options.SkipPattern, "do not list or run tests matching `regexp`");
        if (StartedWith("count"))
            registrar.Int("count", options.Count, "run tests and benchmarks `n` times");
        if (StartedWith("parallel"))
            registrar.Int("parallel", options.Parallel, "run at most `n` tests in parallel");
        if (StartedWith("shuffle"))
            registrar.String("shuffle", options.ShuffleValue, "randomize the execution order of tests and benchmarks");
        if (StartedWith("timeout"))
            registrar.Duration("timeout", options.Timeout, "panic test binary after duration `d`");
    }

    /// <summary>
    /// Runs the converted <c>flag.Parse()</c> if nothing has parsed yet — Go's <c>m.Run</c> step
    /// (<c>if !flag.Parsed() { flag.Parse() }</c>), which is what actually writes the command
    /// line's VALUES into the registered flags. A no-op when the converted <c>flag</c> package is
    /// absent, exactly like <see cref="Register"/>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Without this step a package that declares its own test flags but has NO <c>TestMain</c>
    /// never parses them: registration alone leaves every custom flag at its default, which is a
    /// silently wrong program rather than an error. Measured on <c>os/signal</c>
    /// (2026-08-27): <c>TestDetectNohup</c> re-execs itself with <c>-check_sighup_ignored</c>, the
    /// child's <c>*checkSighupIgnored</c> read <c>false</c>, so the child ran the PARENT branch and
    /// re-exec'd again — an unbounded spawn recursion that ate the package deadline and reported as
    /// a hang. In Go the flag is true in the child because <c>m.Run</c> parses; this is that parse.
    /// </para>
    /// <para>
    /// Ordering with a package's own <c>TestMain</c> is preserved in effect: a <c>TestMain</c> that
    /// calls <c>flag.Parse()</c> re-parses the same arguments into the same definitions (the call
    /// is idempotent over an unchanged command line), and one that never calls it was relying on
    /// <c>m.Run</c>'s parse — which is exactly the step being restored. Both vocabularies are on the
    /// converted flag package by the time this runs — the package's own flags via
    /// <c>InitializePackageUnderTest</c>, the host's via <see cref="Register"/> — so this parse sees
    /// exactly the one combined flag set Go's single <c>flag.Parse()</c> sees. An UNDEFINED name
    /// reaches it too, deliberately (the host stopped ruling on those, 2026-08-28): <c>flag</c> then
    /// applies Go's own contract — its message, the package's <c>flag.Usage</c>, and
    /// <c>ExitOnError</c>'s status — which is the only way a package that overrides <c>Usage</c>
    /// (crypto/tls's bogo <c>os.Exit(89)</c>) can behave as Go specifies.
    /// </para>
    /// </remarks>
    /// <summary>
    /// The command line THIS RUN was handed — <see cref="TestHost.Run"/>'s own <c>args</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's <c>flag.Parse()</c> is <c>CommandLine.Parse(os.Args[1:])</c>, and in a real converted
    /// test binary that IS this array: the generated host is
    /// <c>Main(string[] args) => TestHost.Run(registry, args)</c>. The two only diverge when the
    /// host is driven IN-PROCESS — the MSTest tier the golib guards use — where the ambient
    /// command line belongs to the test RUNNER, not to the run.
    /// </para>
    /// <para>
    /// ⚠ MEASURED (2026-09-02, Linux, GolibTests): with the converted flag package referenced,
    /// the ambient parse rejected MSTest's own <c>--port</c> against
    /// <c>CommandLine = NewFlagSet(os.Args[0], ExitOnError)</c>, printed the <c>-test.*</c> set
    /// under <c>Usage of .../testhost.dll</c> and called <c>os.Exit(2)</c> — killing the test HOST
    /// PROCESS mid-suite (<c>Test Run Aborted</c>, 82 of 474). It reached that parse from any of
    /// the FIVE guard classes that drive <c>TestHost.Run</c>, so patching the classes that happen
    /// to trip it today is the wrong shape: two of the five already owned <c>flag.CommandLine</c>
    /// and the other three did not, and a sixth class tomorrow re-opens it. The run's own args are
    /// the authority, in one place.
    /// </para>
    /// </remarks>
    internal static string[]? HostCommandLine { get; set; }

    // Returns null to continue the run, or the exit status Go's ExitOnError would have exited with
    // (2, or 0 for ErrHelp) when the parse FAILED under this host's in-process ExitOnError emulation
    // (BeginInProcessRun). That status is never produced in a real converted test binary: there the
    // CommandLine is ExitOnError and the converted flag package exits by itself, exactly as Go's does.
    public static int? Parse()
    {
        Type? flagPackage = Type.GetType(FlagPackageTypeName, throwOnError: false);

        if (flagPackage is null)
            return null;

        MethodInfo parsed = Bind(flagPackage, "Parsed");

        if (parsed.Invoke(null, []) is bool alreadyParsed && alreadyParsed)
            return null;

        // The package-level Parse() reduces to CommandLine.Parse(os.Args[1:]); calling the FlagSet
        // method directly over the host's own args is the SAME call with the same argument in a
        // real test binary, and the right one where the ambient command line is the runner's.
        // A host that never announced its args (nothing does today) keeps Go's exact call.
        if (HostCommandLine is not { } hostArgs || !TryParseHostArgs(flagPackage, hostArgs, out object? error))
        {
            Bind(flagPackage, "Parse").Invoke(null, []);
            return null;
        }

        // flag has ALREADY printed its message and called the CommandLine's Usage (crypto/tls's
        // os.Exit(89) fires there, first, as in Go); what ExitOnError would do next is exit. Under a
        // CommandLine the caller made ContinueOnError the error is Go's to ignore, and it is.
        if (error is not null && s_emulatedExitOnError)
            return IsErrHelp(flagPackage, error) ? 0 : 2;

        return null;
    }

    /// <summary>The converted <c>flag.Parsed()</c>; false in a program without the converted <c>flag</c> package.</summary>
    internal static bool Parsed() =>
        Type.GetType(FlagPackageTypeName, throwOnError: false) is { } flagPackage &&
        Bind(flagPackage, "Parsed").Invoke(null, []) is true;

    /// <summary>The text of a defined flag's current value (<c>flag.Lookup(name).Value.String()</c>), or null.</summary>
    internal static string? FlagText(string name)
    {
        if (Type.GetType(FlagPackageTypeName, throwOnError: false) is not { } flagPackage ||
            BindLookup(flagPackage).Invoke(null, [(@string)name]) is not { } flag)
            return null;

        object? contents = flag.GetType().GetProperty("Value")?.GetValue(flag);

        // flag.Value embeds fmt.Stringer, in Go and in the converted package.
        return contents is not null && InstanceField(contents.GetType(), "Value").GetValue(contents) is fmt_package.Stringer value
            ? value.String().ToString()
            : null;
    }

    private static bool IsErrHelp(Type flagPackage, object error)
    {
        object? errHelp = flagPackage.GetField("ErrHelp", BindingFlags.Public | BindingFlags.Static)?.GetValue(null);

        return errHelp is not null && (ReferenceEquals(error, errHelp) || error.Equals(errHelp));
    }

    // CommandLine.Parse(hostArgs) through the converted package's own extension method, handing back
    // the error it returned. Everything is resolved by NAME for the reason the whole bridge is: the
    // host must not reference flag. False — never a throw — when the shape is not what this expects,
    // so an unexpected flag package degrades to Go's own call rather than taking the run down.
    private static bool TryParseHostArgs(Type flagPackage, string[] hostArgs, out object? error)
    {
        error = null;

        object? commandLine = CommandLineOf(flagPackage);

        if (commandLine is null)
            return false;

        // FlagSet.Parse is a method: it stands in the FlagSet type's method holder, not in the package class.
        if (BoxedElementType(commandLine.GetType()) is not { } setType)
            return false;

        MethodInfo? parse = MethodHolderOf(setType)?
            .GetMethods(BindingFlags.Public | BindingFlags.Static)
            .FirstOrDefault(candidate => candidate.Name == "Parse" &&
                                         candidate.GetParameters() is [{ } receiver, { } arguments] &&
                                         receiver.ParameterType.IsInstanceOfType(commandLine) &&
                                         arguments.ParameterType == typeof(slice<@string>));

        if (parse is null)
            return false;

        @string[] converted = new @string[hostArgs.Length];

        for (int i = 0; i < hostArgs.Length; i++)
        {
            converted[i] = hostArgs[i];
        }

        error = parse.Invoke(null, [commandLine, new slice<@string>(converted)]);

        return true;
    }

    private static object? CommandLineOf(Type flagPackage) =>
        flagPackage.GetProperty("CommandLine", BindingFlags.Public | BindingFlags.Static)?.GetValue(null) ??
        flagPackage.GetField("CommandLine", BindingFlags.Public | BindingFlags.Static)?.GetValue(null);

    // EACH IN-PROCESS TestHost.Run IS A FRESH FLAG PARSE (i9, 2026-09-27, COORD ruling). A real
    // converted test binary runs TestHost.Run once per process, as Go runs one flag.Parse() per test
    // binary, and nothing below touches it. The in-process MSTest tier runs many hosts in ONE process
    // against ONE process-global flag.CommandLine: without this, the first run to reach m.Run parsed
    // and every later run parsed NOTHING (Parse above returns once flag.Parsed() is true), so an
    // undefined flag exited 0, a package flag kept an earlier run's value, and -h ran the tests
    // (BehavioralTests' TestingRuntimeTests, every host). And an ExitOnError parse error in-process
    // os.Exit-ed the test host itself.
    //
    // So an in-process run resets the CURRENT CommandLine's parse state IN PLACE: every flag an earlier
    // parse set goes back to its DefValue, and parsed/actual/args are cleared. Every definition
    // (formal), Usage, name and output are KEPT, and it is the same FlagSet object, so a flag a package
    // initializer registered before the run, or a pointer a package captured, is untouched. A fresh
    // NewFlagSet would drop them (COORD's constraint). If the CommandLine is ExitOnError (the real
    // binary's default), the run EMULATES it: the set is ContinueOnError for the run, and Parse returns
    // the status ExitOnError would have exited with. A CommandLine a caller made ContinueOnError keeps
    // Go's contract (flag.Parse ignores the error). The mode is restored when the run ends.
    //
    // In-process is decided by the one fact HostCommandLine's own contract rests on: a real binary's
    // generated Main passes its process arguments, so a run whose args differ from them is driven
    // in-process. Any shape this does not expect degrades to the old behaviour (null), never a throw.
    private static bool s_emulatedExitOnError;

    internal static bool IsDrivenInProcess(string[] args) =>
        !args.SequenceEqual(Environment.GetCommandLineArgs().Skip(1));

    internal static IDisposable? BeginInProcessRun()
    {
        try
        {
            Type? flagPackage = Type.GetType(FlagPackageTypeName, throwOnError: false);

            if (flagPackage is null || CommandLineOf(flagPackage) is not { } commandLine)
                return null;

            Type? setType = BoxedElementType(commandLine.GetType());
            object? continueOnError = StaticValue(flagPackage, "ContinueOnError");
            object? exitOnError = StaticValue(flagPackage, "ExitOnError");

            if (setType is null || continueOnError is null || exitOnError is null)
                return null;

            // Values FIRST: flag.Visit walks the set flags (actual), which the reset below clears.
            ResetSetFlagsToDefaults(flagPackage);

            MethodInfo reset = typeof(TestFlagBridge).GetMethod(nameof(ResetParseState), BindingFlags.NonPublic | BindingFlags.Static)!
                .MakeGenericMethod(setType); // AOT-CONSTRUCT: guarded -- BeginInProcessRun's catch returns null: no in-process flag run

            object? previous = reset.Invoke(null, [commandLine, null, false]);
            bool emulate = Equals(previous, exitOnError);

            if (emulate)
                reset.Invoke(null, [commandLine, continueOnError, true]);

            s_emulatedExitOnError = emulate;
            return new InProcessRun(commandLine, reset, emulate ? previous : null);
        }
        catch (Exception)
        {
            s_emulatedExitOnError = false;
            return null;
        }
    }

    private sealed class InProcessRun(object commandLine, MethodInfo reset, object? restoreErrorHandling) : IDisposable
    {
        public void Dispose()
        {
            s_emulatedExitOnError = false;

            if (restoreErrorHandling is not null)
                reset.Invoke(null, [commandLine, restoreErrorHandling, true]);
        }
    }

    // Clears parsed/actual/args on the FlagSet inside the box and, when errorHandling is non-null,
    // sets that mode; returns the mode it found. modeOnly leaves the parse state alone (the restore).
    private static object? ResetParseState<TSet>(ж<TSet> set, object? errorHandling, bool modeOnly)
    {
        object copy = set.Value!;
        Type type = typeof(TSet);
        FieldInfo handling = InstanceField(type, "errorHandling");
        object? previous = handling.GetValue(copy);

        if (!modeOnly)
        {
            InstanceField(type, "parsed").SetValue(copy, false);
            ZeroField(InstanceField(type, "actual"), copy);
            ZeroField(InstanceField(type, "args"), copy);
        }

        if (errorHandling is not null)
            handling.SetValue(copy, errorHandling);

        set.Value = (TSet)copy;
        return previous;
    }

    // flag.Visit(fn) over the SET flags, each back to its DefValue through its own Value.Set.
    private static void ResetSetFlagsToDefaults(Type flagPackage)
    {
        MethodInfo? visit = flagPackage.GetMethods(BindingFlags.Public | BindingFlags.Static)
            .FirstOrDefault(candidate => candidate.Name == "Visit" &&
                                         candidate.GetParameters() is [{ ParameterType.IsGenericType: true } parameter] &&
                                         parameter.ParameterType.GetGenericTypeDefinition() == typeof(Action<>));

        if (visit is null)
            return;

        Type action = visit.GetParameters()[0].ParameterType;

        if (BoxedElementType(action.GetGenericArguments()[0]) is not { } flagType)
            return;

        Delegate reset = Delegate.CreateDelegate(action, // AOT-CONSTRUCT: guarded -- its only caller is inside BeginInProcessRun's try, whose catch returns null
            typeof(TestFlagBridge).GetMethod(nameof(ResetFlagToDefault), BindingFlags.NonPublic | BindingFlags.Static)!.MakeGenericMethod(flagType));

        visit.Invoke(null, [reset]);
    }

    private static void ResetFlagToDefault<TFlag>(ж<TFlag> flag)
    {
        object copy = flag.Value!;
        FieldInfo valueField = InstanceField(typeof(TFlag), "Value");

        if (valueField.GetValue(copy) is { } value && InstanceField(typeof(TFlag), "DefValue").GetValue(copy) is { } defValue)
            valueField.FieldType.GetMethod("Set", [typeof(@string)])?.Invoke(value, [defValue]);
    }

    // T for the ж<T> a box is (walking a StandardBox<T>-style subclass up to ж<T> itself).
    private static Type? BoxedElementType(Type? boxType)
    {
        for (Type? type = boxType; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    private static object? StaticValue(Type type, string name) =>
        type.GetProperty(name, BindingFlags.Public | BindingFlags.Static)?.GetValue(null) ??
        type.GetField(name, BindingFlags.Public | BindingFlags.Static)?.GetValue(null);

    private static FieldInfo InstanceField(Type type, string name) =>
        type.GetField(name, BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic) ??
        throw new InvalidOperationException($"testing: the converted flag type {type.Name} has no field '{name}'");

    // A nil map or slice: golib's are reference or value types depending on the kind.
    private static void ZeroField(FieldInfo field, object target) =>
        field.SetValue(target, field.FieldType.IsValueType ? Activator.CreateInstance(field.FieldType) : null);

    // The [GoMethodHost] class that holds the methods Go declares on receiver, or null when there is none.
    private static Type? MethodHolderOf(Type receiver) =>
        receiver.Assembly.GetTypes().FirstOrDefault(type =>
            type.GetCustomAttribute<GoMethodHostAttribute>() is { } host && host.Receiver == receiver);

    private static MethodInfo BindLookup(Type flagPackage) =>
        Bind(flagPackage, "Lookup", typeof(@string));

    private static MethodInfo Bind(Type flagPackage, string name, params Type[] parameterTypes) =>
        flagPackage.GetMethod(name, BindingFlags.Public | BindingFlags.Static, binder: null, parameterTypes, modifiers: null) ??
        throw new InvalidOperationException(
            $"testing: the converted flag package does not declare {name}({string.Join(", ", parameterTypes.Select(type => type.Name))}) — " +
            "the test host cannot declare its own command line and a converted TestMain calling flag.Parse() would reject it");

    /// <summary>
    /// The converted <c>flag</c> package's typed package-level registrars, bound once by name.
    /// </summary>
    /// <remarks>
    /// The TYPED registrars are used rather than <c>flag.Func</c>/<c>flag.BoolFunc</c>, whose
    /// <c>funcValue</c> reports an empty <c>String()</c> and is not a <c>flag.Getter</c>. Converted
    /// tests read both — <c>os/exec</c> calls <c>.Value.String()</c> and <c>runtime</c> asserts
    /// <c>.Value.(flag.Getter).Get().(int)</c> — so a definition that parses but cannot report its
    /// value would satisfy <c>flag.Parse</c> and still fail the tests that look.
    /// </remarks>
    private readonly struct Registrar
    {
        private readonly MethodInfo m_lookup;
        private readonly MethodInfo m_bool;
        private readonly MethodInfo m_int;
        private readonly MethodInfo m_uint;
        private readonly MethodInfo m_string;
        private readonly MethodInfo m_duration;
        private readonly Type? m_valueType;
        private readonly MethodInfo? m_var;

        public Registrar(Type flagPackage)
        {
            m_lookup = BindLookup(flagPackage);
            m_bool = Bind(flagPackage, "Bool", typeof(@string), typeof(bool), typeof(@string));
            m_int = Bind(flagPackage, "Int", typeof(@string), typeof(nint), typeof(@string));
            m_uint = Bind(flagPackage, "Uint", typeof(@string), typeof(nuint), typeof(@string));
            m_string = Bind(flagPackage, "String", typeof(@string), typeof(@string), typeof(@string));
            m_duration = Bind(flagPackage, "Duration", typeof(@string), typeof(time_package.Duration), typeof(@string));

            // Var's parameter type is the flag package's OWN Value interface, so unlike every
            // registrar above it cannot be named here — it is a nested type of the package class.
            // Both members are optional: a flag package that declares neither simply leaves the
            // tri-state unavailable and Register falls back, which is why nothing here throws the
            // way Bind does.
            m_valueType = flagPackage.GetNestedType("Value", BindingFlags.Public);
            m_var = m_valueType is null
                ? null
                : flagPackage.GetMethod("Var", BindingFlags.Public | BindingFlags.Static, binder: null,
                    [m_valueType, typeof(@string), typeof(@string)], modifiers: null);
        }

        public void Bool(string name, bool value, string usage) => Define(m_bool, name, value, usage);

        /// <summary>
        /// Declares <paramref name="name"/> as Go's tri-state <c>chattyFlag</c>, returning
        /// <c>false</c> when this flag package offers no way to build a custom <c>Value</c>.
        /// </summary>
        /// <remarks>
        /// <para>
        /// <b>How the host obtains a <c>flag.Value</c> it cannot name.</b> <c>flag.Var</c> needs an
        /// INSTANCE of the converted <c>flag.Value</c> interface, and the host must not reference
        /// <c>flag</c> (see the type's remarks: a compile-time reference does not deploy
        /// <c>flag.dll</c> beside the test hosts whose own package does not import it, and costs
        /// every test project's build a measured +33%). It does not need to: golib's
        /// <see cref="AdapterBinder"/> builds a runtime duck-typing implementation of any converted
        /// named interface over any Go dynamic value, from the two shells go2cs-gen already emits
        /// beside the interface. That is the same machinery every cross-assembly structural
        /// assertion in the corpus resolves through — <c>os.dirFS</c> reaching
        /// <c>io/fs.ReadDirFS</c> is its forcing case — reached here through its public entry
        /// rather than through an assertion.
        /// </para>
        /// <para>
        /// So the dependency stays exactly what it was: <c>flag</c> is bound late, by name, and the
        /// only thing this adds is a Go-shaped value for it to bind to. No assembly, no project
        /// reference, and no dynamic code generation — the reflective shell tier golib calls
        /// "unconditionally available" under Native AOT is the belt when the delegate tier cannot
        /// close a generic over the element type.
        /// </para>
        /// </remarks>
        public bool Chatty(string name, bool verbose, string usage)
        {
            if (m_valueType is null || m_var is null)
                return false;

            // A name the package under test already defined wins, exactly as in Define — and
            // reports success, since the fallback must not redefine it either.
            if (m_lookup.Invoke(null, [(@string)name]) is not null)
                return true;

            ж<ChattyFlag> chatty = new StandardBox<ChattyFlag>(new ChattyFlag { On = verbose });

            if (!AdapterBinder.TryCreate(chatty, m_valueType, out object? value))
                return false;

            m_var.Invoke(null, [value, (@string)name, (@string)usage]);

            return true;
        }

        public void Int(string name, nint value, string usage) => Define(m_int, name, value, usage);

        public void Uint(string name, nuint value, string usage) => Define(m_uint, name, value, usage);

        public void String(string name, string value, string usage) => Define(m_string, name, (@string)value, usage);

        // time.Duration counts NANOSECONDS; a TimeSpan tick is 100 of them.
        public void Duration(string name, TimeSpan value, string usage) =>
            Define(m_duration, name, (time_package.Duration)(value.Ticks * 100L), usage);

        private void Define(MethodInfo registrar, string name, object value, string usage)
        {
            // The converted FlagSet.Var PANICS on a redefinition, so a name the package under test
            // already defined is left alone — its own flag is the one that should win.
            if (m_lookup.Invoke(null, [(@string)name]) is not null)
                return;

            registrar.Invoke(null, [(@string)name, value, (@string)usage]);
        }
    }
}

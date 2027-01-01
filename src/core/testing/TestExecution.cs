// TestExecution.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notices they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - SanitizeName, IsGoSpace, NextSubtestName: INSPIRED BY src/testing/match.go, Go 1.26.11, funcs rewrite, isSpace;
//   method matcher.unique. The same subtest name rewrite and de-duplication.
// - AppendGoEscape: INSPIRED BY src/strconv/quote.go, Go 1.26.11, func appendEscapedRune. The escape forms for a
//   non-printable rune.
// - the rest of the test host's execution model: original go2cs code.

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
/// One running test or subtest — the state behind the <c>*testing.T</c> a converted test body holds.
/// </summary>
/// <remarks>
/// <para>
/// Every <c>t.</c>-something a Go test can call lands here: <c>Fail</c>/<c>FailNow</c>,
/// <c>Skip</c>, <c>Log</c>, <c>Helper</c>, <c>Cleanup</c>, <c>Run</c> (subtests), <c>Parallel</c>,
/// <c>TempDir</c> and <c>Setenv</c>. Instances form a tree — a subtest keeps its parent — because
/// Go's naming, failure propagation and parallel release are all defined over that tree.
/// </para>
/// <para>
/// Each test gets its OWN thread rather than a pool work item, for two independent reasons. A
/// parallel test PARKS its thread until the serial phase completes, and dozens-to-hundreds of
/// parked thread-pool threads would starve the pool — stalling the suite and every converted
/// goroutine the tests spawn, since golib queues those on that same pool. And a dedicated thread
/// can be created with a deliberately huge stack reservation (see <c>TestThreadStackSize</c>):
/// Go goroutine stacks GROW, so deeply recursive test code is legal Go, while a .NET thread's
/// stack is a fixed reservation whose overflow is uncatchable and kills the entire host.
/// </para>
/// <para>
/// <c>FailNow</c> and <c>SkipNow</c> must abandon the test body immediately, which in Go is a
/// <c>runtime.Goexit</c> on the test's goroutine. Here that is <see cref="TestAbortException"/>,
/// thrown on the test's own thread and caught at its root — which is also why several members check
/// they are on the OWNING thread first: Go says those calls are only valid from the test's own
/// goroutine, and honoring them from another one would unwind a stack that is not the test's.
/// </para>
/// <para>
/// The current execution flows to goroutines through an <see cref="AsyncLocal{T}"/>, so a failure
/// raised inside a goroutine the test started can be attributed to the test that started it rather
/// than to whatever happened to be running.
/// </para>
/// </remarks>
public sealed partial class TestExecution
{
    // Go goroutine stacks GROW (to ~1GB on 64-bit), so deeply recursive test code is legal Go —
    // io/fs's TestCVE202230630 legitimately recurses 10,001 frames through globWithLimit before
    // its own depth guard fires. A .NET thread's stack is a FIXED reservation (default ~1MB) and
    // an overflow is uncatchable, killing the whole host. The reservation costs address space only
    // (pages commit on demand), so it is sized at Go's OWN ceiling rather than at a fraction of it.
    //
    // 256MB was not Go-scale, and go/parser is the proof: its parser guards recursion with
    // maxNestLev = 1e5 and TestParseDepthLimit feeds it maxNestLev+1 deliberately, so Go recurses
    // 100,001 levels — about four converted frames each through
    // parseType -> parseFieldDecl -> parseStructType -> tryIdentOrType — before its own guard fires.
    // That is ~400k frames, which 256MB serves only if every frame fits in 671 bytes; the converted
    // frames do not, and the host died with an uncatchable "Stack overflow." partway through the
    // suite, taking every later verdict with it. Matching Go's 1GB maximum makes the host's headroom
    // the same headroom the code was written against.
    private const int TestThreadStackSize = 1024 * 1024 * 1024;

    // A test's log output is a diagnostic, and a diagnostic nobody can read is not one. These two
    // bounds are what stop a runaway test from turning its own output into the thing that kills the
    // host: MaxLogCharacters bounds what ONE execution accumulates, MaxRecordCharacters bounds any
    // single record within it, so neither a storm of small records nor one pathological record can
    // grow the report without limit.
    //
    // Both sit far above any real test's output (Go's own suites report bytes to kilobytes) and far
    // below what breaks a consumer. That gap is not theoretical: System.Text.Json refuses a value
    // near 700 MB, which is exactly how sync/atomic's TestHammerStoreLoad killed this host — a
    // late-goroutine Fatalf storm drove m_logs to a 693 MB join, the join went OutOfMemory inside
    // the fatal path, and the run lost 72 of 108 verdicts because the process died instead of
    // reporting them. Whether the storm won that race was HOST-DEPENDENT, so the package read
    // 104/108 on one machine and 35/108 on another — a false host-dependence the harness owes
    // nobody (coordinator Ruling A, 2026-08-20, which queued this as a bounded robustness fix).
    internal const int MaxLogCharacters = 1 << 20;

    internal const int MaxRecordCharacters = 1 << 16;

    // An oversize record keeps MaxRecordCharacters of its head and RecordTailCharacters of its tail,
    // joined by this marker carrying the count of characters dropped between them.
    internal const int RecordTailCharacters = 1 << 12;

    internal const string RecordTruncatedMarker = " [record truncated: {0} characters dropped] ";

    // The test a goroutine belongs to. Set on the test's own thread, it flows into every goroutine
    // that thread starts (and into theirs, transitively) because ThreadPool.QueueUserWorkItem —
    // golib's goroutine dispatch — captures the ExecutionContext an AsyncLocal lives in.
    private static readonly AsyncLocal<TestExecution?> s_current = new();

    private readonly TestRunner m_runner;
    private readonly TestExecution? m_parent;
    private readonly object m_syncRoot = new();
    // Each cleanup with the stack that registered it (Go's cleanupPc, testing.go:1393).
    private readonly Stack<(Action Cleanup, slice<uintptr> Pc)> m_cleanups = new();
    private readonly List<string> m_logs = [];
    private readonly Dictionary<string, int> m_subtestNames = new(StringComparer.Ordinal);
    private readonly ManualResetEventSlim m_parallelGate = new(false);
    private int m_logCharacters;
    private int m_logsDropped;
    private int m_ownerThread;
    private Goroutine? m_ownerGoroutine;
    // Set when Execute OFFERS the test's twin to Goroutine.RunTwin (DESIGN-mn-test-twin.md). RunTwin may still run the
    // plain body on this thread (a goroutine locked to its thread), so this does not say the twin ran. It need not: a twin
    // moves between carrier threads, so the owner check compares goroutines (OnOwnersGoroutine), and on the fallback the
    // body runs on this thread as the owner goroutine, where the goroutine compare answers as the thread compare would
    // (with no owner goroutine OnOwnersGoroutine is the thread compare). A test whose twin is not offered keeps the
    // thread check.
    private bool m_twinPath;
    private int m_tempDirSequence;

    // Go's common.tempDir (makeTempDir, testing.go:1431): the test's PARENT temp directory, made on the
    // first call and again whenever it no longer exists, its removal registered each time. Under m_syncRoot.
    private string? m_tempDirParent;

    // Go 1.25's common.o (testing.go:1119-1121): the test's Output writer, made on first use here, and
    // its buffered partial line (outputWriter.partial). Both under m_syncRoot.
    private TestOutputWriter? m_outputWriter;
    private readonly List<byte> m_outputPartial = [];

    // Go 1.26's artifactDirOnce / artifactDir / artifactDirErr (testing.go:679-681), under m_syncRoot.
    private bool m_artifactDirMade;
    private string? m_artifactDir;
    private string? m_artifactDirError;

    // Go 1.24's common.ctx / common.cancelCtx (testing.go:666-667), created there eagerly per test.
    // Here it is created on FIRST Context() call instead: the only way to observe the context is to
    // ask for it, and the overwhelming majority of tests never do — an eager context.WithCancel per
    // test would allocate a cancelCtx and a closure for every one of the corpus's thousands of
    // registrations to serve a handful of call sites. m_ctxCanceled preserves the one observable
    // difference laziness could introduce: a Context() asked for DURING the cleanup phase must come
    // back already canceled, exactly as Go's would, rather than freshly live.
    private go.context_package.Context? m_ctx;
    // context.CancelFunc is a delegate of its own (every defined func type is), not Action.
    private go.context_package.CancelFunc? m_cancelCtx;
    private bool m_ctxCanceled;
    private bool m_parallel;
    private bool m_denyParallel;
    // 1 while this test holds a -parallel slot. An int for Interlocked, because two threads can give it back:
    // the test's own (Execute's finally) and the watchdog's (Abandon). Exactly one of them releases it.
    private int m_holdsParallelSlot;
    private bool m_finished;
    private bool m_failed;
    private bool m_skipped;
    private bool m_measurementUnitNoted;

    // The per-test watchdog's claim (TestRunner.WaitBounded; DESIGN-object-lifetime-disclosure.md OQ-L3(b)).
    // Abandon sets it together with m_finished, under m_syncRoot, and reports this test's verdict for it.
    // The CLR cannot stop the test's thread, so the body may still run, call t.Fail or t.Log, start
    // subtests or finish; every path that would report, fail or log for it afterwards reads this flag and
    // does nothing. Go's test was still running there, so none of Go's after-completion panics apply.
    private bool m_abandoned;

    // When the test body last started RUNNING, as a Stopwatch timestamp: in Execute, and again when a
    // parallel test resumes holding its -parallel slot. Zero until then. The per-test deadline counts from
    // here, so a parallel test queued behind -parallel is never charged for its wait.
    //
    // On a TOP-LEVEL test, the one the watchdog reads (its clock root), ChargeClock keeps it instead, and the same
    // rule reaches its subtests: the clock runs while the test's tree is RUNNING (its own body, any test's
    // cleanups, or a -parallel slot held anywhere in it). A PARALLEL top-level test's clock pauses while all that is
    // left is subtests queued for a slot; a sequential one's body holds its clock until it finishes, so that clock
    // runs through its whole tree. Until
    // 2026-10-23 a parallel parent whose body only starts parallel subtests was charged for their whole queue,
    // and with 4 slots TestCheckPtr was abandoned at the 60m deadline with every subtest queued behind other
    // tests. A resume adds to what was charged before the pause, so a body that hangs holding a slot still meets
    // the deadline.
    private long m_runningSince;

    // The top-level test this test's running counts toward (itself for a top-level test), and, on that test, how
    // many activities of its tree hold the clock now and the Stopwatch ticks charged before it last paused. The
    // count and the clock move together under m_clockLock.
    private readonly TestExecution m_clockRoot;
    private readonly object m_clockLock = new();
    private int m_clockHolds;
    private long m_chargedTicks;

    // Every subtest started under this test, for Abandon: a child still in flight is abandoned with it.
    private readonly List<TestExecution> m_children = [];

    internal TestExecution(TestRunner runner, string name, TestExecution? parent, string source, int line, TestRunner.NestedRoot? nestedRoot = null)
    {
        m_runner = runner;
        m_parent = parent;
        m_clockRoot = parent?.m_clockRoot ?? this;
        Name = name;
        Source = source;
        Line = line;
        NestedRoot = nestedRoot ?? parent?.NestedRoot;
        parent?.AddChild(this);
    }

    private void AddChild(TestExecution child)
    {
        lock (m_syncRoot)
            m_children.Add(child);
    }

    /// <summary>Whether the per-test watchdog abandoned this test (see <see cref="Abandon"/>).</summary>
    internal bool Abandoned { get { lock (m_syncRoot) return m_abandoned; } }

    /// <summary>
    /// When the test body last started running (a <see cref="Stopwatch"/> timestamp), or 0 while it has not:
    /// a parallel test parked at its serial-phase gate, or waiting for a <c>-parallel</c> slot, is not running.
    /// </summary>
    internal long RunningSince => Interlocked.Read(ref m_runningSince);

    // The clock the watchdog reads for this test: its top-level test's, or, under a testing.RunTests list, the
    // CALLER's. A list's own top-level tests are never watched; the test that called RunTests is.
    private TestExecution WatchedClock => NestedRoot?.Caller?.WatchedClock ?? m_clockRoot;

    /// <summary>
    /// The instant the per-test watchdog abandons this test's tree if its clock runs on from now, or null when there
    /// is no per-test deadline. testing.T.Deadline reports it when it is earlier than the package deadline.
    /// </summary>
    /// <remarks>
    /// The deadline less what the watched clock has charged so far. A clock that pauses later (a parallel test whose
    /// subtests only queue) or restarts (a test that calls t.Parallel after reading it) moves the abandonment LATER,
    /// never earlier, so a wait sized from this instant always ends before the watchdog does.
    /// </remarks>
    internal DateTime? PerTestDeadlineUtc
    {
        get
        {
            TimeSpan deadline = m_runner.TestDeadline;

            if (deadline <= TimeSpan.Zero)
                return null;

            TestExecution clock = WatchedClock;
            long charged;

            lock (clock.m_clockLock)
            {
                long since = Interlocked.Read(ref clock.m_runningSince);
                charged = since != 0 ? Stopwatch.GetTimestamp() - since : clock.m_chargedTicks;
            }

            return DateTime.UtcNow + (deadline - Stopwatch.GetElapsedTime(0, charged));
        }
    }

    /// <summary>
    /// The per-test watchdog's verdict: this test, and every subtest of it still in flight, did not finish
    /// within the deadline. Reports each as <c>fail</c> marked <see cref="TestEvent.Abandoned"/>, a subtest
    /// before its parent as Go orders them, and counts the failure. Returns false, and reports nothing,
    /// when the test has already claimed its own terminal event.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The claim is the one <see cref="RecordGoroutinePanic"/> and Execute's <c>finally</c> already make:
    /// whichever sets <c>m_finished</c> first under <c>m_syncRoot</c> reports the verdict, and the other
    /// reports nothing. So a test that finishes in the same instant the deadline expires is reported once.
    /// </para>
    /// <para>
    /// The test's thread keeps running; the CLR has no thread abort. Its goroutines are background
    /// threads, so they cannot hold the process at exit, but they can hold a lock or a global a later test
    /// needs. That is what <see cref="TestEvent.AfterAbandoned"/> on every later event makes visible.
    /// </para>
    /// </remarks>
    internal bool Abandon(TimeSpan deadline) => AbandonClaimed(deadline, null);

    private bool AbandonClaimed(TimeSpan deadline, string? abandonedWith)
    {
        string message = abandonedWith is null
            ? $"testing: {Name} did not finish within the per-test deadline ({FormatDeadline(deadline)}); the go2cs test host failed it and went on, and its goroutines may still be running"
            : $"testing: {Name} was still running when {abandonedWith} was abandoned at the per-test deadline ({FormatDeadline(deadline)})";

        double elapsed;
        TestExecution[] children;

        lock (m_syncRoot)
        {
            if (m_finished)
                return false;

            m_finished = true;
            m_failed = true;
            m_abandoned = true;
            AppendLog(message, terminal: true);
            children = m_children.ToArray();
        }

        // The cascade tag first, before ANY verdict of this abandon is reported: an event another parallel test
        // reports while the subtests below are being abandoned already ran beside an abandoned test, and must
        // carry the tag (G's review). Only the root names itself; MarkAbandoned keeps the first test it is given.
        if (abandonedWith is null)
            m_runner.MarkAbandoned(Name);

        // Read before the slot goes back: giving it back can pause the clock this reads, and the verdict would
        // then report 0 s for a test abandoned at the deadline.
        long since = RunningSince;
        elapsed = since == 0 ? 0.0D : Stopwatch.GetElapsedTime(since).TotalSeconds;

        ReleaseParallelSlotOnce();

        // Go reports a subtest's verdict before its parent's.
        foreach (TestExecution child in children)
            child.AbandonClaimed(deadline, abandonedWith ?? Name);

        string? output;
        IReadOnlyList<string>? records;
        int? dropped;

        lock (m_syncRoot)
        {
            output = LogOutput();
            (records, dropped) = LogRecords("fail");
        }

        m_parent?.FailFromChild();

        if (!m_isSynctest)
        {
            ReportEvent(new TestEvent(m_runner.Package, Name, "fail", elapsed, output, Source, Line, records, dropped, Abandoned: true));
            m_runner.Completed(this);
        }

        return true;
    }

    // Go's time.Duration.String() spelling for whole units, which is how the pipeline passes the deadline.
    private static string FormatDeadline(TimeSpan deadline) =>
        deadline.TotalMinutes >= 1.0D && deadline.TotalMinutes == Math.Floor(deadline.TotalMinutes)
            ? $"{(int)deadline.TotalMinutes}m"
            : $"{deadline.TotalSeconds.ToString(CultureInfo.InvariantCulture)}s";

    internal TestRunner Runner => m_runner;

    /// <summary>
    /// The <c>testing.RunTests</c> root this test runs under, inherited by its subtests; null for the
    /// package's own tests. It carries that root's own <c>-test.parallel</c> slots, and a test under it
    /// is no verdict of the package's (see <see cref="TestRunner.Completed"/>).
    /// </summary>
    internal TestRunner.NestedRoot? NestedRoot { get; }

    // Go's c.output (testing.go:661): this test's buffered text, every line already indented four spaces
    // (Go's outputWriter and indenter), its records when it is not chatty and its subtests' reports.
    // Printed after its own `--- FAIL` line by its report, or dropped with a quiet pass. Under m_syncRoot.
    private readonly StringBuilder m_goOutput = new();

    // Go's text output is this test's to print when the run is not --json, and always under a RunTests root
    // whose program redirected os.Stdout (Go's root writes there, and the run hears nothing; see ReportEvent).
    private bool GoText => NestedRoot?.Redirected is not null || !m_runner.Json;

    // Go's chatty printer for the output this test's text goes to: the redirected file's, or stdout's.
    private TestRunner.ChattyPrinter Printer => NestedRoot?.Chatty ?? m_runner.Chatty;

    // Go's `c.chatty != nil`: -test.v (Go's text output prints as it happens).
    private bool Chatty => m_runner.Verbose;

    // Every event goes to the run (results, --json), except under a RunTests root whose program redirected
    // os.Stdout: there the run hears nothing (TestRunner.NestedRoot). Wherever Go's text output is this
    // test's to print (GoText), the event's Go text is printed here as Go's testing package prints it.
    // An infrastructure failure is the host's, and always goes to the run.
    private void ReportEvent(TestEvent testEvent)
    {
        bool redirected = NestedRoot?.Redirected is not null;

        if (!redirected || testEvent.Action is not ("run" or "pass" or "fail" or "skip" or "attr" or "artifacts"))
            m_runner.Report(testEvent);

        if (GoText)
            PrintGoText(testEvent);
    }

    // Go's text for one event: === RUN (t.Run, testing.go:2092), === ATTR (:1616), === ARTIFACTS (:1398) under
    // chatty output, and a terminal event's report (T.report, :2489).
    private void PrintGoText(TestEvent testEvent)
    {
        switch (testEvent.Action)
        {
            case "run":
                if (Chatty)
                    Printer.Updatef(Name, $"=== RUN   {Name}\n");
                break;

            case "attr":
                if (Chatty)
                    Printer.Updatef(Name, $"=== ATTR  {Name} {testEvent.Key} {testEvent.Value}\n");
                break;

            case "artifacts":
                if (Chatty)
                    Printer.Updatef(Name, $"=== ARTIFACTS {Name} {testEvent.Path}\n");
                break;

            case "pass" or "skip" or "fail" or "infrastructure-error":
                Report(testEvent.Action is "fail" or "infrastructure-error" ? "FAIL" : testEvent.Action.ToUpperInvariant(), testEvent.Elapsed);
                break;
        }
    }

    // Go's T.report: a failure always reports, a pass or skip only under chatty output, as
    // "--- %s: %s (%s)\n" followed by the test's buffered output (flushToParent, :815). A top-level test's
    // report goes to the output itself (its parent is the root, whose writer is the output: chatty.Updatef when
    // chatty, a plain write when not); a subtest's goes into its parent's output, four spaces further in (the
    // parent's indenter), to print after the parent's own report line.
    private void Report(string verdict, double elapsed)
    {
        if (verdict != "FAIL" && !Chatty)
        {
            lock (m_syncRoot)
                m_goOutput.Clear();

            return;
        }

        string header = $"--- {verdict}: {Name} ({elapsed.ToString("0.00", CultureInfo.InvariantCulture)}s)\n";
        string block;

        lock (m_syncRoot)
        {
            if (m_logsDropped > 0)
                m_goOutput.Append($"    testing: {m_logsDropped} further log record(s) dropped after {MaxLogCharacters} characters\n");

            block = header + m_goOutput;
            m_goOutput.Clear();
        }

        if (m_parent is null)
        {
            if (Chatty)
                Printer.Updatef(Name, block);
            else
                Printer.Write(block);

            return;
        }

        lock (m_parent.m_syncRoot)
            AppendIndentedLocked(m_parent.m_goOutput, block);
    }

    // Go's outputWriter.writeLine (testing.go:1167): each line of a record prints at once, indented four spaces,
    // while the test runs under chatty output (naming the test first when another printed last), and is buffered
    // into its output otherwise. Callers hold m_syncRoot, as Go's writeLine runs under c.mu.
    private void EmitRecordLocked(string record)
    {
        if (!GoText)
            return;

        StringBuilder lines = new();
        AppendIndentedLocked(lines, record);

        if (Chatty && !m_finished)
            Printer.Printf(Name, lines.ToString());
        else
            m_goOutput.Append(lines);
    }

    // Go's indenter (testing.go:860): every line of `text` four spaces further in, each ending in a newline.
    private static void AppendIndentedLocked(StringBuilder target, string text)
    {
        int start = 0;

        while (start < text.Length)
        {
            int end = text.IndexOf('\n', start);

            if (end < 0)
                end = text.Length;

            target.Append("    ").Append(text.AsSpan(start, end - start).TrimEnd('\r')).Append('\n');
            start = end + 1;
        }
    }

    public string Name { get; }

    public string Source { get; }

    public int Line { get; }

    public bool Failed { get { lock (m_syncRoot) return m_failed; } }

    public bool Skipped { get { lock (m_syncRoot) return m_skipped; } }

    public bool InfrastructureFailed { get; private set; }

    internal Task Completion { get; private set; } = Task.CompletedTask;

    private TaskCompletionSource ParallelSource { get; } = new(TaskCreationOptions.RunContinuationsAsynchronously);

    internal Task ParallelReached => ParallelSource.Task;

    // Go keeps a parent's sub-test bookkeeping under t.mu because t.Run is callable from ANY
    // goroutine (go.dev/issue/64402, whose regression tests are TestConcurrentRun and TestParentRun).
    // This list is that bookkeeping, and it was the ONE member of the per-parent set that was not
    // already guarded: NextSubtestName locks m_syncRoot for the naming counter, TestExecution's own
    // failed/finished accounting locks it, and the child objects are per-child. A bare List<T> whose
    // Add runs on the CALLING goroutine while the parent's wait enumerates it is a torn read on one
    // side and a lost child on the other, so both ends move under the lock the rest of the state
    // already uses. AddParallelChild is the only writer; the wait takes a SNAPSHOT rather than
    // holding the lock across child.Wait(), which would serialise exactly what this exists to allow.
    private readonly List<TestExecution> m_parallelChildren = [];

    internal void AddParallelChild(TestExecution child)
    {
        lock (m_syncRoot)
            m_parallelChildren.Add(child);
    }

    internal TestExecution[] ParallelChildrenSnapshot()
    {
        lock (m_syncRoot)
            return m_parallelChildren.ToArray();
    }

    // testing.(*T).Run, the function that executes Go's `go tRunner(t, f)`.
    private static readonly System.Reflection.MethodBase s_tRunCreator =
        typeof(testing_package).GetMethod(nameof(testing_package.Run),
            [typeof(testing_package.T).MakeByRefType(), typeof(@string), typeof(Action<ж<testing_package.T>>)])!;

    // testing.tRunner, which Execute stands in for (its GoStackRoot).
    private static readonly System.Reflection.MethodBase s_tRunner =
        typeof(TestExecution).GetMethod(nameof(Execute), System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Instance)!;

    internal void Start(Action<ж<testing_package.T>> action)
    {
        TaskCompletionSource completion = new(TaskCreationOptions.RunContinuationsAsynchronously);
        Completion = completion.Task;

        // Each execution gets a DEDICATED thread rather than Task.Run: a parallel test parks its
        // thread on m_parallelGate (and then on the -parallel limiter) until the serial phase
        // completes, and dozens-to-hundreds of parked thread-pool threads would starve the pool
        // (injection is ~1 thread/s) — stalling both the suite and any converted goroutines the
        // tests spawn, which golib queues on that same pool. Dedicated threads keep test parking
        // and goroutine scheduling independent at stdlib-suite scale.
        // Go starts the test's goroutine inside testing.(*T).Run (`go tRunner(t, f)`), from the
        // goroutine that called Run: the main goroutine for a top-level test, the parent test's for a
        // subtest. Read here, on that calling thread.
        Goroutine? creatorGoroutine = Goroutine.Current;

        Thread thread = new(() =>
        {
            // This dedicated thread IS the test's goroutine (Go's tRunner runs every test in one),
            // so mark it as such: runtime.Goexit — which testing.T.FailNow is specified in terms
            // of — is supported from a goroutine and gated from the main goroutine. Its creator is
            // testing.(*T).Run, so a traceback ends with Go's `created by testing.(*T).Run in
            // goroutine N`; the hand-owned testing has no Go position map, so the position line
            // beneath it is Go's unknown one, `?:0`.
            using Goroutine.Scope goroutine = Goroutine.Enter(s_tRunCreator, creatorGoroutine);
            using Goroutine.RunsInScope tRunner = Goroutine.EnterFunction(s_tRunner);

            try
            {
                Execute(action);
            }
            catch (Exception ex)
            {
                // Execute contains its own handling; anything escaping it is a host defect. Contain
                // it here — an unhandled exception on a background thread would hit golib's
                // AppDomain backstop, which prints the report to stderr and exits 2 (like Go):
                // the whole run dies mid-flight with NO result files and every unrelated test
                // killed, instead of one attributed infrastructure failure.
                ReportHostFailure(ex);
            }
            finally
            {
                completion.TrySetResult();
            }
        }, TestThreadStackSize)
        {
            IsBackground = true,
            Name = $"go2cs test: {Name}"
        };

        thread.Start();
    }

    // The containment report is this thread's LAST WORD, so it must not be lost to its own
    // machinery: the interpolation below allocates through the shared char pool, and an exception
    // it raises would escape the containment catch to the AppDomain backstop wearing the REPORT
    // path's stack — the primary exception masked entirely (measured under compare load,
    // 2026-08-28: nine crashes reported only the reporter's own SharedArrayPool NRE; nine
    // primaries unknown). Each fallback asks strictly less of the runtime than the one before it,
    // and the primary's TYPE is written before anything that formats a stack.
    private void ReportHostFailure(Exception primary)
    {
        try
        {
            m_runner.RecordInfrastructureFailure(Name, $"test host failure: {primary}");
        }
        catch (Exception reporterEx)
        {
            try
            {
                Console.Error.Write("test host failure (report path failed): primary ");
                Console.Error.WriteLine(primary.GetType().FullName);
                Console.Error.WriteLine(primary.StackTrace);
                Console.Error.Write("reporter ");
                Console.Error.WriteLine(reporterEx.GetType().FullName);
                Console.Error.WriteLine(reporterEx.StackTrace);
            }
            catch
            {
                // Nothing further can be said on stderr; the record attempt below still runs.
            }

            try
            {
                m_runner.RecordInfrastructureFailure(Name,
                    "test host failure: report path failed; primary exception type and stack are on stderr");
            }
            catch
            {
                // The runner itself cannot record; Completion still resolves in the finally.
            }
        }
    }

    // Gives this test's -parallel slot back if it still holds one. An abandoned parallel test's thread may never
    // finish, so Abandon returns its slot; without that, the parallel tests queued behind it never run. True when
    // this call gave it back.
    private bool ReleaseParallelSlotOnce()
    {
        if (Interlocked.Exchange(ref m_holdsParallelSlot, 0) != 1)
            return false;

        m_runner.ReleaseParallelSlot(NestedRoot);
        ChargeClock(-1);
        return true;
    }

    // Marks the -parallel slot just taken as this test's. Its clock root runs while the slot is held.
    private void TookParallelSlot()
    {
        Volatile.Write(ref m_holdsParallelSlot, 1);
        ChargeClock(+1);
    }

    // One activity of this test's tree starts (+1) or stops (-1) holding its clock root's per-test clock. The first
    // to start resumes the clock where it paused; the last to stop pauses it.
    private void ChargeClock(int delta)
    {
        TestExecution root = m_clockRoot;

        lock (root.m_clockLock)
        {
            int before = root.m_clockHolds;
            root.m_clockHolds = before + delta;
            long now = Stopwatch.GetTimestamp();

            if (before == 0 && root.m_clockHolds > 0)
            {
                Interlocked.Exchange(ref root.m_runningSince, now - root.m_chargedTicks);
            }
            else if (before > 0 && root.m_clockHolds == 0)
            {
                root.m_chargedTicks = now - Interlocked.Read(ref root.m_runningSince);
                Interlocked.Exchange(ref root.m_runningSince, 0);
            }
        }
    }

    // A top-level test parks at the serial-phase gate (t.Parallel): its clock stops, and what its body ran before
    // t.Parallel is not carried into the parallel phase, where the deadline starts again when it holds its slot.
    private void ParkClock()
    {
        lock (m_clockLock)
        {
            m_clockHolds--;
            m_chargedTicks = 0;
            Interlocked.Exchange(ref m_runningSince, 0);
        }
    }

    // The test whose -parallel slot a SEQUENTIAL subtest's chain runs in: its nearest parallel ancestor under the
    // same runner, whose body is blocked in this chain's t.Run. Null when no ancestor is parallel (the serial
    // phase, where Go's count is the main test's, which this host does not keep).
    private TestExecution? SlotLender()
    {
        for (TestExecution? ancestor = m_parent; ancestor is not null && ancestor.NestedRoot == NestedRoot; ancestor = ancestor.m_parent)
        {
            if (ancestor.IsParallel)
                return ancestor;
        }

        return null;
    }

    // Takes back the slot this test lent to a sequential subtest's parallel subtests, once they are done (Go's
    // waitParallel). If the watchdog abandoned this test meanwhile, the slot goes straight back, as Parallel gives
    // back one taken by a test abandoned while it queued.
    private void TakeBackParallelSlot()
    {
        m_runner.AcquireParallelSlot(NestedRoot);
        TookParallelSlot();

        if (Abandoned)
            ReleaseParallelSlotOnce();
    }

    internal void Wait() => Completion.GetAwaiter().GetResult();

    // testing.(*T).Parallel, where a parallel test stands until the serial tests are done.
    private static readonly System.Reflection.MethodBase s_parallelWait =
        typeof(testing_package).GetMethod(nameof(testing_package.Parallel), [typeof(testing_package.T).MakeByRefType()])!;

    // A test's runner stands in testing.(*T).Run, on a channel receive, until the test is done or reaches t.Parallel. A traceback says
    // so, for the leak checkers that pass over the test framework's own goroutines by it (go.uber.org/goleak's isTestStack).
    internal static Goroutine.WaitScope WaitInRun() => Goroutine.WaitIn(s_tRunCreator, WaitReason.ChanReceive);

    internal void ReleaseParallel() => m_parallelGate.Set();

    /// <summary>
    /// Go's <c>common.Fail</c> (testing.go): mark this test failed, propagating to the ancestors
    /// FIRST and only then refusing a call that arrives after this test has finished.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's text, and the ORDER in it is the observable half:
    /// </para>
    /// <code>
    /// func (c *common) Fail() {
    ///     if c.parent != nil { c.parent.Fail() }   // propagate FIRST, unconditionally
    ///     c.mu.Lock()
    ///     defer c.mu.Unlock()
    ///     if c.done { panic("Fail in goroutine after " + c.name + " has completed") }
    ///     c.failed = true
    /// }
    /// </code>
    /// <para>
    /// ORDER. Until 2026-09-06 this checked <c>m_finished</c> first, threw, and NEVER propagated — so
    /// a goroutine failing after its test completed failed NOBODY, while in Go the whole ancestor
    /// chain is marked failed before the panic. That is a VERDICT-visible difference: in Go the parent
    /// test fails, here it did not.
    /// </para>
    /// <para>
    /// KIND. Go PANICS, so a converted <c>recover()</c> can see it and golib's backstop reports it
    /// Go-style. A raw <see cref="InvalidOperationException"/> is invisible to <c>recover()</c> and
    /// lands in the host's INFRASTRUCTURE bucket, which by TestRunner's own definition means "the host
    /// could not run the test" — the opposite of what happened. Same reasoning as <see cref="Log"/>'s.
    /// </para>
    /// <para>
    /// The propagation runs OUTSIDE this execution's lock, as it did before, because
    /// <see cref="FailFromChild"/> takes each ancestor's own lock as it walks — child-then-ancestor,
    /// the one order every path here uses.
    /// </para>
    /// </remarks>
    public void Fail()
    {
        m_parent?.FailFromChild();

        lock (m_syncRoot)
        {
            if (m_finished)
            {
                // The watchdog already failed it, and Go's test was still running: no after-completion panic.
                if (m_abandoned)
                    return;

                throw builtin.panic(FailAfterCompleteText(Name));
            }

            m_failed = true;
        }
    }

    /// <summary>
    /// Go's panic text for a late <c>Fail</c>, composed exactly as testing.go composes it:
    /// <c>"Fail in goroutine after " + c.name + " has completed"</c> — no record appended, unlike
    /// <see cref="LogAfterCompleteText"/>.
    /// </summary>
    internal static string FailAfterCompleteText(string name) =>
        $"Fail in goroutine after {name} has completed";

    public void FailNow()
    {
        if (InOwnersBubble())
        {
            // Go: c.Fail(); c.finished = true; runtime.Goexit() -- on THIS goroutine (see InOwnersBubble).
            Fail();
            throw new GoexitException();
        }

        if (!TryEnsureOwner(nameof(FailNow)))
            return;
        Fail();
        // TestAbortException is Go's runtime.Goexit here, so golib is told a Goexit is unwinding: a panic a
        // deferred call raises during it must not be spliced into runtime.Callers without the Goexit frame.
        GoexitException.MarkGoroutineExiting();
        throw new TestAbortException();
    }

    public void SkipNow()
    {
        if (InOwnersBubble())
        {
            // Go: c.skipped = true; c.finished = true; runtime.Goexit() -- on THIS goroutine.
            lock (m_syncRoot)
                m_skipped = true;
            throw new GoexitException();
        }

        if (!TryEnsureOwner(nameof(SkipNow)))
            return;
        lock (m_syncRoot)
            m_skipped = true;
        GoexitException.MarkGoroutineExiting(); // Go's runtime.Goexit here too (see FailNow).
        throw new TestAbortException();
    }

    /// <summary>
    /// Whether the caller is a goroutine of a <c>synctest</c> bubble whose <c>Run</c> this test's own
    /// goroutine called -- the one place this host's owner rule for <see cref="FailNow"/> and
    /// <see cref="SkipNow"/> is waived.
    /// </summary>
    /// <remarks>
    /// Go checks no owner here at all: <c>FailNow</c> and <c>SkipNow</c> mark the test and
    /// <c>runtime.Goexit</c> whatever goroutine called them. <c>synctest.Run</c> runs its function on a
    /// NEW goroutine, so a <c>t.Skip</c> inside the bubble (net/http's
    /// <c>TestTransportIdleConnRacesRequest/h2unencrypted</c>) ends that goroutine, the bubble then has
    /// no member left, <c>Run</c> returns on the test's goroutine, and the test finishes as skipped.
    /// Refusing it, as <see cref="TryEnsureOwner"/> does for every other goroutine, turned that into an
    /// undisclosable infrastructure error. The waiver is exactly as wide as the bubble: a member unwinds
    /// with <see cref="GoexitException"/>, which ends THAT goroutine (its defers run, and the bubble
    /// counts it exited), where the owner's own <see cref="TestAbortException"/> would unwind a stack
    /// that is not the test's. Anything else off the test's goroutine is still refused.
    /// </remarks>
    private bool InOwnersBubble() =>
        m_ownerGoroutine is not null &&
        !OnOwnersGoroutine() &&
        (SyncTestBubble.Current?.Root == m_ownerGoroutine ||
         // A synctest.Test child (Go 1.25) runs on a bubble MEMBER, not the bubble's root, so its waiver
         // is the same rule keyed on its own bubble: any other goroutine of that bubble may end it.
         m_isSynctest && SyncTestBubble.Current is { } bubble && ReferenceEquals(bubble, m_bubble));

    // Go 1.25's common.isSynctest (testing.go:649): this execution is the T that synctest.Test runs its
    // function with, made by testingSynctestTest inside the bubble; m_bubble is that bubble.
    private bool m_isSynctest;
    private SyncTestBubble? m_bubble;

    // Go's common.cleanupStarted (testing.go:1407's Store): set as the cleanup phase begins.
    private bool m_cleanupStarted;

    internal bool IsSynctest => m_isSynctest;

    private const string ParallelInsideBubbleText = "testing: t.Parallel called inside synctest bubble";
    private const string RunInsideBubbleText = "testing: t.Run called inside synctest bubble";
    private const string RunDuringCleanupText = "testing: t.Run called during t.Cleanup";
    internal const string DeadlineInsideBubbleText = "testing: t.Deadline called inside synctest bubble";

    /// <summary>
    /// Go 1.25's <c>testingSynctestTest</c> (testing.go:2125), the body of testing/synctest's push
    /// linkname: runs <paramref name="action"/> with a new T inside the caller's bubble and reports
    /// whether it passed.
    /// </summary>
    /// <remarks>
    /// <para>
    /// synctest.Test calls this from the bubble's root goroutine. Go starts the child with
    /// <c>go tRunner(t2, f)</c>, so the child is a bubble MEMBER: it shares the bubble's fake clock and
    /// counts in its idle accounting. The host's own test threads are not goroutines a bubble can adopt,
    /// so the child runs on golib's <see cref="Goroutine.Start(Action)"/>, which joins the creator's bubble
    /// at the go statement as Go's newproc does.
    /// </para>
    /// <para>
    /// Go's <c>&lt;-t2.signal</c> is a channel receive, and a bubble root blocked on one is durably
    /// blocked, which is what lets the fake clock advance while the child sleeps. A .NET wait would leave
    /// the root counted as running and the bubble could never go idle, so the signal is a golib channel
    /// made here, inside the bubble.
    /// </para>
    /// </remarks>
    internal bool RunSynctest(Action<ж<testing_package.T>> action)
    {
        lock (m_syncRoot)
        {
            if (m_cleanupStarted)
                throw builtin.panic("testing: synctest.Run called during t.Cleanup");
        }

        TestExecution child = new(m_runner, Name, this, Source, Line)
        {
            m_isSynctest = true,
            m_bubble = SyncTestBubble.Current
        };

        channel<bool> signal = new(1);
        Goroutine.Start(() => child.ExecuteSynctest(action, signal));

        if (!builtin.ᐸꟷ(signal))
        {
            // A parent test finished first (a subtest called FailNow on it): keep aborting up the chain,
            // Go's runtime.Goexit here.
            GoexitException.MarkGoroutineExiting();
            throw new GoexitException();
        }

        return !child.Failed;
    }

    /// <summary>
    /// The synctest child's tRunner: <see cref="Execute"/>, then Go's <c>t.signal &lt;- signal</c>,
    /// false only when a parent finished before this child did (testing.go's errNilPanicOrGoexit walk).
    /// </summary>
    private void ExecuteSynctest(Action<ж<testing_package.T>> action, channel<bool> signal)
    {
        bool ok = true;

        try
        {
            Execute(action);
        }
        catch (Exception ex)
        {
            // Execute contains its own handling; anything escaping it is a host defect (see Start).
            ReportHostFailure(ex);
        }
        finally
        {
            for (TestExecution? ancestor = m_parent; ancestor is not null && ok; ancestor = ancestor.m_parent)
            {
                lock (ancestor.m_syncRoot)
                    ok = !ancestor.m_finished;
            }

            signal.ᐸꟷ(ok);
        }
    }

    /// <summary>
    /// Go's <c>common.logDepth</c> (testing.go:1015-1032): append one record to this test's output,
    /// and when this test has already FINISHED, hand the record to the nearest LIVE ancestor instead
    /// of refusing it.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This host refused every late record until 2026-09-06, and it diverged from Go's contract in
    /// TWO ways at once. Go's own text:
    /// </para>
    /// <code>
    /// if c.done {
    ///     for parent := c.parent; parent != nil; parent = parent.parent {
    ///         parent.mu.Lock()
    ///         defer parent.mu.Unlock()
    ///         if !parent.done {
    ///             parent.output = append(parent.output, parent.decorate(s, depth+1)...)
    ///             return
    ///         }
    ///     }
    ///     panic("Log in goroutine after " + c.name + " has completed: " + s)
    /// }
    /// </code>
    /// <para>
    /// REACHABILITY. Go panics only when NO live ancestor exists, and <c>runTests</c> runs every
    /// top-level test as <c>t.Run</c> on a root <c>T</c> (testing.go:2155-2169, the child's parent
    /// set at :1724), so mid-run there is ALWAYS a live ancestor and Go's panic is effectively
    /// unreachable until the whole run ends. A refusal here therefore fired on a path Go structurally
    /// never takes — and it fires routinely, because <c>internal/testenv.Command</c> installs a
    /// <c>cmd.Cancel</c> closure that calls <c>t.Logf</c> (exec.go:186,199) from <c>os/exec</c>'s
    /// <c>watchCtx</c> goroutine, which can outlive the test that started it.
    /// </para>
    /// <para>
    /// KIND. Go PANICS, so <c>recover()</c> can see it and golib's backstop reports it Go-style and
    /// exits 2. A raw <see cref="InvalidOperationException"/> is invisible to a converted
    /// <c>recover()</c> and lands in the host's INFRASTRUCTURE bucket — which by TestRunner's own
    /// definition means "the host could not run the test", the opposite of what happened. So the
    /// refusal, when it is genuinely owed, is <c>builtin.panic</c> carrying Go's text composed exactly
    /// as testing.go composes it.
    /// </para>
    /// <para>
    /// Two deliberate differences from Go's letter, neither observable. Go holds every ancestor lock
    /// it takes until it returns (its <c>defer</c>s); this walk releases each one before moving on,
    /// which cannot matter because the record is appended INSIDE the lock that proved the ancestor
    /// live. And the appended record keeps this host's existing trailing-newline trim while the PANIC
    /// text carries the caller's string untrimmed, which is what Go's <c>s</c> is.
    /// </para>
    /// </remarks>
    public void Log(string text)
    {
        // Go's destination skips a synctest child (`!c.done && !c.isSynctest`, testing.go:1058): its
        // records go to the test that called synctest.Test.
        if (m_isSynctest && m_parent is not null)
        {
            m_parent.Log(text);
            return;
        }

        lock (m_syncRoot)
        {
            if (!m_finished)
            {
                // Go 1.25's log (testing.go:1047): the destination's buffered Output line goes first.
                FlushPartialOutputLocked();
                AppendLog(text.TrimEnd('\r', '\n'));
                return;
            }

            // An abandoned test's late record has no verdict left to join (see m_abandoned).
            if (m_abandoned)
                return;

            // Child lock, then ancestor locks, outermost-first — the same order FailFromChild takes
            // and the same order Go takes, so this walk cannot invert against either.
            for (TestExecution? ancestor = m_parent; ancestor is not null; ancestor = ancestor.m_parent)
            {
                lock (ancestor.m_syncRoot)
                {
                    if (ancestor.m_finished)
                        continue;

                    ancestor.FlushPartialOutputLocked();
                    ancestor.AppendLog(text.TrimEnd('\r', '\n'));
                    return;
                }
            }

            // The root is live, so Go hands it the record; it prints none, with or without -v. gin's TestH2c logs what
            // http.Serve answered once its listener is closed.
            if (m_runner.RootIsLive)
                return;

            throw builtin.panic(LogAfterCompleteText(Name, text));
        }
    }

    /// <summary>
    /// Go's panic text for a late log with no live ancestor, composed exactly as Go 1.26's
    /// <c>(*common).log</c> composes it (testing.go:1028-1039): the record loses one trailing newline,
    /// its later lines are indented four spaces, and it ends in a newline, before
    /// <c>"Log in goroutine after " + c.name + " has completed: " + s</c>.
    /// </summary>
    /// <remarks>
    /// Composed rather than a constant because Go's own text carries the test's name and the record,
    /// and quoted rather than paraphrased for the reason the Setenv/Parallel texts below are: a
    /// recovered value is compared against the whole string. Go 1.24 used the record unchanged; 1.25
    /// moved the reshaping ahead of the panic.
    /// </remarks>
    internal static string LogAfterCompleteText(string name, string record)
    {
        string s = record.EndsWith('\n') ? record[..^1] : record;
        s = s.Replace("\n", "\n    ") + "\n";
        return $"Log in goroutine after {name} has completed: {s}";
    }

    /// <summary>
    /// Go's <c>(*common).destination</c> (testing.go:1054): this test while it runs, else the nearest
    /// ancestor still running, else null once the test and every parent are done.
    /// </summary>
    private TestExecution? Destination()
    {
        lock (m_syncRoot)
        {
            if (!m_finished)
                return this;
        }

        for (TestExecution? ancestor = m_parent; ancestor is not null; ancestor = ancestor.m_parent)
        {
            lock (ancestor.m_syncRoot)
            {
                if (!ancestor.m_finished)
                    return ancestor;
            }
        }

        return null;
    }

    /// <summary>
    /// Go 1.25's <c>TB.Output</c> (testing.go:1114): one writer per test onto the same log as Log.
    /// </summary>
    internal go.io_package.Writer Output()
    {
        if (Destination() is null && !m_runner.RootIsLive)
            throw builtin.panic($"Output called after {Name} has completed");

        lock (m_syncRoot)
            return m_outputWriter ??= new TestOutputWriter(this);
    }

    /// <summary>
    /// Go's <c>(*outputWriter).Write</c> (testing.go:1136): each complete line is a record, and a
    /// trailing partial line waits for the next write, for Log, or for the end of the test.
    /// </summary>
    /// <remarks>
    /// Go appends a line to the writer's OWN test even when that test is done and only an ancestor is
    /// live (writeLine, :1167), where the late line is never printed; this host does the same, because
    /// a finished execution's records are never reported again. The partial line is kept as BYTES so a
    /// UTF-8 sequence split across two writes decodes whole.
    /// </remarks>
    internal void WriteOutput(ReadOnlySpan<byte> p)
    {
        if (Destination() is null && !m_runner.RootIsLive)
            throw builtin.panic($"Write called after {Name} has completed");

        lock (m_syncRoot)
        {
            int newline;

            while ((newline = p.IndexOf((byte)'\n')) >= 0)
            {
                m_outputPartial.AddRange(p[..newline]);
                AppendLog(Encoding.UTF8.GetString(CollectionsMarshal.AsSpan(m_outputPartial)));
                m_outputPartial.Clear();
                p = p[(newline + 1)..];
            }

            m_outputPartial.AddRange(p);
        }
    }

    /// <summary>Go's <c>flushPartial</c> (testing.go:1096): a buffered partial Output line becomes a record.</summary>
    private void FlushPartialOutputLocked()
    {
        if (m_outputPartial.Count == 0)
            return;

        AppendLog(Encoding.UTF8.GetString(CollectionsMarshal.AsSpan(m_outputPartial)));
        m_outputPartial.Clear();
    }

    /// <summary>
    /// Go 1.25's <c>TB.Attr</c>, after its two refusals (which the caller applies with Errorf): an
    /// <c>attr</c> event under chatty output only, as testing.go:1617-1620 prints its ATTR line.
    /// </summary>
    internal void ReportAttr(string key, string value)
    {
        if (m_runner.Verbose)
            ReportEvent(new TestEvent(m_runner.Package, Name, "attr", Key: key, Value: value));
    }

    /// <summary>
    /// Go 1.26's <c>TB.ArtifactDir</c> (testing.go:1333): made once per test. Returns the directory, or
    /// the error the caller reports as <c>Fatalf("ArtifactDir: %v", err)</c> on every call, as Go does.
    /// </summary>
    /// <remarks>
    /// Without <c>-test.artifacts</c> it is a TempDir child, removed with the test (makeTempDir is what
    /// TempDir uses). With it, Go 1.26.9 builds <c>"/" + pkg + "/" + name</c> and hands it to
    /// <c>filepath.Localize</c>, which refuses the leading slash, so the base is dropped and the directory
    /// is a fresh one directly under <c>&lt;outputdir&gt;/_artifacts</c> (measured with go1.26.9's own
    /// <c>go test -artifacts</c> on 2026-10-14). The host makes that same directory, and reports it as an
    /// <c>artifacts</c> event under chatty output (Go's <c>=== ARTIFACTS</c> line, :1395).
    /// </remarks>
    internal (string? dir, string? error) ArtifactDir()
    {
        bool made = false;

        lock (m_syncRoot)
        {
            if (!m_artifactDirMade)
            {
                m_artifactDirMade = made = true;

                if (!m_runner.Artifacts)
                {
                    (m_artifactDir, m_artifactDirError) = MakeTempDir();
                }
                else
                {
                    try
                    {
                        m_artifactDir = m_runner.MakeArtifactDir();
                    }
                    catch (Exception ex) when (ex is IOException or UnauthorizedAccessException)
                    {
                        m_artifactDirError = ex.Message;
                    }
                }
            }
        }

        if (made && m_runner.Artifacts && m_artifactDir is not null && m_runner.Verbose)
            ReportEvent(new TestEvent(m_runner.Package, Name, "artifacts", Path: m_artifactDir));

        return (m_artifactDir, m_artifactDirError);
    }

    // Go's c.helperNames (testing.go:651-652): the Go names of the functions that called t.Helper. Go keeps their
    // PCs and names them lazily (pcToName); a name is what frameSkip compares, so the name is kept. Under m_syncRoot.
    private readonly HashSet<string> m_helperNames = new(StringComparer.Ordinal);

    // Go's c.creator (testing.go:654, set in T.Run :2065): the stack that called t.Run for this subtest, which
    // frameSkip walks on into when a helper chain reaches tRunner. Null for a top-level test.
    private slice<uintptr>? m_creator;

    // The Go name the host's test body frame reports (Execute's GoStackRoot) -- Go's c.runner.
    private const string RunnerFunction = "testing.tRunner";

    // Go's maxStackLen (testing.go:592).
    private const int MaxStackLen = 50;

    /// <summary>
    /// Go's <c>(*common).Helper</c> (testing.go:1272): marks <paramref name="function"/>, the Go name of the function
    /// that called <c>t.Helper</c>, as a helper of this test, so a record logged from it is attributed to its caller.
    /// A synctest child's helpers are its parent's.
    /// </summary>
    internal void Helper(string function)
    {
        if (m_isSynctest && m_parent is not null)
        {
            m_parent.Helper(function);
            return;
        }

        lock (m_syncRoot)
            m_helperNames.Add(function);
    }

    private bool IsHelper(string function)
    {
        lock (m_syncRoot)
            return m_helperNames.Contains(function);
    }

    /// <summary>
    /// Go's <c>(*common).log</c> (testing.go:1028) for a record a test function logs through <c>T</c>'s API: the
    /// record is decorated with its call site and logged. When the test and every ancestor are done, Go panics
    /// before it decorates, so that panic carries the record as Go composes it (<see cref="Log"/>).
    /// </summary>
    internal void LogFromCaller(string text)
    {
        // Go's destination skips a synctest child (`!c.done && !c.isSynctest`): its records, and its helpers, are
        // the test that called synctest.Test.
        if (m_isSynctest && m_parent is not null)
        {
            m_parent.LogFromCaller(text);
            return;
        }

        if (Destination() is not { } destination)
        {
            Log(text);
            return;
        }

        string s = text.EndsWith('\n') ? text[..^1] : text;
        Log(destination.CallSite() + s.Replace("\n", "\n    "));
    }

    /// <summary>
    /// Go's <c>(*common).callSite</c> (testing.go:1076) over <c>frameSkip</c> (:742): the file and line of the frame
    /// that logged, past this host's own frames and every helper, as <c>"file.go:12: "</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The walk is Go's, over the converted runtime's <c>runtime.Callers</c>, which reports only frames the Go
    /// source declares (each with its Go position). The host's own frames there are <c>runtime.Callers</c> and the
    /// <c>testing.(*T)</c> API it entered through, possibly twice (the <c>ж&lt;T&gt;</c> forwarder reports the
    /// same Go name), and they are passed first, as Go's fixed skip of 3 passes callSite, log and the public
    /// function. Then Go's loop: <c>runtime.gopanic</c> is passed; reaching <c>testing.tRunner</c> (this host's
    /// <see cref="Execute"/>) ends a top-level test's walk at the frame before it, and continues a subtest's into
    /// the stack that called its <c>t.Run</c> with the parent's helpers; the first frame that is not a helper is
    /// the call site.
    /// </para>
    /// <para>
    /// The name is the base name unless <c>-test.fullpath</c>; an unknown file is <c>???</c> and line 0 is 1.
    /// </para>
    /// </remarks>
    internal string CallSite()
    {
        go.runtime_package.Frame frame = FrameSkip();
        string file = frame.File.ToString();

        if (file.Length == 0)
            file = "???";
        else if (!m_runner.FullPath)
            // NIT (G's review): this splits on '/' AND '\' on every OS, where Go's filepath.Base splits only '/' off windows. A
            // frame's file is a Go position (forward slashes) or a C# PDB path, and neither carries a '\' in a name off windows.
            file = file[(file.LastIndexOfAny(['/', '\\']) + 1)..];

        long line = frame.Line == 0 ? 1 : frame.Line;
        return $"{file}:{line.ToString(CultureInfo.InvariantCulture)}: ";
    }

    private go.runtime_package.Frame FrameSkip()
    {
        TestExecution c = this;
        IEnumerator<go.runtime_package.Frame> frames = FramesPastHost(Callers()).GetEnumerator();
        go.runtime_package.Frame first = default, previous = default;
        bool haveFirst = false;

        // Go meets a running cleanup's wrapper frame (c.cleanupName) on the way out and walks on in the stack that
        // registered it; here the next Go frame above a cleanup is tRunner itself, so reaching it while a cleanup
        // runs is that same point, taken once.
        bool cleanupWalked = false;

        while (frames.MoveNext())
        {
            go.runtime_package.Frame frame = frames.Current;
            string function = frame.Function.ToString();

            if (function == "runtime.gopanic")
            {
                previous = frame;
                continue;
            }

            if (!haveFirst)
            {
                first = frame;
                haveFirst = true;
            }

            if (function == RunnerFunction)
            {
                if (!cleanupWalked && c.RunningCleanupPc is { } cleanupPc)
                {
                    cleanupWalked = true;
                    frames = FramesPastHost(cleanupPc).GetEnumerator();
                    previous = frame;
                    continue;
                }

                if (c.m_parent is { } parent && c.m_creator is { } creator)
                {
                    frames = FramesPastHost(creator).GetEnumerator();
                    c = parent;
                    previous = frame;
                    continue;
                }

                return previous;
            }

            if (!c.IsHelper(function))
                return frame;

            previous = frame;
        }

        return first;
    }

    // Go's `runtime.Callers(n, pc[:maxStackLen])`, from here: the host's frames are passed by FramesPastHost.
    internal static slice<uintptr> Callers()
    {
        slice<uintptr> pcs = new(new uintptr[MaxStackLen]);
        nint n = go.runtime_package.Callers(0, pcs);
        return pcs[..(int)n];
    }

    // The Go frames of `pcs` after this host's own: runtime.Callers itself, then the ONE testing API function the
    // caller entered through (Go names a method of a testing type `testing.(*T).Name`), every frame of it: its
    // ж<T> forwarder reports the same Go name. That is Go's fixed skip (callSite + log + the public function, or
    // Callers + Helper, or Callers + Run), so a record a testing method logs through another, as Go's Attr logs
    // through Errorf, is attributed to that method's frame, as Go attributes it.
    internal static IEnumerable<go.runtime_package.Frame> FramesPastHost(slice<uintptr> pcs)
    {
        ж<go.runtime_package.Frames> frames = go.runtime_package.CallersFrames(pcs);
        bool passedCallers = false;
        string? api = null;
        bool pastHost = false;

        while (true)
        {
            (go.runtime_package.Frame frame, bool more) = frames.Value.Next();
            string function = frame.Function.ToString();

            if (!pastHost)
            {
                if (!passedCallers && function == "runtime.Callers")
                {
                    passedCallers = true;
                }
                else if (api is null && IsTestingApiFunction(function))
                {
                    api = function;
                }
                else if (api is null || function != api)
                {
                    pastHost = true;
                }
            }

            if (pastHost && frame.PC != 0)
                yield return frame;

            if (!more)
                yield break;
        }
    }

    private static bool IsTestingApiFunction(string function) =>
        function.StartsWith("testing.(*T).", StringComparison.Ordinal) ||
        function.StartsWith("testing.(*B).", StringComparison.Ordinal) ||
        function.StartsWith("testing.(*F).", StringComparison.Ordinal) ||
        function.StartsWith("testing.(*common).", StringComparison.Ordinal);

    /// <summary>
    /// Records — at most once per test — that a number this test is about was measured in a
    /// different UNIT than the Go declaration reporting it assumes. The note rides the test's
    /// own log output, so it lands beside the assert's own message rather than replacing it.
    /// </summary>
    /// <remarks>
    /// The one caller is <see cref="testing_package.AllocsPerRun"/>. Silently letting a byte
    /// figure be printed by Go's own <c>"got %v allocs"</c> format would present bytes AS a
    /// count, which is the thing that must not happen: a reader — or a later disclosure
    /// decision — has to be able to see which unit the number is in. Attaching it here rather
    /// than at the measurement keeps the seam observable in <c>results.json</c> too, since a
    /// test's log output is carried on its <see cref="TestEvent"/> whatever the verdict.
    /// </remarks>
    internal void NoteMeasurementUnitOnce(string note)
    {
        lock (m_syncRoot)
        {
            if (m_finished || m_measurementUnitNoted)
                return;
            m_measurementUnitNoted = true;
            AppendLog(note);
        }
    }

    public void Cleanup(Action cleanup)
    {
        ArgumentNullException.ThrowIfNull(cleanup);

        // Go's Cleanup keeps `runtime.Callers(2, pc[:])`, the stack that called t.Cleanup, for frameSkip to walk
        // when a record logged from inside the cleanup passes its helpers (testing.go:1386-1404).
        slice<uintptr> pc = Callers();

        lock (m_syncRoot)
        {
            // A cleanup registered after the test completed can never run (the cleanup phase is
            // already over) — reject it instead of silently dropping it. Go panics here too.
            if (m_finished)
            {
                // An abandoned test still running registers into a phase that already ran: drop it.
                if (m_abandoned)
                    return;

                throw new InvalidOperationException($"Cleanup called after {Name} completed");
            }

            m_cleanups.Push((cleanup, pc));
        }
    }

    // Go's c.cleanupPc while a cleanup runs (set by its wrapper, testing.go:1395-1400), null otherwise. Under m_syncRoot.
    private slice<uintptr>? m_cleanupPc;

    private slice<uintptr>? RunningCleanupPc
    {
        get
        {
            lock (m_syncRoot)
                return m_cleanupPc;
        }
    }

    /// <summary>
    /// Go's <c>T.Run</c>. Callable from ANY goroutine, deliberately.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <b>There is no owner-goroutine check here, and its absence is the contract.</b> Go's
    /// <c>testing</c> restricts <c>FailNow</c> and <c>Fatal</c> to the test's own goroutine — a
    /// restriction this host keeps, because those unwind the frame — but it places NO such
    /// restriction on <c>Run</c>. Two of Go's own tests pin that, both regression tests for
    /// go.dev/issue/64402: <c>TestConcurrentRun</c> starts two goroutines that each call
    /// <c>t.Run</c> on the SAME parent, and <c>TestParentRun</c> calls <c>t1.Run</c> from inside
    /// <c>t2</c>'s body.
    /// </para>
    /// <para>
    /// This host refused both until 2026-09-04, and the two refusals failed differently, which is
    /// why only one of them was visible: <c>TestParentRun</c> merely reported an infrastructure
    /// error and lost its inner subtest, while <c>TestConcurrentRun</c> DEADLOCKED — the refused
    /// <c>Run</c> never runs the body, so the body's <c>ready.Done()</c> never happens and the
    /// parent's <c>ready.Wait()</c> blocks until the package deadline kills the whole run. One
    /// defect, one row unmeasurable.
    /// </para>
    /// <para>
    /// What made the check safe to remove is not the reading but the audit behind it: Go keeps a
    /// parent's sub-test bookkeeping under <c>t.mu</c>, and every member of this host's equivalent
    /// set was already guarded except one. <see cref="NextSubtestName"/> locks for the naming
    /// counter, the failed/finished accounting locks, the child objects are per-child — and the
    /// parallel-children list was a bare <c>List&lt;T&gt;</c> written by the calling goroutine and
    /// enumerated by the parent's wait. That list now moves under the same lock
    /// (<see cref="AddParallelChild"/> / <see cref="ParallelChildrenSnapshot"/>); removing the check
    /// without it would have traded a deadlock for a race.
    /// </para>
    /// </remarks>
    public bool Run(string name, Action<ж<testing_package.T>> action)
    {
        // Go 1.25 (testing.go:2051), before the cleanup check.
        if (m_isSynctest)
            throw builtin.panic(RunInsideBubbleText);

        // Go's `if t.cleanupStarted.Load()` (testing.go:2054), Issue 48515.
        lock (m_syncRoot)
        {
            if (m_cleanupStarted)
                throw builtin.panic(RunDuringCleanupText);
        }

        // Go's t.creator (testing.go:2065): the stack that called t.Run, for the child's frameSkip.
        return m_runner.RunChild(this, name, action, Callers());
    }

    // Set by TestRunner.Start before the execution's thread starts.
    internal void SetCreator(slice<uintptr>? creator) => m_creator = creator;

    /// <summary>
    /// Go's <c>common.isParallel</c> for this execution, read under the lock
    /// <see cref="Parallel"/> writes it under.
    /// </summary>
    private bool IsParallel
    {
        get
        {
            lock (m_syncRoot)
                return m_parallel;
        }
    }

    /// <summary>
    /// Go 1.24's <c>T.checkParallel</c> (testing.go:1596): panic if this execution or ANY ancestor has
    /// called <c>t.Parallel</c>, otherwise mark this execution as denying a later <c>t.Parallel</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go walks the whole chain — <c>for c := &amp;t.common; c != nil; c = c.parent</c> — and its own
    /// comment says why: a NON-parallel subtest of a PARALLEL parent still runs concurrently with tests
    /// outside that parent, so it is only serial with respect to its siblings. <c>Setenv</c> and
    /// <c>Chdir</c> mutate the whole process, so the ancestor's parallelism disqualifies the child just
    /// as the child's own would. Checking only this execution's flag — which is what this host did until
    /// 2026-09-03 — accepts exactly the two cases Go's own suite pins,
    /// <c>TestSetenvWithParallelParentBefore</c> and its grand-parent sibling.
    /// </para>
    /// <para>
    /// ⚠ At 1.23.12 this was TWO rules with two texts: <c>Setenv</c> refused a parallel ancestor, and
    /// <c>Parallel</c> refused a prior <c>Setenv</c>. 1.24 made them ONE — a single helper that both
    /// <c>T.Setenv</c> (:1617) and <c>T.Chdir</c> (:1628) call, setting <c>denyParallel</c>, which
    /// <c>T.Parallel</c> (:1540) then tests. The flag this sets is that <c>denyParallel</c>: it is not
    /// "an environment variable was set", which is why the field is no longer named for one.
    /// </para>
    /// </remarks>
    internal void CheckParallel()
    {
        for (TestExecution? execution = this; execution is not null; execution = execution.m_parent)
        {
            if (execution.IsParallel)
                throw builtin.panic(ParallelConflictText);
        }

        // Set BEFORE the caller's process mutation, as Go does (checkParallel returns having set the
        // flag, ahead of common.Setenv / common.Chdir): a later t.Parallel must be refused whether or
        // not that mutation succeeded, because the test has already declared an intent to make one.
        lock (m_syncRoot)
            m_denyParallel = true;
    }

    // Go's panic texts for the Setenv/Chdir/Parallel contract, VERBATIM from testing.go at the pinned
    // go1.24.13. They are quoted rather than composed because Go's own tests compare the recovered
    // value against the whole string with ==, so a paraphrase, a truncation at the semicolon (what this
    // host shipped once), or an interpolated test name all read as "no panic".
    //
    // ⚠ TWO of these were THREE at 1.23.12. That release had one text for "Parallel after Setenv"
    // (testing.go:1448) and another for "Setenv after Parallel" (:1523); 1.24 replaced BOTH with the
    // single parallelConflict (:1530), which names Chdir as well because Chdir joined the contract —
    // T.Chdir does not exist at 1.23.12 at all. Occurrences of either old text anywhere in 1.24.13's
    // testing.go or testing_test.go: zero, measured. They are gone, not deprecated.
    //
    // ⚠ The "called multiple times" text below is NOT part of that replacement. It is UNCHANGED at
    // 1.24.13 (testing.go:1538) and must stay spelled exactly as it is: modernising all three texts
    // together is a wrong change that compiles.
    //
    // ⚠ Go 1.26 renamed the conflict a third time (testing.go:1752): cryptotest.SetGlobalRandom joined the
    // contract through the checkParallel push (testing.cs), so the text names it beside Setenv and Chdir.
    private const string ParallelCalledMultipleTimesText =
        "testing: t.Parallel called multiple times";
    internal const string ParallelConflictText =
        "testing: test using t.Setenv, t.Chdir, or cryptotest.SetGlobalRandom can not use t.Parallel";

    public void Parallel()
    {
        if (!TryEnsureOwner(nameof(Parallel)))
            return;
        lock (m_syncRoot)
        {
            // Go's order, which is observable: isParallel is tested before denyParallel (testing.go
            // :1537 then :1540), so a test that is both already-parallel and deny-marked recovers the
            // "multiple times" text.
            if (m_parallel)
                throw builtin.panic(ParallelCalledMultipleTimesText);
            // Go 1.25 (testing.go:1762): between the two, in Go's order.
            if (m_isSynctest)
                throw builtin.panic(ParallelInsideBubbleText);
            if (m_denyParallel)
                throw builtin.panic(ParallelConflictText);
            m_parallel = true;
        }

        // Go's chatty line as the test parks (testing.go:1797).
        if (GoText && Chatty)
            Printer.Updatef(Name, $"=== PAUSE {Name}\n");

        // Parked at the serial-phase gate the test is not running, so its per-test deadline stops until it
        // resumes below. Without this the parked time, which is every later serial test's, would count.
        if (m_clockRoot == this)
            ParkClock();
        else
            Interlocked.Exchange(ref m_runningSince, 0);
        ParallelSource.TrySetResult();

        using (Goroutine.WaitIn(s_parallelWait, WaitReason.ChanReceive))
            m_parallelGate.Wait();

        // Released from the serial-phase gate; now compete for a -parallel slot so at most
        // Options.Parallel parallel tests RUN simultaneously (Go's -parallel semantics).
        BeforeParallelSlotForGuard?.Invoke(this);
        m_runner.AcquireParallelSlot(NestedRoot);
        TookParallelSlot();

        // The per-test deadline restarts here: the time parked at the gate and queued for a slot is not the test's.
        // A top-level test's clock restarted in TookParallelSlot; a subtest's own is the elapsed time an abandon reports.
        if (m_clockRoot != this)
            Interlocked.Exchange(ref m_runningSince, Stopwatch.GetTimestamp());

        // Go's parallelStart.Add(1): counted here, once the test is released and holds its slot
        // (testing.go:1805, right after t.tstate.waitParallel()), not when Parallel is called.
        Interlocked.Increment(ref s_parallelStart);

        // ABANDONED WHILE QUEUED for the slot (G's review, BLOCKING): the watchdog abandoned this test while it
        // waited above, and its Exchange found no slot to give back, so the slot just taken would be held by a
        // body nobody waits for, and every parallel test queued behind it would wait forever. Give it back and
        // leave without running the body, as FailNow leaves. Abandon sets the flag under m_syncRoot BEFORE its
        // own Exchange, so in every order exactly one side releases. parallelStart was counted above and
        // Execute's finally counts parallelStop, so the pair still balances (AllocsPerRun reads it).
        if (Abandoned)
        {
            ReleaseParallelSlotOnce();
            GoexitException.MarkGoroutineExiting();
            throw new TestAbortException();
        }

        // Go's chatty line as the test resumes, holding its slot (testing.go:1807).
        if (GoText && Chatty)
            Printer.Updatef(Name, $"=== CONT  {Name}\n");
    }

    /// <summary>
    /// GUARD SEAM (GolibTests' TestHostWatchdogTests): runs on the test's own thread after it leaves the
    /// serial-phase gate and before it queues for a <c>-parallel</c> slot, so an arm can hold a test there
    /// until the watchdog has abandoned it. That interleaving is a race no test body can force. Null in
    /// every real run.
    /// </summary>
    internal static Action<TestExecution>? BeforeParallelSlotForGuard { get; set; }

    // Go's process-wide parallel accounting (testing.go:429-430). AllocsPerRun panics while they
    // differ (allocs.go:21), so each is incremented exactly where Go increments it: parallelStart in
    // Parallel above, parallelStop at the end of the test's run (see Execute). Go's binary exits when
    // a test panics, so its deferred increment skips that case (didPanic); this host keeps running
    // after a panicking test, so it counts every finished parallel test, or a later serial
    // AllocsPerRun would panic where Go's would never have been reached.
    private static long s_parallelStart;
    private static long s_parallelStop;

    /// <summary>Whether any parallel test is running: Go's <c>parallelStart != parallelStop</c>.</summary>
    internal static bool ParallelTestsRunning =>
        Interlocked.Read(ref s_parallelStart) != Interlocked.Read(ref s_parallelStop);

    /// <summary>
    /// Go's <c>t.TempDir()</c>: a per-test directory, removed when the test finishes.
    /// </summary>
    /// <remarks>
    /// It lives at the run sandbox's ROOT rather than under the working directory, and the
    /// difference is observable. Go's <c>TempDir</c> goes through <c>os.MkdirTemp("")</c>, so it
    /// lands in the system temp — a location with no <c>go.mod</c> anywhere above it and outside the
    /// package's own directory. Under the working directory it would be neither: the staged ancestry
    /// puts <c>src/go.mod</c> (module std) and a <c>vendor</c> directory above every path inside the
    /// package tree, so a test that runs the toolchain in its own temp directory would have the
    /// module walk terminate at the standard library instead of finding nothing — go/build's
    /// TestImportPackageOutsideModule wants exactly "go.mod file not found in current directory or
    /// any parent directory" and got the vendor-mode error instead. Hoisting it to the run root
    /// restores Go's property, and incidentally keeps <c>.tmp</c> out of the working directory a
    /// test may enumerate.
    /// </remarks>
    public @string TempDir()
    {
        (string? dir, string? error) = MakeTempDir();
        return dir ?? throw new IOException(error);
    }

    /// <summary>
    /// Go 1.26's <c>makeTempDir</c> (testing.go:1431): a numbered child of the test's parent temp
    /// directory, or the error Go's <c>TempDir</c> reports as <c>Fatalf("TempDir: %v", err)</c> and its
    /// <c>ArtifactDir</c> as <c>Fatalf("ArtifactDir: %v", err)</c>.
    /// </summary>
    /// <remarks>
    /// The parent sits under <c>GOTMPDIR</c> when it is set, read through the converted <c>os</c> where
    /// <c>t.Setenv</c> writes it, as Go's <c>os.MkdirTemp(os.Getenv("GOTMPDIR"), pattern)</c> does;
    /// otherwise under the run root, for the reason above. A creation failure is the TEST's, as in Go,
    /// never an infrastructure error: before Go's 64-byte name limit was mirrored (see
    /// <see cref="TempDirName"/>), testing's TestTempDir/aaaa... overflowed the path component and the
    /// host raised it as one.
    /// </remarks>
    internal (string? dir, string? error) MakeTempDir()
    {
        // ⚠ ONE cleanup, registered on the FIRST call, removing the test's PARENT directory — Go's own
        // shape (testing.go:1265-1269), where later calls only number a child inside it and register
        // nothing. A cleanup PER CALL is what this host did until 2026-09-15, and the difference is an
        // ORDER, not an accounting detail: cleanups run LAST-IN-FIRST-OUT, so a Chdir restore registered
        // BETWEEN two TempDir calls ran AFTER the later child's removal, and Windows refuses to delete the
        // directory a process stands in. os's TestChdirAndGetwd is exactly that shape — t.Chdir(t.TempDir())
        // and two more TempDir calls, the last of which it chdirs into — and it failed 3 of 3 on this host
        // with "The process cannot access the file ... because it is being used by another process" while
        // passing under `go test`. Diagnosed at both sources and ruled to Go's shape by COORD 5e2193a59d.
        // The on-disk LAYOUT does not move: the parent is the directory the numbered children already sat in.
        //
        // ⚠ RE-REGISTERED WHEN THE PARENT IS GONE, which is Go's own `nonExistent` test
        // (testing.go:1224-1251 at 1.24.13): each call Stats c.tempDir and, if its removal has already
        // RUN, makes a fresh one and registers its removal again. testing's TestTempDirInCleanup is that
        // shape -- a user Cleanup calling TempDir, registered BEFORE the test's own TempDir -- so under
        // last-in-first-out the parent's removal runs first and the cleanup's TempDir recreates beneath
        // it. With a once-only flag the host created `parent\N` there and registered nothing, leaving it
        // on disk ("Directory ... from user Cleanup still exists"). RunCleanups already drains cleanups
        // registered during the cleanup phase, so the re-registered removal runs.
        try
        {
            string parent;

            lock (m_syncRoot)
            {
                if (m_tempDirParent is null || !Directory.Exists(m_tempDirParent))
                {
                    string gotmpdir = os_package.Getenv("GOTMPDIR").ToString();
                    string made;

                    if (gotmpdir.Length > 0)
                    {
                        // Go's os.MkdirTemp(os.Getenv("GOTMPDIR"), pattern), through the converted os: a parent
                        // unique to this test even when another process runs the same test name under the same
                        // GOTMPDIR, and Go's own error when the directory is missing (MkdirTemp returns Stat's).
                        (@string dir, error err) = os_package.MkdirTemp(gotmpdir, GoTempDirPattern(GoTempDirNamePrefix(Name)));

                        if (err is not null)
                            return (null, err.Error().ToString());

                        made = dir.ToString();
                    }
                    else
                    {
                        // The run root is this run's own sandbox, so the stable name cannot meet another process.
                        made = Path.Combine(m_runner.RunRoot, ".tmp", TempDirName(Name));

                        // Go makes this one with os.MkdirTemp: no other user may enter it.
                        if (OperatingSystem.IsWindows())
                            Directory.CreateDirectory(made);
                        else
                            Directory.CreateDirectory(made, UnixFileMode.UserRead | UnixFileMode.UserWrite | UnixFileMode.UserExecute);
                    }

                    m_tempDirParent = made;
                    Cleanup(() => RemoveAllWithWindowsRetry(made));
                }

                parent = m_tempDirParent;
            }

            // Go's fmt.Sprintf("%s%c%03d", c.tempDir, os.PathSeparator, seq).
            string path = Path.Combine(parent, Interlocked.Increment(ref m_tempDirSequence).ToString("D3", CultureInfo.InvariantCulture));
            Directory.CreateDirectory(path);
            return (path, null);
        }
        catch (Exception ex) when (ex is IOException or UnauthorizedAccessException)
        {
            return (null, ex.Message);
        }
    }

    /// <summary>
    /// <see cref="RemoveAll"/>, retrying the two Windows errors that mean "something still has this
    /// open, briefly" — mirroring Go's own <c>testing.removeAll</c>, which its <c>TempDir</c> cleanup
    /// uses for exactly this reason.
    /// </summary>
    /// <remarks>
    /// On Windows a handle outlives the process that closed it by a short, unpredictable interval —
    /// an antivirus scan, an indexer, or a child process the test spawned and waited for. Go
    /// accommodates that with a bounded retry (go.dev/issue/50051 and 51442) rather than failing the
    /// cleanup, and a host that does not is REPRODUCIBLY less tolerant than the runtime it is
    /// standing in for: os's TestStatLxSymLink drives a WSL child inside its TempDir and its cleanup
    /// failed 3 runs of 3 with <c>ERROR_SHARING_VIOLATION</c> on the directory, while `go test`
    /// passed the same test every time. The timeout and the jittered backoff are Go's.
    /// </remarks>
    private static void RemoveAllWithWindowsRetry(string path)
    {
        TimeSpan timeout = TimeSpan.FromSeconds(2);
        TimeSpan nextSleep = TimeSpan.FromMilliseconds(1);
        DateTime start = default;

        // A test can leave a tree deeper than PATH_MAX (os's TestGetwdDeep does), which RemoveAll's
        // full-path walk cannot name on Unix: re-parent the deep directories within it first.
        LongPathTree.Flatten(path);

        while (true)
        {
            try
            {
                RemoveAll(path);
                return;
            }
            catch (Exception ex) when (IsWindowsRetryable(ex))
            {
                if (start == default)
                {
                    start = DateTime.UtcNow;
                }
                else if (DateTime.UtcNow - start + nextSleep >= timeout)
                {
                    throw;
                }

                Thread.Sleep(nextSleep);
                nextSleep += TimeSpan.FromTicks(Random.Shared.NextInt64(nextSleep.Ticks + 1));
            }
        }
    }

    // ERROR_SHARING_VIOLATION (32) and ERROR_ACCESS_DENIED (5) — the two Go's isWindowsRetryable
    // names. .NET surfaces the first as IOException and the second as UnauthorizedAccessException,
    // both carrying the Win32 code in HResult.
    private static bool IsWindowsRetryable(Exception ex)
    {
        const int ErrorAccessDenied = unchecked((int)0x80070005);
        const int ErrorSharingViolation = unchecked((int)0x80070020);

        return ex is IOException or UnauthorizedAccessException &&
               ex.HResult is ErrorAccessDenied or ErrorSharingViolation;
    }

    // Go's os.RemoveAll semantics for the TempDir cleanup: a reparse point (junction or symlink)
    // is removed as the link itself and never traversed, and a read-only attribute is cleared
    // before a retry the way os.Remove does on Windows. .NET's Directory.Delete(path, true)
    // instead opens some junction targets during its recursive walk -- a junction to an
    // NT-namespace volume root (filepath's TestNTNamespaceSymlink) fails it with
    // UnauthorizedAccessException where Go's cleanup succeeds.
    private static void RemoveAll(string path)
    {
        if (File.Exists(path))
        {
            DeleteEntry(new FileInfo(path));
            return;
        }

        DirectoryInfo directory = new(path);

        if (!directory.Exists)
            return;

        if ((directory.Attributes & FileAttributes.ReparsePoint) == 0)
        {
            foreach (FileSystemInfo entry in directory.GetFileSystemInfos())
            {
                if (entry is DirectoryInfo)
                    RemoveAll(entry.FullName);
                else
                    DeleteEntry(entry);
            }
        }

        DeleteEntry(directory);
    }

    private static void DeleteEntry(FileSystemInfo entry)
    {
        try
        {
            entry.Delete();
        }
        catch (UnauthorizedAccessException) when ((entry.Attributes & FileAttributes.ReadOnly) != 0)
        {
            entry.Attributes &= ~FileAttributes.ReadOnly;
            entry.Delete();
        }
    }

    public void Setenv(string key, string value)
    {
        if (!TryEnsureOwner(nameof(Setenv)))
            return;

        // Go 1.24's T.Setenv is exactly `t.checkParallel(); t.common.Setenv(key, value)`
        // (testing.go:1617) — the refusal and the deny mark are the helper's, not this member's.
        CheckParallel();

        // Write BOTH env stores the corpus reads through. The corpus has two disjoint env-reader
        // paths on the Linux flavor, and a foundational test host must feed both or it fixes one
        // consumer while breaking the other:
        //   - syscall.Getenv reads golib's PRIVATE `envs` copy (syscall/linux/env_unix.cs). This is
        //     what time.LoadLocation reads for ZONEINFO — and t.Setenv writing ONLY the managed
        //     store left ZONEINFO invisible there, so time.TestEnvVarUsage read empty on Linux (R6;
        //     it passed on Windows because there syscall.Getenv reads the same Win32 block the
        //     managed store updates — the two coincide on Windows and diverge on Linux).
        //   - Environment.GetEnvironmentVariable is what internal/godebug's GODEBUG reader observes.
        //     Writing ONLY the syscall store regressed every GODEBUG-driven test (archive/tar's
        //     tarinsecurepath, mime/multipart's multipartmax*, go/types' gotypesalias) — measured.
        // Writing both keeps every reader consistent; each store's previous value is captured and
        // restored on cleanup. (Go itself needs only os.Setenv because its runtime and os share one
        // environ; the managed split is a go2cs-specific fact of the two-store corpus.)
        var (syscallPrevious, syscallHad) = go.syscall_package.Getenv(key);
        string? managedPrevious = Environment.GetEnvironmentVariable(key);

        go.syscall_package.Setenv(key, value);
        Environment.SetEnvironmentVariable(key, value);

        Cleanup(() =>
        {
            if (syscallHad)
                go.syscall_package.Setenv(key, syscallPrevious);
            else
                go.syscall_package.Unsetenv(key);
            Environment.SetEnvironmentVariable(key, managedPrevious);
        });
    }

    /// <summary>
    /// The working directory as Go's <c>os.Getwd</c> answers it, for the host sites where Go's testing
    /// package calls <c>os.Getwd</c>: <see cref="Chdir"/>'s relative case and the artifact root's
    /// <c>filepath.Abs</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// On unix Go's <c>os.Getwd</c> answers <c>$PWD</c> when it is absolute and names the same file as
    /// <c>"."</c>, and getcwd only otherwise. getcwd, which is what <see cref="Directory.GetCurrentDirectory"/>
    /// and <see cref="Path.GetFullPath(string)"/> read, answers the PHYSICAL path. Under a symlinked
    /// directory the two spellings part: darwin's <c>$TMPDIR</c> is under <c>/var</c>, a link to
    /// <c>/private/var</c>, and the host's sandbox sits there. So this calls the converted
    /// <c>os.Getwd</c>, which reads <c>PWD</c> from the converted environment that
    /// <see cref="Setenv"/> and the host's own PWD publication write.
    /// </para>
    /// <para>
    /// Windows keeps <see cref="Directory.GetCurrentDirectory"/>: Go's <c>os.Getwd</c> skips <c>$PWD</c>
    /// there, and the host's windows behaviour stays byte-identical.
    /// </para>
    /// </remarks>
    internal static string GoWorkingDirectory()
    {
        if (OperatingSystem.IsWindows())
            return Directory.GetCurrentDirectory();

        (@string dir, error err) = os_package.Getwd();

        if (err is not null)
            throw new IOException(err.Error().ToString());

        return dir.ToString();
    }

    /// <summary>
    /// Go 1.24's <c>common.Chdir</c> (testing.go:1351) — change the process working directory for
    /// the duration of the test, restoring it on cleanup.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <b>Two deliberate fidelities, and one unavoidable divergence.</b>
    /// </para>
    /// <para>
    /// FIDELITY 1 — <b>Windows sets no PWD, and therefore takes no parallel refusal.</b> Go's switch
    /// skips the <c>c.Setenv("PWD", …)</c> call on windows and plan9 because those platforms do not
    /// use the variable. That has a second, unstated consequence worth naming: <c>Setenv</c> is what
    /// enforces "cannot be used in parallel tests", so on Windows Go performs NO parallel check here
    /// at all. Refusing a parallel Chdir on Windows would be STRICTER than Go and would fail a test
    /// Go passes, so this does not add one — the constraint is inherited exactly where Go inherits
    /// it and absent exactly where Go leaves it absent.
    /// </para>
    /// <para>
    /// FIDELITY 2 — the relative-path case resolves through <see cref="GoWorkingDirectory"/> AFTER
    /// the change, as Go's does through <c>os.Getwd</c>, so PWD records an absolute path rather than
    /// the relative spelling the caller passed. Because <c>os.Getwd</c> reads the still-unchanged
    /// <c>$PWD</c> first, <c>t.Chdir(".")</c> under a symlinked directory keeps PWD's LOGICAL spelling
    /// where getcwd would answer the physical one (testing's TestChdir, "current (relative) with extra
    /// os.Chdir", on darwin).
    /// </para>
    /// <para>
    /// ⚠ DIVERGENCE 1, and it is a HOST DECISION rather than Go fidelity — say so plainly, because
    /// the rest of this comment is fidelity and the two must not be read as the same thing.
    /// <c>TryEnsureOwner</c> below refuses (and FAILS the test on) a call from a goroutine other
    /// than the test's. <b>Go performs no such check in Chdir.</b> It is kept for three reasons:
    /// the working directory is process-global state, which is the class this host already guards
    /// in <see cref="Setenv"/>; Chdir CALLS Setenv on non-Windows, so a non-owner call already
    /// fails there and dropping the check would make the windows and linux flavors disagree; and
    /// Go's own doc declares Chdir unusable in parallel tests, so a cross-goroutine call is outside
    /// its supported envelope either way. It is still STRICTER than Go, which is the thing to
    /// notice if a converted test ever fails here and passes under `go test`.
    /// (<see cref="Context"/> had the same guard copied into it, where none of those reasons hold;
    /// it was removed. See the remark there.)
    /// </para>
    /// <para>
    /// DIVERGENCE 2 — Go holds a <b>directory handle</b> (<c>os.Open(".")</c>) and restores with
    /// <c>oldwd.Chdir()</c>, so the restore survives the original directory being RENAMED under the
    /// test. .NET exposes no managed equivalent, so this captures the old directory's PATH. The
    /// difference is observable only for a test that renames an ancestor of its own starting
    /// directory and then relies on the restore; nothing in the roster does, and the alternative is
    /// a P/Invoke per Chdir call on every flavor. Stated rather than silently accepted.
    /// </para>
    /// </remarks>
    public void Chdir(string dir)
    {
        if (!TryEnsureOwner(nameof(Chdir)))
            return;

        // ⚠ BEFORE the directory is touched, and on EVERY GOOS. Go 1.24's T.Chdir is
        // `t.checkParallel(); t.common.Chdir(dir)` (testing.go:1628), so the refusal precedes the
        // process mutation and does not depend on the PWD write below — which is skipped on windows
        // and plan9. Until 2026-09-16 this host reached a parallel check only by COINCIDENCE, through
        // its own Setenv("PWD", …) on non-Windows, so Chdir-then-Parallel was unrefused on Windows in
        // both directions and refused elsewhere with 1.23's text.
        CheckParallel();

        string previous;

        try
        {
            previous = Directory.GetCurrentDirectory();
        }
        catch (Exception ex)
        {
            Log($"testing: Chdir: {ex.Message}");
            FailNow();
            return;
        }

        try
        {
            Directory.SetCurrentDirectory(dir);
        }
        catch (Exception ex)
        {
            // Go's `c.Fatal(err)`: log, then end the test.
            Log($"testing: Chdir: {ex.Message}");
            FailNow();
            return;
        }

        if (!OperatingSystem.IsWindows())
        {
            string pwd = dir;

            if (!Path.IsPathRooted(pwd))
            {
                try
                {
                    pwd = GoWorkingDirectory();
                }
                catch (Exception ex)
                {
                    Log($"testing: Chdir: {ex.Message}");
                    FailNow();
                    return;
                }
            }

            // Routed through the host's own Setenv so BOTH env stores are written and restored --
            // the two-store split documented on Setenv above applies to PWD like any other name.
            Setenv("PWD", pwd);
        }

        Cleanup(() =>
        {
            // Go panics if the restore fails, and the reasoning carries over unchanged: every later
            // test in this process inherits the working directory, so continuing after a failed
            // restore silently corrupts tests that have nothing to do with this one.
            try
            {
                Directory.SetCurrentDirectory(previous);
            }
            catch (Exception ex)
            {
                throw builtin.panic($"testing.Chdir: {ex.Message}");
            }
        });
    }

    /// <summary>
    /// Go 1.24's <c>common.Context</c> (testing.go:1392) — a context canceled just before this
    /// test's Cleanup-registered functions run, so a cleanup can wait on resources that shut down
    /// on <c>Context.Done</c>.
    /// </summary>
    /// <remarks>
    /// ⚠ <b>There is deliberately NO owner-goroutine check here, and an earlier version had one.</b>
    /// It was copied from <see cref="Setenv"/> because that is the neighbouring method, without
    /// asking whether Go imposes the same restriction. <b>Go's Context is
    /// <c>checkFuzzFn; return c.ctx</c> — no goroutine restriction of any kind</b>, and calling
    /// <c>t.Context()</c> from a spawned goroutine is most of what a test context is FOR. Worse,
    /// <see cref="TryEnsureOwner"/> does not merely return false: it sets InfrastructureFailed and
    /// FAILS the test, so the guard would have turned an ordinary Go pattern into an infrastructure
    /// failure — and the fallback returned <c>Background()</c>, a DIFFERENT context that never
    /// cancels, which is the quieter half of the same defect. Found by re-reading this file after
    /// the b.Loop reset turned out to be invented rather than read; one such error is a reason to
    /// look for the next.
    /// </remarks>
    public go.context_package.Context Context()
    {
        lock (m_syncRoot)
        {
            if (m_ctx is null)
            {
                var (ctx, cancel) = go.context_package.WithCancel(go.context_package.Background());
                m_ctx = ctx;
                m_cancelCtx = cancel;

                // Asked for at or after the cancellation point (a cleanup calling Context()): Go
                // would hand back the context it already canceled, so this one is canceled too.
                // Without this, laziness would be observable as a live context where Go has a dead
                // one -- and a cleanup selecting on Done() would block forever instead of proceeding.
                if (m_ctxCanceled)
                    cancel();
            }

            return m_ctx;
        }
    }

    /// <summary>
    /// Cancels this test's context, if one was ever asked for. Called immediately before the
    /// cleanup phase, which is the point Go's own <c>cancelCtx</c> call sits at (testing.go:1429).
    /// </summary>
    private void CancelContext()
    {
        go.context_package.CancelFunc? cancel;

        lock (m_syncRoot)
        {
            m_ctxCanceled = true;
            cancel = m_cancelCtx;
        }

        // Invoked OUTSIDE the lock: cancellation runs the context's own registered work, and holding
        // m_syncRoot across it would invite a lock-order inversion against anything that cancellation
        // touches which itself calls back into this execution.
        cancel?.Invoke();
    }

    internal string NextSubtestName(string requested)
    {
        string baseName = SanitizeName(requested);
        lock (m_syncRoot)
        {
            int sequence = m_subtestNames.TryGetValue(baseName, out int current) ? current + 1 : 0;
            m_subtestNames[baseName] = sequence;
            // Go names EVERY empty-name subtest by its per-parent sequence alone (#00, #01, …,
            // matching Go's testing.tRunner naming) — the sequence IS the name, never a dedup
            // suffix on a shared "#00" (the old form emitted #00, #00#01, … and every subtest
            // row keyed one-sided against `go test -json`). Duplicate NON-empty names keep the
            // Go dedup form name#NN, byte-identical to before (sort.TestFind's ab/ab#01/ab#02).
            string unique = requested.Length == 0
                ? $"#{sequence:00}"
                : sequence == 0 ? baseName : $"{baseName}#{sequence:00}";
            return $"{Name}/{unique}";
        }
    }

    internal static TestExecution? Current => s_current.Value;

    // Q54: a test body, or a goroutine it started, that dies while holding a converted runtime lock
    // would leave that lock's key orphaned — the next locker would poll forever and the package
    // deadline would be consumed (measured eight times on the runtime row). The protocol poisons
    // every lock the dying THREAD holds so the next locker dies by name instead
    // (runtime/lock_managed_impl.cs); each seam below runs on the dying goroutine's own thread.
    private static void AbandonRuntimeLocks(Exception ex)
    {
        global::go.runtime_package.GoAbandonRuntimeLocksHeldByCurrentThread($"{ex.GetType().Name}: {ex.Message}");
    }

    internal void RecordGoroutineFailure(Exception ex)
    {
        AbandonRuntimeLocks(ex);
        string message = $"unhandled exception on a goroutine started by {Name}: {ex}";
        bool completed;
        bool abandoned;

        lock (m_syncRoot)
        {
            completed = m_finished;
            abandoned = m_abandoned;

            if (!completed)
            {
                InfrastructureFailed = true;
                AppendLog(message);
            }
        }

        // The watchdog's verdict stands: an event naming the test here would replace it as the
        // comparison's terminal status for this test.
        if (abandoned)
            return;

        if (completed)
        {
            // The test already reported its terminal event and was counted; record the late failure
            // at the runner level so it still fails the run and is disclosed as an event.
            m_runner.RecordInfrastructureFailure(Name, message);
        }
        else
        {
            FailFromInfrastructure();
        }
    }

    /// <summary>
    /// Records the panic that is about to end the process against this test, and reports the terminal
    /// event its own thread will now never reach.
    /// </summary>
    /// <remarks>
    /// Unlike <see cref="RecordGoroutineFailure"/> there is no "and the run continues" here: the
    /// caller is inside the fatal path, so marking the execution finished and reporting its verdict
    /// IS the completion. A panic that arrives after the test already reported is recorded at the
    /// runner level instead, exactly as a late infrastructure failure is.
    /// </remarks>
    internal void RecordGoroutinePanic(string report)
    {
        string message = $"panic on a goroutine started by {Name}{Environment.NewLine}{report}";
        bool completed;
        string output;
        IReadOnlyList<string>? records;
        int? dropped;
        bool abandoned;

        lock (m_syncRoot)
        {
            completed = m_finished;
            abandoned = m_abandoned;

            if (!completed)
            {
                // Claim the terminal event here: Execute's finally is on a thread that will be
                // killed mid-test, so nothing else will ever report this execution.
                m_finished = true;
                m_failed = true;
                AppendLog(message, terminal: true);
            }

            output = LogOutput();
            (records, dropped) = LogRecords("fail");
        }

        // The watchdog reported this test already; the runner's package event still says the binary died.
        if (abandoned)
            return;

        if (completed)
        {
            m_runner.RecordInfrastructureFailure(Name, message);
            return;
        }

        m_parent?.FailFromChild();
        ReportEvent(new TestEvent(m_runner.Package, Name, "fail", 0.0D, output, Source, Line, records, dropped));
        m_runner.Completed(this);
    }

    /// <summary>
    /// Appends one record to this execution's log, bounded. Callers must hold <c>m_syncRoot</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Truncation keeps the HEAD, deliberately. A disclosure is matched by a <c>Contains</c> over
    /// this very text (testConversion.go's signature matching), and the message a signature pins is
    /// the FIRST failure — so dropping the tail of a storm keeps every signature that could ever
    /// have matched, while dropping the head would silently unpin disclosed rows.
    /// </para>
    /// <para>
    /// An oversize RECORD keeps its whole <see cref="MaxRecordCharacters"/> head, byte-identical to
    /// the head-only cut, plus its last <see cref="RecordTailCharacters"/>, joined by a marker that
    /// states how many characters were dropped. The tail is a long-running test's last state:
    /// crypto/tls's TestBogoSuite reports the BoGo runner's progress as one record past the cap, and
    /// the head-only cut showed the runner ~70-160 s in as if it were the state at its 600 s wall.
    /// </para>
    /// <para>
    /// <paramref name="terminal"/> marks the one record the head-keeping policy must not apply to:
    /// the goroutine-panic report is appended LAST and is the whole reason the report is being
    /// built at all. It still passes <see cref="MaxRecordCharacters"/>, so the worst case stays
    /// bounded at the aggregate plus one record plus the notice.
    /// </para>
    /// </remarks>
    private void AppendLog(string text, bool terminal = false)
    {
        if (text.Length > MaxRecordCharacters + RecordTailCharacters)
            text = TruncateRecord(text);

        if (!terminal && m_logCharacters >= MaxLogCharacters)
        {
            m_logsDropped++;
            return;
        }

        m_logs.Add(text);
        m_logCharacters += text.Length + Environment.NewLine.Length;
        EmitRecordLocked(text);
    }

    // The head and the tail of an oversize record around the dropped-count marker. Neither cut splits
    // a surrogate pair, so the record stays valid UTF-16 for results.json.
    private static string TruncateRecord(string text)
    {
        int head = MaxRecordCharacters;

        if (char.IsHighSurrogate(text[head - 1]))
            head--;

        int tail = text.Length - RecordTailCharacters;

        if (char.IsLowSurrogate(text[tail]))
            tail++;

        return string.Concat(text.AsSpan(0, head), string.Format(RecordTruncatedMarker, tail - head), text.AsSpan(tail));
    }

    /// <summary>
    /// This execution's log as one string — null when it logged nothing, and stating its own
    /// truncation when the cap dropped anything. Callers must hold <c>m_syncRoot</c>.
    /// </summary>
    /// <remarks>
    /// The notice is part of the output rather than a side channel because the output is what every
    /// consumer sees: a reader diagnosing a failure, and results.json. A truncated report that does
    /// not say so is worse than a long one.
    /// </remarks>
    private string? LogOutput()
    {
        if (m_logs.Count == 0)
            return null;

        string output = string.Join(Environment.NewLine, m_logs);

        if (m_logsDropped == 0)
            return output;

        return $"{output}{Environment.NewLine}testing: {m_logsDropped} further log record(s) dropped after {MaxLogCharacters} characters";
    }

    /// <summary>
    /// This execution's log records as a list, for a terminal <c>fail</c>/<c>skip</c> event (null on
    /// every other terminal, so a passing row's event is unchanged). Callers must hold <c>m_syncRoot</c>.
    /// </summary>
    /// <remarks>
    /// <see cref="LogOutput"/> joins these with <see cref="Environment.NewLine"/>, the same separator a
    /// record can contain, so only this list says where one record ends. A disclosure pins the COUNT:
    /// it is what makes an extra failure beside the pinned one visible (testConversion.go's
    /// record-count pin).
    /// </remarks>
    private (IReadOnlyList<string>? records, int? dropped) LogRecords(string terminal) =>
        terminal is "fail" or "skip" ? (m_logs.ToArray(), m_logsDropped > 0 ? m_logsDropped : null) : (null, null);

    // Go runs every test body from testing.tRunner (testing.go:2036 is its `fn(t)`), and a Callers walk
    // reports that frame here, where the host stands in for it, above runtime.goexit (GoStackRoot).
    [GoStackRoot("testing.tRunner", "testing/testing.go", 2036)]
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private void Execute(Action<ж<testing_package.T>> action)
    {
        Stopwatch timer = Stopwatch.StartNew();
        m_ownerThread = Environment.CurrentManagedThreadId;
        m_ownerGoroutine = Goroutine.Current;
        s_current.Value = this;

        if (m_clockRoot == this)
            ChargeClock(+1);
        else
            Interlocked.Exchange(ref m_runningSince, Stopwatch.GetTimestamp());

        // A synctest child is not a subtest: Go's t.Run prints === RUN, and testingSynctestTest does not.
        if (!m_isSynctest)
            ReportEvent(new TestEvent(m_runner.Package, Name, "run", Source: Source, Line: Line));

        // A running T holds a func, as Go's does, so reflect.DeepEqual of two tests' Ts answers no (testify's suites ask).
        testing_package.T t = new() { Execution = this, Uncomparable = static () => { } };
        try
        {
            ж<testing_package.T> box = new StandardBox<testing_package.T>(t);

            // Under the M:N scheduler a top-level test with a twin runs as its twin, multiplexed (DESIGN-mn-test-twin.md).
            // With the scheduler off nothing below is read: the plain call is today's path, byte for byte.
            // Q54 holds on this path too: a runtime lock the twin takes on a carrier is on the GOROUTINE's held list
            // (runtime/lock_managed_impl.cs, RegisterMounted), which RunTwin's return mounts back on this thread, so
            // the catches below abandon it here as on the plain path (GoroutineRunTwinTests, host-twin-abandons).
            if (GoScheduler.Enabled && m_parent is null && !m_isSynctest && TwinOf(action) is { } twin)
            {
                m_twinPath = true;
                Goroutine.RunTwin(() => action(box), () => twin(box));
            }
            else
            {
                action(box);
            }
        }
        catch (TestAbortException)
        {
        }
        catch (GoexitException)
        {
            // The test's goroutine ended without the test function completing — Go's tRunner
            // detects the same state and reports errNilPanicOrGoexit against the test. FailNow's
            // contract IS this (Go: mark failed, then runtime.Goexit) and it arrives above as a
            // TestAbortException, so a GoexitException here means the test body called
            // runtime.Goexit itself. Go fails the test and then panics the whole binary; failing
            // this one test and letting the run finish keeps the rest of the package measurable.
            Log("test executed panic(nil) or runtime.Goexit");
            Fail();
        }
        catch (PanicException ex)
        {
            AbandonRuntimeLocks(ex);
            Log($"panic: {ex.Message}\n{ex.StackTrace}");
            Fail();
        }
        catch (Exception ex) when (RuntimeErrorPanic.TryAsPanic(ex, out PanicException? panic))
        {
            AbandonRuntimeLocks(panic!);
            Log($"panic: {panic!.Message}\n{panic.StackTrace}");
            Fail();
        }
        catch (Exception ex)
        {
            AbandonRuntimeLocks(ex);
            InfrastructureFailed = true;
            Log(ex.ToString());
            FailFromInfrastructure();
        }
        finally
        {
            // ONE snapshot for both passes: a child added between them would be released and
            // never waited for, which is the lost-child half of the race above.
            TestExecution[] parallelChildren = ParallelChildrenSnapshot();

            // Give the -parallel slot back BEFORE waiting on parallel children (Go's ordering):
            // a parallel parent that held its slot while waiting would deadlock its own children
            // under a small -parallel cap. A test with no parallel children keeps it through its
            // cleanups, below.
            if (parallelChildren.Length > 0)
                ReleaseParallelSlotOnce();

            // Go's tRunner gives a running count back before it waits on parallel subtests, and a SEQUENTIAL test
            // takes one again after them (testing.go, tRunner: t.context.release(), then waitParallel when
            // !t.isParallel). A sequential subtest holds no slot of its own here: its chain runs in its nearest
            // parallel ancestor's, so that one is lent to the subtests. Without it, under a small -parallel cap
            // they wait for the slot their own grandparent holds (-parallel=1 hung where Go 1.26 passes), and the
            // grandparent's clock runs through their whole queue (TestFinalizerOrCleanupDeadlock's shape).
            TestExecution? lender = parallelChildren.Length > 0 && !IsParallel ? SlotLender() : null;
            bool lent = lender?.ReleaseParallelSlotOnce() == true;

            foreach (TestExecution child in parallelChildren)
                child.ReleaseParallel();
            foreach (TestExecution child in parallelChildren)
                child.Wait();

            // Every test's cleanups run on its top-level test's clock, as Go marks the test running while they run,
            // so one that hangs still meets the deadline, even in a parallel subtest whose slot is already back.
            ChargeClock(+1);

            // The slot and the clock are given back in a finally: CancelContext runs the converted context
            // package's cancel outside any catch, and if it threw, a queued parallel test would wait for the slot
            // with its clock stopped and no deadline. (Start contains the exception itself.)
            try
            {
                // Go cancels the test's context immediately before the cleanup phase (testing.go:1429),
                // and the ORDER is the contract, not an implementation detail: Context()'s documented
                // purpose is to let a cleanup wait on resources that shut down on Done(). Cancel after
                // RunCleanups and every such cleanup blocks until its own deadline.
                CancelContext();

                RunCleanups();
            }
            finally
            {
                timer.Stop();

                ChargeClock(-1);

                // Go runs a test's cleanups before it gives the count back when the test has no parallel subtests
                // (tRunner's last defer runs runCleanup, then the first one's release), so under -parallel=1 no
                // sibling starts while they run.
                if (parallelChildren.Length == 0)
                    ReleaseParallelSlotOnce();

                // Go takes the lent count back only after the cleanups (tRunner: runCleanup, then waitParallel), so
                // a sibling queued for the slot can run while they do.
                if (lent)
                    lender!.TakeBackParallelSlot();
            }

            // Go's "Output buffered logs" (testing.go:2015-2018): after the subtests, before the report,
            // this test's buffered partial Output line and each ancestor's become records.
            for (TestExecution? node = this; node is not null; node = node.m_parent)
            {
                lock (node.m_syncRoot)
                    node.FlushPartialOutputLocked();
            }

            // The claim Abandon also makes: if the watchdog reported this test first, its verdict stands and
            // this late finish reports nothing and is not counted again.
            bool abandoned;

            lock (m_syncRoot)
            {
                abandoned = m_abandoned;
                m_finished = true;
            }

            string terminal = InfrastructureFailed ? "infrastructure-error" : Failed ? "fail" : Skipped ? "skip" : "pass";
            string? output;
            IReadOnlyList<string>? records;
            int? dropped;

            lock (m_syncRoot)
            {
                output = LogOutput();
                (records, dropped) = LogRecords(terminal);
            }

            // Go's report: `if t.isSynctest { return // t.parent will handle reporting }`. The child's
            // failure already reached the parent through Fail, and its log records through Log.
            if (!m_isSynctest && !abandoned)
                ReportEvent(new TestEvent(m_runner.Package, Name, terminal, timer.Elapsed.TotalSeconds, output, Source, Line, records, dropped));

            // Go's parallelStop.Add(1) (testing.go:1949): after the cleanups and the parallel subtests,
            // immediately before the test signals its parent, which here is the Completion that
            // Start sets once Execute returns. A synctest child is never parallel (Parallel refuses it).
            bool wasParallel;

            lock (m_syncRoot)
                wasParallel = m_parallel;

            if (wasParallel)
                Interlocked.Increment(ref s_parallelStop);

            if (!m_isSynctest && !abandoned)
                m_runner.Completed(this);
        }
    }

    private void RunCleanups()
    {
        // Go's c.cleanupStarted.Store(true) as runCleanup begins, and its deferred Store(false) as it ends:
        // t.Run and synctest.Test refuse to start in between.
        lock (m_syncRoot)
            m_cleanupStarted = true;

        try
        {
            RunCleanupsLoop();
        }
        finally
        {
            lock (m_syncRoot)
                m_cleanupStarted = false;
        }
    }

    private void RunCleanupsLoop()
    {
        while (true)
        {
            Action cleanup;
            lock (m_syncRoot)
            {
                if (m_cleanups.Count == 0)
                    return;
                (cleanup, m_cleanupPc) = m_cleanups.Pop();
            }

            try
            {
                cleanup();
            }
            catch (TestAbortException)
            {
            }
            catch (Exception ex) when (RuntimeErrorPanic.TryAsPanic(ex, out PanicException? panic))
            {
                lock (m_syncRoot)
                    AppendLog($"cleanup panic: {panic!.Message}\n{panic.StackTrace}");
                FailFromInfrastructure();
            }
            catch (Exception ex)
            {
                InfrastructureFailed = true;
                lock (m_syncRoot)
                    AppendLog($"cleanup failed: {ex}");
                FailFromInfrastructure();
            }
            finally
            {
                // Go's wrapper clears cleanupName and cleanupPc as the cleanup returns (testing.go:1395).
                lock (m_syncRoot)
                    m_cleanupPc = null;
            }
        }
    }

    /// <summary>
    /// The ancestor-propagation path <see cref="Fail"/> and the infrastructure paths walk.
    /// </summary>
    /// <remarks>
    /// <para>
    /// IT HAS NO <c>m_finished</c> CHECK AND DELIBERATELY DOES NOT GET ONE, which is a difference from
    /// Go worth stating rather than repairing. Go propagates by RECURSING THROUGH <c>Fail()</c>
    /// itself, so every ancestor tests its own <c>done</c> and could panic; this walk cannot.
    /// </para>
    /// <para>
    /// The branch would be UNREACHABLE. <c>runTests</c> runs every top-level test as <c>t.Run</c> on a
    /// root <c>T</c> (testing.go:2155-2169, the child's parent set at :1724), so mid-run there is
    /// always a live ancestor — the same structural fact that makes <c>logDepth</c>'s panic
    /// effectively unreachable and that <see cref="Log"/>'s walk is written against. Adding the check
    /// on the strength of symmetry with Go would put a branch in this host that nothing can exercise,
    /// which is the one thing a host with a hand-written test runner least needs.
    /// </para>
    /// <para>
    /// Coordinator ruling, 2026-09-06, on exactly this question: fix the ORDER in <see cref="Fail"/>,
    /// leave the propagation path's omission explained here.
    /// </para>
    /// </remarks>
    private void FailFromChild()
    {
        lock (m_syncRoot)
            m_failed = true;
        m_parent?.FailFromChild();
    }

    private void FailFromInfrastructure()
    {
        lock (m_syncRoot)
            m_failed = true;
        m_parent?.FailFromChild();
    }

    /// <summary>
    /// Verifies the caller is the test's own goroutine for operations Go restricts to it
    /// (FailNow/SkipNow/Run/Parallel/Setenv). A violation is recorded as an infrastructure
    /// failure on THIS execution and the operation becomes a no-op — it must never throw.
    /// </summary>
    /// <remarks>
    /// Throwing here would surface inside foreign converted code: golib's GoFunc exception filter
    /// only captures panic-convertible exceptions (its comment: "Non-panic exceptions fail the
    /// filter and propagate unchanged"), converted goroutines are queued on the bare thread pool
    /// (builtin.goǃ), and golib's AppDomain.UnhandledException backstop prints the report to
    /// stderr and exits 2 (like Go) — terminating the whole run mid-flight with NO result files
    /// and every unrelated test killed. Routing to an infrastructure failure keeps the misuse
    /// disclosed (req §6.1) without throwing into code that cannot handle it. (Fail/Error/Log
    /// intentionally have no owner check — Go permits them from any goroutine.)
    /// </remarks>
    private bool TryEnsureOwner(string operation)
    {
        if (OnOwnersGoroutine())
            return true;

        string message = $"testing: {operation} called from a goroutine other than the test goroutine for {Name}";
        bool completed;

        lock (m_syncRoot)
        {
            completed = m_finished;

            if (!completed)
            {
                InfrastructureFailed = true;
                AppendLog(message);
            }
        }

        if (completed)
        {
            // The owning execution already reported its terminal event and was counted — record
            // the late misuse at the runner level so it still fails the run and emits an event.
            m_runner.RecordInfrastructureFailure(Name, message);
        }
        else
        {
            FailFromInfrastructure();
        }

        return false;
    }

    /// <summary>Whether the caller is this test's own goroutine: the goroutine itself on the twin path, its thread otherwise.</summary>
    private bool OnOwnersGoroutine() =>
        m_twinPath && m_ownerGoroutine is not null
            ? ReferenceEquals(Goroutine.Current, m_ownerGoroutine)
            : Environment.CurrentManagedThreadId == m_ownerThread;

    // Each test method's twin, found once (null: it has none).
    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodInfo, Func<ж<testing_package.T>, GoTask>?> s_twins = new();

    /// <summary>
    /// The twin go2cs-gen generated for a top-level test function: <c>&lt;Name&gt;ꞏtwin</c> in the same type, with the
    /// same parameters, returning <see cref="GoTask"/>, and stamped <see cref="GoTwinOfAttribute"/> with that type and
    /// name. A closure (a subtest literal) is out of this cut and has none here. Read only under the scheduler.
    /// </summary>
    private static Func<ж<testing_package.T>, GoTask>? TwinOf(Action<ж<testing_package.T>> action) =>
        action.Target is not null ? null : s_twins.GetOrAdd(action.Method, static method =>
        {
            if (!method.IsStatic || method.DeclaringType is not { } host)
                return null;

            System.Reflection.MethodInfo? twin = host.GetMethod(method.Name + "ꞏtwin",
                System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.DeclaredOnly,
                binder: null, method.GetParameters().Select(parameter => parameter.ParameterType).ToArray(), modifiers: null);

            if (twin is null || twin.ReturnType != typeof(GoTask) ||
                System.Reflection.CustomAttributeExtensions.GetCustomAttribute<GoTwinOfAttribute>(twin) is not { } stamp ||
                stamp.Host != host || stamp.Name != method.Name)
                return null;

            // AOT-CONSTRUCT: closed-set -- a non-generic method; the delegate type is spelled in source
            return twin.CreateDelegate<Func<ж<testing_package.T>, GoTask>>();
        });

    /// <summary>
    /// Rewrites a subtest name the way Go's <c>testing.rewrite</c> does: whitespace folds to
    /// <c>_</c>, and any rune Go does not consider printable becomes its Go ESCAPE \u2014 the body of
    /// <c>strconv.QuoteRune</c>, so U+001A reads <c>\x1a</c>.
    /// </summary>
    /// <remarks>
    /// The escape is not cosmetic; it is the NAME, and the differential oracle pairs results by name.
    /// Folding a non-printable to U+FFFD instead \u2014 which this did \u2014 made every such subtest a matched
    /// pair of one-sided rows (<c>Go="pass" C#=""</c> beside <c>Go="" C#="pass"</c>), and os's
    /// TestReadStdin has two inputs containing U+001A across 462 subtests: 924 lines that read exactly
    /// like a mass failure and were none, on a top-level test that AGREED. Go's own rule is in
    /// testing/match.go (rewrite/isSpace) and strconv/quote.go (IsPrint/appendEscapedRune).
    /// </remarks>
    private static string SanitizeName(string value)
    {
        if (string.IsNullOrEmpty(value))
            return "#00";

        StringBuilder rewritten = new(value.Length);

        for (int i = 0; i < value.Length; i++)
        {
            int rune = char.IsHighSurrogate(value[i]) && i + 1 < value.Length && char.IsLowSurrogate(value[i + 1])
                ? char.ConvertToUtf32(value[i], value[++i])
                : value[i];

            if (IsGoSpace(rune))
                rewritten.Append('_');
            else if (IsGoPrintable(rune))
                rewritten.Append(char.ConvertFromUtf32(rune));
            else
                AppendGoEscape(rewritten, rune);
        }

        return rewritten.ToString();
    }

    // testing/match.go's isSpace \u2014 deliberately its own list rather than unicode.IsSpace, so the
    // rewrite folds exactly the runes Go folds.
    private static bool IsGoSpace(int rune)
    {
        if (rune < 0x2000)
        {
            return rune is '\t' or '\n' or '\v' or '\f' or '\r' or ' ' or 0x85 or 0xA0 or 0x1680;
        }

        if (rune <= 0x200A)
            return true;

        return rune is 0x2028 or 0x2029 or 0x202F or 0x205F or 0x3000;
    }

    // unicode.IsPrint: letters, marks, numbers, punctuation, symbols, and the ASCII space. Space
    // never reaches here (isSpace claims it first), so the ASCII-space clause is omitted.
    private static bool IsGoPrintable(int rune)
    {
        if (rune > 0x10FFFF)
            return false;

        return CharUnicodeInfo.GetUnicodeCategory(char.ConvertFromUtf32(rune), 0) switch
        {
            UnicodeCategory.UppercaseLetter or UnicodeCategory.LowercaseLetter or
            UnicodeCategory.TitlecaseLetter or UnicodeCategory.ModifierLetter or
            UnicodeCategory.OtherLetter or
            UnicodeCategory.NonSpacingMark or UnicodeCategory.SpacingCombiningMark or
            UnicodeCategory.EnclosingMark or
            UnicodeCategory.DecimalDigitNumber or UnicodeCategory.LetterNumber or
            UnicodeCategory.OtherNumber or
            UnicodeCategory.ConnectorPunctuation or UnicodeCategory.DashPunctuation or
            UnicodeCategory.OpenPunctuation or UnicodeCategory.ClosePunctuation or
            UnicodeCategory.InitialQuotePunctuation or UnicodeCategory.FinalQuotePunctuation or
            UnicodeCategory.OtherPunctuation or
            UnicodeCategory.MathSymbol or UnicodeCategory.CurrencySymbol or
            UnicodeCategory.ModifierSymbol or UnicodeCategory.OtherSymbol => true,
            _ => false
        };
    }

    // strconv's appendEscapedRune, minus the quote/backslash cases a non-printable rune cannot be.
    private static void AppendGoEscape(StringBuilder builder, int rune)
    {
        switch (rune)
        {
            case '\a': builder.Append("\\a"); return;
            case '\b': builder.Append("\\b"); return;
            case '\f': builder.Append("\\f"); return;
            case '\n': builder.Append("\\n"); return;
            case '\r': builder.Append("\\r"); return;
            case '\t': builder.Append("\\t"); return;
            case '\v': builder.Append("\\v"); return;
        }

        if (rune < ' ' || rune == 0x7F)
            builder.Append("\\x").Append(rune.ToString("x2", CultureInfo.InvariantCulture));
        else if (rune > 0x10FFFF)
            builder.Append("\\ufffd");
        else if (rune < 0x10000)
            builder.Append("\\u").Append(rune.ToString("x4", CultureInfo.InvariantCulture));
        else
            builder.Append("\\U").Append(rune.ToString("x8", CultureInfo.InvariantCulture));
    }

    /// <summary>
    /// Builds the per-test directory component of a <see cref="TempDir"/> path -- the sanitized test
    /// name plus a deterministic discriminator that makes the component unique per EXACT name.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <see cref="SanitizeName"/> alone is not a safe path component. It is case-PRESERVING but the
    /// filesystem underneath is case-INSENSITIVE on Windows and macOS, so two tests whose names
    /// differ only by case resolve to ONE directory -- <c>TestFileReaddir</c> and
    /// <c>TestFileReadDir</c> in os's suite, both parallel, each one's <c>t.Cleanup</c> deleting the
    /// other's tree. The whitespace folding has the same shape without any help from the filesystem:
    /// <c>"a b"</c> and <c>"a_b"</c> sanitize to the same string.
    /// </para>
    /// <para>
    /// The discriminator is a hash of the exact name rather than a counter because a temp directory
    /// must be STABLE run to run: the same test always gets the same path, so a failed run's tree is
    /// findable afterwards, and the whole <c>.tmp</c> layout is reproducible. A shared counter would
    /// depend on thread interleaving under <c>-parallel</c> and change every run. Go does not need
    /// this at all -- its <c>TempDir</c> goes through <c>os.MkdirTemp</c>, whose random suffix is
    /// unique by construction but deliberately NOT reproducible.
    /// </para>
    /// <para>
    /// A subtest's name carries <c>/</c> separators, which stay separators here: the component
    /// nests, and the discriminator lands on the leaf, which is the only part a sibling can collide
    /// with. Two names that share a case-folded prefix therefore share the parent directory (already
    /// true, and harmless -- cleanup only ever removes its own leaf) and never the leaf.
    /// </para>
    /// </remarks>
    /// <summary>
    /// The characters Go's <c>TempDir</c> mapper admits beyond ASCII alphanumerics -- its
    /// <c>allowed</c> constant, verbatim from <c>testing.go</c> at the pinned go1.23.12. The
    /// trailing SPACE is Go's and is deliberate.
    /// </summary>
    private const string TempDirAllowedAscii = "!#$%&()+,-.=@^_{}~ ";

    /// <summary>
    /// Go's <c>TempDir</c> name mapper: everything the filesystem or a glob cannot carry is
    /// DROPPED, not escaped.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This is <c>strings.Map(mapper, c.Name())</c> from <c>(*common).TempDir</c>, and Go's own
    /// comment says why it exists: <i>"Drop unusual characters (such as path separators or
    /// characters interacting with globs) from the directory name to avoid surprising
    /// os.MkdirTemp behavior."</i> An ASCII rune survives only if it is alphanumeric or appears in
    /// <see cref="TempDirAllowedAscii"/>; a non-ASCII rune survives only if it is a letter or a
    /// number. Everything else disappears, <c>/</c> included, so a subtest's temp directory is
    /// FLAT exactly as Go's is.
    /// </para>
    /// <para>
    /// The host used <see cref="SanitizeName"/> here, which is Go's <c>testing.rewrite</c> -- the
    /// mapper for a test NAME, which ESCAPES a non-printable rather than dropping it and leaves
    /// <c>:</c>, <c>*</c>, <c>[</c> and <c>]</c> untouched because a name may legitimately carry
    /// them. Two mappers for two jobs, and using the name one for a PATH is what broke four of
    /// Go's own <c>TestTempDir</c> leaves (measured 2026-09-04): <c>test*</c> and
    /// <c>test:subtest</c> could not be created on Windows at all, and <c>test[]</c> was created
    /// fine and then failed the test's own <c>filepath.Glob</c> with "syntax error in pattern",
    /// because the surviving brackets read as a character class in the DIRECTORY part of the
    /// pattern.
    /// </para>
    /// </remarks>
    internal static string GoTempDirPattern(string value)
    {
        StringBuilder builder = new(value.Length);

        foreach (Rune rune in value.EnumerateRunes())
        {
            int codePoint = rune.Value;

            if (codePoint < 0x80)
            {
                if (codePoint is >= '0' and <= '9' or >= 'a' and <= 'z' or >= 'A' and <= 'Z' ||
                    TempDirAllowedAscii.Contains((char)codePoint))
                {
                    builder.Append(rune);
                }

                continue;
            }

            if (Rune.IsLetter(rune) || Rune.IsNumber(rune))
                builder.Append(rune);
        }

        return builder.ToString();
    }

    /// <summary>
    /// Go's mapped pattern plus a deterministic hash of the ORIGINAL name.
    /// </summary>
    /// <remarks>
    /// The hash is this host's, not Go's, and it does the job Go gets from <c>os.MkdirTemp</c>'s
    /// random suffix. The mapper is LOSSY, so two different subtest names can map to one pattern
    /// (<c>test/..</c> and <c>test..</c> both give <c>TestTempDirtest..</c>) and without the hash
    /// they would share a directory; it is taken over the ORIGINAL value for that reason. A
    /// backslash needs no special handling any more -- the mapper drops it, along with every other
    /// separator.
    /// </remarks>
    internal static string TempDirName(string value)
    {
        return $"{GoTempDirPattern(GoTempDirNamePrefix(value))}-{Fnv1a32(value):x8}";
    }

    /// <summary>
    /// Go 1.25's cut (makeTempDir): <i>"Limit length of file names on disk. Invalid runes from slicing are
    /// dropped by strings.Map below."</i> — <c>pattern[:min(len(pattern), 64)]</c>, in BYTES, before mapping.
    /// </summary>
    /// <remarks>
    /// A rune the cut splits decodes to U+FFFD, which <see cref="GoTempDirPattern"/> drops as Go's mapper
    /// drops <c>utf8.RuneError</c>. The hash in <see cref="TempDirName"/> stays over the WHOLE name, so two
    /// long names sharing 64 bytes still get two directories.
    /// </remarks>
    internal static string GoTempDirNamePrefix(string value)
    {
        byte[] bytes = Encoding.UTF8.GetBytes(value);
        return bytes.Length <= 64 ? value : Encoding.UTF8.GetString(bytes, 0, 64);
    }

    /// <summary>
    /// FNV-1a over the UTF-16 code units of <paramref name="value"/>, low byte first.
    /// </summary>
    /// <remarks>
    /// Chosen for being short, dependency-free and identical on every platform and every run --
    /// <see cref="string.GetHashCode()"/> is randomized per process and would give a test a new temp
    /// directory on every run. Eight hex digits keep the path short enough not to crowd Windows'
    /// path limit, which a long subtest name already presses against.
    /// </remarks>
    private static uint Fnv1a32(string value)
    {
        const uint OffsetBasis = 2166136261;
        const uint Prime = 16777619;

        uint hash = OffsetBasis;

        unchecked
        {
            foreach (char ch in value)
            {
                hash = (hash ^ (byte)ch) * Prime;
                hash = (hash ^ (byte)(ch >> 8)) * Prime;
            }
        }

        return hash;
    }
}

/// <summary>
/// Control flow, not an error: thrown to abandon a test body at <c>t.FailNow()</c> / <c>t.SkipNow()</c>,
/// and caught at the root of that test's own thread.
/// </summary>
/// <remarks>
/// Go implements both with <c>runtime.Goexit</c>, which unwinds the test's goroutine while still
/// running its deferred calls. An exception is the managed equivalent — it unwinds and runs
/// <c>finally</c> blocks — and it stays on the test's OWN thread, which is why the members that
/// throw it verify thread ownership first. It carries no message because nothing reports it: the
/// verdict was already recorded before the throw, and reaching a handler that treats this as a
/// failure REASON means it escaped the thread it belongs to. It is a <see cref="GoexitException"/>, so a deferring
/// frame treats it as Go's Goexit; the catches here name this type first, which tells it from the test's own.
/// </remarks>
internal sealed class TestAbortException : GoexitException;

/// <summary>
/// Go 1.25's <c>outputWriter</c> (testing.go:1124): the <see cref="go.io_package.Writer"/> that
/// <c>TB.Output</c> returns. Every write goes to its test's log, line by line.
/// </summary>
internal sealed class TestOutputWriter(TestExecution owner) : go.io_package.Writer
{
    public (nint n, go.error err) Write(go.slice<byte> p)
    {
        owner.WriteOutput(p.ToSpan());
        return (p.Length, default!);
    }
}

// GoTestFrames.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using go.golib;

[module: go.GoManualConversion]

namespace go;

/// <summary>
/// The frames of Go's own <c>testing</c> package this host stands in for, with the lines of testing.go at the pinned
/// go1.26.12: what a traceback of another goroutine prints for a test's goroutine (<see cref="Goroutine.StandIn"/>).
/// </summary>
internal static class GoTestFrames
{
    private const string File = "testing/testing.go";

    // `fn(t)` in tRunner: the bottom of every test's goroutine.
    private static readonly GoStackRootAttribute s_runner = new("testing.tRunner", File, 2036);

    // `if !<-t.signal`: a test that waits for its subtest.
    private static readonly GoStackRootAttribute s_run = new("testing.(*T).Run", File, 2109);

    // `<-t.parent.barrier`: a parallel test that waits for the serial ones.
    private static readonly GoStackRootAttribute s_parallel = new("testing.(*T).Parallel", File, 1803);

    // `<-sub.signal`: a test that waits for its parallel subtests, in tRunner's deferred function.
    private static readonly GoStackRootAttribute s_runnerWait = new("testing.tRunner.func1", File, 1993);

    // The main goroutine below its root test: tRunner(t, func(t *T) {…}) in runTests, called by M.Run.
    private static readonly GoStackRootAttribute s_runTestsLoop = new("testing.runTests.func1", File, 2585);
    private static readonly GoStackRootAttribute s_runTests = new("testing.runTests", File, 2583);
    private static readonly GoStackRootAttribute s_mainRun = new("testing.(*M).Run", File, 2443);

    internal static Goroutine.HostStackScope Runner() => Goroutine.StandIn(WaitReason.Zero, s_runner);

    internal static Goroutine.HostStackScope WaitInRun() => Goroutine.StandIn(WaitReason.ChanReceive, s_run);

    internal static Goroutine.HostStackScope WaitInParallel() => Goroutine.StandIn(WaitReason.ChanReceive, s_parallel);

    internal static Goroutine.HostStackScope WaitForSubtests() => Goroutine.StandIn(WaitReason.ChanReceive, s_runnerWait);

    internal static Goroutine.HostStackScope MainWaitsInRun() =>
        Goroutine.StandIn(WaitReason.ChanReceive, s_run, s_runTestsLoop, s_runner, s_runTests, s_mainRun);

    internal static Goroutine.HostStackScope MainWaitsForSubtests() =>
        Goroutine.StandIn(WaitReason.ChanReceive, s_runnerWait, s_runner, s_runTests, s_mainRun);
}

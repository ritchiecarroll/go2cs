// MainGoexit.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using System.Threading;

namespace go.golib;

/// <summary>
/// <c>runtime.Goexit</c> called from the MAIN goroutine, once main's deferred calls have all run.
/// </summary>
/// <remarks>
/// <para>
/// Go ends <c>main</c> without returning and keeps running the other goroutines. When none of them can run any more,
/// its dead-program check (<c>checkdead</c>, runtime/proc.go) ends the process with status 2: <c>fatal error: no
/// goroutines (main called runtime.Goexit) - deadlock!</c> when none is left, or <c>all goroutines are asleep -
/// deadlock!</c> when the ones left are all blocked. Until then another goroutine can end it with <c>os.Exit</c> or a
/// panic.
/// </para>
/// <para>
/// Here the Goexit travels as a <see cref="GoexitException"/> marked <see cref="GoexitException.FromMain"/>: every
/// deferring frame on main's stack catches it, runs its deferred calls and raises it again (<c>GoFrame</c>). Past the
/// outermost one it reaches golib's unhandled-exception backstop on the main thread, or, for a test binary's TestMain,
/// the test host's catch around it, and parks there (<see cref="Park"/>). The main thread then waits for the other
/// user goroutines to end and reports the fatal error Go reports. The other report, "all goroutines are asleep", comes
/// from the goroutines themselves: a goroutine in a forever wait polls the dead-program check, which counts an exited
/// main as blocked for good (<c>Goroutine.MarkMainExited</c>). docs/DESIGN-goexit-main.md.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class MainGoexit
{
    // The poll period of the park: the wait is for other threads to finish, so its latency is what the fatal report
    // adds after the last goroutine ends.
    private static readonly TimeSpan PollPeriod = TimeSpan.FromMilliseconds(1);

    /// <summary>Go's text for a main that called Goexit with no goroutine left (runtime/proc.go, checkdead).</summary>
    public const string NoGoroutines = "no goroutines (main called runtime.Goexit) - deadlock!";

    /// <summary>
    /// Whether <paramref name="exception"/> is main's Goexit, directly or wrapped by machinery it travelled through
    /// (a faulted Task's <see cref="AggregateException"/>, reflection's invocation wrapper).
    /// </summary>
    public static bool Is(Exception? exception)
    {
        for (Exception? current = exception; current is not null;)
        {
            if (current is GoexitException { FromMain: true })
                return true;

            current = current is AggregateException { InnerExceptions.Count: 1 } aggregate ? aggregate.InnerExceptions[0] : current.InnerException;
        }

        return false;
    }

    /// <summary>
    /// Parks the thread main's Goexit ended on until no other user goroutine is left and no timer is pending that
    /// could start one, then reports Go's fatal error and exits with status 2. Never returns.
    /// </summary>
    [DoesNotReturn]
    public static void Park()
    {
        Goroutine.MarkMainExited();

        while (!NothingLeft() || MainExit.Panicking)
        {
            // A fatal report has begun on another goroutine (a panic, a deadlock, a throw): its owner ends the process,
            // and Go's checkdead never runs beside it.
            if (MainExit.Panicking)
                Thread.Sleep(Timeout.Infinite);

            Thread.Sleep(PollPeriod);
        }

        MainExit.BeginFatal(2);

        // Go writes the line alone: there is no goroutine left to trace.
        string report = $"fatal error: {NoGoroutines}\n";

        try
        {
            Console.Error.Write(report);
            Console.Error.Flush();
        }
        catch (Exception)
        {
        }

        CrashReport.WriteToCrashOutput(report);
        MainExit.FatalReported();
        MainExit.Exit(2);
    }

    /// <summary>
    /// Whether, at one instant, no user goroutine but main is left and no timer is pending that Go would hold in a
    /// timer heap: Go does not run its dead-program check while a heap holds a timer, so a pending
    /// <c>time.AfterFunc</c> (a context's deadline is one) or an armed I/O deadline keeps the program running until it
    /// has fired. A channel timer nobody can be waiting on does not
    /// (<see cref="GoTimer.AnyPendingBesideChannelTimers"/>).
    /// </summary>
    /// <remarks>
    /// The goroutine count is read first and the timers after it, between two equal readings of the deadlock epoch,
    /// which every goroutine's registration moves inside the <c>go</c> statement that creates it. None was left at
    /// the first read and none was registered up to the last, so none was there when the timers were read: the
    /// goroutine a timer starts as it fires, and the timer a goroutine arms before it ends, are each seen by one of
    /// the two reads or by the epoch.
    /// <para>
    /// That rests on the order inside <c>Goroutine.Register</c> and <c>Goroutine.Unregister</c>: a registration moves
    /// the count BEFORE the epoch (with the epoch first, the new epoch could be read twice around the old count), and
    /// the system count moves so that <see cref="Goroutine.UserCount"/> is for a moment one too many, never one too
    /// few: last when a goroutine registers, first when it ends. <c>MainGoexitTests</c> reads that order from the
    /// source and walks every interleaving of the writes with these reads.
    /// </para>
    /// </remarks>
    internal static bool NothingLeft()
    {
        long epoch = Goroutine.DeadlockEpoch;

        // main's registry entry is never removed, so the other user goroutines are the user count less one.
        if (Goroutine.UserCount > 1 || GoTimer.AnyPendingBesideChannelTimers)
            return false;

        return epoch == Goroutine.DeadlockEpoch;
    }
}

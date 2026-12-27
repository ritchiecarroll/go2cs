// WaitSenseTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO.Pipes;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// The premise of N5's sensing (DESIGN-mn-n5-invisible-blocking.md, 3a and prediction I0): a thread blocked in a managed
/// wait reads <see cref="System.Threading.ThreadState.WaitSleepJoin"/> when ANOTHER thread reads its state, and a thread
/// that spins or blocks in native code does not. The M:N monitor relies on that read to retake the P of a carrier stuck
/// in a wait it cannot otherwise see, so this row must hold on every OS the scheduler runs on. It needs no scheduler.
/// </summary>
[TestClass]
public class WaitSenseTests
{
    private const int BlockMs = 1500;

    [DataTestMethod]
    [DataRow("Thread.Sleep")]
    [DataRow("Monitor.Enter")]
    [DataRow("Monitor.Wait")]
    [DataRow("Lock.Enter")]
    [DataRow("SemaphoreSlim.Wait")]
    [DataRow("ManualResetEventSlim.Wait")]
    [DataRow("ManualResetEvent.WaitOne")]
    [DataRow("Task.Wait")]
    public void AManagedWaitReadsWaitSleepJoinFromAnotherThread(string wait)
    {
        object monitor = new();
        Lock gate = new();
        using SemaphoreSlim semaphore = new(0);
        using ManualResetEventSlim slim = new(false);
        using ManualResetEvent manual = new(false);
        TaskCompletionSource source = new();

        Action body = wait switch
        {
            "Thread.Sleep" => () => Thread.Sleep(BlockMs),
            "Monitor.Enter" => () => { lock (monitor) { } },
            "Monitor.Wait" => () => { lock (monitor) Monitor.Wait(monitor, BlockMs); },
            "Lock.Enter" => () => { lock (gate) { } },
            "SemaphoreSlim.Wait" => () => semaphore.Wait(BlockMs),
            "ManualResetEventSlim.Wait" => () => slim.Wait(BlockMs),
            "ManualResetEvent.WaitOne" => () => manual.WaitOne(BlockMs),
            "Task.Wait" => () => source.Task.Wait(BlockMs),
            _ => throw new ArgumentOutOfRangeException(nameof(wait))
        };

        // The contended rows hold the lock on this thread while the other blocks on it.
        bool holdMonitor = wait == "Monitor.Enter";
        bool holdGate = wait == "Lock.Enter";

        if (holdMonitor)
            Monitor.Enter(monitor);

        if (holdGate)
            gate.Enter();

        Thread blocked = new(() => body()) { IsBackground = true, Name = "wait-sense " + wait };

        try
        {
            blocked.Start();

            // The wait may spin first (SemaphoreSlim, ManualResetEventSlim, Lock), and a thread that has yet to block can read
            // WaitSleepJoin for a moment and then run on, so one such read is not the wait: the state has to stay.
            Assert.IsTrue(StaysWithin(blocked, 50, 1000, out string seen), $"{wait}: the blocked thread never stayed WaitSleepJoin for 50 ms; {seen}");
        }
        finally
        {
            if (holdMonitor)
                Monitor.Exit(monitor);

            if (holdGate)
                gate.Exit();

            semaphore.Release();
            slim.Set();
            manual.Set();
            source.TrySetResult();
            lock (monitor) Monitor.PulseAll(monitor);
            blocked.Join(BlockMs * 2);
        }
    }

    [DataTestMethod]
    [DataRow("spin")]
    [DataRow("pipe read")]
    public void ASpinOrANativeBlockDoesNotReadWaitSleepJoin(string kind)
    {
        using AnonymousPipeServerStream server = new(PipeDirection.Out);
        using AnonymousPipeClientStream client = new(PipeDirection.In, server.ClientSafePipeHandle);
        bool stop = false;

        Action body = kind switch
        {
            "spin" => () => { Stopwatch watch = Stopwatch.StartNew(); while (!Volatile.Read(ref stop) && watch.ElapsedMilliseconds < BlockMs) { } },
            "pipe read" => () => { byte[] one = new byte[1]; _ = client.Read(one, 0, 1); },
            _ => throw new ArgumentOutOfRangeException(nameof(kind))
        };

        Thread running = new(() => body()) { IsBackground = true, Name = "wait-sense " + kind };

        try
        {
            running.Start();
            Thread.Sleep(50);
            Assert.IsFalse(SeenWithin(running, 200), $"{kind}: read WaitSleepJoin, so the monitor would sense it ({running.ThreadState})");
        }
        finally
        {
            Volatile.Write(ref stop, true);
            server.WriteByte(1);
            running.Join(BlockMs * 2);
        }
    }

    // Whether every read of the thread's state over some stretch of stayMs, inside the first limitMs, is WaitSleepJoin. seen
    // names the states that were read, how often each was, and the longest such stretch.
    private static bool StaysWithin(Thread thread, int stayMs, int limitMs, out string seen)
    {
        Dictionary<System.Threading.ThreadState, int> reads = [];
        Stopwatch watch = Stopwatch.StartNew();
        long since = -1;
        long longest = 0;

        while (longest < stayMs && watch.ElapsedMilliseconds < limitMs)
        {
            System.Threading.ThreadState state = thread.ThreadState;
            long now = watch.ElapsedMilliseconds;
            reads[state] = reads.GetValueOrDefault(state) + 1;

            if ((state & System.Threading.ThreadState.WaitSleepJoin) == 0)
                since = -1;
            else if (since < 0)
                since = now;
            else
                longest = Math.Max(longest, now - since);

            Thread.Sleep(1);
        }

        seen = $"read {string.Join(", ", reads.Select(read => $"[{read.Key}] {read.Value} times"))}; longest stay {longest} ms";
        return longest >= stayMs;
    }

    private static bool SeenWithin(Thread thread, int ms)
    {
        Stopwatch watch = Stopwatch.StartNew();

        while (watch.ElapsedMilliseconds < ms)
        {
            if ((thread.ThreadState & System.Threading.ThreadState.WaitSleepJoin) != 0)
                return true;

            Thread.Sleep(1);
        }

        return false;
    }
}

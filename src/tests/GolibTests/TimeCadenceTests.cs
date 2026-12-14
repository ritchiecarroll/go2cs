// TimeCadenceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// Package time's cadence, read through the package (time.Sleep, time.NewTicker), where GoTimerTests reads the
// GoTimer heap underneath it. Two properties a converted time.Tick / time.Sleep loop shows on the console:
//
// 1. A time.Sleep is as precise as a timer. Sleep arms the sleeper's own GoTimer, and the service thread waits on a
//    high-resolution waitable timer on windows, so a 5 ms sleep is not rounded up to the 15.6 ms system tick. Same
//    bar as GoTimerTests.AFiringIsCloseToItsDueTime: a median overshoot under 1.5 ms. Go's own time.Sleep(5ms) on
//    windows reads a median 0.3-0.5 ms over (time-cadence investigation, 2026-12-13). On macOS
//    the bar is read against the host's own precise wait in the same pair, as AFiringIsCloseToItsDueTime reads it.
//
// 2. A Ticker drops the ticks a slow receiver misses, as Go's does: the receiver finds ONE tick waiting, and the
//    next arrives on the ticker's phase, not straight after it. A receiver busy 110 ms on a 20 ms ticker reads one
//    tick at once and the next ~10 ms later (Go: ticker 10 ms, busy 55 ms, receives at 55.1-55.9 then 60.1-60.2).
//    A ticker that queued its missed ticks would hand the second one over back to back.
[TestClass]
[DoNotParallelize]
public class TimeCadenceTests
{
    private static long now() => MonotonicClock.Nanoseconds();

    private const long Millisecond = 1_000_000;

    [TestMethod]
    public void ASleepIsCloseToItsDuration()
    {
        // One sleep first, outside the reading: the first arm starts the timer service thread.
        time_package.Sleep(Millisecond);

        List<double> over = new();
        List<double> beyondHost = new();

        for (int i = 0; i < 20; i++)
        {
            long started = now();
            time_package.Sleep(5 * Millisecond);
            double sleepOver = (now() - started - 5 * Millisecond) / 1e6;
            over.Add(sleepOver);

            // macOS: the hosted runners coalesce every wait, so the bar is read against the host's own precise wait
            // in the same pair, as GoTimerTests.AFiringIsCloseToItsDueTime reads it. Elsewhere kernelWait answers false.
            long hostStart = now();

            if (GoTimerTests.kernelWait(5 * Millisecond))
                beyondHost.Add(sleepOver - (now() - hostStart - 5 * Millisecond) / 1e6);
        }

        over.Sort();
        double median = over[over.Count / 2];

        System.Console.WriteLine($"time.Sleep(5ms) overshoot, ms: min {over[0]:F3} median {median:F3} max {over[^1]:F3}");
        Assert.IsTrue(over[0] >= 0, $"a sleep ended {-over[0]:F3} ms EARLY");

        if (beyondHost.Count == over.Count)
        {
            beyondHost.Sort();
            double beyond = beyondHost[beyondHost.Count / 2];
            System.Console.WriteLine($"time.Sleep(5ms) beyond the host's own wait, per pair, ms: median {beyond:F3}");
            Assert.IsTrue(beyond < 1.5, $"median time.Sleep(5ms) overshoot beyond the host's own wait {beyond:F3} ms (absolute median {median:F3} ms)");
        }
        else
        {
            Assert.IsTrue(median < 1.5, $"median time.Sleep(5ms) overshoot {median:F3} ms");
        }
    }

    [TestMethod]
    public void ATickerDropsTheTicksASlowReceiverMisses()
    {
        const long period = 20 * Millisecond;

        // A first ticker outside the reading: the first NewTicker in a process pays its first-use cost, and the phase
        // is fixed when NewTicker reads the clock, so that cost would shift the phase against `started`.
        time_package.NewTicker(period).Stop();

        // Read BEFORE NewTicker: the ticker's phase (its first due time less a period) is then at or after `started`.
        long started = now();
        ж<time_package.Ticker> ticker = time_package.NewTicker(period);

        try
        {
            // Busy, not blocked on the channel: the ticker fires at 20, 40, ... 100 ms with nobody receiving.
            while (now() - started < 110 * Millisecond)
                Thread.SpinWait(100);

            long beforeFirst = now();
            ticker.Value.C.Receive();
            long first = now();
            ticker.Value.C.Receive();
            long second = now();

            double waitFirst = (first - beforeFirst) / 1e6;
            double gap = (second - first) / 1e6;

            System.Console.WriteLine($"ticker 20 ms, receiver busy 110 ms: first receive waited {waitFirst:F3} ms, the second {gap:F3} ms after it");

            Assert.IsTrue(waitFirst < 5, $"no tick was waiting for a receiver that missed five ({waitFirst:F3} ms)");

            // On the ticker's phase (~120 ms) the second tick comes ~10 ms after the first; a queued missed tick would
            // come at once. A quarter period leaves room for the service thread's wake and still separates the two.
            Assert.IsTrue(gap >= period / 4 / 1e6, $"the second tick came {gap:F3} ms after the first: a missed tick was queued, not dropped");
        }
        finally
        {
            ticker.Stop();
        }
    }
}

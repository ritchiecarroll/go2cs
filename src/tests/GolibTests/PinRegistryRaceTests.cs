// PinRegistryRaceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// Pins of ONE address from several threads at once, each from boxes of its own, as goroutines taking `&amp;b[0]` of a
/// shared buffer do (gorilla/websocket's mask loop on a connection several writers share). Every box that is still
/// alive and pinned there must still answer for the address afterwards: a reader holding any of them converts its number
/// back to that box. The registry read the address's latest registrant, kept it beside the table, and then replaced
/// whatever the table held by then, so a box another thread stored in between was in neither the table nor the list.
/// </summary>
[TestClass]
public class PinRegistryRaceTests
{
    private const int Threads = 8;
    private const int PerThread = 200;
    private const int Rounds = 50;

    [TestMethod]
    public void EveryLiveBoxPinnedFromManyThreadsStillAnswersForItsAddress()
    {
        int lost = 0, total = 0, roundsWithALoss = 0;

        for (int round = 0; round < Rounds; round++)
        {
            int before = lost;
            slice<byte> buffer = new(16);
            ж<byte>[][] boxes = new ж<byte>[Threads][];
            uintptr[] addresses = new uintptr[Threads];
            using Barrier start = new(Threads);
            Thread[] threads = new Thread[Threads];

            for (int t = 0; t < Threads; t++)
            {
                int me = t;

                threads[t] = new Thread(() =>
                {
                    ж<byte>[] mine = new ж<byte>[PerThread];
                    start.SignalAndWait();

                    for (int i = 0; i < PerThread; i++)
                    {
                        mine[i] = Ꮡ(buffer, 0);
                        addresses[me] = ManagedPointerTokenRunningCountTests.registered(mine[i]);
                    }

                    boxes[me] = mine;
                });

                threads[t].Start();
            }

            foreach (Thread thread in threads)
                thread.Join();

            nuint address = (nuint)addresses[0];

            for (int t = 0; t < Threads; t++)
            {
                Assert.AreEqual(address, (nuint)addresses[t], "every thread pinned the same address");

                foreach (ж<byte> box in boxes[t])
                {
                    total++;

                    if (ManagedPointerTokens.ResolveWhere(address, held => ReferenceEquals(held, box) ? held : null) is null)
                        lost++;
                }
            }

            if (lost > before)
                roundsWithALoss++;

            GC.KeepAlive(boxes);
            GC.KeepAlive(buffer);
        }

        Console.WriteLine($"READING PinRegistryRace: {lost} of {total} live boxes lost, in {roundsWithALoss} of {Rounds} rounds ({Threads} threads x {PerThread} pins of one address each)");
        Assert.AreEqual(0, lost, $"{lost} of {total} live pinned boxes no longer answer for their address");
    }
}

// DeepPanicCallersTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace go
{
    public static class deeppaniccallers_package
    {
        private static void nothing() { }

        // func level(n int) { defer nothing(); if n == 0 { panic("bottom") }; level(n - 1) }, as the converter writes it.
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static void level(nint n)
        {
            GoFrame ᒐ = default; try {
                builtin.defer(nothing, ref ᒐ);

                if (n == 0)
                    throw builtin.panic("bottom");

                level(n - 1);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); }
        }

        // func handled(n int, handler func()) { defer handler(); level(n) }
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static void handled(nint n, Action handler)
        {
            GoFrame ᒐ = default; try {
                builtin.defer(handler, ref ᒐ);
                level(n);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); }
        }
    }
}

namespace GolibTests
{
    // runtime.Callers in the handler of a panic that left a deep recursion: the frames of every level are the panic's site
    // (PanicException.ExtendSite), and Callers splices them (runtime's splicePanic). It looked for each of them in the whole
    // list from its start, so a hundred thousand levels took 15 s, and it made all of them for a caller that asked for one.
    [TestClass]
    public class DeepPanicCallersTests
    {
        private static T Handled<T>(int depth, Func<T> read)
        {
            T answer = default!;

            Thread thread = new(() => deeppaniccallers_package.handled(depth, () =>
            {
                answer = read();
                builtin.recover();
            }), 256 * 1024 * 1024);

            thread.Start();
            thread.Join();
            return answer;
        }

        private static nuint[] Callers(nint skip, int capacity)
        {
            slice<uintptr> pc = new(new uintptr[capacity]);
            nint count = runtime_package.Callers(skip, pc);
            nuint[] frames = new nuint[count];

            for (nint i = 0; i < count; i++)
                frames[i] = (nuint)pc[i];

            return frames;
        }

        [TestMethod]
        public void AShortBufferTakesTheFirstFramesOfALongOne()
        {
            Handled(60, () =>
            {
                nuint[] all = Callers(0, 1000);

                Assert.IsTrue(all.Length > 60, $"the frames of 60 levels are {all.Length}");

                for (int skip = 0; skip < all.Length; skip += skip < 8 ? 1 : 13)
                {
                    foreach (int capacity in (int[])[1, 2, 5, 59, 61, 64])
                    {
                        nuint[] some = Callers(skip, capacity), expected = all[skip..Math.Min(all.Length, skip + capacity)];

                        // The first frame is Callers' own, whose call here is another than the one above.
                        int from = skip == 0 ? 1 : 0;
                        CollectionAssert.AreEqual(expected[from..], some[from..], $"skip {skip}, room for {capacity}");
                    }
                }

                return true;
            });
        }

        private static double MillisecondsAt(int depth)
        {
            double best = double.MaxValue;

            for (int round = 0; round < 3; round++)
            {
                best = Math.Min(best, Handled(depth, () =>
                {
                    long start = Stopwatch.GetTimestamp();
                    Assert.IsTrue(Callers(0, 2 * depth).Length > depth);
                    return Stopwatch.GetElapsedTime(start).TotalMilliseconds;
                }));
            }

            return best;
        }

        [TestMethod]
        public void WhatTheFramesOfADeepPanicTakeGrowsWithItsDepthAndNotWithTheSquare()
        {
            MillisecondsAt(500);

            double small = MillisecondsAt(5_000), large = MillisecondsAt(80_000);

            // Sixteen times the depth. With the square it was over two hundred times.
            Assert.IsTrue(large < 80 * small, $"the frames of 5,000 levels take {small:N1} ms and those of 80,000 {large:N1} ms, {large / small:N1} times as long");
        }
    }
}

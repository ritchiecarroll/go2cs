// LiveStackTests.cs - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace go
{
    public static class livestack_package
    {
        // Every frame runtime.Callers gives for each skip and buffer size, the whole stack taken and then its top. Both ways call from
        // the one line, so equal frames are equal pcs.
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static void both(List<(string asked, nuint[] whole, nuint[] top)> seen, string where, nint[] skips, nint[] sizes)
        {
            foreach (nint skip in skips)
            {
                foreach (nint size in sizes)
                {
                    nuint[][] ways = new nuint[2][];

                    for (int way = 0; way < 2; way++)
                    {
                        bool was = runtime_package.GoCallersReadTheWholeStack(way == 0);
                        slice<uintptr> pc = new(new uintptr[size]);
                        nint n = runtime_package.Callers(skip, pc);

                        runtime_package.GoCallersReadTheWholeStack(was);
                        ways[way] = new nuint[n];

                        for (nint i = 0; i < n; i++)
                            ways[way][i] = (nuint)pc[i];
                    }

                    seen.Add(($"{where}, skip {skip}, room for {size}", ways[0], ways[1]));
                }
            }
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static nint down(nint n, Action bottom)
        {
            if (n == 0)
            {
                bottom();
                return 0;
            }

            return down(n - 1, bottom) + 1;
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static void sorting(Action once)
        {
            slice<nint> data = new nint[] { 2, 1 };
            bool done = false;

            sort_package.Slice(data, (i, j) =>
            {
                if (!done)
                {
                    done = true;
                    once();
                }

                return data[i] < data[j];
            });
        }
    }
}

namespace GolibTests
{
    // runtime.Callers reads the top of the stack through an internal class of .NET (runtime's livestack_impl.cs). These tests hold that
    // the class has what is needed, that the frames are those of the whole stack, and that the top is what is read.
    [TestClass]
    [DoNotParallelize]
    public class LiveStackTests
    {
        private static readonly nint[] s_skips = [-1, 0, 1, 2, 3, 5, 9, 14, 40, 300, 1500, 2990, 3010, 100_000, nint.MaxValue];
        private static readonly nint[] s_sizes = [1, 2, 3, 8, 33, 64, 700, 5000];

        [TestMethod]
        public void ThisDotNetHasWhatReadingTheTopNeeds() =>
            Assert.IsNull(runtime_package.GoCallersTopOfStackMissing(),
                $".NET {Environment.Version} lacks a member that src/core/runtime/livestack_impl.cs reads the top of the stack through: " +
                $"{runtime_package.GoCallersTopOfStackMissing()} runtime.Callers still answers right, by taking the whole stack each time.");

        [TestMethod]
        public void TheTopHasTheFramesOfTheWhole()
        {
            List<(string asked, nuint[] whole, nuint[] top)> seen = [];

            void look(string where) => livestack_package.both(seen, where, s_skips, s_sizes);

            look("plain");
            livestack_package.sorting(() => look("a literal called by sort"));
            OnABigStack(() => livestack_package.down(3000, () => look("3,000 deep")));
            OnABigStack(() => livestack_package.down(3000, () => livestack_package.sorting(() => look("a literal, 3,000 deep"))));

            foreach (int depth in new[] { 0, 3, 40, 1200 })
            {
                OnABigStack(() => deeppaniccallers_package.handled(depth, () =>
                {
                    look($"a panic from {depth} deep, in its handler");
                    livestack_package.down(50, () => look($"a panic from {depth} deep, 50 calls into its handler"));
                    builtin.recover();
                }));
            }

            using ManualResetEventSlim done = new();
            Exception? failed = null;

            builtin.goǃ(() =>
            {
                try
                {
                    livestack_package.down(20, () => look("a goroutine"));
                }
                catch (Exception e)
                {
                    failed = e;
                }

                done.Set();
            });

            Assert.IsTrue(done.Wait(TimeSpan.FromMinutes(1)), "the goroutine did not end");
            Assert.IsNull(failed);

            foreach ((string asked, nuint[] whole, nuint[] top) in seen)
                CollectionAssert.AreEqual(whole, top, asked);

            // Controls: the stacks are as deep as they say, and a buffer was filled, ran out of stack and got nothing.
            Assert.AreEqual(13 * s_skips.Length * s_sizes.Length, seen.Count);
            Assert.IsTrue(seen.Any(s => s.whole.Length > 3000), "no capture of a deep stack");
            Assert.IsTrue(seen.Any(s => s.whole.Length == 0), "no capture that skips the whole stack");
            Assert.IsTrue(seen.Any(s => s.whole.Length == 33), "no buffer filled");
        }

        [TestMethod]
        public void OneCallerCostsTheSameDeepDown()
        {
            if (runtime_package.GoCallersTopOfStackMissing() is not null)
                Assert.Inconclusive("this .NET takes the whole stack");

            double whole = 0, top = 0;

            OnABigStack(() => livestack_package.down(4000, () =>
            {
                whole = Cost(readWhole: true);
                top = Cost(readWhole: false);
            }));

            // About 650 and 2 microseconds.
            Assert.IsTrue(top < whole / 10, $"one caller, 4,000 calls deep: {top:F1} us from the top, {whole:F1} us with the whole stack");
        }

        private static double Cost(bool readWhole)
        {
            bool was = runtime_package.GoCallersReadTheWholeStack(readWhole);
            slice<uintptr> pc = new(new uintptr[1]);
            double best = double.MaxValue;

            for (int i = 0; i < 40; i++)
            {
                long start = Stopwatch.GetTimestamp();
                runtime_package.Callers(1, pc);
                best = Math.Min(best, Stopwatch.GetElapsedTime(start).TotalMicroseconds);
            }

            runtime_package.GoCallersReadTheWholeStack(was);
            return best;
        }

        private static void OnABigStack(Action run)
        {
            Exception? failed = null;

            Thread thread = new(() =>
            {
                try
                {
                    run();
                }
                catch (Exception e)
                {
                    failed = e;
                }
            }, 256 * 1024 * 1024);

            thread.Start();
            thread.Join();
            Assert.IsNull(failed);
        }
    }
}

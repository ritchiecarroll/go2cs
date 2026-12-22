// DeferredResultCallTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// <c>deferᶠ(c.Close, ref ᒐ)</c>: a deferred method group with a result, which the frame keeps as a
/// <see cref="GoFrame"/> <c>DiscardingCall</c> beside the <see cref="Action"/>s of the other rungs.
/// </summary>
[TestClass]
public class DeferredResultCallTests
{
    private sealed class Conn(List<string> log, string name)
    {
        public bool Shut()
        {
            log.Add(name);
            return true;
        }

        public string Name()
        {
            log.Add(name);
            return name;
        }

        public void Close() => log.Add(name);

        public bool Panics() => throw panic(name);

        public bool Recovers()
        {
            bool direct = GoFrame.TakeDeferredCall();
            log.Add($"{name} direct={direct} {recover()}");
            return direct;
        }
    }

    private static List<string> Run(Action<List<string>> body)
    {
        List<string> log = [];
        body(log);
        return log;
    }

    [TestMethod]
    public void BothKindsOfResultRunLastInFirstOutAmongActionsPastTheInlineSlots()
    {
        List<string> log = Run(static log =>
        {
            GoFrame frame = default;

            try
            {
                for (int i = 0; i < 9; i++)
                {
                    Conn conn = new(log, i.ToString());

                    switch (i % 3)
                    {
                        case 0:
                            deferᶠ(conn.Shut, ref frame);
                            break;
                        case 1:
                            deferᶠ(conn.Name, ref frame);
                            break;
                        default:
                            defer(conn.Close, ref frame);
                            break;
                    }
                }
            }
            catch (Exception ex) when (frame.Is(ex))
            {
                frame.Capture();
            }
            finally
            {
                frame.Run();
            }
        });

        CollectionAssert.AreEqual(new[] { "8", "7", "6", "5", "4", "3", "2", "1", "0" }, log);
    }

    [TestMethod]
    public void APanicInACallWithAResultIsRecoveredByAnEarlierOne()
    {
        List<string> log = Run(static log =>
        {
            GoFrame frame = default;

            try
            {
                deferᶠ(new Conn(log, "recoverer").Recovers, ref frame, recovers: true);
                deferᶠ(new Conn(log, "between").Shut, ref frame);
                deferᶠ(new Conn(log, "raised").Panics, ref frame);
            }
            catch (Exception ex) when (frame.Is(ex))
            {
                frame.Capture();
            }
            finally
            {
                frame.Run();
            }
        });

        CollectionAssert.AreEqual(new[] { "between", "recoverer direct=True raised" }, log);
    }

    // 64 bytes for the method's own delegate and 24 for the frame's object: what a closure over the call and its Action
    // took before deferᶠ. A closure over the Func is 64 bytes more.
    [TestMethod]
    public void ACallWithAResultAllocatesItsDelegateAndOneObject()
    {
        Conn conn = new([], "c");
        Register(conn, 100);

        long before = GC.GetAllocatedBytesForCurrentThread();
        Register(conn, 1000);
        long each = (GC.GetAllocatedBytesForCurrentThread() - before) / 1000;

        Assert.IsTrue(each <= 88, $"{each} bytes a registration");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Register(Conn conn, int count)
    {
        for (int i = 0; i < count; i++)
        {
            GoFrame frame = default;
            deferᶠ(conn.Shut, ref frame);
        }
    }
}

// ConcurrentMapWriteTextTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Threading;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go reports two goroutines writing one map as the fatal error "concurrent map writes", exit 2, which no recover sees.
/// A go.map is a .NET Dictionary underneath, and Dictionary reports a write racing another operation, when it
/// notices one, with an InvalidOperationException ("Operations that change non-concurrent collections must have
/// exclusive access"); golib's unhandled-exception backstop printed that exception. FatalReport.IsConcurrentMapWrite
/// tells the backstop which exceptions are this one, so it prints Go's text instead. Detection itself is .NET's and
/// best effort, as Go's is.
/// </summary>
[TestClass]
public class ConcurrentMapWriteTextTests
{
    [TestMethod]
    public void DictionarysConcurrentOperationReportUnderAGoMapIsGosConcurrentMapWrites()
    {
        // A real one: eight threads writing one go.map until Dictionary notices, or a bounded number of rounds pass.
        Exception? caught = null;

        for (int round = 0; round < 50 && caught is null; round++)
        {
            map<nint, nint> m = new();
            Thread[] writers = new Thread[8];

            for (int t = 0; t < writers.Length; t++)
            {
                nint offset = t;
                writers[t] = new Thread(() =>
                {
                    try
                    {
                        for (nint i = 0; i < 200_000 && Volatile.Read(ref caught) is null; i++)
                            m[i % 1000 + offset] = i;
                    }
                    catch (Exception ex)
                    {
                        Interlocked.CompareExchange(ref caught, ex, null);
                    }
                });
                writers[t].Start();
            }

            foreach (Thread writer in writers)
                writer.Join();
        }

        if (caught is null)
            Assert.Inconclusive("Dictionary did not notice the race in 50 rounds (its detection is best effort)");

        Assert.IsTrue(FatalReport.IsConcurrentMapWrite(caught), caught.ToString());
    }

    [TestMethod]
    public void OtherExceptionsAreNotConcurrentMapWrites()
    {
        Assert.IsFalse(FatalReport.IsConcurrentMapWrite(new InvalidOperationException("Sequence contains no elements")));
        Assert.IsFalse(FatalReport.IsConcurrentMapWrite(new ArgumentException("An item with the same key has already been added.")));

        // Dictionary's report from a Dictionary golib uses for itself, not under a go.map, keeps its own text.
        Exception? internalRace = null;

        try
        {
            Dictionary<int, int> plain = new();
            ThrowConcurrentOperation(plain);
        }
        catch (InvalidOperationException ex)
        {
            internalRace = ex;
        }

        Assert.IsNotNull(internalRace);
        Assert.IsFalse(FatalReport.IsConcurrentMapWrite(internalRace), internalRace.ToString());
    }

    // .NET's own text for the report, thrown from a frame that is not under a go.map.
    private static void ThrowConcurrentOperation(Dictionary<int, int> _) =>
        throw new InvalidOperationException("Operations that change non-concurrent collections must have exclusive access. A concurrent update was performed on this collection and corrupted its state. The collection's state is no longer correct.");
}

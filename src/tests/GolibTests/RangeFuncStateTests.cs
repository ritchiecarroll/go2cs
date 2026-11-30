// RangeFuncStateTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

/// <summary>
/// Guards <see cref="RangeFuncState"/>, the state of a range-over-func loop that is converted as a direct call of
/// its iterator: each of Go's four checks panics with Go's text, and a loop used as Go allows panics nowhere.
/// </summary>
/// <remarks>
/// Every loop below is written the way the converter emits one: the state is a local, the loop body is a lambda that
/// captures it, <c>Enter</c> opens the body, <c>Continue</c> or <c>Break</c> is its answer, and <c>Exit</c> follows
/// the call. The iterators are the misbehaving ones of Go's own tests (cmd/compile/internal/rangefunc).
/// </remarks>
[TestClass]
public class RangeFuncStateTests
{
    private const string Continued = "runtime error: range function continued iteration after function for loop body returned false";
    private const string ContinuedAfterPanic = "runtime error: range function continued iteration after loop body panic";
    private const string ContinuedAfterExit = "runtime error: range function continued iteration after whole loop exit";
    private const string MissingPanic = "runtime error: range function recovered a loop body panic and did not resume panicking";

    private static string PanicText(Action action)
    {
        try
        {
            action();
        }
        catch (PanicException panic)
        {
            return PanicException.PanicText(panic.State);
        }

        return "";
    }

    // seq(yield): calls yield for 1, 2, 3 and stops when it answers false, as a correct iterator does.
    private static void Count(Func<int, bool> yield)
    {
        for (int i = 1; i <= 3; i++)
        {
            if (!yield(i))
                return;
        }
    }

    [TestMethod]
    public void ALoopThatRunsToItsEndPanicsNowhere()
    {
        int sum = 0;
        var state = new RangeFuncState();

        Count(i =>
        {
            state.Enter();
            sum += i;
            return state.Continue();
        });

        state.Exit();

        Assert.AreEqual(6, sum);
    }

    [TestMethod]
    public void ALoopThatBreaksPanicsNowhere()
    {
        int sum = 0;
        var state = new RangeFuncState();

        Count(i =>
        {
            state.Enter();
            sum += i;

            if (i == 2)
                return state.Break();

            return state.Continue();
        });

        state.Exit();

        Assert.AreEqual(3, sum);
    }

    [TestMethod]
    public void YieldCalledAfterItAnsweredFalsePanics()
    {
        int calls = 0;
        var state = new RangeFuncState();

        string text = PanicText(() =>
        {
            // The iterator ignores yield's answer.
            Action<Func<int, bool>> seq = yield =>
            {
                yield(1);
                yield(2);
            };

            seq(i =>
            {
                state.Enter();
                calls++;
                return state.Break();
            });
        });

        Assert.AreEqual(Continued, text);
        Assert.AreEqual(1, calls, "the body ran again after it left the loop");
    }

    [TestMethod]
    public void YieldCalledAfterTheBodyPanickedPanics()
    {
        int calls = 0;
        var state = new RangeFuncState();

        string text = PanicText(() =>
        {
            // The iterator swallows the body's panic and calls yield again.
            Action<Func<int, bool>> seq = yield =>
            {
                try
                {
                    yield(1);
                }
                catch (PanicException)
                {
                }

                yield(2);
            };

            seq(i =>
            {
                state.Enter();
                calls++;
                throw new PanicException("body");
            });
        });

        Assert.AreEqual(ContinuedAfterPanic, text);
        Assert.AreEqual(1, calls, "the body ran again after it panicked");
    }

    [TestMethod]
    public void YieldCalledWhileTheBodyRunsPanics()
    {
        var state = new RangeFuncState();
        Func<int, bool>? again = null;

        string text = PanicText(() =>
        {
            Action<Func<int, bool>> seq = yield =>
            {
                again = yield;
                yield(1);
            };

            seq(i =>
            {
                state.Enter();

                if (i == 1)
                    again!(2);

                return state.Continue();
            });
        });

        Assert.AreEqual(ContinuedAfterPanic, text);
    }

    [TestMethod]
    public void ASwallowedBodyPanicIsReportedAfterTheCall()
    {
        var state = new RangeFuncState();

        string text = PanicText(() =>
        {
            // The iterator swallows the body's panic and returns as if the loop had ended.
            Action<Func<int, bool>> seq = yield =>
            {
                try
                {
                    yield(1);
                }
                catch (PanicException)
                {
                }
            };

            seq(i =>
            {
                state.Enter();
                throw new PanicException("body");
            });

            state.Exit();
        });

        Assert.AreEqual(MissingPanic, text);
    }

    // The state is a struct local the body's lambda captures. An iterator that keeps yield and calls it after the
    // loop is over must reach the state the loop's own Exit wrote: a lambda that held a copy would read a state that
    // is still ready, and the body would run.
    [TestMethod]
    public void YieldCalledAfterTheWholeLoopExitedPanicsThroughTheCapture()
    {
        int calls = 0;
        Func<int, bool>? kept = null;
        var state = new RangeFuncState();

        Action<Func<int, bool>> seq = yield =>
        {
            kept = yield;
            yield(1);
        };

        seq(i =>
        {
            state.Enter();
            calls++;
            return state.Continue();
        });

        state.Exit();

        Assert.AreEqual(1, calls);

        string text = PanicText(() => kept!(2));

        Assert.AreEqual(ContinuedAfterExit, text);
        Assert.AreEqual(1, calls, "the body ran after the loop was over");

        // The state does not come back. Go marks the body as running before it reads the state it replaced, so a
        // second late call is reported as a call after a panic.
        Assert.AreEqual(ContinuedAfterPanic, PanicText(() => kept!(3)));
        Assert.AreEqual(1, calls);
    }

    // A loop inside another loop's body declares its state inside that body, so each pass of the outer loop ranges
    // with a new one: a kept yield of the first pass is over, and the second pass still runs.
    [TestMethod]
    public void EachExecutionOfTheLoopStatementHasItsOwnState()
    {
        int calls = 0;
        Func<int, bool>? first = null;

        for (int pass = 0; pass < 2; pass++)
        {
            var state = new RangeFuncState();

            Action<Func<int, bool>> seq = yield =>
            {
                first ??= yield;
                yield(1);
            };

            seq(i =>
            {
                state.Enter();
                calls++;
                return state.Continue();
            });

            state.Exit();
        }

        Assert.AreEqual(2, calls);
        Assert.AreEqual(ContinuedAfterExit, PanicText(() => first!(9)));
        Assert.AreEqual(2, calls);
    }
}

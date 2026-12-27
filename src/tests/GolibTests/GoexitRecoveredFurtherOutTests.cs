// GoexitRecoveredFurtherOutTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

// Go's recovery never jumps past a pending Goexit (runtime/panic.go, func recovery): a panic that a Goexit's deferred call
// raises, recovered in a function further out, leaves the Goexit to go on from there. The behavioral rows GoexitDefers and
// GoexitFromMain hold the same beside Go; these tests hold what a Go program cannot show: which exception leaves the
// frame, and that a Goexit C# code stopped does not come back.
//
// Each test runs on a thread of its own, as MainGoexitTests' do.
[TestClass]
public class GoexitRecoveredFurtherOutTests
{
    private static Exception? OnFreshThread(Action body)
    {
        Exception? escaped = null;

        Thread thread = new(() =>
        {
            try
            {
                body();
            }
            catch (Exception ex)
            {
                escaped = ex;
            }
        });

        thread.Start();
        thread.Join();
        return escaped;
    }

    // func f() { defer deferred(); body() }, as the converter writes it.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Frame(Action deferred, Action body)
    {
        GoFrame ᒐ = default; try {
            defer(deferred, ref ᒐ);
            body();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); }
    }

    private static void Raise() => throw panic("x");

    [DataTestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void TheGoexitGoesOnFromTheFrameThatRecovered(bool fromMain)
    {
        List<object?> recovered = [];
        bool wentOn = false;
        GoexitException goexit = new(fromMain);

        Exception? escaped = OnFreshThread(() => Frame(() => recovered.Add(recover()), () =>
        {
            Frame(() => recovered.Add(recover()), () => Frame(Raise, () => throw goexit));
            wentOn = true;
        }));

        Assert.IsFalse(wentOn, "the function that recovered must not return to its caller");
        Assert.AreEqual(2, recovered.Count, "both frames run their deferred call");
        Assert.AreEqual("x", recovered[0]?.ToString());
        Assert.IsNull(recovered[1], "recover() reads nil while the Goexit runs the deferred calls");
        Assert.IsTrue(escaped is GoexitException left && left.FromMain == fromMain, $"escaped: {escaped}");
    }

    // The test host's FailNow and SkipNow unwind by a type of their own, which the host tells from a runtime.Goexit in the
    // test: the exception that goes on is the one that was raised.
    [TestMethod]
    public void TheExceptionThatGoesOnIsTheOneThatWasRaised()
    {
        GoexitException goexit = new HostGoexit();
        Exception? escaped = OnFreshThread(() => Frame(() => recover(), () => Frame(Raise, () => throw goexit)));

        Assert.AreSame(goexit, escaped);
    }

    private sealed class HostGoexit : GoexitException;

    // The control: a Goexit that C# code stopped is over, and a panic after it is an ordinary one.
    [TestMethod]
    public void AStoppedGoexitDoesNotComeBack()
    {
        object? recovered = null;
        bool wentOn = false;

        Exception? escaped = OnFreshThread(() =>
        {
            try
            {
                Frame(() => { }, () => throw new GoexitException());
            }
            catch (GoexitException)
            {
            }

            Frame(() => recovered = recover(), () => Frame(Raise, () => { }));
            wentOn = true;
        });

        Assert.AreEqual("x", recovered?.ToString());
        Assert.IsTrue(wentOn, "the recovery ends the panic");
        Assert.IsNull(escaped, $"escaped: {escaped}");
    }

    // The same panic object raised again after its recovery (sync.OnceFunc keeps one) carries no Goexit with it.
    [TestMethod]
    public void ARecoveredPanicRaisedAgainCarriesNoGoexit()
    {
        PanicException raised = panic("kept");
        bool wentOn = false;

        Exception? first = OnFreshThread(() => Frame(() => recover(), () => Frame(() => throw raised, () => throw new GoexitException())));

        Exception? second = OnFreshThread(() =>
        {
            Frame(() => recover(), () => throw raised);
            wentOn = true;
        });

        Assert.IsInstanceOfType(first, typeof(GoexitException));
        Assert.IsNull(second, $"escaped: {second}");
        Assert.IsTrue(wentOn);
    }
}

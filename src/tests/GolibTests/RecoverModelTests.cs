using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// Go's recover() rules, driven through GoFrame in the exact shape the converter emits
/// (docs/phase4/DESIGN-recover-model.md). Each arm mirrors a runtime defer_test.go case:
/// <list type="bullet">
/// <item>DIRECT eligibility — only a deferred call the panic sequence itself runs can recover; a
/// recover in the defers of a deferred function's OWN normal return reads nil (TestRecoverMatching).</item>
/// <item>The panic CHAIN — a nested panic recovered inside a deferred call leaves the outer panic in
/// flight and recoverable (TestIssue43920, TestIssue43921), and a panic replaced within the SAME
/// sequence is aborted (TestAbortedPanic, the arm that was already green and must stay so).</item>
/// </list>
/// </summary>
[TestClass]
public class RecoverModelTests
{
    private delegate void FrameBody(ref GoFrame frame);

    // One emitted frame; returns the panic that escaped it, or null. The escaped panic's captured
    // slot is cleared here, standing in for the enclosing frame that would re-capture it.
    private static PanicException? RunInFrame(FrameBody body)
    {
        try
        {
            GoFrame frame = default;

            try
            {
                body(ref frame);
            }
            catch (Exception ex) when (GoFrame.IsPanic(ex, out PanicException? p))
            {
                GoFrame.Capture(p);
            }
            finally
            {
                frame.Run();
            }
        }
        catch (PanicException escaped)
        {
            GoFuncRoot.CapturedPanicValue = null;
            return escaped;
        }

        return null;
    }

    // A nested converted callee: an unrecovered panic keeps going to the caller.
    private static void Call(FrameBody body)
    {
        PanicException? escaped = RunInFrame(body);

        if (escaped is not null)
            throw escaped;
    }

    [TestCleanup]
    public void NoPanicOutlivesAnArm()
    {
        Assert.IsNull(GoFuncRoot.InFlightPanic, "a panic outlived its arm");
        Assert.IsNull(recover(), "a recoverable panic outlived its sequence");
    }

    // Functions as the converter writes them. The first three call recover; the others call the first, and recover nothing.
    private static string s_read = "";

    private static void Recoverer()
    {
        bool calledByDefer = GoFrame.TakeDeferredCall();
        s_read = $"{recover(calledByDefer) ?? "nil"}";
    }

    private static void RecovererOf(nint n)
    {
        bool calledByDefer = GoFrame.TakeDeferredCall();
        s_read = $"{recover(calledByDefer) ?? "nil"}";
    }

    private static bool RecovererWithResult()
    {
        bool calledByDefer = GoFrame.TakeDeferredCall();
        s_read = $"{recover(calledByDefer) ?? "nil"}";
        return true;
    }

    private interface IRecovers
    {
        void Method();
    }

    // As go2cs-gen implements an interface of the converter's: explicitly, so the method's name holds the interface's.
    private sealed class Implementation : IRecovers
    {
        void IRecovers.Method() => Method();

        private static void Method()
        {
            bool calledByDefer = GoFrame.TakeDeferredCall();
            s_read = $"{recover(calledByDefer) ?? "nil"}";
        }
    }

    private static void Helper() => Recoverer();

    [MethodImpl(MethodImplOptions.AggressiveOptimization)]
    private static void HelperOf(nint n) => Recoverer();

    private static bool HelperWithResult()
    {
        Recoverer();
        return true;
    }

    // `f := helper; defer f()`: the converter marks the defer, since the value may hold a function that recovers. A helper
    // leaves the mark, and the recovering function it calls took it, stopped the panic and said nothing; Go's recover
    // returns nil there and the panic goes on. The mark names the function of the defer now.
    [TestMethod]
    public void OnlyTheFunctionADeferNamesTakesItsMark()
    {
        Action over = Helper;
        IRecovers implementation = new Implementation();

        (string name, FrameBody register, bool recovers)[] rows =
        [
            ("a recovering function", (ref GoFrame frame) => defer(Recoverer, ref frame, recovers: true), true),
            ("with an argument", (ref GoFrame frame) => defer(RecovererOf, (nint)1, ref frame, recovers: true), true),
            ("with a result", (ref GoFrame frame) => deferᶠ(RecovererWithResult, ref frame, recovers: true), true),
            ("behind the converter's closure", (ref GoFrame frame) => defer(() => Recoverer(), ref frame, recovers: true), true),
            ("a delegate made at run time, as reflect.MakeFunc makes it", (ref GoFrame frame) =>
                defer((Action)GoReflect.MakeGoFuncDelegate(typeof(Action), _ => { Recoverer(); return null; }), ref frame, recovers: true), true),
            ("one with an argument", (ref GoFrame frame) =>
                defer((Action<nint>)GoReflect.MakeGoFuncDelegate(typeof(Action<nint>), _ => { Recoverer(); return null; }), (nint)1, ref frame, recovers: true), true),
            ("a delegate over its delegate", (ref GoFrame frame) => defer(new Action(((Action)Recoverer).Invoke), ref frame, recovers: true), true),
            ("a method of an interface", (ref GoFrame frame) => defer(implementation.Method, ref frame, recovers: true), true),
            ("a helper", (ref GoFrame frame) => defer(Helper, ref frame, recovers: true), false),
            ("a helper with an argument", (ref GoFrame frame) => defer(HelperOf, (nint)1, ref frame, recovers: true), false),
            ("a helper with a result", (ref GoFrame frame) => deferᶠ(HelperWithResult, ref frame, recovers: true), false),
            ("a delegate over a helper's", (ref GoFrame frame) => defer(new Action(over.Invoke), ref frame, recovers: true), false),
            ("a Go function literal", (ref GoFrame frame) => defer([GoFunc("f.func1")] () => Recoverer(), ref frame, recovers: true), false),
        ];

        foreach ((string name, FrameBody register, bool recovers) in rows)
        {
            s_read = "not called";

            PanicException? escaped = RunInFrame((ref GoFrame frame) =>
            {
                register(ref frame);
                throw panic("raised");
            });

            Assert.AreEqual(recovers ? "raised" : "nil", s_read, name);
            Assert.AreEqual(recovers, escaped is null, name + ": the panic");
        }

        // Without a panic the mark changes nothing, and it does not outlive its call.
        Assert.IsNull(RunInFrame((ref GoFrame frame) => defer(Helper, ref frame, recovers: true)));
        Assert.IsFalse(GoFrame.TakeDeferredCall(), "a mark outlived its deferred call");
    }

    [TestMethod]
    public void ARecoverInADeferredFunctionsOwnDefersReadsNil()
    {
        // TestRecoverMatching
        object? outer = "unset", nested = "unset";

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => outer = recover());
            frame.Push(() => Call((ref GoFrame d2) =>
            {
                d2.Push(() => nested = recover());
            }));

            throw panic("panic1");
        });

        Assert.IsNull(nested, "a recover in the defers of a deferred function's normal return must read nil");
        Assert.AreEqual((@string)"panic1", outer, "the outer deferred call recovers the panic");
        Assert.IsNull(escaped);
    }

    [TestMethod]
    public void ANestedPanicRecoveredInADeferredCallLeavesTheOuterPanicInFlight()
    {
        // TestIssue43921
        object? r1 = "unset", r4 = "unset";

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => r1 = recover());

            Call((ref GoFrame inner) =>
            {
                inner.Push(() => { });
                inner.Push(() => Call((ref GoFrame dx) =>
                {
                    dx.Push(() => r4 = recover());
                    throw panic(4);
                }));

                throw panic(1);
            });
        });

        Assert.AreEqual(4, r4);
        Assert.AreEqual(1, r1, "the outer panic must survive the nested one's recovery");
        Assert.IsNull(escaped);
    }

    [TestMethod]
    public void TheIssue43920ChainRecoversFiveThreeAndOne()
    {
        // TestIssue43920
        object? r1 = "unset", r3 = "unset", r5 = "unset";
        int steps = 0;

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => r1 = recover());
            frame.Push(() => Call((ref GoFrame d2) =>
            {
                d2.Push(() => Call((ref GoFrame d2a) =>
                {
                    d2a.Push(() => r5 = recover());
                    d2a.Push(() => throw panic(5));
                    Call((ref GoFrame _) => throw panic(4));
                }));
                d2.Push(() => r3 = recover());
                d2.Push(() => throw panic(3));
            }));

            Call((ref GoFrame f) =>
            {
                f.Push(() => steps++);
                throw panic(1);
            });
        });

        Assert.AreEqual(1, steps);
        Assert.AreEqual(3, r3);
        Assert.AreEqual(5, r5);
        Assert.AreEqual(1, r1, "panic 1 must still be recoverable after 3 and 5 were recovered");
        Assert.IsNull(escaped);
    }

    [TestMethod]
    public void APanicReplacedInTheSameSequenceIsAborted()
    {
        // TestAbortedPanic -- green before the change; guards the abort half of the chain rule.
        object? first = "unset", second = "unset";

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => first = recover());
            frame.Push(() => second = recover());
            frame.Push(() => throw panic("panic2"));

            throw panic("panic1");
        });

        Assert.AreEqual((@string)"panic2", second);
        Assert.IsNull(first, "panic1 was aborted when panic2 replaced it and was recovered");
        Assert.IsNull(escaped);
    }

    [TestMethod]
    public void AnUnrecoveredOuterPanicStillEscapesPastARecoveredNestedOne()
    {
        // The swallow shape underneath TestIssue43921, with no outer recover: the outer panic must
        // leave the frame instead of the frame returning normally.
        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => Call((ref GoFrame d) =>
            {
                d.Push(() => _ = recover());
                throw panic("inner");
            }));

            throw panic("outer");
        });

        Assert.IsNotNull(escaped, "the outer panic was swallowed");
        Assert.AreEqual((@string)"outer", escaped.State);
    }

    // RESIDUAL, docs/Limitations.md: "recover() catches Go panics, not every .NET exception." A .NET exception that is
    // not a Go runtime error (NotImplementedException here, which a converted stub throws) runs the deferred calls,
    // recover() reads nil in them, and the exception leaves the frame with its identity. Go has no such exception; the
    // nearest Go shape, a panic, recovers. When this row fails, recover() has started catching foreign exceptions:
    // retire the bullet. The control arm is a divide by zero, which recovers as in Go and must keep doing so.
    [TestMethod]
    public void ResidualANonGoExceptionRunsTheDefersButRecoverReadsNil()
    {
        NotImplementedException thrown = new("a converted stub");
        object? recovered = "unset";
        bool deferRan = false;
        Exception? left = null;

        try
        {
            RunInFrame((ref GoFrame frame) =>
            {
                frame.Push(() =>
                {
                    deferRan = true;
                    recovered = recover();
                });

                throw thrown;
            });
        }
        catch (Exception ex)
        {
            left = ex;
        }

        Assert.IsTrue(deferRan, "the deferred call runs while the exception unwinds");
        Assert.IsNull(recovered, "recover() now stops a NotImplementedException: retire the Limitations bullet and flip this row");
        Assert.AreSame(thrown, left, "the exception leaves the frame as itself");

        // Control: a divide by zero is a Go runtime error, and recovers.
        object? divide = "unset";
        int zero = 0;

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            frame.Push(() => divide = recover());
            _ = 1 / zero;
        });

        Assert.IsNull(escaped, "a divide by zero is recovered");
        StringAssert.Contains(divide?.ToString(), "integer divide by zero");
    }

    [TestMethod]
    public void RecoverOutsideAnyDeferredSequenceReadsNil()
    {
        Assert.IsNull(recover());
    }

    // A func value made in a twin body is bound to a pair (go2cs-gen's go2cs.TwinPairs), whose Invoke stands on the stack
    // between the literal and its caller. Deferred, straight or through the converter's own closure, the literal is still
    // the deferred call; called by the deferred literal, it still is not. Optimized code leaves no frame for Invoke, so
    // this was wrong only in the code the JIT makes first.
    [TestMethod]
    public void ALiteralBehindATwinPairIsTheDeferredCallAndNotAHelper()
    {
        object? read = null;
        Action f = new global::go2cs.TwinPairs.RecoverTestPair([GoFunc("pair.func1")] () => { read = recoverChecked(); }).Invoke;

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(f, ref frame);
            throw panic("straight");
        });

        Assert.AreEqual("straight", read?.ToString());
        Assert.IsNull(escaped);

        escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(() => f(), ref frame);
            throw panic("through the converter's closure");
        });

        Assert.AreEqual("through the converter's closure", read?.ToString());
        Assert.IsNull(escaped);

        escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer([GoFunc("pair.func2")] () => { f(); }, ref frame);
            throw panic("called");
        });

        Assert.IsNull(read);
        Assert.AreEqual("called", escaped?.State?.ToString());
    }

    // `defer func(g func()) { g() }(f)`: the frame keeps the deferred literal beside its arguments, so golib knows it is not
    // f, also when optimized code leaves no frame for it. Without optimization the frame alone says so.
    [TestMethod]
    public void ALiteralPassedToADeferredLiteralReadsNil()
    {
        object? read = "not run";
        Action f = [GoFunc("passed.func1")] () => { read = recoverChecked(); };

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer([GoFunc("passed.func2"), MethodImpl(MethodImplOptions.AggressiveOptimization)] (Action g) => g(), f, ref frame);
            throw panic("passed");
        });

        Assert.IsNull(read);
        Assert.AreEqual("passed", escaped?.State?.ToString());
    }

    // A func value of a defined type reaches golib through a thunk of the converter's, `defer(ᴛ0 => ᴛ0(), h, ref ᒐ)`. The
    // thunk calls its first argument: that is the deferred function, and a literal that it calls is not.
    [TestMethod]
    public void AThunkStandsForTheFuncValueItIsHanded()
    {
        object? read = "not run";
        Action f = [GoFunc("thunk.func1")] () => { read = recoverChecked(); };
        Action caller = [GoFunc("thunk.func2"), MethodImpl(MethodImplOptions.AggressiveOptimization)] () => f();

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(ᴛ0 => ᴛ0(), f, ref frame);
            throw panic("deferred");
        });

        Assert.AreEqual("deferred", read?.ToString());
        Assert.IsNull(escaped);

        escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(ᴛ0 => ᴛ0(), caller, ref frame);
            throw panic("called");
        });

        Assert.IsNull(read);
        Assert.AreEqual("called", escaped?.State?.ToString());
    }

    // `defer run(f)` is `defer(ᴛ1 => run(ᴛ1), f, ref ᒐ, recovers: true)`: here the first argument is not the deferred
    // function, and run, which recovers, takes the mark. A lost recover would end a program that Go keeps running.
    private static void Run(Action g)
    {
        bool calledByDefer = GoFrame.TakeDeferredCall();
        s_read = $"{recover(calledByDefer) ?? "nil"}";
        g();
    }

    [TestMethod]
    public void AFunctionBehindAThunkTakesTheMarkWhateverItsArgumentIs()
    {
        s_read = "not run";

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(ᴛ1 => Run(ᴛ1), [GoFunc("behind.func1")] () => { }, ref frame, recovers: true);
            throw panic("behind a thunk");
        });

        Assert.AreEqual("behind a thunk", s_read);
        Assert.IsNull(escaped);
    }

    // `f := t.clean; defer f()` registers a closure, which hides that clean does not recover. clean says so itself: its
    // first line takes the mark, so the recovering function that it calls finds none.
    private static void Recovers() => s_read = $"{recover(GoFrame.TakeDeferredCall()) ?? "nil"}";

    private static void Clean()
    {
        GoFrame.TakeDeferredCall();
        Recovers();
    }

    [TestMethod]
    public void AFunctionThatDoesNotRecoverTakesTheMarkFromTheOneItCalls()
    {
        s_read = "not run";

        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(() => Clean(), ref frame, recovers: true);
            throw panic("helper of a method value");
        });

        Assert.AreEqual("nil", s_read);
        Assert.AreEqual("helper of a method value", escaped?.State?.ToString());
    }

    // An exported function that recovers asks whether it is the deferred one, `recover(GoFrame.IsDeferredCall())`: another package
    // defers it, and sets no mark. The defers are the converter's forms for a call without arguments, one with, and a method value.
    private static void Exported() => s_read = $"{recover(GoFrame.IsDeferredCall()) ?? "nil"}";

    private static void ExportedOf(nint n) => s_read = $"{recover(GoFrame.IsDeferredCall()) ?? "nil"}";

    private static Err ExportedWithResult()
    {
        s_read = $"{recover(GoFrame.IsDeferredCall()) ?? "nil"}";
        return new Err();
    }

    private static void CallsExported() => Exported();

    // The conversion of a result is a call too, and no Go function.
    private readonly struct Err
    {
        public static implicit operator string(Err _) => "";
    }

    [TestMethod]
    public void AnExportedFunctionRecoversWhereItIsTheDeferredOne()
    {
        string conversion = "";

        (string Name, FrameBody Defer)[] forms =
        [
            ("a function", static (ref GoFrame frame) => defer(Exported, ref frame)),
            ("a thunk", static (ref GoFrame frame) => defer(ᴛ1 => ExportedOf(ᴛ1), (nint)1, ref frame)),
            ("a closure", static (ref GoFrame frame) => defer(() => Exported(), ref frame)),
            ("a result", static (ref GoFrame frame) => defer(() => { ExportedWithResult(); }, ref frame)),
            ("a converted result", (ref GoFrame frame) => defer(() => { conversion = ExportedWithResult(); }, ref frame))
        ];

        foreach ((string name, FrameBody register) in forms)
        {
            PanicException? escaped = RunInFrame((ref GoFrame frame) =>
            {
                register(ref frame);
                throw panic(name);
            });

            Assert.AreEqual(name, s_read, name);
            Assert.IsNull(escaped, name);
        }
    }

    [TestMethod]
    public void AnExportedFunctionThatTheDeferredOneCallsReadsNil()
    {
        (string Name, FrameBody Defer)[] forms =
        [
            ("a function", static (ref GoFrame frame) => defer(CallsExported, ref frame)),
            ("a closure", static (ref GoFrame frame) => defer(() => CallsExported(), ref frame)),
            ("a literal", static (ref GoFrame frame) => defer([GoFunc("calls.func1")] () => Exported(), ref frame)),
            ("a function that takes the mark", static (ref GoFrame frame) => defer(TakesTheMark, ref frame, recovers: true))
        ];

        foreach ((string name, FrameBody register) in forms)
        {
            PanicException? escaped = RunInFrame((ref GoFrame frame) =>
            {
                register(ref frame);
                throw panic(name);
            });

            Assert.AreEqual("nil", s_read, name);
            Assert.AreEqual(name, escaped?.State?.ToString(), name);
        }
    }

    private static void TakesTheMark()
    {
        GoFrame.TakeDeferredCall();
        Exported();
    }

    // Another package defers a func it knows by its type alone, and so without a mark: `defer f()`. The function it holds recovers
    // where it is the deferred one, and one that it calls does not.
    [TestMethod]
    public void AFunctionDeferredWithoutAMarkRecovers()
    {
        PanicException? escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(Recoverer, ref frame);
            throw panic("without a mark");
        });

        Assert.AreEqual("without a mark", s_read);
        Assert.IsNull(escaped);

        escaped = RunInFrame((ref GoFrame frame) =>
        {
            defer(Helper, ref frame);
            throw panic("called");
        });

        Assert.AreEqual("nil", s_read);
        Assert.AreEqual("called", escaped?.State?.ToString());
    }

    // `var f hook = helper; defer f(1)` is `defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), f, 1, ref ᒐ, recovers: true)`: the thunk's code says that it
    // calls the func it is handed, so helper is the deferred function and the one it calls, last, is not. Optimized code has no
    // frame for helper.
    [TestMethod]
    public void AThunkThatCallsItsFuncDoesNotStandForWhatThatOneCalls()
    {
        [MethodImpl(MethodImplOptions.AggressiveOptimization)]
        static void helper(nint n) => RecovererOf(n);

        Action<nint> f = [MethodImpl(MethodImplOptions.AggressiveOptimization)] (n) => helper(n);

        foreach ((string name, Action<nint> callee, string expected) in new (string, Action<nint>, string)[] { ("recovers", RecovererOf, "recovers"), ("calls", HelperOf, "nil"), ("closure", f, "nil") })
        {
            PanicException? escaped = RunInFrame((ref GoFrame frame) =>
            {
                defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), callee, (nint)1, ref frame, recovers: true);
                throw panic(name);
            });

            Assert.AreEqual(expected, s_read, name);
            Assert.AreEqual(expected == "nil", escaped is not null, name);
        }
    }
}

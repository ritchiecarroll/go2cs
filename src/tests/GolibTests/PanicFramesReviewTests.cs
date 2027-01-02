using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// The shapes COORD's review of the first panic-frames cut named (review-r-panic-frames-2026-09-27.md),
/// with Go's go1.24.13 answer on each probe. Two kinds of arm: a shape Go's frames are spliced for
/// asserts Go's list; a shape whose site does not provably reach the walked Run asserts NO splice (only
/// the deferring function below the deferred call), because a missing splice is a stated divergence and
/// a wrong one is a silent lie. Every probe runs on a goroutine of its own (onGoroutine).
/// </summary>
[TestClass]
public class PanicFramesReviewTests
{
    private const string Pkg = "panicframesprobe.";

    private static List<string> Below(List<string> names, string owner)
    {
        Assert.IsTrue(names.Count > 3, $"too few frames: {string.Join(" | ", names)}");
        Assert.AreEqual("runtime.Callers", names[0], string.Join(" | ", names));

        int end = names.IndexOf(Pkg + owner, 3);
        Assert.IsTrue(end >= 3, $"the owner {owner} is missing: {string.Join(" | ", names)}");

        return names.GetRange(3, end - 3 + 1);
    }

    private static void AssertNoSplice(List<string> names, string owner)
    {
        List<string> below = Below(names, owner);
        CollectionAssert.AreEqual(new[] { Pkg + owner }, below, $"expected NO splice; got {string.Join(" | ", below)}");
    }

    // The deferred function's last call is a tail call in an optimized build: the trace does not name that function, and no
    // frame is added. A build without the optimizer makes no tail call, and the frames are Go's.
    private static void AssertNoSpliceWhereATailCallHidesTheDeferred(List<string> names, string owner, string deferred)
    {
        if (typeof(panicframesprobe_package).Assembly.GetCustomAttribute<DebuggableAttribute>() is not { IsJITOptimizerDisabled: true })
        {
            AssertNoSplice(names, owner);
            return;
        }

        List<string> below = Below(names, owner);
        CollectionAssert.AreEqual(new[] { "runtime.gopanic", Pkg + "gDeferPanics", Pkg + deferred, "runtime.gopanic", Pkg + owner }, below,
            $"expected Go's frames; got {string.Join(" | ", below)}");
    }

    private static List<string> Run(System.Func<List<string>> probe) => panicframesprobe_package.onGoroutine(probe);

    // ---- The site moved on to a further Run: Go's frames ----

    [TestMethod]
    public void TheCatchersCallerDeferredSplicesGosFrames() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", Pkg + "gDeferPanics", Pkg + "dCallsG", "runtime.gopanic", Pkg + "deferACallerOfTheCatcher" },
            Below(Run(panicframesprobe_package.deferACallerOfTheCatcher), "deferACallerOfTheCatcher"));

    [TestMethod]
    public void ANilDeferredFuncFaultingInACalleeSplicesGosFrames() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", "runtime.panicmem", "runtime.sigpanic", Pkg + "nilDeferInCallee", Pkg + "nilDeferPropagated" },
            Below(Run(panicframesprobe_package.nilDeferPropagated), "nilDeferPropagated"));

    // ---- NO splice: the site does not provably reach this Run (each a stated residual) ----

    [TestMethod]
    public void ShapeA_AReplacingPanicReRaisedThroughAClosureSplicesNothing() =>
        // Go names the closure shapeA.func2: the probe is written by hand and records no name, so its own number stands.
        AssertNoSpliceWhereATailCallHidesTheDeferred(Run(panicframesprobe_package.shapeA), "shapeA", "shapeA.func1");

    [TestMethod]
    public void ShapeB_ANormalReturnPanicReRaisedThroughAClosureSplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.shapeB), "shapeB");

    [TestMethod]
    public void ARecursiveActivationIsListedBeneathTheOneThatPanicked()
    {
        List<string> names = Run(panicframesprobe_package.recursion);
        int from = names.IndexOf("runtime.gopanic");

        CollectionAssert.AreEqual(new[] { "runtime.gopanic", Pkg + "rec", Pkg + "rec", Pkg + "recursion" },
            names.GetRange(from, 4), string.Join(" | ", names));
    }

    [TestMethod]
    public void AnIndexOutOfRangeNamesPanicBounds() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", "runtime.panicBounds64", "runtime.panicBounds", Pkg + "indexPanic" },
            Below(Run(() => panicframesprobe_package.indexPanic(5)), "indexPanic"));

    [TestMethod]
    public void APanicADeferredCallRaisesDuringGoexitSplicesNothing() =>
        AssertNoSplice(panicframesprobe_package.goexitShape(), "panicDuringGoexit");

    // ---- Go's list ----

    [TestMethod]
    public void TheDeferredDelegateThatCaughtFirstIsSplicedWithThePanicBeneath() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", Pkg + "gDeferPanics", "runtime.gopanic", Pkg + "deferTheCatcher" },
            Below(Run(panicframesprobe_package.deferTheCatcher), "deferTheCatcher"));

    // The same re-raise out of Run's NORMAL-RETURN loop: the raising delegate is re-read from its slot.
    [TestMethod]
    public void TheDeferredDelegateThatCaughtFirstIsSplicedOnANormalReturn() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", Pkg + "gDeferPanics", Pkg + "deferTheCatcherOnNormalReturn" },
            Below(Run(panicframesprobe_package.deferTheCatcherOnNormalReturn), "deferTheCatcherOnNormalReturn"));

    // ---- a panic an UNRECORDED deferred CLOSURE raises: NO splice. The converter's defer wrappers
    // (`defer panic(v)`'s thunk, `() => c()`, the lambda for a call whose results are dropped) look like Go
    // closures at run time, and Go shows its deferwrap only over the panic machinery, so splicing any
    // closure-raised site risks a frame Go does not show (verification B2/C3). This probe carries no
    // GoPositionMap record, so its closures read as an older artifact's; the converter's DEFERRED-CLOSURE
    // record splices a recorded closure's site (DeferredClosureChainTests, B1).

    // Go: normalReturnPanic.func1 | gopanic | normalReturnPanic.func2 | normalReturnPanic.
    [TestMethod]
    public void ADeferredClosurePanickingOnANormalReturnSplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.normalReturnPanic), "normalReturnPanic");

    // Go: panicAfterRecovery.func1 | gopanic | panicAfterRecovery.func2 | panicAfterRecovery.
    [TestMethod]
    public void ADeferredClosurePanickingAfterACompletedRecoverySplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.panicAfterRecovery), "panicAfterRecovery");

    // Go: deferPanicArg.func1 | gopanic | deferPanicArg.deferwrap1 | deferPanicArg. The converter's thunk
    // would splice as deferPanicArg.funcN: a misnamed frame.
    [TestMethod]
    public void DeferPanicArgSplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.deferPanicArg), "deferPanicArg");

    [TestMethod]
    public void ANilDeferredFuncFaultingWhileAPanicRunsKeepsTheOlderGopanic() =>
        CollectionAssert.AreEqual(
            new[] { "runtime.gopanic", "runtime.panicmem", "runtime.sigpanic", "runtime.gopanic", Pkg + "nilDeferWhilePanicking" },
            Below(Run(panicframesprobe_package.nilDeferWhilePanicking), "nilDeferWhilePanicking"));

    // Go: twoLinkChain.func2 | gopanic | twoLinkChain.func3 | gopanic | twoLinkChain.func4 | gopanic | twoLinkChain.
    [TestMethod]
    public void ATwoLinkChainOfClosureRaisersSplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.twoLinkChain), "twoLinkChain");

    // Go: recoverThenPanic.func1 | gopanic | recoverThenPanic.func2 | gopanic | recoverThenPanic.
    [TestMethod]
    public void RecoverThenPanicInOneDeferredClosureSplicesNothing() =>
        AssertNoSplice(Run(panicframesprobe_package.recoverThenPanic), "recoverThenPanic");

    // ---- [P2-3]: skip, capacity, and the spliced frames' lines ----

    [TestMethod]
    public void CallerOneInsideAPanicsDeferredCallIsGopanic()
    {
        (string file, long line) = panicframesprobe_package.onGoroutine(panicframesprobe_package.callerOneInDefer);

        // Go 1.26.10's gopanic calls the deferred function at panic.go:860, the line Go itself reports here.
        StringAssert.EndsWith(file, "runtime/panic.go");
        Assert.AreEqual(860L, line);
    }

    [TestMethod]
    public void ASmallBufferFillsFromTheTopAndSkipCountsGopanic()
    {
        (List<string> three, List<string> skipTwo) = panicframesprobe_package.onGoroutine(panicframesprobe_package.capacityAndSkip);

        Assert.AreEqual(3, three.Count, string.Join(" | ", three));
        Assert.AreEqual("runtime.Callers", three[0]);
        Assert.AreEqual("runtime.gopanic", three[2], string.Join(" | ", three));

        Assert.AreEqual("runtime.gopanic", skipTwo[0], string.Join(" | ", skipTwo));
        Assert.AreEqual(Pkg + "f3", skipTwo[1], string.Join(" | ", skipTwo));
    }

    [TestMethod]
    public void TheSplicedSiteFramesCarryTheirGoLines()
    {
        List<(string function, long line)> frames = panicframesprobe_package.onGoroutine(panicframesprobe_package.plainPanicWithLines);

        (string function, long line) Frame(string name) => frames.First(frame => frame.function == Pkg + name);

        Assert.AreEqual((long)panicframesprobe_package.f3Line, Frame("f3").line, "f3: its throw line");
        Assert.AreEqual((long)panicframesprobe_package.f2Line, Frame("f2").line, "f2: its call of f3");
        Assert.AreEqual((long)panicframesprobe_package.f1Line, Frame("f1").line, "f1: its call of f2");
    }
}

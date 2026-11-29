using System;
using System.Threading;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// cgo Phase 5's callback panics (docs/phase4/DESIGN-native-call-seam.md §14, the owner's OQ-1 ruling, option (ii)): a
/// panic in an <c>//export</c> callback is recorded on the goroutine for the C call that called back, C gets its zero
/// value, a further callback in that C call runs no Go code, and <see cref="GoNativeCall.Exit"/> rethrows the panic when
/// the C call returns.
/// </summary>
/// <remarks>
/// Each arm stands in for the native frames with managed code: <see cref="CCall"/> is a generated cgo wrapper's bracket,
/// and <see cref="Thunk"/> is the converter's <c>[UnmanagedCallersOnly]</c> thunk body, the same helper calls in the same
/// order. The run-time comparison with <c>go run</c> is the cgo-e2e arms'.
/// </remarks>
[TestClass]
public class GoNativeCallCallbackPanicTests
{
    private static void OnFreshThread(Action body)
    {
        Exception? failure = null;

        Thread thread = new(() =>
        {
            try
            {
                using (Goroutine.Enter())
                    body();
            }
            catch (Exception ex)
            {
                failure = ex;
            }
        });

        thread.Start();
        thread.Join();

        if (failure is not null)
            throw new AssertFailedException($"the arm failed on its thread: {failure}", failure);
    }

    // A generated cgo wrapper's bracket around the native call.
    private static int CCall(Func<int> native)
    {
        GoNativeCall.Enter();

        try
        {
            return native();
        }
        finally
        {
            GoNativeCall.Exit();
        }
    }

    // The converter's thunk body for an export returning a C int. The thunk crosses through the runtime family's
    // callback crossing, which runs ReenterManaged and ReturnToNative around the status move; these two stand in for it.
    private static int Thunk(Func<int> export)
    {
        if (!GoCgoCallback.Enter("export"))
            return default;

        GoNativeCall.ReenterManaged();

        int result = default;

        try
        {
            result = export();
        }
        catch (Exception exception)
        {
            GoCgoCallback.Panicked(exception);
        }

        GoNativeCall.ReturnToNative();

        return result;
    }

    [TestMethod]
    public void ACallbackPanicReturnsZeroToCAndIsRethrownWhenTheCCallReturns()
    {
        OnFreshThread(() =>
        {
            PanicException panic = new("boom");
            int seenByC = -1;
            int afterCallback = 0;
            PanicException? caught = null;

            try
            {
                CCall(() =>
                {
                    seenByC = Thunk(() => throw panic);

                    // C runs on after the callback returns zero; under go it would not (the ruling's stated divergence).
                    afterCallback++;

                    return 7;
                });
            }
            catch (PanicException ex)
            {
                caught = ex;
            }

            Assert.AreEqual(0, seenByC, "C did not get the zero value");
            Assert.AreEqual(1, afterCallback);
            Assert.AreSame(panic, caught, "the recorded panic was not the one rethrown");
            Assert.AreEqual(0, GoNativeCall.TransitionDepth, "a throwing Exit left the depth unbalanced");
        });
    }

    [TestMethod]
    public void ASecondCallbackInTheSameCCallRunsNoGoCode()
    {
        OnFreshThread(() =>
        {
            int ran = 0;
            int second = -1;
            int depthAtSecond = -1;

            Assert.ThrowsException<PanicException>(() => CCall(() =>
            {
                Thunk(() => throw new PanicException("first"));
                depthAtSecond = GoNativeCall.TransitionDepth;
                second = Thunk(() => ++ran);

                return 0;
            }));

            Assert.AreEqual(0, ran, "the second callback ran Go code");
            Assert.AreEqual(0, second);
            Assert.AreEqual(1, depthAtSecond);
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }

    [TestMethod]
    public void TheNextCCallAfterTheRethrowIsNotShortCircuited()
    {
        OnFreshThread(() =>
        {
            Assert.ThrowsException<PanicException>(() => CCall(() => Thunk(() => throw new PanicException("once"))));

            // A stale slot would short-circuit this callback (the reason the drain is in Exit, not in the wrapper).
            Assert.AreEqual(42, CCall(() => Thunk(() => 42)));
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }

    [TestMethod]
    public void ANestedPanicDrainsAtTheInnerCallAndIsRecordedAgainForTheOuter()
    {
        OnFreshThread(() =>
        {
            PanicException panic = new("inner");
            int innerDepthSeen = -1;
            int outerSeenByC = -1;
            PanicException? caught = null;

            try
            {
                CCall(() =>
                {
                    outerSeenByC = Thunk(() =>
                    {
                        // Go -> C -> Go -> C -> Go: the inner callback panics, and the inner C call's Exit rethrows it
                        // into the outer callback's Go code, which does not recover.
                        return CCall(() =>
                        {
                            innerDepthSeen = GoNativeCall.TransitionDepth;

                            return Thunk(() => throw panic);
                        });
                    });

                    return 0;
                });
            }
            catch (PanicException ex)
            {
                caught = ex;
            }

            Assert.AreEqual(3, innerDepthSeen);
            Assert.AreEqual(0, outerSeenByC, "the outer C call did not get the zero value");
            Assert.AreSame(panic, caught);
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }

    [TestMethod]
    public void AnInnerPanicTheOuterCallbackRecoversDoesNotReachTheOuterCall()
    {
        OnFreshThread(() =>
        {
            int outer = CCall(() => Thunk(() =>
            {
                try
                {
                    return CCall(() => Thunk(() => throw new PanicException("recovered")));
                }
                catch (PanicException)
                {
                    // recover() in the outer callback's Go code.
                    return 5;
                }
            }));

            Assert.AreEqual(5, outer);
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }

    // GoCgoCallback.Enter's same-thread check (P3's SHOULD-FIX 2, COORD 20261129T000511Z): a callback on a thread with no
    // goroutine, or on a goroutine outside any native call, is refused by name; Enter ends the program with this text.
    [TestMethod]
    public void ACallbackOffTheThreadThatEnteredCIsRefusedByName()
    {
        string? noGoroutine = null;
        Thread bare = new(() => noGoroutine = GoCgoCallback.SameThreadRefusal("twice_go"));

        bare.Start();
        bare.Join();

        StringAssert.Contains(noGoroutine, "cgo callback to twice_go on a thread go2cs did not enter C from");

        OnFreshThread(() =>
        {
            StringAssert.Contains(GoCgoCallback.SameThreadRefusal("twice_go"), "did not enter C from", "a goroutine outside any native call");

            GoNativeCall.Enter();

            try
            {
                Assert.IsNull(GoCgoCallback.SameThreadRefusal("twice_go"), "a goroutine inside a native call is the same thread");
            }
            finally
            {
                GoNativeCall.Exit();
            }
        });
    }

    // GoCgoArgs.FunctionPointer, the C function-pointer parameter's door (cgo Phase 5, E2): nil crosses as 0 (P3's
    // SHOULD-FIX 2 on e3041c7e1e: each refusal and arm owes a row).
    [TestMethod]
    public void ANilFunctionPointerCrossesAsZero()
    {
        Assert.AreEqual((nint)0, GoCgoArgs.FunctionPointer<array<byte>>(null, "f"));
        Assert.AreEqual((nint)0, GoCgoArgs.FunctionPointer(global::go.ж<array<byte>>.NilBox, "f"));
    }

    // A pointer into Go memory handed where C expects a function pointer is refused by name: Go memory is no C function.
    [TestMethod]
    public void AGoPointerAsAFunctionPointerIsRefusedByName()
    {
        builtin.heap(new array<byte>(4), out ж<array<byte>> goMemory);

        PanicException refused = Assert.ThrowsException<PanicException>(() => GoCgoArgs.FunctionPointer(goMemory, "go2cs_call_twice"));

        StringAssert.Contains(refused.Message, "C.go2cs_call_twice was handed a pointer to Go memory where C expects a C function pointer");
    }

    // A native address crosses as itself: an export's thunk, or a function pointer C handed Go.
    [TestMethod]
    public void ANativeFunctionPointerCrossesAsItsAddress()
    {
        nint address = unchecked((nint)0x7F00_1234_5000);

        Assert.AreEqual(address, GoCgoArgs.FunctionPointer(builtin.NativeArrayPointer<byte>((nuint)address, 0), "f"));
    }

    [TestMethod]
    public void GoexitInACallbackTakesTheSameSlot()
    {
        OnFreshThread(() =>
        {
            GoexitException goexit = new();
            GoexitException? caught = null;

            try
            {
                CCall(() => Thunk(() => throw goexit));
            }
            catch (GoexitException ex)
            {
                caught = ex;
            }

            Assert.AreSame(goexit, caught);
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }

    [TestMethod]
    public void AnExitAtAnotherDepthLeavesTheRecordInPlace()
    {
        OnFreshThread(() =>
        {
            int innerResult = -1;

            Assert.ThrowsException<PanicException>(() => CCall(() =>
            {
                Thunk(() => throw new PanicException("outer"));

                // A runtime-internal bracket below Go level (golib's own P/Invokes) opens and closes a deeper native
                // call while the record waits; it must not drain the outer call's panic.
                GoNativeCall.ReenterManaged();
                innerResult = CCall(() => 3);
                GoNativeCall.ReturnToNative();

                return 0;
            }));

            Assert.AreEqual(3, innerResult);
            Assert.AreEqual(0, GoNativeCall.TransitionDepth);
        });
    }
}

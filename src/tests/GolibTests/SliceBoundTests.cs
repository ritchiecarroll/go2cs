using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using Δruntime = go.runtime_package;

namespace GolibTests;

// An unsigned slice bound above the largest int is named in the panic as the number it is (golib's SliceBound). The row
// UnsignedSliceBounds compares the forms converted code writes with Go; this holds what it does not reach: every C# type
// a bound is written as in one expression, a stack string, and golib's own text for a program without the runtime package.
[TestClass]
public class SliceBoundTests
{
    private const ulong Huge = (1UL << 63) + 5;

    private static string PanicText(Action fn)
    {
        object? recovered = null;
        GoFrame frame = default;

        try
        {
            frame.Push(() => recovered = recover());
            fn();
        }
        catch (Exception ex) when (GoFrame.IsPanic(ex, out PanicException? p))
        {
            GoFrame.Capture(p);
        }
        finally
        {
            frame.Run();
        }

        Assert.IsTrue(recovered._<error>(out error? err), $"recovered {recovered}, no error");
        return err!.Error().ToString()["runtime error: slice bounds out of range ".Length..];
    }

    [TestMethod]
    public void EveryKindOfBoundMixesWithAnUnsignedOne()
    {
        slice<int> s = new int[] { 1, 2, 3 }.slice();
        ulong hi = 2;

        Assert.AreEqual(1, s.slice((byte)1, hi).Length);
        Assert.AreEqual(1, s.slice((ushort)1, hi).Length);
        Assert.AreEqual(1, s.slice((sbyte)1, hi).Length);
        Assert.AreEqual(1, s.slice((short)1, hi).Length);
        Assert.AreEqual(1, s.slice(1, hi).Length);
        Assert.AreEqual(1, s.slice(1U, hi).Length);
        Assert.AreEqual(1, s.slice(1L, hi).Length);
        Assert.AreEqual(1, s.slice((nint)1, hi).Length);
        Assert.AreEqual(1, s.slice((nuint)1, hi).Length);
        Assert.AreEqual(1, s.slice(new uintptr(1), hi).Length);

        Assert.AreEqual("[-1:]", PanicText(() => _ = s.slice((sbyte)-1, hi)));
        Assert.AreEqual("[-1:]", PanicText(() => _ = s.slice(-1L, hi)));
        Assert.AreEqual("[:9223372036854775813] with capacity 3", PanicText(() => _ = s.slice(-1, Huge)));
        Assert.AreEqual("[9223372036854775813:2]", PanicText(() => _ = s.slice(Huge, 2)));
        Assert.AreEqual("[::9223372036854775813] with capacity 3", PanicText(() => _ = s.slice(Huge, Huge, Huge)));
        Assert.AreEqual("[:9223372036854775813:3]", PanicText(() => _ = s.slice(Huge, Huge, 3)));
        Assert.AreEqual("[9223372036854775813:2:]", PanicText(() => _ = s.slice(Huge, 2, 3)));
    }

    [TestMethod]
    public void AStackStringNamesTheBound()
    {
        Assert.AreEqual("[:9223372036854775813] with length 3", PanicText(() => _ = new sstring("abc"u8).slice(0, Huge)));
        Assert.AreEqual("[9223372036854775813:3]", PanicText(() => _ = new sstring("abc"u8).slice(Huge)));
        Assert.AreEqual("bc", new sstring("abc"u8).slice(1UL).ToString());
    }

    [TestMethod]
    public void TheTextIsTheSameWithoutTheRuntimePackage()
    {
        RuntimeHelpers.RunModuleConstructor(typeof(Δruntime).Module.ModuleHandle);
        Func<long, long, bool, byte, object>? registered = RuntimeErrorPanic.BoundsErrorValue;
        slice<int> s = new int[] { 1, 2, 3 }.slice();
        int[] a = [1, 2, 3];

        foreach ((Action fn, string want) in new (Action, string)[]
        {
            (() => _ = s.slice(0, Huge), "[:9223372036854775813] with capacity 3"),
            (() => _ = s.slice(Huge), "[9223372036854775813:3]"),
            (() => _ = s.slice(0, 1, Huge), "[::9223372036854775813] with capacity 3"),
            (() => _ = s.slice(0, Huge, 2), "[:9223372036854775813:2]"),
            (() => _ = s.slice(Huge, 1, 2), "[9223372036854775813:1:]"),
            (() => _ = a.slice(0, Huge), "[:9223372036854775813] with length 3"),
            (() => _ = a.slice(0, 1, Huge), "[::9223372036854775813] with length 3"),
            (() => _ = a.slice(-1, 1UL), "[-1:]")
        })
        {
            Assert.AreEqual(want, PanicText(fn));

            try
            {
                RuntimeErrorPanic.BoundsErrorValue = null;
                Assert.AreEqual(want, PanicText(fn), "golib's own value");
            }
            finally
            {
                RuntimeErrorPanic.BoundsErrorValue = registered;
            }
        }
    }
}

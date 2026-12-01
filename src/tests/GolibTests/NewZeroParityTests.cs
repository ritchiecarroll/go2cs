// NewZeroParityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using Δruntime = go.runtime_package;
using fmt = go.fmt_package;
using sha3 = go.crypto.sha3_package;

namespace GolibTests;

/// <summary>
/// Pins Go's <c>new(T)</c> to <see cref="builtin.GoZero{T}()"/>: the box <see cref="builtin.@new{T}()"/> hands back
/// holds exactly the zero value GoZero answers, kind by kind.
/// </summary>
/// <remarks>
/// <para>
/// Until 2026-11-28 <c>new(T)</c> built its zero with <c>Activator.CreateInstance&lt;T&gt;()</c> and carved the slice,
/// map, chan and reference kinds out to <c>default</c>. That needed a DynamicallyAccessedMembers annotation on
/// <c>T</c>, which every generic caller inherited as IL2091 under trimming. GoZero answers the same zeros without it.
/// </para>
/// <para>
/// The ZERO-SHAPE CHANGE this seat names: golib's own <see cref="array{T}"/> and <see cref="@string"/> declare
/// parameterless constructors that allocate an EMPTY backing array, which Activator ran. <c>default</c> leaves the
/// backing null. Both shapes read as length 0 and compare equal to their default, which the arms below pin, so no
/// Go-visible behavior moves. A fixed-size <c>[N]E</c> zero is not built here at all: the converter emits
/// <see cref="GoArrayZero.New{T, TDims}"/> for it, whose dimension companion carries the length.
/// </para>
/// </remarks>
[TestClass]
public class NewZeroParityTests
{
    private const BindingFlags InstanceFields = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic;

    private struct Plain
    {
        public int n;
        public @string s;
        public slice<int> xs;
    }

    // A generic needy struct carrying the construction hook exactly as go2cs-gen writes it.
    private struct HookedGenericNeedy<T> : IGoZeroConstructed
    {
        public array<T> vals = new(4);

        public HookedGenericNeedy() { }

        object IGoZeroConstructed.GoZeroNew() => new HookedGenericNeedy<T>();
    }

    // The box's own storage, as the converter reads it (`*p == nil` on a `new(any)` emits `p.ValueSlot == nil`).
    // Value is the guarded dereference, which answers nil for a box whose reference-typed value is null.
    private static T NewValue<T>() => @new<T>().ValueSlot;

    // What recover() sees when fn panics, run in a frame shaped as the converter emits `defer func() { r = recover() }()`
    // (RuntimeErrorPanicValueTests' helper). A .NET exception that is not a Go panic escapes, which is itself a failure.
    private static object? PanicValue(Action fn)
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

        return recovered;
    }

    // SHA3 holds a fips140 sha3.Digest, whose `a [200]byte` is the fixed-array field.
    private static nint DigestStateLength(sha3.SHA3 value)
    {
        object digest = typeof(sha3.SHA3).GetField("s", InstanceFields)!.GetValue(value)!;
        object state = digest.GetType().GetField("a", InstanceFields)!.GetValue(digest)!;

        return ((array<byte>)state).Length;
    }

    [TestMethod]
    public void TheReferenceKindsAreNil()
    {
        // Go: p := new([]int); *p == nil, and the same for a map and a channel.
        Assert.IsTrue(NewValue<slice<int>>() == nil, "new([]int) points at a nil slice");
        Assert.IsTrue(NewValue<map<@string, int>>() == nil, "new(map[string]int) points at a nil map");
        Assert.IsTrue(NewValue<channel<int>>() == nil, "new(chan int) points at a nil channel");

        Assert.IsNull(NewValue<object>(), "new(any) points at a nil interface");
        Assert.IsNull(NewValue<Action>(), "new(func()) points at a nil func");

        // Control: the instrument can tell a nil container from an allocated one.
        Assert.IsFalse(new slice<int>(0) == nil, "make([]int, 0) is not nil");
    }

    [TestMethod]
    public void AStringIsTheEmptyStringInEitherShape()
    {
        @string value = NewValue<@string>();

        Assert.AreEqual((nint)0, value.Length, "new(string) points at a length-0 string");
        Assert.IsTrue(value == "", "and it equals \"\"");
        Assert.IsTrue(value == default(@string), "and its default");

        // The zero-shape change: Activator ran the constructor, which allocates an empty backing. That shape is
        // equal to this one too, so nothing Go can observe moved.
        Assert.IsTrue(value == new @string(), "the constructed empty string compares equal");
    }

    [TestMethod]
    public void AnUnsizedArrayIsLengthZeroInEitherShape()
    {
        // new(T) of a bare array type argument refuses by name (below), so the unsized shape is read where golib
        // builds it without the refusal: a map miss, a closed receive, a failed assertion.
        array<int> value = GoZeroUnchecked<array<int>>();

        Assert.AreEqual((nint)0, value.Length, "the bare array<T> zero has length 0");
        Assert.IsTrue(value == default(array<int>), "and equals its default");

        // The zero-shape change: the constructor's EMPTY backing against default's NULL one. Equal, and both length 0.
        Assert.IsTrue(value == new array<int>(), "the constructed empty array compares equal");
        Assert.AreEqual((nint)0, new array<int>().Length, "and is length 0");
    }

    [TestMethod]
    public void TheNullBackingArrayBehavesAsGosEmptyArray()
    {
        // Every read goes through the backing's empty fallback (array.cs Backing), so the default shape is Go's [0]T
        // in each use, not only in len and ==. P3's review of new<T>, NIT 2.
        // new(T) of a bare array type argument refuses by name (below), so the unsized shape is read where golib
        // builds it without the refusal: a map miss, a closed receive, a failed assertion.
        array<int> value = GoZeroUnchecked<array<int>>();

        int ranged = 0;

        foreach (int _ in value)
            ranged++;

        Assert.AreEqual(0, ranged, "range yields nothing");

        slice<int> whole = value[..];

        Assert.AreEqual((nint)0, len(whole), "a[:] has length 0");
        Assert.AreEqual((nint)0, cap(whole), "and capacity 0");
        Assert.IsFalse(whole == nil, "and is not nil: Go's a[:] points at the array");

        slice<int> grown = append(whole, 7);

        Assert.AreEqual((nint)1, len(grown), "append onto it grows a new backing");
        Assert.AreEqual(7, grown[0]);

        Assert.AreEqual("[]", fmt.Sprint(value).ToString(), "it prints as Go prints a [0]int");

        object? recovered = PanicValue(() => _ = value[0]);

        Assert.IsNotNull(recovered, "an index panics");
        Assert.IsTrue(recovered._<Δruntime.Error>(out Δruntime.Error? error), "with Go's run-time error, not a NullReferenceException");
        Assert.AreEqual("runtime error: index out of range [0] with length 0", error!.Error().ToString());
    }

    [TestMethod]
    public void TheNullBackingStringBehavesAsGosEmptyString()
    {
        @string value = NewValue<@string>();

        Assert.AreEqual(0, value.Bytes.Length, "its bytes are an empty span");
        Assert.IsTrue(value + "go" == "go", "concatenation treats it as \"\"");
        Assert.AreEqual("", fmt.Sprint(value).ToString(), "it prints as Go prints \"\"");
    }

    [TestMethod]
    public void AStructIsItsZeroValue()
    {
        Plain value = NewValue<Plain>();

        Assert.AreEqual(0, value.n);
        Assert.IsTrue(value.s == "", "a string field is \"\"");
        Assert.IsTrue(value.xs == nil, "a slice field is nil");
        Assert.AreEqual(0, NewValue<int>(), "new(int) points at 0");
    }

    [TestMethod]
    public void ANeedyStructIsConstructed()
    {
        // The generator's hook: a generic needy struct no factory can register.
        Assert.AreEqual((nint)4, NewValue<HookedGenericNeedy<int>>().vals.Length, "new builds a hooked struct through its hook");

        // The generator's registration: a converted non-generic needy struct.
        RuntimeHelpers.RunModuleConstructor(typeof(sha3.SHA3).Module.ModuleHandle);
        Assert.AreEqual((nint)200, DigestStateLength(NewValue<sha3.SHA3>()), "new builds a registered struct from its factory");

        // Control: the instrument reads the broken zero when there is one.
        Assert.AreEqual((nint)0, DigestStateLength(default), "default(SHA3) leaves the array at length 0");
        Assert.AreEqual((nint)0, default(HookedGenericNeedy<int>).vals.Length, "default leaves the hooked array at length 0");
    }

    [TestMethod]
    public void NewAgreesWithGoZeroForEveryArm()
    {
        Assert.IsTrue(NewValue<slice<int>>() == nil && GoZero<slice<int>>() == nil);
        Assert.IsTrue(NewValue<@string>() == GoZero<@string>());
        // A bare array type argument has no length in C#: both refuse by name rather than build a short zero.
        Assert.ThrowsException<PanicException>(() => NewValue<array<int>>());
        Assert.ThrowsException<PanicException>(() => GoZero<array<int>>());
        Assert.AreEqual(GoZero<HookedGenericNeedy<int>>().vals.Length, NewValue<HookedGenericNeedy<int>>().vals.Length);
        Assert.AreEqual(DigestStateLength(GoZero<sha3.SHA3>()), DigestStateLength(NewValue<sha3.SHA3>()));
    }
}

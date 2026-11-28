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
using static go.builtin;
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
        array<int> value = NewValue<array<int>>();

        Assert.AreEqual((nint)0, value.Length, "the bare array<T> zero has length 0");
        Assert.IsTrue(value == default(array<int>), "and equals its default");

        // The zero-shape change: the constructor's EMPTY backing against default's NULL one. Equal, and both length 0.
        Assert.IsTrue(value == new array<int>(), "the constructed empty array compares equal");
        Assert.AreEqual((nint)0, new array<int>().Length, "and is length 0");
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
        Assert.IsTrue(NewValue<array<int>>() == GoZero<array<int>>());
        Assert.AreEqual(GoZero<HookedGenericNeedy<int>>().vals.Length, NewValue<HookedGenericNeedy<int>>().vals.Length);
        Assert.AreEqual(DigestStateLength(GoZero<sha3.SHA3>()), DigestStateLength(NewValue<sha3.SHA3>()));
    }
}

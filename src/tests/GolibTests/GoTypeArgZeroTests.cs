// GoTypeArgZeroTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// The zero values golib builds for a type known only through a type parameter (<see cref="GoTypeArgZero"/>): the
/// elements of <c>make([]T, n)</c>, of <c>[N]T</c> and of a literal that leaves some out, and the type-parameter field of
/// a generic struct, when the type argument is a struct that holds a fixed-size array. Behavioral
/// ZeroValueNeedyStructPaths compares the converted forms with Go.
/// </summary>
[TestClass]
public class GoTypeArgZeroTests
{
    // `type S struct{ id [3]int; n int }`, and `type Box[T any] struct{ v T }`, as go2cs-gen writes them.
    private struct Holder : IGoZeroConstructed
    {
        public array<nint> id = new(3);
        public nint n;

        public Holder() { }

        public Holder(nint n) => this.n = n;

        object IGoZeroConstructed.GoZeroNew() => new Holder();
    }

    private struct Box<T> : IGoZeroConstructed
    {
        public T v;

        public Box() => v = GoTypeArgZero.Of<T>();

        public Box(T v) => this.v = v;

        object IGoZeroConstructed.GoZeroNew() => new Box<T>();
    }

    private struct Plain
    {
        public @string name;
        public nint n;
    }

    // As `func zeros[T any](n int) []T` converts: nothing here says what T is.
    private static slice<T> Zeros<T>(nint n) => new(n);

    private static array<T> Array<T>(nint n) => new(n);

    [TestMethod]
    public void MakeBuildsEachElementWithItsOwnArray()
    {
        slice<Holder> s = Zeros<Holder>(2);

        Assert.AreEqual((nint)3, s[0].id.Length);
        s[0].id[1] = 7;
        Assert.AreEqual((nint)0, s[1].id[1], "the elements share no array");
    }

    [TestMethod]
    public void MakeBuildsTheSpareCapacityToo()
    {
        slice<Holder> s = new slice<Holder>(0, 3)[..3];

        for (int i = 0; i < 3; i++)
            Assert.AreEqual((nint)3, s[i].id.Length, $"element {i}");
    }

    [TestMethod]
    public void AConcreteMakeBuildsItsElementsOnce()
    {
        int built = 0;
        slice<Holder> s = new(2, () => { built++; return new Holder(); });

        Assert.AreEqual((nint)3, s[1].id.Length);
        Assert.AreEqual(0, built, "the length constructor has built the same zeros already");

        // Control: a factory golib cannot stand in for, the unnamed array whose length only the converter knows.
        slice<array<nint>> rows = new(2, () => { built++; return new array<nint>(4); });

        Assert.AreEqual(2, built);
        Assert.AreEqual((nint)4, rows[1].Length);
    }

    [TestMethod]
    public void AnArrayBuildsItsElements()
    {
        Assert.AreEqual((nint)3, Array<Holder>(2)[1].id.Length);
        Assert.AreEqual((nint)3, new array<Holder>(2)[1].id.Length, "the int length");
        Assert.AreEqual((nint)3, new array<Holder>(2UL)[1].id.Length, "the ulong length");
    }

    [TestMethod]
    public void ALiteralKeepsWhatItWroteAndBuildsWhatItLeftOut()
    {
        Holder written = new() { n = 1 };
        array<Holder> tail = new[] { written }.array(3);

        Assert.AreEqual((nint)1, tail[0].n);
        Assert.AreEqual((nint)3, tail[2].id.Length, "[3]T{x}");

        array<Holder> gap = new SparseArray<Holder> { [1] = written }.array(3);

        Assert.AreEqual((nint)3, gap[0].id.Length, "[3]T{1: x}, before");
        Assert.AreEqual((nint)1, gap[1].n);
        Assert.AreEqual((nint)3, gap[2].id.Length, "[3]T{1: x}, after");

        slice<Holder> sparse = new SparseArray<Holder> { [2] = written }.slice();

        Assert.AreEqual((nint)3, sparse[0].id.Length, "[]T{2: x}");
        Assert.AreEqual((nint)1, sparse[2].n);
    }

    [TestMethod]
    public void AGenericStructBuildsItsTypeParameterField()
    {
        Assert.AreEqual((nint)3, new Box<Holder>().v.id.Length, "var b Box[S]");
        Assert.AreEqual((nint)3, new Box<Holder>(v: GoTypeArgZero.Of<Holder>()).v.id.Length, "a literal that leaves v out");
        Assert.AreEqual((nint)3, new Box<Box<Holder>>().v.v.id.Length, "Box[Box[S]]");
        Assert.AreEqual((nint)3, GoZero<Box<Holder>>().v.id.Length, "a generic body's var b Box[T]");
        Assert.AreEqual((nint)3, Zeros<Box<Holder>>(1)[0].v.id.Length, "make([]Box[T], n)");
        Assert.AreEqual((nint)3, @new<Box<Holder>>().Value.v.id.Length, "new(Box[T])");
        Assert.AreEqual((nint)3, new map<nint, Box<Holder>>(0)[1].v.id.Length, "a map miss");
    }

    // A struct that carries the hook and whose zero is `default`, as Box[int] is: go2cs-gen writes the hook on Box[T].
    private struct Counted : IGoZeroConstructed
    {
        internal static int Built;

        public object? x;

        object IGoZeroConstructed.GoZeroNew()
        {
            Built++;
            return new Counted();
        }
    }

    [TestMethod]
    public void AZeroThatIsDefaultIsBuiltOnceToSeeThatAndNeverAgain()
    {
        for (int i = 0; i < 3; i++)
        {
            Assert.AreEqual((nint)4, Zeros<Counted>(4).Length);
            Assert.AreEqual((nint)4, Array<Counted>(4).Length);
            Assert.IsNull(GoZero<Counted>().x);
        }

        Assert.AreEqual(1, Counted.Built, "one zero is built, to read its bits");
    }

    // `func (c *Cache[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }`, as the converter writes it.
    private static (V, bool) Get<V>(map<nint, V> m, nint k) => m[k, builtin.GoZero<V>, true];

    [TestMethod]
    public void AMapMissOfAnArrayTakesTheLengthTheMapKnows()
    {
        map<nint, array<nint>> filled = new(0) { [1] = new array<nint>(3) };
        (array<nint> v, bool ok) = Get(filled, 2);

        Assert.IsFalse(ok);
        Assert.AreEqual((nint)3, v.Length, "an entry shows the length");
        v[0] = 5;
        Assert.AreEqual((nint)0, filled[1][0], "the zero is an array of its own");
        Assert.AreEqual((nint)3, filled[2, builtin.GoZero<array<nint>>].Length, "v := m[k]");

        map<nint, array<array<nint>>> nested = new(0) { [1] = new array<array<nint>>(2, () => new array<nint>(4)) };

        Assert.AreEqual((nint)4, Get(nested, 2).Item1[1].Length, "every dimension");

        map<nint, array<nint>> made = GoReflect.WithMapElemDims(new map<nint, array<nint>>(0), 3);

        Assert.AreEqual((nint)3, Get(made, 2).Item1.Length, "the site that made the empty map recorded the length");
    }

    [TestMethod]
    public void AMapMissOfAnArrayNoOneSizedStillRefusesByName()
    {
        PanicException refusal = Assert.ThrowsException<PanicException>(() => Get(new map<nint, array<nint>>(0), 1));

        StringAssert.Contains(refusal.Message, "has no length in C#");
        Assert.ThrowsException<PanicException>(() => Get(default(map<nint, array<nint>>), 1), "a nil map");
        Assert.AreEqual((nint)2, new map<nint, array<nint>>(0)[1, () => new array<nint>(2)].Length, "a concrete site's own zero is asked");
    }

    // `make(chan T, n)` in generic code: no element length.
    private static channel<T> Chan<T>(nint n) => new(n);

    [TestMethod]
    public void AClosedChannelTakesTheLengthOfWhatWasSent()
    {
        channel<array<nint>> ch = Chan<array<nint>>(1);

        ch.Send(new array<nint>(3));
        ch.Close();
        Assert.AreEqual((nint)3, ch.Receive().Length, "the value sent");

        (array<nint> v, bool ok) = ch.Receive(true);

        Assert.IsFalse(ok);
        Assert.AreEqual((nint)3, v.Length, "v, ok := <-ch");
        Assert.AreEqual((nint)3, ch.Receive().Length, "v := <-ch");
        Assert.IsTrue(ch.Received(out v));
        Assert.AreEqual((nint)3, v.Length, "a select's receive");
        Assert.AreEqual((nint)3, ch.ReceiveAsync().Result.Length, "an awaited receive");
    }

    [TestMethod]
    public void AClosedChannelNothingWasSentToRefusesByName()
    {
        channel<array<nint>> ch = Chan<array<nint>>(0);

        ch.Close();
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => ch.Receive()).Message, "has no length in C#");
        Assert.ThrowsException<PanicException>(() => ch.Receive(true));
        Assert.ThrowsException<PanicException>(() => ch.Received(out _));

        System.Threading.Tasks.Task<array<nint>> awaited = ch.ReceiveAsync();

        Assert.IsInstanceOfType(awaited.Exception?.InnerException, typeof(PanicException), "an awaited receive's failure is the task's");

        foreach (array<nint> _ in ch)
            Assert.Fail("a range over it ends");

        Assert.IsFalse(ch.TryReceive(out _), "and so does a probe for a value");
    }

    [TestMethod]
    public void AnOpenChannelThatIsNotReadyDoesNotRefuse()
    {
        channel<array<nint>> ch = Chan<array<nint>>(1);

        Assert.IsFalse(ch.Received(out _), "a select's receive that is not ready");
        Assert.IsFalse(ch.Received(out _, out _));
    }

    [TestMethod]
    public void ABareArrayStaysAsItWas()
    {
        // Its length is not in its C# type, so golib cannot build it here (GO2CS2019 warns; see Known issues).
        Assert.AreEqual((nint)0, Zeros<array<nint>>(1)[0].Length);
        Assert.AreEqual((nint)0, new Box<array<nint>>().v.Length);
    }
}

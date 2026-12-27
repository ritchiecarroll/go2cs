// NestedUnhashableKeyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go hashes a map key's dynamic value all the way down, and compares an array of interface values element by element
/// with the interface ==. So a key unhashable only through a nested part (an array of interface values holding a slice)
/// panics "hash of unhashable type", and comparing two arrays of interface values holding uncomparable values panics
/// "comparing uncomparable type", each a runtime error that recover catches. golib checked a key's type only (an
/// interface-typed part was not followed) and compared an interface element through .NET's structural comparer, which
/// threw ArgumentException, a crash no recover sees. The behavioral row NestedUnhashableKey reads the same against go
/// run, through a struct's interface field too. Hashable and comparable parts are the near misses.
/// </summary>
[TestClass]
public class NestedUnhashableKeyTests
{
    private static array<object> HoldingASlice() => new object[] { (slice<nint>)new nint[] { 1 } };

    // A struct of nine compared fields, as go2cs-gen writes one: field-wise ==, and a hash of nested typed
    // go.golib.HashCode.Combine calls, eight members at most per call, so each field keeps its static type.
    private readonly struct Wide(object x) : System.IEquatable<Wide>
    {
        private readonly nint A = 1, B = 2, C = 3, D = 4, E = 5, F = 6, G = 7, H = 8;
        private readonly object X = x;

        public bool Equals(Wide other) => A == other.A && B == other.B && C == other.C && D == other.D && E == other.E &&
            F == other.F && G == other.G && H == other.H && builtin.AreEqual(X, other.X);

        public override bool Equals(object? obj) => obj is Wide other && Equals(other);

        public override int GetHashCode() => go.golib.HashCode.Combine(go.golib.HashCode.Combine(A, B, C, D, E, F, G, H), go.golib.HashCode.Combine(X));
    }

    // A C# consumer's (or a hand-owned file's) hash of nine values through the params form: a slice FIELD is not an
    // interface part, and a struct holding one is not comparable in Go, so no Go map hashes it; the hash must answer.
    [TestMethod]
    public void TheParamsFormHashesASliceValueAsItself()
    {
        slice<nint> s = new nint[] { 1 };
        object[] values = [(nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, s];
        Assert.AreEqual(go.golib.HashCode.Combine(values), go.golib.HashCode.Combine(values), "answers, and stably");
    }

    [TestMethod]
    public void AWideStructKeyWhoseInterfaceFieldHoldsASlicePanics()
    {
        map<Wide, nint> m = new();
        m[new Wide((nint)1)] = 1;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[new Wide(HoldingASlice()[0])] = 2).Message, "hash of unhashable type []int");
        Assert.AreEqual(1, m.Count);
    }

    // A nil func in an interface is golib's carrier of its type (NilFuncValue), which .NET would hash as any object.
    [TestMethod]
    public void ANilFuncKeyPanicsAsItsTypeDoes()
    {
        object key = GoReflect.CanonicalNilFunc(typeof(System.Action))!;
        map<object, nint> m = new();

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[key]).Message, "hash of unhashable type: func()", "lookup, empty");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[key] = 1).Message, "hash of unhashable type func()", "store, empty");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[new array<object>(new object[] { (nint)1, key })] = 1).Message, "hash of unhashable type func()", "in an array");
        Assert.AreEqual(0, m.Count);
    }

    [TestMethod]
    public void ComparingArraysOfInterfacesHoldingSlicesPanicsAsGo()
    {
        array<object> a = HoldingASlice(), b = HoldingASlice();
        PanicException panic = Assert.ThrowsException<PanicException>(() => a == b);
        StringAssert.Contains(panic.Message, "comparing uncomparable type []int");
    }

    [TestMethod]
    public void AnArrayOfInterfacesKeyHoldingASlicePanicsOnEveryOperation()
    {
        map<array<object>, nint> m = new();
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[HoldingASlice()] = 1).Message, "hash of unhashable type []int", "store, empty");

        m[new object[] { (nint)1 }] = 1;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[HoldingASlice()] = 2).Message, "hash of unhashable type []int", "store, populated");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = m[HoldingASlice()]).Message, "hash of unhashable type []int", "lookup, populated");
        Assert.AreEqual(1, m.Count);
    }

    [TestMethod]
    public void AnInterfaceKeyHoldingAnArrayOfInterfacesHoldingASlicePanics()
    {
        map<object, nint> m = new();
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => m[HoldingASlice()] = 1).Message, "hash of unhashable type []int");
    }

    private struct HoldsASlice
    {
        public nint A;
        public slice<nint> S;
    }

    // Go names the whole dynamic type of the key (alg.go: "we want to report the struct, not the slice").
    [TestMethod]
    public void AnUnhashableStructKeyIsNamedByItsOwnType()
    {
        map<object, nint> m = new();
        string name = GoReflect.GoTypeName(typeof(HoldsASlice));
        StringAssert.EndsWith(name, "HoldsASlice");
        StringAssert.EndsWith(Assert.ThrowsException<PanicException>(() => _ = m[new HoldsASlice()]).Message, "hash of unhashable type: " + name, "empty");
        StringAssert.EndsWith(Assert.ThrowsException<PanicException>(() => m[new HoldsASlice()] = 1).Message, "hash of unhashable type " + name, "store");
        StringAssert.EndsWith(Assert.ThrowsException<PanicException>(() => m[new object[] { new HoldsASlice() }.array()] = 1).Message, "hash of unhashable type " + name, "in an array of interfaces");
    }

    // Every NaN is a key of its own. One hash for all of them made n stores take time in n squared: 200,000 did not finish
    // in a minute, and take well under a second with a hash each.
    [TestMethod, Timeout(30000)]
    public void NaNKeysDoNotShareAHash()
    {
        const int Count = 200_000;
        map<double, nint> f64 = new();
        map<float, nint> f32 = new();
        map<System.Numerics.Complex, nint> c128 = new();
        map<complex64, nint> c64 = new();

        for (int i = 0; i < Count; i++)
        {
            f64[double.NaN] = 1;
            f32[float.NaN] = 1;
            c128[new System.Numerics.Complex(1, double.NaN)] = 1;
            c64[new complex64(float.NaN, 1)] = 1;
        }

        Assert.AreEqual(Count, f64.Count);
        Assert.AreEqual(Count, f32.Count);
        Assert.AreEqual(Count, c128.Count);
        Assert.AreEqual(Count, c64.Count);
    }

    // The same for a NaN inside a key: in an interface, a field or an element, and in an interface inside those.
    [TestMethod, Timeout(30000)]
    public void NaNsInsideAKeyDoNotShareAHash()
    {
        Spread("any float64", () => GoEqualityComparer.InterfacePartHash(double.NaN));
        Spread("any float32", () => GoEqualityComparer.InterfacePartHash(float.NaN));
        Spread("any complex128", () => GoEqualityComparer.InterfacePartHash(new System.Numerics.Complex(double.NaN, 1)));
        Spread("any complex64", () => GoEqualityComparer.InterfacePartHash(new complex64(1, float.NaN)));
        Spread("a field", () => go.golib.HashCode.Combine((nint)1, double.NaN));
        Spread("an interface field", () => go.golib.HashCode.Combine((nint)1, (object)float.NaN));
        Spread("an element", () => new[] { 1, double.NaN }.array().GetHashCode());
        Spread("an interface element", () => new object[] { (nint)1, double.NaN }.array().GetHashCode());

        // What == holds equal hashes alike: the two zeros, and any number with itself.
        Assert.AreEqual(go.golib.HashCode.Of(0.0), go.golib.HashCode.Of(-0.0));
        Assert.AreEqual(GoEqualityComparer.InterfacePartHash(0.0f), GoEqualityComparer.InterfacePartHash(-0.0f));
        Assert.AreEqual(go.golib.HashCode.Combine((nint)1, 0.0), go.golib.HashCode.Combine((nint)1, -0.0));
        Assert.AreEqual(new[] { 0.0, 1.5 }.array().GetHashCode(), new[] { -0.0, 1.5 }.array().GetHashCode());
        Assert.AreEqual(1.5.GetHashCode(), go.golib.HashCode.Of(1.5), "a number's hash is its own");

        static void Spread(string what, System.Func<int> hash)
        {
            System.Collections.Generic.HashSet<int> seen = [];

            for (int i = 0; i < 1000; i++)
                seen.Add(hash());

            Assert.IsTrue(seen.Count > 990, $"{what}: 1,000 NaNs have {seen.Count} hashes");
        }
    }

    [TestMethod]
    public void HashableAndComparablePartsAreUnchanged()
    {
        map<array<object>, nint> m = new();
        m[new object[] { (nint)1, (@string)"x" }] = 1;
        m[new object[] { (nint)1, (@string)"x" }] = 2;
        Assert.AreEqual(1, m.Count);
        Assert.AreEqual(2, m[new object[] { (nint)1, (@string)"x" }]);

        Assert.IsTrue((array<object>)new object[] { (nint)1, (@string)"x" } == (array<object>)new object[] { (nint)1, (@string)"x" });
        Assert.IsFalse((array<object>)new object[] { HoldingASlice()[0] } == (array<object>)new object[] { (nint)1 }, "different dynamic types: false, no panic");
    }
}

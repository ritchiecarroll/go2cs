// ValueConvertPointerRuleTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// reflect.Value.Convert between two pointer types answers Go's rule, the one ConvertibleTo and CanConvert already
/// answer (I9-VALUECONVERT-PTR-OVERREACH, COORD 2026-12-08, design A): the pair converts when the two pointer types have
/// identical underlying types, or when both are unnamed and their pointee types have identical underlying types.
/// Every other pair panics with Go's text, nil included.
/// </summary>
/// <remarks>
/// The named pointer types are stand-ins for the go2cs-gen wrapper (<c>type P *int</c>), the shape
/// NamedPointerAssignabilityTests and InterfaceHeaderNamedPointerTests reproduce.
/// </remarks>
[TestClass]
public class ValueConvertPointerRuleTests
{
    private struct A
    {
        public nint X;
    }

    private struct B
    {
        public nint X;
    }

    [GoType("ж<nint>")]
    private struct P : IPointer<nint>, ICorePointer<P, nint>, INilPointer, System.IEquatable<P>
    {
        private readonly ж<nint> m_value;
        public P(ж<nint> value) => m_value = value;
        public P(NilType _) => m_value = default!;
        internal static P NilInstance => default;
        public bool Equals(P other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is P other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(P left, P right) => left.m_value == right.m_value;
        public static bool operator !=(P left, P right) => !(left == right);
        public static bool operator ==(P value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(P value, NilType _) => !(value == nil);
        public static implicit operator P(ж<nint> value) => new(value);
        public static implicit operator ж<nint>(P value) => value.m_value;
        public ref nint Value => ref (m_value ?? global::go.ж<nint>.NilBox).Value;
        public ref nint ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<nint>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<nint>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<nint>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<nint>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<nint>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<nint>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<nint>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<nint>.NilBox)).WriteReflectSlot(value);
        static nint IPointer<nint>.operator ~(IPointer<nint> value) => value.Value;
        ж<nint> ICorePointer<P, nint>.Box => m_value;
        static P ICorePointer<P, nint>.FromBox(ж<nint> box) => new(box);
        internal ж<nint> Box => m_value;
    }

    [GoType("ж<nint>")]
    private struct Q : IPointer<nint>, ICorePointer<Q, nint>, INilPointer, System.IEquatable<Q>
    {
        private readonly ж<nint> m_value;
        public Q(ж<nint> value) => m_value = value;
        public Q(NilType _) => m_value = default!;
        internal static Q NilInstance => default;
        public bool Equals(Q other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is Q other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(Q left, Q right) => left.m_value == right.m_value;
        public static bool operator !=(Q left, Q right) => !(left == right);
        public static bool operator ==(Q value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(Q value, NilType _) => !(value == nil);
        public static implicit operator Q(ж<nint> value) => new(value);
        public static implicit operator ж<nint>(Q value) => value.m_value;
        public ref nint Value => ref (m_value ?? global::go.ж<nint>.NilBox).Value;
        public ref nint ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<nint>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<nint>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<nint>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<nint>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<nint>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<nint>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<nint>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<nint>.NilBox)).WriteReflectSlot(value);
        static nint IPointer<nint>.operator ~(IPointer<nint> value) => value.Value;
        ж<nint> ICorePointer<Q, nint>.Box => m_value;
        static Q ICorePointer<Q, nint>.FromBox(ж<nint> box) => new(box);
        internal ж<nint> Box => m_value;
    }

    // reflect's TestPtrToGC family: `type T *uintptr`.
    [GoType("ж<uintptr>")]
    private struct T : IPointer<uintptr>, ICorePointer<T, uintptr>, INilPointer, System.IEquatable<T>
    {
        private readonly ж<uintptr> m_value;
        public T(ж<uintptr> value) => m_value = value;
        public T(NilType _) => m_value = default!;
        internal static T NilInstance => default;
        public bool Equals(T other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is T other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(T left, T right) => left.m_value == right.m_value;
        public static bool operator !=(T left, T right) => !(left == right);
        public static bool operator ==(T value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(T value, NilType _) => !(value == nil);
        public static implicit operator T(ж<uintptr> value) => new(value);
        public static implicit operator ж<uintptr>(T value) => value.m_value;
        public ref uintptr Value => ref (m_value ?? global::go.ж<uintptr>.NilBox).Value;
        public ref uintptr ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<uintptr>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<uintptr>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<uintptr>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<uintptr>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<uintptr>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<uintptr>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<uintptr>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<uintptr>.NilBox)).WriteReflectSlot(value);
        static uintptr IPointer<uintptr>.operator ~(IPointer<uintptr> value) => value.Value;
        ж<uintptr> ICorePointer<T, uintptr>.Box => m_value;
        static T ICorePointer<T, uintptr>.FromBox(ж<uintptr> box) => new(box);
        internal ж<uintptr> Box => m_value;
    }

    private static reflect.Type PointerToFloat64()
    {
        heap(0.0, out ж<double> typeOf);
        return reflect.TypeOf(typeOf);
    }

    [TestMethod]
    public void ANilPointerToAnUnrelatedPointeeIsRefusedAsInGo()
    {
        // Go: convertOp refuses *int -> *float64 whatever the value, so a nil *int panics too.
        reflect.Value v = reflect.Zero(reflect.TypeOf(new StandardBox<nint>(0)));

        PanicException panic = Assert.ThrowsException<PanicException>(() => v.Convert(PointerToFloat64()), "Convert(nil *int -> *float64)");

        Assert.AreEqual("reflect.Value.Convert: value of type *int cannot be converted to type *float64", panic.Message, "Go's text, whole");
    }

    [TestMethod]
    public void ANamedPointerToAnUnrelatedPointeeIsRefusedLikeTheUnnamedPair()
    {
        heap((nint)1, out ж<nint> n);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.ValueOf(new P(n)).Convert(PointerToFloat64()), "Convert(P -> *float64)");

        StringAssert.Contains(panic.Message, "cannot be converted", "Go's text");
    }

    [TestMethod]
    public void CanConvertAndConvertibleToAgreeWithConvertOnAnUnrelatedPair()
    {
        heap((nint)1, out ж<nint> n);

        Assert.IsFalse(reflect.ValueOf(n).CanConvert(PointerToFloat64()), "CanConvert(*int -> *float64)");
        Assert.IsFalse(reflect.TypeOf(n).ConvertibleTo(PointerToFloat64()), "ConvertibleTo(*int -> *float64)");
    }

    [TestMethod]
    public void PointersToTwoDefinedStructsOfOneUnderlyingTypeConvertAndAlias()
    {
        // Go: *A and *B are unnamed and A, B have identical underlying types, so (*B)(pa) is legal.
        heap(new A { X = 3 }, out ж<A> a);
        heap(new B(), out ж<B> typeOf);

        var b = reflect.ValueOf(a).Convert(reflect.TypeOf(typeOf)).Interface() as ж<B>;

        Assert.IsNotNull(b, "a *B");
        Assert.AreEqual((nint)3, b.Value.X);

        a.Value.X = 4;
        Assert.AreEqual((nint)4, b.Value.X, "an alias of a, not a copy");
    }

    [TestMethod]
    public void ANamedPointerConvertsToAnotherNamedPointerOfTheSameUnderlyingType()
    {
        // Go: type P *int; type Q *int -- identical underlying types, cvtDirect.
        heap((nint)7, out ж<nint> n);

        object? qValue = reflect.ValueOf(new P(n)).Convert(reflect.TypeOf(Q.NilInstance)).Interface();

        Assert.IsInstanceOfType(qValue, typeof(Q), "a Q");
        var q = (Q)qValue!;
        Assert.AreSame(n, q.Box, "Q over the same box");
    }

    [TestMethod]
    public void AnUnnamedPointerConvertsToANamedPointerOverIt()
    {
        // reflect's TestArrayOfGC family: ValueOf(p).Convert(tt) with p a *uintptr and tt `type T *uintptr`.
        heap((uintptr)5, out ж<uintptr> p);

        object? tValue = reflect.ValueOf(p).Convert(reflect.TypeOf(T.NilInstance)).Interface();

        Assert.IsInstanceOfType(tValue, typeof(T), "a T");
        var t = (T)tValue!;
        Assert.AreSame(p, t.Box, "T over the same box");
    }

    [TestMethod]
    public void APointerToAPointerConvertsToAPointerToANamedPointerAsGoAllowsIt()
    {
        // reflect's TestPtrToGC: ValueOf(p).Convert(PointerTo(T)) with p a **uintptr, then Elem() read and Set. Go allows
        // it (both unnamed, *uintptr and T of identical underlying type). The class wrapper could not alias ж<ж<uintptr>>
        // as ж<T> and refused with Go's text; the struct over one box can, so *T is p seen as a pointer to a T.
        heap((uintptr)9, out ж<uintptr> inner);
        heap(inner, out ж<ж<uintptr>> p);

        reflect.Value elem = reflect.ValueOf(p).Convert(reflect.PointerTo(reflect.TypeOf(T.NilInstance))).Elem();

        object? read = elem.Interface();
        Assert.IsInstanceOfType(read, typeof(T), "*(*T)(p) is a T");
        Assert.AreSame(inner, ((T)read!).Box, "T over p's own pointee box");

        heap((uintptr)11, out ж<uintptr> other);
        elem.Set(reflect.ValueOf(new T(other)));
        Assert.AreSame(other, p.Value, "a store through *T reaches p");
        Assert.AreEqual((uintptr)11, p.Value.Value, "**p after the store");
    }
}

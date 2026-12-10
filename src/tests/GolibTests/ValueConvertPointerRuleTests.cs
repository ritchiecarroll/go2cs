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
    private sealed class P : IPointer<nint>, INilPointer
    {
        private readonly ж<nint> m_value;
        public P(ж<nint> value) => m_value = value;
        public P(NilType _) => m_value = default!;
        internal static P NilInstance { get; } = new(nil);
        internal ж<nint> Box => m_value;
        public ref nint Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static nint IPointer<nint>.operator ~(IPointer<nint> value) => value.Value;
    }

    [GoType("ж<nint>")]
    private sealed class Q : IPointer<nint>, INilPointer
    {
        private readonly ж<nint> m_value;
        public Q(ж<nint> value) => m_value = value;
        public Q(NilType _) => m_value = default!;
        internal static Q NilInstance { get; } = new(nil);
        internal ж<nint> Box => m_value;
        public ref nint Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static nint IPointer<nint>.operator ~(IPointer<nint> value) => value.Value;
    }

    // reflect's TestPtrToGC family: `type T *uintptr`.
    [GoType("ж<uintptr>")]
    private sealed class T : IPointer<uintptr>, INilPointer
    {
        private readonly ж<uintptr> m_value;
        public T(ж<uintptr> value) => m_value = value;
        public T(NilType _) => m_value = default!;
        internal static T NilInstance { get; } = new(nil);
        internal ж<uintptr> Box => m_value;
        public ref uintptr Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static uintptr IPointer<uintptr>.operator ~(IPointer<uintptr> value) => value.Value;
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

        var q = reflect.ValueOf(new P(n)).Convert(reflect.TypeOf(Q.NilInstance)).Interface() as Q;

        Assert.IsNotNull(q, "a Q");
        Assert.AreSame(n, q.Box, "Q over the same box");
    }

    [TestMethod]
    public void AnUnnamedPointerConvertsToANamedPointerOverIt()
    {
        // reflect's TestArrayOfGC family: ValueOf(p).Convert(tt) with p a *uintptr and tt `type T *uintptr`.
        heap((uintptr)5, out ж<uintptr> p);

        var t = reflect.ValueOf(p).Convert(reflect.TypeOf(T.NilInstance)).Interface() as T;

        Assert.IsNotNull(t, "a T");
        Assert.AreSame(p, t.Box, "T over the same box");
    }

    [TestMethod]
    public void APointerToAPointerConvertedToAPointerToANamedPointerKeepsItsRecordedRefusal()
    {
        // reflect's TestPtrToGC: ValueOf(p).Convert(PointerTo(T)) with p a **uintptr. Go ALLOWS it (both unnamed, *uintptr
        // and T of identical underlying type); the managed model cannot alias ж<ж<uintptr>> as ж<T> and refuses with Go's
        // text, the boundary value_impl's pointer arm records. The cure leaves that boundary exactly where it was.
        heap((uintptr)9, out ж<uintptr> inner);
        heap(inner, out ж<ж<uintptr>> p);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.ValueOf(p).Convert(reflect.PointerTo(reflect.TypeOf(T.NilInstance))), "Convert(**uintptr -> *T)");

        StringAssert.Contains(panic.Message, "cannot be converted", "Go's text");
    }
}

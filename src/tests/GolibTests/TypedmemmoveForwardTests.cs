// TypedmemmoveForwardTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The body a <c>//go:linkname</c> pull of reflect.typedmemmove forwards to (C45 TYPEDMEMMOVE-FORWARD):
/// reflect_package.GoLinknameTypedmemmove, called as reflect2's UnsafeStructField.Set calls its pull, with the Data
/// word of a reflect.Type interface as the type word.
/// </summary>
/// <remarks>
/// Criteria: a copy lands in the destination and is a value copy; a type word that is no reflect descriptor, and a
/// destination or source pointer NewAt's resolution cannot reach, are refused by name rather than copied as a no-op.
/// The row ReflectTypedmemmovePull drives the converted pull end to end.
/// </remarks>
[TestClass]
public class TypedmemmoveForwardTests
{
    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    public struct Rec
    {
        public long A;
        public @string B;
    }

    // reflect2's rtype word: the Data word of the reflect.Type interface for v's type.
    private static @unsafe.Pointer RTypeOf(object v)
    {
        builtin.heap((object?)reflect.TypeOf(v), out ж<object?> t);
        return t.Reinterpret<object?, Eface>().Value.data;
    }

    [TestMethod]
    public void ACopyLandsInTheDestinationAsAValue()
    {
        ж<Rec> src = new StandardBox<Rec>(new Rec { A = 1, B = "x" });
        ж<Rec> dst = new StandardBox<Rec>(new Rec());

        reflect.GoLinknameTypedmemmove(RTypeOf(new Rec()), @unsafe.Pointer.FromBoxObject(dst), @unsafe.Pointer.FromBoxObject(src));

        Assert.AreEqual(1L, dst.Value.A);
        Assert.AreEqual("x", dst.Value.B.ToString());

        src.Value.A = 2;
        Assert.AreEqual(1L, dst.Value.A, "the destination holds a copy, not the source");
    }

    [TestMethod]
    public void ATypeWordThatIsNoDescriptorIsRefusedByName()
    {
        ж<Rec> box = new StandardBox<Rec>(new Rec());
        @unsafe.Pointer notAType = @unsafe.Pointer.FromBoxObject(new StandardBox<long>(1L));

        PanicException refusal = Assert.ThrowsException<PanicException>(() =>
            reflect.GoLinknameTypedmemmove(notAType, @unsafe.Pointer.FromBoxObject(box), @unsafe.Pointer.FromBoxObject(box)));

        StringAssert.Contains(refusal.Message, "reflect.typedmemmove: the type word names no reflect type descriptor");
    }

    [TestMethod]
    public void ADestinationNamingNoStorageOfTheTypeIsRefusedByName()
    {
        ж<Rec> src = new StandardBox<Rec>(new Rec { A = 1 });
        @unsafe.Pointer elsewhere = @unsafe.Pointer.FromBoxObject(new StandardBox<@string>("s"));

        PanicException refusal = Assert.ThrowsException<PanicException>(() =>
            reflect.GoLinknameTypedmemmove(RTypeOf(new Rec()), elsewhere, @unsafe.Pointer.FromBoxObject(src)));

        StringAssert.Contains(refusal.Message, "reflect.typedmemmove: the destination pointer names no");
    }
}

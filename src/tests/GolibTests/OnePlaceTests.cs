// OnePlaceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using go;
using go.golib;
using static go.builtin;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An element of an array in a struct, &amp;x.Arr[2], reached in 25 ways: each gives one pointer with one number. The behavioral
/// row ManyWaysToAnElement compares what Go prints for them. This class also holds what is not as in Go, the exception of
/// docs/phase4/DESIGN-one-place-one-name.md: an array WITHOUT references that is apart from its struct has the address of its own
/// storage for a number, which the kernel and C read, and that is not the struct's number plus the offset.
/// </summary>
[TestClass]
public class OnePlaceTests
{
    // struct{ A T; Arr [4]int16; B int32 }, whose array is apart, as in each generic struct of a converted program.
    private struct Plain<T>
    {
        public T A;
        [GoArrayDims(4)] public array<short> Arr;
        public int B;

        public Plain() => Arr = new array<short>(4);

        internal static ref array<short> ᏑArr(ref Plain<T> p) => ref p.Arr;
    }

    // struct{ A T; Arr [4]int16; B string }: the struct has a reference and no address, its array has none and an address.
    private struct Mixed<T>
    {
        public T A;
        [GoArrayDims(4)] public array<short> Arr;
        public @string B;

        public Mixed() => Arr = new array<short>(4);

        internal static ref array<short> ᏑArr(ref Mixed<T> p) => ref p.Arr;
    }

    private const int Start = 8, Offset = 12; // of Arr, and of Arr[2]

    private static @unsafe.Pointer At(uintptr number) => (@unsafe.Pointer)number;

    private static @unsafe.Pointer P<T>(ж<T> p) => @unsafe.Pointer.FromPinnedBox(p);

    private static ж<short> To(@unsafe.Pointer p) => @unsafe.Pointer.To<short>(p);

    private static nuint N(@unsafe.Pointer p) => ((uintptr)p).Value;

    private static (string, Func<ж<short>>)[] Ways<S>(ж<S> x, Func<ж<short>> direct)
    {
        @unsafe.Pointer up = P(x);

        reflect.Value arr() => reflect.ValueOf(x).Elem().FieldByName("Arr");
        reflect.Value elem() => arr().Index(2);

        return
        [
            ("the variable's own", direct),
            ("moved from the struct", () => To(@unsafe.Add(up, Offset))),
            ("the struct's number and the offset", () => To(At((uintptr)up + Offset))),
            ("the same in one expression", () => To(@unsafe.Add(P(x), Offset))),
            ("reflect's pointer", () => elem().Addr().Interface()._<ж<short>>()),
            ("UnsafeAddr, kept", () => To(At(elem().UnsafeAddr()))),
            ("Pointer, kept", () => To(At(elem().Addr().Pointer()))),
            ("UnsafePointer", () => To(elem().Addr().UnsafePointer())),
            ("UnsafeAddr", () => To((@unsafe.Pointer)elem().UnsafeAddr())),
            ("Pointer", () => To((@unsafe.Pointer)elem().Addr().Pointer())),
            ("moved by nothing", () => To(@unsafe.Add(P(To(@unsafe.Add(up, Offset))), 0))),
            ("its number, moved by nothing", () => To(At((uintptr)To(@unsafe.Add(up, Offset)) + 0))),
            ("moved from an element before", () => To(@unsafe.Add(P(To(@unsafe.Add(up, Start))), 4))),
            ("the number of an element before", () => To(At((uintptr)To(@unsafe.Add(up, Start)) + 4))),
            ("moved back from behind", () => To(@unsafe.Add(@unsafe.Add(up, Offset + 2), -2))),
            ("made as another type first", () => @unsafe.Pointer.To<sbyte>(At(elem().UnsafeAddr())).Reinterpret<sbyte, short>()),
            ("UnsafeAddr of the array, moved", () => To(@unsafe.Add((@unsafe.Pointer)arr().UnsafeAddr(), 4))),
            ("UnsafeAddr of the array, its number", () => To(At(arr().UnsafeAddr() + 4))),
            ("through an array pointer", () => @unsafe.Pointer.Element<short>(@unsafe.Add(up, Start), 2, 4)),
            ("through unsafe.Slice", () => Ꮡ(@unsafe.Slice(To(@unsafe.Add(up, Start)), 4), 2)),
            ("UnsafePointer of the array", () => To(@unsafe.Add(arr().Addr().UnsafePointer(), 4))),
            ("Pointer of the array", () => To(@unsafe.Add((@unsafe.Pointer)arr().Addr().Pointer(), 4))),
            ("the array's own pointer", () => To(@unsafe.Add(P(arr().Addr().Interface()._<ж<array<short>>>(4)), 4))),
            ("a slice of the array", () => Ꮡ(arr().Slice(0, 4).Interface()._<slice<short>>(), 2)),
            ("a slice converted to an array", () => arr().Slice(0, 4).Convert(reflect.TypeOf(go.ж<go.ж<array<short>>>.NilBoxOfDims(4L)).Elem())
                .Interface()._<ж<array<short>>>(4).at<short>(2)),
        ];
    }

    // Each pair of ways on a variable of its own: an answer could depend on what was asked before.
    private static void EachPair<S>(string what, Func<(ж<S>, Func<ж<short>>)> make)
    {
        List<string> apart = [];
        int ways = Ways(make().Item1, null!).Length;

        for (int i = 0; i < ways; i++)
        {
            for (int j = 0; j < ways; j++)
            {
                void ask(string question, Func<ж<short>, ж<short>, bool> holds)
                {
                    (ж<S> x, Func<ж<short>> direct) = make();
                    (string, Func<ж<short>>)[] all = Ways(x, direct);

                    if (!holds(all[i].Item2(), all[j].Item2()))
                        apart.Add($"{question}: {all[i].Item1}, {all[j].Item1}");
                }

                ask("==", (p, q) => p == q);
                ask("unsafe.Pointer ==", (p, q) => P(p) == P(q));
                ask("hash", (p, q) => P(p).GetHashCode() == P(q).GetHashCode());
                ask("number", (p, q) => N(P(p)) == N(P(q)));
                ask("store", (p, q) => { p.Value = 7; return q.Value == 7; });
            }
        }

        Assert.AreEqual(25, ways);
        Assert.AreEqual("", string.Join("\n", apart), what);
    }

    private static (ж<Plain<long>>, Func<ж<short>>) NewPlain()
    {
        ж<Plain<long>> x = new StandardBox<Plain<long>>(new Plain<long>());
        return (x, () => x.of((FieldRefFunc<Plain<long>, array<short>>)Plain<long>.ᏑArr).at<short>(2));
    }

    private static (ж<Mixed<long>>, Func<ж<short>>) NewMixed()
    {
        ж<Mixed<long>> x = new StandardBox<Mixed<long>>(new Mixed<long>());
        return (x, () => x.of((FieldRefFunc<Mixed<long>, array<short>>)Mixed<long>.ᏑArr).at<short>(2));
    }

    [TestMethod]
    public void EachWayGivesOnePointerWithoutReferences() => EachPair("no reference", NewPlain);

    [TestMethod]
    public void EachWayGivesOnePointerWithReferences() => EachPair("a string", NewMixed);

    // struct{ A T; Arr [4]string }, whose array holds references: no memory has Go's layout, and so each number is a place.
    private struct Words<T>
    {
        public T A;
        [GoArrayDims(4)] public array<@string> Arr;

        public Words() => Arr = new array<@string>(4);

        internal static ref array<@string> ᏑArr(ref Words<T> p) => ref p.Arr;
    }

    [TestMethod]
    public void AnArrayWithReferencesCountsFromTheStruct()
    {
        ж<Words<long>> x = new StandardBox<Words<long>>(new Words<long>());
        ж<array<@string>> array = x.of((FieldRefFunc<Words<long>, array<@string>>)Words<long>.ᏑArr);

        for (int i = 0; i < 4; i++)
        {
            ж<@string> element = array.at<@string>(i);

            Assert.AreEqual((nuint)(8 + 16 * i), N(P(element)) - N(P(x)), $"element {i}");
            Assert.IsTrue(P(element) == @unsafe.Add(P(x), 8 + 16 * i), $"element {i}, moved from the struct");
            Assert.AreEqual(element, @unsafe.Pointer.To<@string>(At((uintptr)P(x) + (uintptr)(nuint)(8 + 16 * i))), $"element {i}, from the number");
        }
    }

    // THE EXCEPTION, held as it is: not as in Go for any of the 25 ways. docs/KnownIssues.md names it. Who cures it turns these.
    [TestMethod]
    public void WithoutReferencesTheNumberIsTheAddressOfTheArraysOwnStorage() =>
        EachNumberIsAnAddress(NewPlain, x => x.of((FieldRefFunc<Plain<long>, array<short>>)Plain<long>.ᏑArr));

    // The array is what counts: a reference beside it in the struct changes nothing for its numbers.
    [TestMethod]
    public void AReferenceBesideTheArrayLeavesItsNumbersAddresses() =>
        EachNumberIsAnAddress(NewMixed, x => x.of((FieldRefFunc<Mixed<long>, array<short>>)Mixed<long>.ᏑArr));

    private static void EachNumberIsAnAddress<S>(Func<(ж<S>, Func<ж<short>>)> make, Func<ж<S>, ж<array<short>>> arrayOf)
    {
        for (int i = 0; i < 25; i++)
        {
            (ж<S> x, Func<ж<short>> direct) = make();
            (string name, Func<ж<short>> way) = Ways(x, direct)[i];
            ж<array<short>> array = arrayOf(x);
            ж<short> element = way();

            Assert.AreNotEqual((nuint)Offset, N(P(element)) - N(P(x)), name + ": in Go it is the offset");
            Assert.AreEqual((nuint)4, N(P(element)) - N(P(array)), name + ": it counts from the array");
            Assert.IsFalse(ManagedPointerTokens.IsTaggedToken(N(P(element))), name + ": an address, and no place");
            Assert.IsTrue(P(element) == @unsafe.Add(P(x), Offset), name + ": the pointer moved from the struct is the same");
        }
    }

    // The nil pointer has no number to look at: it is equal to itself and to no place, from either side and as a key.
    [TestMethod]
    public void TheNilPointerIsEqualToItselfAlone()
    {
        @unsafe.Pointer none = new(nil), zero = At((uintptr)0);

        foreach (@unsafe.Pointer some in new[] { P(NewPlain().Item2()), P(NewMixed().Item2()), P(NewMixed().Item1), At((uintptr)4096) })
        {
            Assert.IsFalse(none == some);
            Assert.IsFalse(some == none);
            Assert.IsFalse(zero == some);
            Assert.IsFalse(some == zero);
            Assert.AreNotEqual(none, some);
        }

        Assert.IsTrue(none == zero);
        Assert.IsTrue(zero == none);
        Assert.AreEqual(none, zero);
        Assert.AreEqual(none.GetHashCode(), zero.GetHashCode());
    }
}

// FieldPlacesTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Reflection;
using System.Runtime.CompilerServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The number of a number field beside a reference, <c>uintptr(unsafe.Pointer(&amp;t.n))</c>: its place in the variable
/// (FieldPlaces.cs), and the field's own address where the number is handed to the kernel or to C.
/// </summary>
/// <remarks>
/// The number was the address of the moment, and the variable's was its order token: the distance of the two was nonsense, a map
/// keyed on it lost its entries, and the kernel waited on a futex word the collector had moved. The converted forms are the
/// FieldNumberPlaces and FieldNumberSyscalls behavioral rows.
/// </remarks>
[TestClass]
public unsafe class FieldPlacesTests
{
    private struct state
    {
        internal @string name;
        internal uint seq;
        internal uint after;
        internal ulong big;

        internal static ref uint Ꮡseq(ref state instance) => ref instance.seq;
        internal static ref uint Ꮡafter(ref state instance) => ref instance.after;
        internal static ref ulong Ꮡbig(ref state instance) => ref instance.big;
    }

    // A number first, and nothing beside it that keeps the variable from crossing as a copy.
    private struct leading
    {
        internal uint seq;
        internal uint after;
        internal ж<uint> next;

        internal static ref uint Ꮡseq(ref leading instance) => ref instance.seq;
    }

    private static nuint NumberOf<T>(ж<T> pointer) => ((uintptr)pointer).Value;

    private static nuint AddressOf(ж<uint> field) => (nuint)Unsafe.AsPointer(ref field.Value);

    private static void Compact()
    {
        for (int i = 0; i < 4; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    // A program compares field pointers and keys maps with them far more often than it makes a number of one, and every `&s[i].f`
    // is a new pointer: what only a number needs to know is not worked out for a compare or a hash. It was, and comparing two
    // such pointers took a sixth more time, using one as a map key a tenth to a sixth more.
    [TestMethod]
    public void ACompareDoesNotAskForTheFieldsPlace()
    {
        slice<state> variables = new state[] { new() { name = "a", seq = 1 }, new() { name = "b", seq = 2 } };
        ж<uint> first = Ꮡ(variables, 0).of<uint>(state.Ꮡseq), second = Ꮡ(variables, 1).of<uint>(state.Ꮡseq);

        Assert.IsTrue(first != second && first == Ꮡ(variables, 0).of<uint>(state.Ꮡseq));
        Assert.AreEqual(first.GetHashCode(), Ꮡ(variables, 0).of<uint>(state.Ꮡseq).GetHashCode());
        Assert.IsFalse(PlaceIsKnown(first) || PlaceIsKnown(second), "a compare worked out whether the field's number is its place");

        // The number is still the place, before and after a compare, and a pointer that has it still compares.
        nuint number = NumberOf(first);
        Assert.IsTrue(PlaceIsKnown(first), "the test reads another fact");
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken(number), "the field's number is no place");
        Assert.AreEqual(number, NumberOf(Ꮡ(variables, 0).of<uint>(state.Ꮡseq)));
        Assert.IsTrue(first != second && first == Ꮡ(variables, 0).of<uint>(state.Ꮡseq));
        GC.KeepAlive(first);

        static bool PlaceIsKnown(ж<uint> field)
        {
            const BindingFlags Hidden = BindingFlags.Instance | BindingFlags.Static | BindingFlags.NonPublic;
            byte facts = (byte)typeof(ж<uint>).GetField("m_identityFacts", Hidden)!.GetValue(field)!;

            return (facts & (byte)typeof(FieldRefBox).GetField("FactHeldField", Hidden)!.GetRawConstantValue()!) != 0;
        }
    }

    // Garbage between the objects, so that a compacting collection has somewhere to move them.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static List<ж<state>> Variables(int count, bool elements)
    {
        List<ж<state>> variables = [];

        for (int i = 0; i < count; i++)
        {
            _ = new byte[200 + i % 7 * 40];
            state value = new() { name = "s" + i, seq = (uint)i, after = 77 };
            variables.Add(elements ? Ꮡ((slice<state>)new[] { default, value }, 1) : new StandardBox<state>(value));
        }

        return variables;
    }

    private static int Moved(List<nuint> before, List<nuint> after, Predicate<int> which)
    {
        int moved = 0;

        for (int i = 0; i < before.Count; i++)
        {
            if (which(i) && before[i] != after[i])
                moved++;
        }

        return moved;
    }

    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void TheNumbersOfTheFieldsAreGosOffsetsApartAndStay(bool elements)
    {
        List<ж<state>> variables = Variables(100, elements);
        List<nuint> numbers = variables.ConvertAll(v => NumberOf(v.of(state.Ꮡseq)));
        List<nuint> places = variables.ConvertAll(v => AddressOf(v.of(state.Ꮡseq)));

        for (int i = 0; i < variables.Count; i++)
        {
            ж<state> t = variables[i];
            Assert.AreEqual((nuint)16, numbers[i] - NumberOf(t), "seq from the variable");
            Assert.AreEqual((nuint)4, NumberOf(t.of(state.Ꮡafter)) - numbers[i], "after from seq");
            Assert.AreEqual((nuint)24, NumberOf(t.of(state.Ꮡbig)) - NumberOf(t), "big from the variable");
        }

        Compact();
        Assert.AreNotEqual(0, Moved(places, variables.ConvertAll(v => AddressOf(v.of(state.Ꮡseq))), _ => true), "no variable moved: the test shows nothing");
        CollectionAssert.AreEqual(numbers, variables.ConvertAll(v => NumberOf(v.of(state.Ꮡseq))));

        for (int i = 0; i < variables.Count; i++)
        {
            ((ж<uint>)new uintptr(numbers[i])).Value = 1000u + (uint)i;
            ((ж<uint>)new uintptr(numbers[i] + 4)).Value = 2000u + (uint)i;

            Assert.AreEqual(1000u + (uint)i, variables[i].Value.seq, "a store through the number");
            Assert.AreEqual(2000u + (uint)i, variables[i].Value.after, "a store through the number, moved to the next field");
        }
    }

    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void ANumberHandedToTheKernelIsTheFieldHeldStill(bool elements)
    {
        List<ж<state>> variables = Variables(200, elements);
        List<object> holds = [];
        List<nuint> given = [];

        // Every second one is handed over: the others are the control.
        for (int i = 0; i < variables.Count; i++)
        {
            ж<uint> field = variables[i].of(state.Ꮡseq);

            if (i % 2 != 0)
            {
                given.Add(AddressOf(field));
                continue;
            }

            Span<nuint> args = [7, NumberOf(field), NumberOf(field) + 4, 0];
            object? hold = FieldPlaces.HoldArguments(args);

            Assert.IsNotNull(hold);
            Assert.AreEqual((nuint)7, args[0]);
            Assert.AreEqual(AddressOf(field), args[1], "the field's own memory");
            Assert.AreEqual(AddressOf(field) + 4, args[2], "a number moved to the next field");
            Assert.AreEqual((nuint)0, args[3]);
            holds.Add(hold);
            given.Add(args[1]);
        }

        Compact();
        List<nuint> now = variables.ConvertAll(v => AddressOf(v.of(state.Ꮡseq)));

        Assert.AreEqual(0, Moved(given, now, i => i % 2 == 0), "a held field moved");
        Assert.AreNotEqual(0, Moved(given, now, i => i % 2 != 0), "no variable moved: the test shows nothing");
        GC.KeepAlive(holds);
    }

    [TestMethod]
    public void AVariableCrossesAsACopyAndItsFirstFieldAsItself()
    {
        ж<leading> t = new StandardBox<leading>(new leading { seq = 5 });
        ж<uint> first = t.of(leading.Ꮡseq);

        nuint whole = NumberOf(t);
        Assert.IsNull(FieldPlaces.HoldForCall(whole, out _), "the variable");

        nuint field = NumberOf(first);
        Assert.AreEqual(whole, field, "Go gives the two one address");

        for (int i = 0; i < 8; i++) // the conversion of the variable is forgotten
            _ = NumberOf(new StandardBox<leading>(new leading()));

        field = NumberOf(first);
        Assert.IsNotNull(FieldPlaces.HoldForCall(field, out nuint address), "the field");
        Assert.AreEqual(AddressOf(first), address);

        _ = NumberOf(t);
        Assert.IsNull(FieldPlaces.HoldForCall(field, out _), "both were converted: the copy holds the field too");
    }

    [TestMethod]
    public void AVariableThatCannotCrossAsACopyHandsOverTheField()
    {
        ж<state> t = new StandardBox<state>(new state { name = "s", seq = 5 });
        ж<uint> field = t.of(state.Ꮡseq);
        nuint number = NumberOf(field);

        for (int i = 0; i < 20; i++)
            _ = NumberOf(new StandardBox<leading>(new leading()));

        Assert.IsNotNull(FieldPlaces.HoldForCall(number, out nuint address), "a number the program kept");
        Assert.AreEqual(AddressOf(field), address);
        Assert.IsNull(FieldPlaces.HoldForCall(NumberOf(t), out _), "a string has no address");
        Assert.IsNull(FieldPlaces.HoldForCall(12345, out _), "an integer");
    }

    [TestMethod]
    public void ASliceAndAMovedPointerOverTheFieldKeepItsPlace()
    {
        ж<state> t = new StandardBox<state>(new state { name = "s", seq = 0x04030201 });
        nuint start = NumberOf(t);
        slice<byte> bytes = @unsafe.Slice(t.of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);

        Assert.AreEqual((nuint)18, NumberOf(Ꮡ(bytes, 2)) - start);
        Assert.AreEqual((nuint)24, ((uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t.of(state.Ꮡseq)), 8)).Value - start);
        Assert.IsNotNull(FieldPlaces.HoldForCall(NumberOf(Ꮡ(bytes, 2)), out nuint address));
        Assert.AreEqual(3, *(byte*)address);
        Assert.AreEqual((nuint)(void*)Ꮡ(bytes, 2), address, "the native form is the memory's address");
    }

    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void APinnerHoldsAVariableThatHoldsReferencesStill(bool elements)
    {
        List<ж<state>> variables = Variables(200, elements);
        List<object> pinned = [];

        for (int i = 0; i < variables.Count; i += 2)
        {
            pinned.Add(((INilPointer)variables[i]).ReferentObject);
            GoPinTable.Pin(pinned[^1]);
        }

        try
        {
            List<nuint> before = variables.ConvertAll(v => AddressOf(v.of(state.Ꮡseq)));
            Compact();
            List<nuint> after = variables.ConvertAll(v => AddressOf(v.of(state.Ꮡseq)));

            Assert.AreEqual(0, Moved(before, after, i => i % 2 == 0), "a pinned variable moved");
            Assert.AreNotEqual(0, Moved(before, after, i => i % 2 != 0), "no variable moved: the test shows nothing");
        }
        finally
        {
            pinned.ForEach(referent => GoPinTable.Unpin(referent));
        }
    }
}

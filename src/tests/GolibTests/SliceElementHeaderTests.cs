// SliceElementHeaderTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// What github.com/modern-go/reflect2, as published, does with a slice through its header: it computes element i's
/// address as <c>Data + i*size</c> (UnsafeGetIndex), hands that address to an interface header, to
/// <c>*(*unsafe.Pointer)(p)</c> or to reflect.NewAt, and packs the address of a header struct (MakeSlice) or of a
/// variable holding a map's word (MakeMap) under the pointer type it stands for.
/// </summary>
/// <remarks>
/// Criteria: a stepped pointer names the element it was stepped to, never the element it started from, whether the
/// element holds a reference (a token) or not (an address), and where the element is itself an array, whose elements
/// go2cs does not store one after another; a step past the slice's end is refused by name; a defined slice type's
/// header is that variable's; a header struct and a map-word variable pack as the slice and the map they name. The row
/// ReflectSliceLinknamePull drives the converted code end to end.
/// </remarks>
[TestClass]
public class SliceElementHeaderTests
{
    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    public struct SliceHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;
    }

    // `type tags []string`, in the shape go2cs-gen writes: no generator runs in this project.
    [GoType("[]string")]
    private readonly struct Tags(slice<@string> value)
    {
        private readonly slice<@string> m_value = value;

        public slice<@string> Value => m_value;
    }

    [ClassInitialize]
    public static void RegisterHeaders(TestContext _) => go.golib.SliceHeaderViewRegistrations.Register<SliceHeader>();

    private const int StringSize = 16;

    private static readonly int s_intSize = IntPtr.Size;

    private static @unsafe.Pointer TypeWord(object value)
    {
        heap((object?)value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value.rtype;
    }

    private static object? Pack(@unsafe.Pointer rtype, @unsafe.Pointer data)
    {
        heap((object?)null, out ж<object?> box);
        HeaderStore.Store(box.Reinterpret<object?, Eface>(), new Eface { rtype = rtype, data = data });
        return box.ValueSlot;
    }

    // Data + i*size, as UnsafeGetIndex computes it.
    private static @unsafe.Pointer Index<T>(slice<T> s, int index, int size) =>
        @unsafe.Add(@unsafe.Pointer.FromBoxObject(Ꮡ(s, 0)), (uintptr)(nuint)(index * size));

    private static slice<@string> Texts() => new(new @string[] { "a", "b", "c" });

    private static slice<array<nint>> Arrays() => new(new[] { array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6]) });

    [TestMethod]
    public void AnElementsAddressUnderItsPointerTypeIsThatElement()
    {
        slice<@string> texts = Texts();
        ж<@string> text = (ж<@string>)Pack(TypeWord(Ꮡ(texts, 0)), Index(texts, 1, StringSize))!;
        text.Value = "B";
        CollectionAssert.AreEqual(new[] { "a", "B", "c" }, texts.ToArray().Select(s => s.ToString()).ToArray(), "a token stepped");

        slice<nint> ints = new(new nint[] { 1, 2, 3 });
        ж<nint> number = (ж<nint>)Pack(TypeWord(Ꮡ(ints, 0)), Index(ints, 2, s_intSize))!;
        number.Value = 30;
        CollectionAssert.AreEqual(new nint[] { 1, 2, 30 }, ints.ToArray(), "an address stepped");
    }

    [TestMethod]
    public void AnElementsAddressUnderItsOwnTypeIsACopyOfThatElement()
    {
        slice<@string> texts = Texts();
        Assert.AreEqual((@string)"c", Pack(TypeWord((@string)""), Index(texts, 2, StringSize)));

        slice<nint> ints = new(new nint[] { 1, 2, 3 });
        Assert.AreEqual((nint)2, Pack(TypeWord((nint)0), Index(ints, 1, s_intSize)));
    }

    [TestMethod]
    public void AStepPastTheSliceIsRefusedByName()
    {
        PanicException refusal = Assert.ThrowsException<PanicException>(() => Pack(TypeWord((@string)""), Index(Texts(), 5, StringSize)));
        StringAssert.Contains(refusal.Message, "its Data word points inside a Go value, at no string this runtime can reach");
    }

    [TestMethod]
    public void AStepBetweenArrayElementsReachesTheSibling()
    {
        slice<array<nint>> arrays = Arrays();
        int size = 2 * s_intSize;
        @unsafe.Pointer last = Index(arrays, 2, size);

        Assert.AreEqual((nint)5, @unsafe.Pointer.To<array<nint>>(last).Value[0]);
        Assert.AreEqual((nint)1, @unsafe.Pointer.To<array<nint>>(@unsafe.Add(last, (uintptr)(nuint)(nint)(-2 * size))).Value[0], "back");

        ж<nint> inside = @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromBoxObject(Ꮡ(arrays, 0)), (uintptr)(nuint)(size + s_intSize)));
        Assert.AreEqual((nint)4, inside.Value, "a step into the sibling");
        inside.Value = 40;
        Assert.AreEqual((nint)40, arrays[1][1]);

        ((ж<array<nint>>)Pack(TypeWord(Ꮡ(arrays, 0)), Index(arrays, 1, size))!).Value[0] = 30;
        Assert.AreEqual((nint)30, arrays[1][0], "through an interface header");
    }

    [TestMethod]
    public void AStepInsideAnArrayElementReachesItsFields()
    {
        slice<array<@string>> texts = new(new[] { array<@string>(["a", "b"]), array<@string>(["c", "d"]) });

        for (int i = 0; i < 2; i++)
        {
            @unsafe.Pointer element = Index(texts, i, 2 * StringSize);
            @unsafe.Pointer.To<@string>(@unsafe.Add(element, (uintptr)(nuint)0)).Value = $"x{i}";
            @unsafe.Pointer.To<@string>(@unsafe.Add(element, (uintptr)(nuint)StringSize)).Value = $"y{i}";
            Assert.AreEqual((@string)$"x{i}", texts[i][0]);
            Assert.AreEqual((@string)$"y{i}", texts[i][1]);
        }

        // The same place by either route: &texts[1] plus one string, and &texts[1][1].
        Assert.IsTrue(@unsafe.Add(Index(texts, 1, 2 * StringSize), (uintptr)(nuint)StringSize) == @unsafe.Pointer.FromPinnedBox(Ꮡ(texts[1], 1)));
    }

    [TestMethod]
    public void NewAtReachesTheElementAPointerWasSteppedTo()
    {
        slice<@string> texts = Texts();
        reflect.NewAt(reflect.TypeOf((@string)""), Index(texts, 2, StringSize)).Elem().SetString("C");
        Assert.AreEqual((@string)"C", texts[2]);

        slice<nint> ints = new(new nint[] { 1, 2, 3 });
        reflect.NewAt(reflect.TypeOf((nint)0), Index(ints, 1, s_intSize)).Elem().SetInt(22);
        CollectionAssert.AreEqual(new nint[] { 1, 22, 3 }, ints.ToArray());
    }

    [TestMethod]
    public void AnElementsPointerWordIsRead()
    {
        heap((nint)1, out ж<nint> one);
        heap((nint)3, out ж<nint> three);
        slice<ж<nint>> pointers = new(new[] { one, null!, three });

        @unsafe.Pointer Word(int index) => @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(Index(pointers, index, s_intSize)));

        Assert.AreSame(three, Word(2).RetainedSource);
        Assert.IsTrue(Word(1) == nil);
    }

    [TestMethod]
    public void ADefinedSlicesHeaderIsTheVariables()
    {
        heap(new Tags(Texts()), out ж<Tags> list);
        ж<SliceHeader> header = list.Reinterpret<Tags, SliceHeader>();

        Assert.AreEqual((nint)3, header.Value.Len);
        SliceHeader shorter = header.Value;
        shorter.Len = 1;
        HeaderStore.Store(header, shorter);
        Assert.AreEqual((nint)1, len(list.Value.Value));

        HeaderStore.Store(header, default(SliceHeader));
        Assert.IsTrue(list.Value.Value == nil);
    }

    [TestMethod]
    public void AHeaderStructPacksAsTheSliceItNames()
    {
        slice<@string> texts = Texts();
        heap(new SliceHeader { Data = @unsafe.Pointer.FromBoxObject(Ꮡ(texts, 0)), Len = 2, Cap = 3 }, out ж<SliceHeader> header);
        heap(texts, out ж<slice<@string>> variable);
        @unsafe.Pointer type = TypeWord(variable);

        ж<slice<@string>> made = (ж<slice<@string>>)Pack(type, @unsafe.Pointer.FromBoxObject(header))!;
        Assert.AreEqual((nint)2, len(made.Value));
        Assert.AreEqual((nint)3, cap(made.Value));
        made.Value[1] = "B";
        Assert.AreEqual((@string)"B", texts[1], "the elements are shared");

        ж<SliceHeader> view = variable.Reinterpret<slice<@string>, SliceHeader>();
        Assert.AreSame(variable, Pack(type, @unsafe.Pointer.FromBoxObject(view)), "a variable's header is the variable");
    }

    [TestMethod]
    public void AVariableHoldingAMapsWordPacksAsTheMap()
    {
        map<@string, nint> m = new();
        m["a"] = 1;
        heap(m, out ж<map<@string, nint>> variable);
        heap(@unsafe.Pointer.OfWordValue(m), out ж<@unsafe.Pointer> word);

        ж<map<@string, nint>> made = (ж<map<@string, nint>>)Pack(TypeWord(variable), @unsafe.Pointer.FromBoxObject(word))!;
        made.Value["b"] = 2;
        Assert.AreEqual((nint)2, m["b"], "one map");
    }

    [TestMethod]
    public void AStepInsideASteppedArrayElementReadsThatArray()
    {
        // The array value's own slot, which holds a reference, was read as its first element.
        slice<array<nint>> arrays = Arrays();
        @unsafe.Pointer second = Index(arrays, 1, 2 * s_intSize);

        Assert.AreEqual((nint)3, @unsafe.Pointer.To<nint>(second).Value, "the array's address is its first element's");
        Assert.AreEqual((nint)4, @unsafe.Pointer.To<nint>(@unsafe.Add(second, (uintptr)(nuint)s_intSize)).Value);
    }

    // `struct{ P *int }`, whose value is its one pointer.
    private struct One(ж<nint> p)
    {
        internal ж<nint> P = p;
    }

    [TestMethod]
    public void AOnePointerValueIsPackedFromAndReadAsItsPointer()
    {
        heap((nint)7, out ж<nint> seven);
        @unsafe.Pointer type = TypeWord(new One(null!));

        One packed = (One)Pack(type, @unsafe.Pointer.FromBoxObject(seven))!;
        Assert.AreSame(seven, packed.P, "eface{typ, unsafe.Pointer(p)}");
        Assert.IsNull(((One)Pack(type, nil)!).P);

        // `*(*unsafe.Pointer)(unsafe.Pointer(&word))` over a variable holding the value's Data word.
        heap((object?)new One(seven), out ж<object?> any);
        heap(any.Reinterpret<object?, Eface>().Value.data, out ж<@unsafe.Pointer> word);
        @unsafe.Pointer loaded = @unsafe.Pointer.LoadWord(word);
        Assert.AreEqual((nint)7, @unsafe.Pointer.To<nint>(loaded).Value);
    }
}

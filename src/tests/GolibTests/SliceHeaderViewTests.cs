// SliceHeaderViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A slice read as a slice header through the NUMBER conversion and through a CARRIED pointer, not only through the
/// direct <c>(*sliceHeader)(unsafe.Pointer(&amp;s))</c> form (the slice-header view seat, 2026-12-13, json-iterator's
/// reflect2). reflect2's UnsafeSliceType reads <c>(*sliceHeader)(obj)</c> where obj is a struct field's address
/// (<c>unsafe.Pointer(uintptr(p) + field.Offset())</c>) or an interface's data word, so three entrances reach the
/// header and none of them is the direct form:
/// <list type="bullet">
/// <item>a slice field at a non-zero offset: the token arithmetic arm of <see cref="ж{T}.FromNumber"/>;</item>
/// <item>a slice field at offset 0: the struct's own token, walked down to the field;</item>
/// <item>an interface's data word, or any pointer carrying the slice's box: <c>unsafe.Pointer.To</c>.</item>
/// </list>
/// Before the seat the first refused by the arithmetic name, the second dereferenced a managed pointer with no
/// address, and the third read the managed slice struct as native memory and refused its layout. The view is the one
/// box the direct form builds, <see cref="SliceHeaderBox{TDst}"/>, so every entrance reads the LIVE slice and a whole
/// header store commits into the field. Refusals kept: a field that is not a slice, a shape that is not a header, and a
/// header type no compilation registered (go2cs-gen registers each header-shaped struct a package reads fields of through
/// a pointer; this class registers its own, as that generated registration does).
/// </summary>
[TestClass]
public class SliceHeaderViewTests
{
    [ClassInitialize]
    public static void RegisterHeaders(TestContext _)
    {
        SliceHeaderViewRegistrations.Register<SliceHeader>();
        SliceHeaderViewRegistrations.Register<NumberHeader>();

        // Not a header's shape, so not registered: the refusal row below reads it.
        SliceHeaderViewRegistrations.Register<ThreeWords>();
    }

    // reflect2's sliceHeader: Data unsafe.Pointer; Len, Cap int.
    public struct SliceHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;
    }

    // reflect.SliceHeader: the NUMBER shape.
    public struct NumberHeader
    {
        public uintptr Data;
        public nint Len;
        public nint Cap;
    }

    // A header's shape that nothing registers.
    public struct UnregisteredHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;
    }

    // Three integers: the size of a header and not one.
    public struct ThreeWords
    {
        public nint a;
        public nint b;
        public nint c;
    }

    // The slice field first, so its address is the struct's own.
    public struct AtZero
    {
        public slice<@string> S;
        public nint N;
    }

    // The slice field second, so its address is token arithmetic.
    public struct AtEight
    {
        public nint N;
        public slice<nint> S;
    }

    // A reference-bearing struct whose first field is not a slice.
    public struct NotASlice
    {
        public @string Name;
        public slice<byte> S;
    }

    private static nuint tokenOf<T>(ж<T> box) => (nuint)(uintptr)box;

    private static ж<T> at<T>(nuint number) => (ж<T>)(uintptr)number;

    private static nuint goOffsetOf<T>(string field)
    {
        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(typeof(T));

        for (int i = 0; i < fields.Length; i++)
        {
            if (fields[i].Name == field)
                return (nuint)GoReflect.GoFieldOffsets(typeof(T))![i];
        }

        throw new InvalidOperationException(field);
    }

    // What the converter emits for `(*[2]unsafe.Pointer)(unsafe.Pointer(&i))`.
    private static ж<array<@unsafe.Pointer>> Words<T>(ж<T> variable) =>
        @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(variable));

    private static slice<nint> numbers(int length, int capacity)
    {
        slice<nint> s = make<slice<nint>>(length, capacity);

        for (int i = 0; i < length; i++)
            s[i] = 100 + i;

        return s;
    }

    [TestMethod]
    public void AFieldAtOffsetZeroReadsItsSlicesWords()
    {
        slice<@string> s = new(new @string[] { "a", "b", "c" });
        heap(new AtZero { S = s[..2], N = 7 }, out ж<AtZero> rec);

        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec));

        Assert.IsInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>), "the field's header is the header box");
        Assert.AreEqual((nint)2, header.Value.Len);
        Assert.AreEqual((nint)3, header.Value.Cap, "cap runs to the end of the backing");
        Assert.IsFalse(header.Value.Data.IsNull);
        Assert.IsInstanceOfType(header.Value.Data.RetainedSource, typeof(ж<@string>), "Data retains element 0's box");
        Assert.AreEqual("a", ((ж<@string>)header.Value.Data.RetainedSource!).Value.ToString());
    }

    [TestMethod]
    public void AFieldAtANonZeroOffsetReadsItsSlicesWords()
    {
        heap(new AtEight { N = 1, S = numbers(3, 5) }, out ж<AtEight> rec);
        nuint offset = goOffsetOf<AtEight>(nameof(AtEight.S));
        Assert.AreNotEqual((nuint)0, offset, "the premise: the slice is not the struct's first word");

        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec) + offset);

        Assert.IsInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>));
        Assert.AreEqual((nint)3, header.Value.Len);
        Assert.AreEqual((nint)5, header.Value.Cap);
        Assert.AreEqual((nint)100, ((ж<nint>)header.Value.Data.RetainedSource!).Value);
    }

    [TestMethod]
    public void TheViewFollowsTheLiveField()
    {
        heap(new AtEight { S = numbers(2, 2) }, out ж<AtEight> rec);
        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S)));

        Assert.AreEqual((nint)2, header.Value.Len);

        rec.ValueSlot.S = numbers(4, 8);

        Assert.AreEqual((nint)4, header.Value.Len, "the header reads the field as it is now");
        Assert.AreEqual((nint)8, header.Value.Cap);
    }

    [TestMethod]
    public void ANilSliceFieldReadsNilWords()
    {
        heap(new AtEight { N = 3 }, out ж<AtEight> rec);
        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S)));

        Assert.IsTrue(header.Value.Data.IsNull);
        Assert.AreEqual((nint)0, header.Value.Len);
        Assert.AreEqual((nint)0, header.Value.Cap);
    }

    [TestMethod]
    public void AnInterfacesDataWordReadsTheSlicesWords()
    {
        // reflect2's UnsafeSliceType over an `any` holding a slice: the data word names a box of the slice.
        heap((object?)numbers(3, 4), out ж<object?> x);
        @unsafe.Pointer data = Words(x).Value[1];

        ж<SliceHeader> header = @unsafe.Pointer.To<SliceHeader>(data);

        Assert.IsInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>));
        Assert.AreEqual((nint)3, header.Value.Len);
        Assert.AreEqual((nint)4, header.Value.Cap);
        Assert.AreEqual((nint)100, ((ж<nint>)header.Value.Data.RetainedSource!).Value, "Data is element 0");
    }

    [TestMethod]
    public void AStoreThroughAnInterfacesDataWordIsRefusedByName()
    {
        // The data word names a copy of the slice the interface holds (InterfaceHeaders.WordSourcesOf), so a commit there
        // would never reach the interface: Go's store would rewrite the slice the interface holds. Refused by name.
        heap((object?)numbers(3, 4), out ж<object?> x);
        ж<SliceHeader> header = @unsafe.Pointer.To<SliceHeader>(Words(x).Value[1]);

        SliceHeader h = header.Value;
        h.Len = 1;
        PanicException refusal = Assert.ThrowsException<PanicException>(() => HeaderStore.Store(header, h));

        StringAssert.Contains(refusal.Message, "over the data word of an interface holding a []int");
        StringAssert.Contains(refusal.Message, "the view is read only");
        Assert.AreEqual(3, (int)((slice<nint>)x.Value!).Length, "the interface still holds its slice");
        Assert.AreEqual((nint)3, header.Value.Len, "and the view still reads it");
    }

    [TestMethod]
    public void AnInterfaceVariableHoldingASliceIsNotAHeader()
    {
        // (*sliceHeader)(unsafe.Pointer(&vs)) with vs any: Go reads the interface's two words there, not a slice's
        // three, so the view is never minted over the interface variable (keyed on the box's pointee, not its value).
        heap((object?)numbers(3, 4), out ж<object?> x);

        object? header = null;
        PanicException? refusal = null;
        try
        {
            header = @unsafe.Pointer.To<SliceHeader>(@unsafe.Pointer.FromPinnedBox(x));
        }
        catch (PanicException ex)
        {
            refusal = ex;
        }

        Assert.IsNotInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>), "an interface variable is not a slice");
        Assert.IsNull(refusal, refusal?.Message);
        Assert.AreEqual(3, (int)((slice<nint>)x.Value!).Length, "the interface still holds its slice");
    }

    [TestMethod]
    public void ACarriedPointerToASliceVariableReadsItsWords()
    {
        ref slice<nint> s = ref heap(numbers(2, 6), out ж<slice<nint>> Ꮡs);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡs);

        ж<SliceHeader> header = @unsafe.Pointer.To<SliceHeader>(p);

        Assert.IsInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>));
        Assert.AreEqual((nint)2, header.Value.Len);
        Assert.AreEqual((nint)6, header.Value.Cap);

        s = numbers(5, 5);
        Assert.AreEqual((nint)5, header.Value.Len, "and follows the variable");
    }

    [TestMethod]
    public void AWholeHeaderStoreCommitsIntoTheField()
    {
        heap(new AtEight { S = numbers(4, 4) }, out ж<AtEight> rec);
        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S)));

        SliceHeader h = header.Value;
        h.Len = 1;
        HeaderStore.Store(header, h);

        Assert.AreEqual(1, (int)rec.Value.S.Length, "len(S) is the stored Len");
        Assert.AreEqual(4, (int)rec.Value.S.Capacity);
        Assert.AreEqual((nint)100, rec.Value.S[0], "over the same backing");
    }

    [TestMethod]
    public void TheNumberShapeReadsAFieldToo()
    {
        heap(new AtEight { S = numbers(2, 3) }, out ж<AtEight> rec);
        ж<NumberHeader> header = at<NumberHeader>(tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S)));

        Assert.IsInstanceOfType(header, typeof(SliceHeaderBox<NumberHeader>));
        Assert.AreEqual((nint)2, header.Value.Len);
        Assert.AreEqual((nint)3, header.Value.Cap);
        Assert.AreNotEqual((nuint)0, (nuint)header.Value.Data, "Data is element 0's registered address");
    }

    [TestMethod]
    public void TwoViewsOfOneFieldAreOnePointer()
    {
        heap(new AtEight { S = numbers(1, 1) }, out ж<AtEight> rec);
        nuint number = tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S));

        Assert.IsTrue(at<SliceHeader>(number) == at<SliceHeader>(number), "one address, one pointer");
    }

    [TestMethod]
    public void AFieldThatIsNotASliceIsNotAHeader()
    {
        heap(new NotASlice { Name = "n", S = new slice<byte>(new byte[2]) }, out ж<NotASlice> rec);

        ж<SliceHeader> header = at<SliceHeader>(tokenOf(rec));

        Assert.IsNotInstanceOfType(header, typeof(SliceHeaderBox<SliceHeader>), "a string field is not a slice");
        Assert.ThrowsException<PanicException>(() => _ = header.Value.Len);
    }

    [TestMethod]
    public void ThreeIntegersOverASliceFieldAreNotAHeader()
    {
        heap(new AtEight { S = numbers(1, 1) }, out ж<AtEight> rec);

        nuint number = tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S));

        // The arithmetic refusal stands: three integers are not a header, so no view answers the field.
        PanicException refusal = Assert.ThrowsException<PanicException>(() => _ = at<ThreeWords>(number));
        StringAssert.Contains(refusal.Message, "unsafe pointer arithmetic");
        Assert.IsFalse(SliceHeaderBox<ThreeWords>.Applies);
    }

    [TestMethod]
    public void AHeaderNoCompilationRegisteredKeepsTheRefusal()
    {
        heap(new AtEight { S = numbers(1, 1) }, out ж<AtEight> rec);

        nuint number = tokenOf(rec) + goOffsetOf<AtEight>(nameof(AtEight.S));

        // The view is compiled only for a registered header type (AOT size, ж.SliceHeaderBox.cs), so a header's shape
        // that nothing registered keeps the answer it had before the view.
        PanicException refusal = Assert.ThrowsException<PanicException>(() => _ = at<UnregisteredHeader>(number));
        StringAssert.Contains(refusal.Message, "unsafe pointer arithmetic");
        Assert.IsTrue(SliceHeaderBox<UnregisteredHeader>.Applies, "the shape is a header's; only the registration is missing");
    }
}

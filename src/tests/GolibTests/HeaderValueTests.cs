using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A slice or a string read out of a header the program built (ж.HeaderValueBox.cs): <c>*(*string)(unsafe.Pointer(&amp;h))</c>,
/// emitted as <c>Ꮡh.Reinterpret&lt;StringHeader, @string&gt;()</c>, or <c>unsafe.Pointer.To&lt;T&gt;</c> where the pointer
/// was carried. Before, a header whose Data is a number was read as golib's own struct: an empty string, or a number where
/// .NET expects a reference.
/// </summary>
[TestClass]
public class HeaderValueTests
{
    // reflect.SliceHeader and reflect.StringHeader.
    private struct NumberSlice(nuint data, nint len, nint cap)
    {
        public uintptr Data = (uintptr)data;
        public nint Len = len;
        public nint Cap = cap;
    }

    private struct NumberString(nuint data, nint len)
    {
        public uintptr Data = (uintptr)data;
        public nint Len = len;
    }

    // The same with an unsafe.Pointer.
    private struct PointerSlice(@unsafe.Pointer data, nint len, nint cap)
    {
        public @unsafe.Pointer data = data;
        public nint len = len;
        public nint cap = cap;
    }

    private struct PointerString(@unsafe.Pointer data, nint len)
    {
        public @unsafe.Pointer data = data;
        public nint len = len;
    }

    // gin's and fasthttp's struct{ string; Cap int }.
    private struct StringAndCap(@string s, nint cap)
    {
        public @string s = s;
        public nint Cap = cap;
    }

    private struct ThreeInts
    {
        public nint a;
        public nint b;
        public nint c;
    }

    private static ж<THeader> At<THeader>(THeader header)
    {
        heap(header, out ж<THeader> Ꮡheader);
        return Ꮡheader;
    }

    private static string Refusal(Action action) => Assert.ThrowsException<PanicException>(action).Message;

    [TestMethod]
    public void ANumberHeaderReadsAsItsStringAndItsSlice()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        ж<byte> first = Ꮡ(b, 1);
        nuint data = ((INilPointer)first).StableAddress();

        @string text = At(new NumberString(data, 4)).Reinterpret<NumberString, @string>().Value;
        slice<byte> bytes = At(new NumberSlice(data, 4, 6)).Reinterpret<NumberSlice, slice<byte>>().Value;

        Assert.AreEqual("ello", text.ToString());
        Assert.AreEqual(4, (int)len(bytes));
        Assert.AreEqual(6, (int)cap(bytes));

        bytes[0] = (byte)'E';
        Assert.AreEqual((byte)'E', b[1], "the slice shares the array");
        Assert.AreEqual("Ello", text.ToString(), "and so does the string, as in Go");
        GC.KeepAlive(first);
    }

    [TestMethod]
    public void APointerHeaderReadsAsItsStringAndItsSlice()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        Assert.AreEqual("ello", At(new PointerString(@unsafe.Pointer.FromBox(Ꮡ(b, 1)), 4)).Reinterpret<PointerString, @string>().Value.ToString());

        // An array of references has no address, and none is asked for.
        slice<@string> s = new(["a", "b", "c"]);
        slice<@string> tail = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(s, 1)), 1, 2)).Reinterpret<PointerSlice, slice<@string>>().Value;
        Assert.AreEqual(1, (int)len(tail));
        Assert.AreEqual(2, (int)cap(tail));
        tail[0] = "Z";
        tail = append(tail, (@string)"N");
        Assert.AreEqual("Z", s[1].ToString());
        Assert.AreEqual("N", s[2].ToString());
    }

    [TestMethod]
    public void AStringAndACapacityReadAsItsBytes()
    {
        @string s = new("hello"u8.ToArray());
        slice<byte> bytes = At(new StringAndCap(s, 5)).Reinterpret<StringAndCap, slice<byte>>().Value;
        Assert.AreEqual("hello", ((@string)bytes).ToString());
        Assert.AreEqual(5, (int)cap(bytes));
        Assert.IsTrue(At(new StringAndCap("", 0)).Reinterpret<StringAndCap, slice<byte>>().Value == nil);
        StringAssert.Contains(Refusal(() => _ = At(new StringAndCap(s, 9)).Reinterpret<StringAndCap, slice<byte>>().Value), "passes the end");
    }

    [TestMethod]
    public void ThePointerFollowsTheHeader()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        ж<PointerSlice> header = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(b, 0)), 2, 11));
        ж<slice<byte>> value = header.Reinterpret<PointerSlice, slice<byte>>();

        Assert.AreEqual(2, (int)len(value.Value));
        header.Value.len = 5;
        Assert.AreEqual("hello", ((@string)value.Value).ToString());
        Assert.IsTrue(value.Equals(header.Reinterpret<PointerSlice, slice<byte>>()), "two conversions of one pointer are equal");
    }

    [TestMethod]
    public void ACarriedPointerReadsTheHeaderToo()
    {
        slice<@string> s = new(["a", "b", "c"]);
        ж<PointerSlice> header = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(s, 0)), 3, 3));
        @unsafe.Pointer carried = @unsafe.Pointer.FromBox(header);
        Assert.AreEqual("c", @unsafe.Pointer.To<slice<@string>>(carried).Value[2].ToString());

        slice<byte> b = new("hello"u8.ToArray());
        ж<byte> first = Ꮡ(b, 0);
        ж<NumberString> text = At(new NumberString(((INilPointer)first).StableAddress(), 5));
        Assert.AreEqual("hello", @unsafe.Pointer.To<@string>(@unsafe.Pointer.FromBox(text)).Value.ToString());
        GC.KeepAlive(first);
    }

    [TestMethod]
    public void AHeaderViewReadBackIsTheVariable()
    {
        heap(new slice<byte>("hello"u8.ToArray()), out ж<slice<byte>> Ꮡb);
        Assert.AreSame(Ꮡb, Ꮡb.Reinterpret<slice<byte>, NumberSlice>().Reinterpret<NumberSlice, slice<byte>>());
        Assert.AreSame(Ꮡb, Ꮡb.Reinterpret<slice<byte>, PointerSlice>().Reinterpret<PointerSlice, slice<byte>>());

        heap((@string)"hello", out ж<@string> Ꮡs);
        Assert.AreSame(Ꮡs, Ꮡs.Reinterpret<@string, NumberString>().Reinterpret<NumberString, @string>());
    }

    [TestMethod]
    public void AnotherElementTypeReadsTheArraysMemory()
    {
        slice<int> v = new([1, 2, 258]);
        ж<int> first = Ꮡ(v, 0);
        nuint data = ((INilPointer)first).StableAddress();
        slice<byte> bytes = At(new NumberSlice(data, 12, 12)).Reinterpret<NumberSlice, slice<byte>>().Value;
        CollectionAssert.AreEqual(new byte[] { 1, 0, 0, 0, 2, 0, 0, 0, 2, 1, 0, 0 }, bytes.ToSpan().ToArray());
        bytes[0] = 9;
        Assert.AreEqual(9, v[0]);
        StringAssert.Contains(Refusal(() => _ = At(new NumberSlice(data, 13, 13)).Reinterpret<NumberSlice, slice<byte>>().Value), "passes the end");
        GC.KeepAlive(first);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint DataOf<E>(E[] elements)
    {
        heap(new slice<E>(elements), out ж<slice<E>> Ꮡsource);
        return Ꮡsource.Reinterpret<slice<E>, NumberSlice>().Value.Data.Value;
    }

    private static void Collect()
    {
        GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
        GC.WaitForPendingFinalizers();
    }

    [TestMethod]
    public void ANumberMovedInsideTheArrayOfAnotherHeaderNamesItsElement()
    {
        // `Data: h.Data + 6`, h the header of a slice nothing else keeps.
        ж<NumberSlice> header = At(new NumberSlice(DataOf("hello world"u8.ToArray()) + 6, 5, 5));
        ж<slice<byte>> bytes = header.Reinterpret<NumberSlice, slice<byte>>();
        Collect();
        Assert.AreEqual("world", ((@string)bytes.Value).ToString());

        header.Value.Len = 3;
        Collect();
        Assert.AreEqual("wor", ((@string)bytes.Value).ToString(), "the same number still names the same element");
        Assert.AreEqual("lo", At(new NumberString(DataOf("hello"u8.ToArray()) + 3, 2)).Reinterpret<NumberString, @string>().Value.ToString());

        // Between two elements: the array's memory.
        slice<byte> middle = At(new NumberSlice(DataOf(new int[] { 1, 2, 258 }) + 7, 5, 5)).Reinterpret<NumberSlice, slice<byte>>().Value;
        Collect();
        CollectionAssert.AreEqual(new byte[] { 0, 2, 1, 0, 0 }, middle.ToSpan().ToArray());
    }

    [TestMethod]
    public void ANumberNothingKeptIsRefusedByName()
    {
        nuint lost = DataOf("hello"u8.ToArray());

        for (int i = 0; i < 4; i++)
            DataOf("other"u8.ToArray());

        Collect();
        StringAssert.Contains(Refusal(() => _ = At(new NumberString(lost, 5)).Reinterpret<NumberString, @string>().Value), "nothing kept the pointer");
    }

    [TestMethod]
    public unsafe void NativeMemoryIsViewedByASliceAndCopiedByAString()
    {
        byte* memory = (byte*)NativeMemory.Alloc(4);

        try
        {
            "abcd"u8.CopyTo(new Span<byte>(memory, 4));
            slice<byte> bytes = At(new NumberSlice((nuint)memory, 4, 4)).Reinterpret<NumberSlice, slice<byte>>().Value;
            @string text = At(new NumberString((nuint)memory, 4)).Reinterpret<NumberString, @string>().Value;
            memory[0] = (byte)'z';
            Assert.AreEqual((byte)'z', bytes[0]);
            Assert.AreEqual("abcd", text.ToString());
        }
        finally
        {
            NativeMemory.Free(memory);
        }
    }

    [TestMethod]
    public void NilAndEmptyHeaders()
    {
        Assert.IsTrue(At(default(NumberSlice)).Reinterpret<NumberSlice, slice<byte>>().Value == nil);
        Assert.IsTrue(At(default(PointerSlice)).Reinterpret<PointerSlice, slice<@string>>().Value == nil);
        Assert.AreEqual("", At(default(NumberString)).Reinterpret<NumberString, @string>().Value.ToString());
        Assert.AreEqual("", At(default(PointerString)).Reinterpret<PointerString, @string>().Value.ToString());
    }

    [TestMethod]
    public void AHeaderThatNamesNothingIsRefusedByName()
    {
        slice<byte> b = new(new byte[4]);
        slice<@string> s = new(["a"]);
        @unsafe.Pointer data = @unsafe.Pointer.FromBox(Ꮡ(b, 0));

        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(data, 5, 4)).Reinterpret<PointerSlice, slice<byte>>().Value), "less than its length");
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(data, 5, 5)).Reinterpret<PointerSlice, slice<byte>>().Value), "passes the end");
        StringAssert.Contains(Refusal(() => _ = At(new PointerString(data, 5)).Reinterpret<PointerString, @string>().Value), "passes the end");
        StringAssert.Contains(Refusal(() => _ = At(new PointerString(data, -1)).Reinterpret<PointerString, @string>().Value), "its length is -1");
        StringAssert.Contains(Refusal(() => _ = At(new PointerString(null!, 1)).Reinterpret<PointerString, @string>().Value), "nil");
        StringAssert.Contains(Refusal(() => _ = At(new PointerString(data, 4)).Reinterpret<PointerString, slice<byte>>().Value), "no capacity");
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(s, 0)), 1, 1)).Reinterpret<PointerSlice, slice<byte>>().Value), "string");
    }

    [TestMethod]
    public void OtherStructsAreNotHeaders()
    {
        Assert.IsFalse(HeaderValues.Reads(typeof(ThreeInts), typeof(slice<byte>)));
        Assert.IsFalse(HeaderValues.Reads(typeof(PointerSlice), typeof(PointerSlice)));
        Assert.IsFalse(HeaderValues.Reads(typeof(@string), typeof(slice<byte>)));
        Assert.IsFalse(HeaderValues.Reads(typeof(slice<byte>), typeof(@string)));
        Assert.IsNull(HeaderValues.TryRead(typeof(slice<byte>), At(default(ThreeInts))));
    }
}

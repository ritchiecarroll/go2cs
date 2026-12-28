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

        // A capacity past the string's bytes is cut to them.
        bytes = At(new StringAndCap(s, 9)).Reinterpret<StringAndCap, slice<byte>>().Value;
        Assert.AreEqual("hello", ((@string)bytes).ToString());
        Assert.AreEqual(5, (int)cap(bytes));
    }

    // gjson.GetBytes gives the unescaped copy of a string the capacity of the escaped text. Go reads the elements and never
    // looks at that number. The slice gets the capacity its memory has, so an append past it leaves that memory alone.
    [TestMethod]
    public void ACapacityPastTheMemoryIsCutToIt()
    {
        slice<byte> b = new("hello"u8.ToArray());
        @unsafe.Pointer data = @unsafe.Pointer.FromBox(Ꮡ(b, 1));
        slice<byte> bytes = At(new PointerSlice(data, 3, 9)).Reinterpret<PointerSlice, slice<byte>>().Value;

        Assert.AreEqual("ell", ((@string)bytes).ToString());
        Assert.AreEqual(4, (int)cap(bytes));
        bytes[0] = (byte)'E';
        Assert.AreEqual((byte)'E', b[1], "the slice shares the array");
        _ = append(append(bytes, (byte)'x'), (byte)'y');
        Assert.AreEqual("hEllx", ((@string)b).ToString(), "the first append had room, the second has not");

        // Another element type: the array's memory, viewed in place.
        slice<int> numbers = new([1, 2, 258]);
        slice<byte> view = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(numbers, 1)), 4, 64)).Reinterpret<PointerSlice, slice<byte>>().Value;
        Assert.AreEqual(8, (int)cap(view));
        Assert.AreEqual((byte)2, view[0]);
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(numbers, 1)), 9, 64)).Reinterpret<PointerSlice, slice<byte>>().Value), "its length, 9, passes the end");

        Assert.IsTrue(At(new PointerSlice(null!, 0, 4)).Reinterpret<PointerSlice, slice<byte>>().Value == nil);
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(data, 5, 9)).Reinterpret<PointerSlice, slice<byte>>().Value), "its length, 5, passes the end");
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(data, 3, 2)).Reinterpret<PointerSlice, slice<byte>>().Value), "less than its length");
    }

    // An ordinary struct of a string and an int, `type Inner struct{ S string; K int }`, is not a header where the pointer is to
    // a string: it names the first field, and a store reaches the struct. json-iterator decodes a string field this way.
    [TestMethod]
    public void AStringAndAnIntReadAsAStringIsTheFirstField()
    {
        Assert.IsTrue(HeaderValues.Reads(typeof(StringAndCap), typeof(slice<byte>)));
        Assert.IsFalse(HeaderValues.Reads(typeof(StringAndCap), typeof(@string)));

        ж<StringAndCap> carried = At(new StringAndCap("a", 1));
        @unsafe.Pointer.To<@string>(@unsafe.Pointer.FromBox(carried)).Value = "b";
        Assert.AreEqual("b", carried.Value.s.ToString());

        ж<StringAndCap> direct = At(new StringAndCap("a", 1));
        direct.Reinterpret<StringAndCap, @string>().Value = "c";
        Assert.AreEqual("c", direct.Value.s.ToString());
        Assert.AreEqual(1, (int)direct.Value.Cap);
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
    public void ACarriedPointerFollowsTheHeaderToo()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        ж<PointerSlice> header = At(new PointerSlice(@unsafe.Pointer.FromBox(Ꮡ(b, 0)), 2, 11));
        ж<slice<byte>> value = @unsafe.Pointer.To<slice<byte>>(@unsafe.Pointer.FromBox(header));

        Assert.AreEqual("he", ((@string)value.Value).ToString());
        header.Value.len = 5;
        Assert.AreEqual("hello", ((@string)value.Value).ToString());
        header.Value.data = @unsafe.Pointer.FromBox(Ꮡ(b, 6));
        header.Value.cap = 5;
        Assert.AreEqual("world", ((@string)value.Value).ToString());
        Assert.IsTrue(value.Equals(header.Reinterpret<PointerSlice, slice<byte>>()), "carried or not, it is one pointer");

        // Converted back, it is the pointer to the header.
        Assert.IsTrue((uintptr)value == (uintptr)header);
        Assert.AreSame(header, value.Reinterpret<slice<byte>, PointerSlice>());
        Assert.AreSame(header, @unsafe.Pointer.To<PointerSlice>(@unsafe.Pointer.FromBox(value)));
        ж<NumberSlice> number = At(default(NumberSlice));
        Assert.AreSame(number, @unsafe.Pointer.To<NumberSlice>(@unsafe.Pointer.FromBox(number.Reinterpret<NumberSlice, slice<byte>>())));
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

    // `uintptr(unsafe.Pointer(&b[i]))`, the pointer dropped.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint NumberOf<E>(slice<E> source, int index) => ((uintptr)Ꮡ(source, index)).Value;

    [TestMethod]
    public void ANumberComputedFromAnAddressTheProgramTookNamesItsElement()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        slice<byte> bytes = At(new NumberSlice(NumberOf(b, 0) + 6, 3, 5)).Reinterpret<NumberSlice, slice<byte>>().Value;
        Collect();
        Assert.AreEqual("wor", ((@string)bytes).ToString());
        bytes[0] = (byte)'W';
        Assert.AreEqual("hello World", ((@string)b).ToString(), "the array itself, not a view of where it was");
        Assert.AreEqual("ld", ((@string)bytes[3..5]).ToString());

        // Backwards, past the end of no element, and between two.
        Assert.AreEqual("lo", At(new NumberString(NumberOf(b, 6) - 3, 2)).Reinterpret<NumberString, @string>().Value.ToString());
        Assert.AreEqual(0, (int)len(At(new NumberSlice(NumberOf(b, 0) + 11, 0, 0)).Reinterpret<NumberSlice, slice<byte>>().Value));
        slice<int> v = new([1, 2, 258]);
        slice<byte> middle = At(new NumberSlice(NumberOf(v, 0) + 7, 5, 5)).Reinterpret<NumberSlice, slice<byte>>().Value;
        Collect();
        CollectionAssert.AreEqual(new byte[] { 0, 2, 1, 0, 0 }, middle.ToSpan().ToArray());
        middle[1] = 3;
        Assert.AreEqual(259, v[2]);
        Assert.AreEqual(5, (int)cap(At(new NumberSlice(NumberOf(b, 0) + 6, 3, 6)).Reinterpret<NumberSlice, slice<byte>>().Value));
        StringAssert.Contains(Refusal(() => _ = At(new NumberSlice(NumberOf(b, 0) + 6, 6, 6)).Reinterpret<NumberSlice, slice<byte>>().Value), "passes the end");

        // As an unsafe.Pointer, and out of a struct variable.
        Assert.AreEqual("world", At(new PointerString(new @unsafe.Pointer((uintptr)(NumberOf(b, 0) + 6)), 5)).Reinterpret<PointerString, @string>().Value.ToString().ToLowerInvariant());
        ж<ThreeInts> variable = At(new ThreeInts { a = 1, b = 2, c = 3 });
        slice<nint> tail = At(new NumberSlice(((uintptr)variable).Value + 8, 2, 2)).Reinterpret<NumberSlice, slice<nint>>().Value;
        tail[0] = 5;
        Assert.AreEqual(5, variable.Value.b);
        Assert.AreEqual(3, tail[1]);
    }

    // The header is read after the array may have moved: the element, or a refusal, and never other memory.
    [TestMethod]
    public void AComputedNumberIsNeverReadWhereItsArrayWas()
    {
        int refused = 0;

        for (int i = 0; i < 60; i++)
        {
            byte[] made = new byte[32];
            Array.Fill(made, (byte)(i + 1));
            slice<byte> source = new(made);
            nuint number = NumberOf(source, 0) + 8;

            if (i % 3 == 0)
                Collect();

            try
            {
                slice<byte> read = At(new NumberSlice(number, 8, 8)).Reinterpret<NumberSlice, slice<byte>>().Value;
                Collect();
                read[0] = 200;
                Assert.AreEqual(200, made[8], "it is the array");
                Assert.AreEqual(i + 1, read[7]);
            }
            catch (PanicException panic)
            {
                StringAssert.Contains(panic.Message, "nothing kept the pointer");
                refused++;
            }

            GC.KeepAlive(made);
        }

        Assert.IsTrue(refused <= 20, $"refused {refused}, where only 20 were collected first");
    }

    [TestMethod]
    public void AComputedNumberWhoseArrayIsGoneIsRefusedByName()
    {
        nuint lost = numberOfNew();
        Collect();
        Collect(); // the first released the pin that kept the array
        StringAssert.Contains(Refusal(() => _ = At(new NumberString(lost + 1, 3)).Reinterpret<NumberString, @string>().Value), "nothing kept the pointer");
        StringAssert.Contains(Refusal(() => _ = At(new PointerSlice(new @unsafe.Pointer((uintptr)(lost + 2)), 1, 1)).Reinterpret<PointerSlice, slice<byte>>().Value), "nothing kept the pointer");

        [MethodImpl(MethodImplOptions.NoInlining)]
        static nuint numberOfNew() => NumberOf(new slice<byte>("hello"u8.ToArray()), 0);
    }

    // Older than the last 256 addresses taken, with a pointer that keeps the array where it is.
    [TestMethod]
    public void AComputedNumberIsFoundThroughALivePointer()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        ж<byte> first = Ꮡ(b, 0);
        nuint number = ((uintptr)first).Value + 6;

        for (int i = 0; i < 300; i++)
            NumberOf(new slice<byte>(new byte[8]), 0);

        Assert.AreEqual("world", At(new NumberString(number, 5)).Reinterpret<NumberString, @string>().Value.ToString());
        GC.KeepAlive(first);
    }

    [TestMethod]
    public void ANumberNothingKeptIsRefusedByName()
    {
        nuint lost = DataOf("hello"u8.ToArray());

        for (int i = 0; i < 4; i++)
            DataOf("other"u8.ToArray());

        Collect();
        Collect(); // the first released the pin that kept the array
        StringAssert.Contains(Refusal(() => _ = At(new NumberString(lost, 5)).Reinterpret<NumberString, @string>().Value), "nothing kept the pointer");
    }

    // The array's box left the four a goroutine holds, and the array is alive where it was.
    [TestMethod]
    public void AComputedNumberOfALiveArrayOutlivesTheHold()
    {
        byte[] big = "0123456789abcdef"u8.ToArray();
        ж<byte> first = Ꮡ(new slice<byte>(big), 0);
        nuint number = ((uintptr)first).Value + 8;
        DataOf(big);

        for (int i = 0; i < 5; i++)
            DataOf("other"u8.ToArray());

        Assert.AreEqual("89ab", At(new NumberString(number, 4)).Reinterpret<NumberString, @string>().Value.ToString());
        slice<byte> tail = At(new NumberSlice(number, 4, 8)).Reinterpret<NumberSlice, slice<byte>>().Value;
        tail[0] = (byte)'x';
        Assert.AreEqual((byte)'x', big[8]);
        GC.KeepAlive(first);
    }

    // `fmt.Printf("%p", p)` and `uintptr(unsafe.Pointer(&s[i].f))` remember the pointer's number. C memory stays where it
    // is when that pointer is collected, and a Go value may not.
    [TestMethod]
    public unsafe void NativeMemoryStaysNativeWhenAPointerToItIsCollected()
    {
        ThreeInts* memory = (ThreeInts*)NativeMemory.AllocZeroed(2, (nuint)sizeof(ThreeInts));

        try
        {
            memory[0].a = 'a';
            memory[1].c = 'c';
            registerRoot((nuint)memory);
            registerField((nuint)memory);
            Collect();
            Assert.IsNull(ManagedPointerTokens.Resolve((nuint)memory, out bool collected));
            Assert.IsFalse(collected);
            Assert.AreEqual("a", At(new NumberString((nuint)memory, 1)).Reinterpret<NumberString, @string>().Value.ToString());
            Assert.AreEqual("c", At(new NumberString((nuint)(&memory[1].c), 1)).Reinterpret<NumberString, @string>().Value.ToString());

            // Once a Go value has answered for a number, a pointer made from the bare number does not make it C memory's.
            const nuint number = 0x7654_3210;
            registerValue(number);
            Collect();
            registerRoot(number);
            Collect();
            Assert.IsNull(ManagedPointerTokens.Resolve(number, out collected));
            Assert.IsTrue(collected);
        }
        finally
        {
            NativeMemory.Free(memory);
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        static void registerRoot(nuint address) => ManagedPointerTokens.Register(address, new NativeBox<ThreeInts>(address));

        [MethodImpl(MethodImplOptions.NoInlining)]
        static void registerValue(nuint address) => ManagedPointerTokens.Register(address, At(new ThreeInts()));

        [MethodImpl(MethodImplOptions.NoInlining)]
        static void registerField(nuint address) =>
            _ = ((uintptr)new ElemRefBox<ThreeInts>(go.slice<ThreeInts>.OverNativeMemory(address, 2, 2), 1).of(static (ref ThreeInts x) => ref x.c)).Value;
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
    public unsafe void NativeMemoryAFieldPointerNamesStaysNative()
    {
        ThreeInts* memory = (ThreeInts*)NativeMemory.AllocZeroed(2, (nuint)sizeof(ThreeInts));

        try
        {
            memory[1].a = 'n';
            ж<ThreeInts> element = new ElemRefBox<ThreeInts>(go.slice<ThreeInts>.OverNativeMemory((nuint)memory, 2, 2), 0);
            ж<nint> field = element.of(static (ref ThreeInts x) => ref x.c);
            Assert.AreEqual((nuint)(&memory->c), ((uintptr)field).Value);
            Assert.IsFalse(PinnedRuns.InHeap((nuint)memory));

            slice<byte> bytes = At(new NumberSlice(((uintptr)field).Value + 8, 8, 8)).Reinterpret<NumberSlice, slice<byte>>().Value;
            Assert.AreEqual((byte)'n', bytes[0]);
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

    // struct{ data, len, cap uintptr }, and [3]uintptr{data, len, cap}.
    private struct ThreeWords(nuint data, nuint len, nuint cap)
    {
        public uintptr data = (uintptr)data;
        public uintptr len = (uintptr)len;
        public uintptr cap = (uintptr)cap;
    }

    [TestMethod]
    public void WordsReadAsTheHeaderTheyAre()
    {
        slice<byte> b = new("hello world"u8.ToArray());
        ж<byte> first = Ꮡ(b, 0);
        nuint data = ((uintptr)first).Value;

        Assert.AreEqual("hello", ((@string)At(new ThreeWords(data, 5, 11)).Reinterpret<ThreeWords, slice<byte>>().Value).ToString());

        ж<array<uintptr>> words = At(new array<uintptr>([(uintptr)data, (uintptr)5, (uintptr)11]));
        slice<byte> bytes = words.Reinterpret<array<uintptr>, slice<byte>>().Value;
        Assert.AreEqual("hello", ((@string)bytes).ToString());
        Assert.AreEqual(11, (int)cap(bytes));
        bytes[0] = (byte)'J';
        Assert.AreEqual((byte)'J', b[0]);
        ж<slice<byte>> carried = @unsafe.Pointer.To<slice<byte>>(@unsafe.Pointer.FromBox(words));
        words.Value[1] = (uintptr)3;
        Assert.AreEqual("Jel", ((@string)carried.Value).ToString());
        Assert.AreEqual("Jel", words.Reinterpret<array<uintptr>, @string>().Value.ToString());

        ж<array<uintptr>> two = At(new array<uintptr>([(uintptr)data, (uintptr)5]));
        Assert.AreEqual("Jello", two.Reinterpret<array<uintptr>, @string>().Value.ToString());
        StringAssert.Contains(Refusal(() => _ = two.Reinterpret<array<uintptr>, slice<byte>>().Value), "it has 2 words");
        GC.KeepAlive(first);
    }

    // Any other memory holds no slice and no string: reading it as one took its words for a .NET reference.
    [TestMethod]
    public unsafe void OtherMemoryReadAsASliceOrAStringIsRefusedByName()
    {
        const string Reason = "a managed reference where Go stores words";
        StringAssert.Contains(Refusal(() => _ = At(new ThreeInts { a = 1, b = 2, c = 3 }).Reinterpret<ThreeInts, slice<byte>>().Value), Reason);
        StringAssert.Contains(Refusal(() => _ = @unsafe.Pointer.To<@string>(@unsafe.Pointer.FromBox(At(new ThreeInts { a = 1, b = 2, c = 3 }))).Value), Reason);
        StringAssert.Contains(Refusal(() => _ = At(new array<byte>(24)).Reinterpret<array<byte>, @string>().Value), Reason);

        nint* memory = (nint*)NativeMemory.AllocZeroed(24);

        try
        {
            memory[0] = memory[1] = 1;
            StringAssert.Contains(Refusal(() => _ = ((ж<slice<byte>>)(uintptr)(nuint)memory).Value), Reason);
        }
        finally
        {
            NativeMemory.Free(memory);
        }
    }

    [TestMethod]
    public void OtherStructsAreNotHeaders()
    {
        Assert.IsFalse(HeaderValues.Reads(typeof(ThreeInts), typeof(slice<byte>)));
        Assert.IsFalse(HeaderValues.Reads(typeof(PointerSlice), typeof(PointerSlice)));
        Assert.IsFalse(HeaderValues.Reads(typeof(@string), typeof(slice<byte>)));
        Assert.IsFalse(HeaderValues.Reads(typeof(slice<byte>), typeof(@string)));
        Assert.IsNull(HeaderValueBox<slice<byte>>.TryMint(At(default(ThreeInts)), typeof(ThreeInts)));
    }
}

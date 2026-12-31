using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The WRITE direction of the slice and string header views: a header built field by field through
/// <c>(*unsafeheader.Slice)(unsafe.Pointer(&amp;alias))</c> reaches <c>alias</c>, as Go's does. internal/unsafeheader's
/// TestWriteThroughHeader (Go 1.26) is the consumer: Go passes it, and the converted host failed both subtests on
/// go2cs's own refusals (the slice header's detached-copy write, and no string header box at all).
/// </summary>
/// <remarks>
/// A store reaches the box through the generated header accessor's SETTER, which writes the field and then calls
/// <see cref="ж{T}.OnHeaderStore"/>; these arms do the same two steps by hand. After each store the box commits the
/// header's words into the source when they name a value Go could build, and holds them while they do not (limit L2).
/// A Data the box cannot resolve to the source's own element type, or to native memory, is refused by name (L3).
/// </remarks>
[TestClass]
public class HeaderWriteThroughTests
{
    // unsafeheader.Slice and runtime.slice: Data unsafe.Pointer; Len, Cap int.
    private struct SliceHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;
    }

    // reflect.SliceHeader: Data uintptr; Len, Cap int.
    private struct NumberHeader
    {
        public uintptr Data;
        public nint Len;
        public nint Cap;
    }

    // reflect.StringHeader's shape.
    private struct NumberStringHeader
    {
        public uintptr Data;
        public nint Len;
    }

    // unsafeheader.String and runtime.stringStruct: Data unsafe.Pointer; Len int.
    private struct StringHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;
    }

    private static slice<byte> Hello() => new slice<byte>("Hello, checkptr!"u8.ToArray())[..5];

    [TestMethod]
    public void ASliceHeaderStoredInGosOrderRebuildsTheSlice()
    {
        // TestWriteThroughHeader/Slice, statement for statement.
        slice<byte> s = Hello();
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);

        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0));
        hdr.OnHeaderStore();
        hdr.Value.Cap = cap(s);
        hdr.OnHeaderStore();
        hdr.Value.Len = len(s);
        hdr.OnHeaderStore();

        Assert.AreEqual(5, (int)len(alias), "len(alias) is the header's Len");
        Assert.AreEqual(16, (int)cap(alias), "cap(alias) is the header's Cap, as Go's TestWriteThroughHeader requires");
        CollectionAssert.AreEqual(s.ToArray(), alias.ToArray(), "bytes.Equal(alias, s)");

        Assert.IsTrue(Ꮡ(alias, 0).Equals(Ꮡ(s, 0)), "&alias[0] == &s[0]: the managed backing itself, not a native view of its pinned address");

        alias[0] = (byte)'J';
        Assert.AreEqual((byte)'J', s[0], "alias SHARES s's backing, as the header's Data names it");
    }

    [TestMethod]
    public void ANumberReadFromAHeaderThatIsGoneStillNamesItsBytesAtTheStore()
    {
        // `bh.Data = (*reflect.SliceHeader)(unsafe.Pointer(&in)).Data`: the source header is dead once its Data is read, and
        // the number is all that reaches the setter. A collection there must not lose the bytes.
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<NumberHeader> bh = Ꮡalias.Reinterpret<slice<byte>, NumberHeader>();

        uintptr data = ReadNumber("0123456789"u8.ToArray());
        Collect();
        bh.Value.Data = data;
        bh.OnHeaderStore();
        bh.Value.Len = 10;
        bh.OnHeaderStore();
        bh.Value.Cap = 10;
        bh.OnHeaderStore();

        CollectionAssert.AreEqual("0123456789"u8.ToArray(), alias.ToArray(), "Data, Len, Cap");
    }

    [TestMethod]
    public void AHeldHeaderKeepsTheBytesItsStoredNumberNames()
    {
        // Len, Data, Cap: the header is inconsistent until the last store, and holds its words until then.
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<NumberHeader> bh = Ꮡalias.Reinterpret<slice<byte>, NumberHeader>();

        bh.Value.Len = 10;
        bh.OnHeaderStore();
        bh.Value.Data = ReadNumber("0123456789"u8.ToArray());
        bh.OnHeaderStore();

        for (int i = 0; i < 8; i++)
            ReadNumber([(byte)i, 1, 2]);

        Collect();
        bh.Value.Cap = 10;
        bh.OnHeaderStore();

        CollectionAssert.AreEqual("0123456789"u8.ToArray(), alias.ToArray(), "Len, Data, Cap");
    }

    // A capacity past the memory: the variable shows the elements, with the capacity that is there, and the header keeps its
    // own number, which may belong to a Data that is stored after it.
    [TestMethod]
    public void ACapacityPastTheMemoryShowsTheElements()
    {
        slice<byte> five = new("hello"u8.ToArray());
        slice<byte> hundred = new(new byte[100]);
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(five, 0));
        hdr.OnHeaderStore();
        hdr.Value.Len = 5;
        hdr.OnHeaderStore();
        hdr.Value.Cap = 60;
        hdr.OnHeaderStore();

        CollectionAssert.AreEqual("hello"u8.ToArray(), alias.ToArray());
        Assert.AreEqual((nint)5, cap(alias));
        Assert.AreEqual((nint)60, hdr.Value.Cap, "the header's own word");

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(hundred, 0));
        hdr.OnHeaderStore();
        Assert.AreEqual((nint)60, cap(alias), "the Data stored last has room for it");
        Assert.AreEqual((nint)5, len(alias));
    }

    [TestMethod]
    public void AVariableAssignedUnderAHeldHeaderShowsItsOwnNumber()
    {
        ref slice<byte> alias = ref heap(new slice<byte>("abcdef"u8.ToArray()), out ж<slice<byte>> Ꮡalias);
        ж<NumberHeader> bh = Ꮡalias.Reinterpret<slice<byte>, NumberHeader>();
        uintptr own = bh.Value.Data;

        // Held: Cap runs past the one byte Data now names.
        bh.Value.Data = ReadNumber("x"u8.ToArray());
        bh.OnHeaderStore();
        Assert.AreNotEqual(own, bh.Value.Data, "the held word reads back");

        alias = alias[..3];
        Assert.AreEqual(own, bh.Value.Data, "a slice assignment overwrites the header");

        bh.Value.Len = 2;
        bh.OnHeaderStore();
        CollectionAssert.AreEqual("ab"u8.ToArray(), alias.ToArray());
    }

    private static byte[] Text(int i) => System.Text.Encoding.ASCII.GetBytes($"text {i}");

    // `bh.Data, bh.Len, bh.Cap = data, n, n` into a new slice.
    private static slice<byte> Store(uintptr data, nint n)
    {
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<NumberHeader> bh = Ꮡalias.Reinterpret<slice<byte>, NumberHeader>();
        bh.Value.Data = data;
        bh.OnHeaderStore();
        bh.Value.Len = n;
        bh.OnHeaderStore();
        bh.Value.Cap = n;
        bh.OnHeaderStore();
        return alias;
    }

    [TestMethod]
    public void CopiesThatCompleteDoNotPushOutANumberThatWaits()
    {
        uintptr data = ReadNumber(Text(0));

        for (int i = 1; i <= 8; i++)
            Assert.AreEqual($"text {i}", ((@string)Store(ReadNumber(Text(i)), 6)).ToString());

        Collect();
        Assert.AreEqual("text 0", ((@string)Store(data, 6)).ToString());
    }

    [TestMethod]
    public void ANumberWhoseBoxIsGoneIsRefusedByName()
    {
        // Five wait at once and four are held, so the first one's array may move.
        uintptr[] waiting = new uintptr[5];

        for (int i = 0; i < waiting.Length; i++)
            waiting[i] = ReadNumber(Text(i));

        Collect();

        PanicException refusal = Assert.ThrowsException<PanicException>(() => Store(waiting[0], 6));
        StringAssert.Contains(refusal.Message, "nothing kept the pointer it came from");

        for (int i = 1; i < waiting.Length; i++)
            Assert.AreEqual($"text {i}", ((@string)Store(waiting[i], 6)).ToString());

        // So is one whose goroutine ended, once its box is collected.
        uintptr ended = default;
        System.Threading.Thread thread = new(() =>
        {
            ended = ReadNumber(Text(5));
            GoroutineThreadState.ResetForReuse();
        });
        thread.Start();
        thread.Join();
        Collect();
        Assert.ThrowsException<PanicException>(() => Store(ended, 6));
    }

    [TestMethod]
    public void ANumberRefusedOnceIsRefusedAgain()
    {
        // The registry says that a number's box is gone once, and more arrays than the hold remembers are lost in between.
        uintptr data = LostNumber(0);
        LoseOthers(5);
        Collect();
        Assert.ThrowsException<PanicException>(() => Store(data, 6));

        for (int i = 0; i < 3; i++)
        {
            LoseOthers(200);
            Assert.ThrowsException<PanicException>(() => Store(data, 6), $"after {200 * (i + 1)} others");
        }

        // One the hold has forgotten by the time it is first stored: only the registry says it is gone.
        data = LostNumber(1);
        LoseOthers(300);
        Collect();
        Assert.ThrowsException<PanicException>(() => Store(data, 6), "first");
        Assert.ThrowsException<PanicException>(() => Store(data, 6), "again");
    }

    // In a frame of its own: an unoptimized caller keeps the array it handed over alive, and a live array in place answers.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static uintptr LostNumber(int i) => ReadNumber(Text(i));

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static void LoseOthers(int count)
    {
        for (int i = 0; i < count; i++)
            ReadNumber(Text(i));
    }

    [TestMethod]
    public void ANumberMovedInsideTheArrayOfAnotherHeaderNamesItsElement()
    {
        // `dst.Data = src.Data + 5`: the number itself was never a pointer's, and the array is found through src's.
        uintptr data = ReadNumber("text 0"u8.ToArray());
        Collect();
        slice<byte> tail = Store((uintptr)(data.Value + 5), 1);
        Collect();
        Assert.AreEqual("0", ((@string)tail).ToString());
        Assert.IsFalse(tail.IsNativeBacked, "it shares the array, and is not a view of an address");
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static uintptr ReadNumber(byte[] bytes)
    {
        ref slice<byte> source = ref heap(new slice<byte>(bytes), out ж<slice<byte>> Ꮡsource);
        return Ꮡsource.Reinterpret<slice<byte>, NumberHeader>().Value.Data;
    }

    private static void Collect()
    {
        for (int i = 0; i < 3; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }
    }

    [TestMethod]
    public void ANumberHeaderStoredDataFirstKeepsTheWordUntilTheSliceIsBuilt()
    {
        // The zero-copy string to []byte: `bh.Data = sh.Data; bh.Len = sh.Len; bh.Cap = sh.Len`. After the first store the
        // header says Len 0, Cap 0, so the slice committed then has no element; the stored word must still name the bytes.
        ref @string text = ref heap(new @string("Hello, checkptr!"u8.ToArray()), out ж<@string> Ꮡtext);
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<NumberStringHeader> sh = Ꮡtext.Reinterpret<@string, NumberStringHeader>();
        ж<NumberHeader> bh = Ꮡalias.Reinterpret<slice<byte>, NumberHeader>();

        bh.Value.Data = sh.Value.Data;
        bh.OnHeaderStore();
        Assert.AreEqual((nuint)sh.Value.Data, (nuint)bh.Value.Data, "the header keeps the word it was given");
        bh.Value.Len = sh.Value.Len;
        bh.OnHeaderStore();
        bh.Value.Cap = sh.Value.Len;
        bh.OnHeaderStore();

        CollectionAssert.AreEqual("Hello, checkptr!"u8.ToArray(), alias.ToArray());

        // A new value in the variable wins over the stored word, as an assignment overwrites Go's header.
        alias = Hello();
        Assert.AreEqual(5, (int)bh.Value.Len);
        Assert.AreEqual(16, (int)bh.Value.Cap);
        bh.Value.Len = 2;
        bh.OnHeaderStore();
        CollectionAssert.AreEqual("He"u8.ToArray(), alias.ToArray());
        GC.KeepAlive(sh);
    }

    [TestMethod]
    public void AnInconsistentHeaderReachesTheSourceOnlyOnceItIsConsistent()
    {
        // The runtime's addrRanges shape: the header names a nil array with a non-zero capacity in between. Go shows
        // those broken words; the box holds them (L2) and commits the first consistent state. Each store is followed by
        // OnHeaderStore, as the generated setter does.
        slice<byte> s = Hello();
        slice<byte> before = new slice<byte>(new byte[] { 1, 2, 3 });
        ref slice<byte> alias = ref heap(before, out ж<slice<byte>> Ꮡalias);

        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value.Data = default!;
        hdr.OnHeaderStore();
        hdr.Value.Cap = cap(s);
        hdr.OnHeaderStore();
        Assert.AreEqual(3, (int)len(alias), "a nil Data with Cap > 0 is not a slice Go can build; the source keeps its last consistent value");
        Assert.AreEqual(16, (int)hdr.Value.Cap, "the held header reads back its own words, as Go's does");

        hdr.Value.Len = len(s);
        hdr.OnHeaderStore();
        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0));
        hdr.OnHeaderStore();

        Assert.AreEqual(5, (int)len(alias));
        Assert.AreEqual(16, (int)cap(alias));
        CollectionAssert.AreEqual(s.ToArray(), alias.ToArray());
    }

    [TestMethod]
    public void TheReverseStoreOrderCommitsTheSameSlice()
    {
        // Len, Cap, then Data: the first two stores name a nil array with a non-zero length, held (L2); Data commits.
        slice<byte> s = Hello();
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value.Len = len(s);
        hdr.OnHeaderStore();
        hdr.Value.Cap = cap(s);
        hdr.OnHeaderStore();
        Assert.IsTrue(alias == nil, "a nil Data with Len 5 is held; the variable is still nil");

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0));
        hdr.OnHeaderStore();

        Assert.AreEqual(5, (int)len(alias));
        Assert.AreEqual(16, (int)cap(alias));
        Assert.IsTrue(Ꮡ(alias, 0).Equals(Ꮡ(s, 0)));
    }

    [TestMethod]
    public void AHeaderOverNativeMemoryIsTheSliceOverIt()
    {
        nint block = System.Runtime.InteropServices.Marshal.AllocHGlobal(8);

        try
        {
            System.Runtime.InteropServices.Marshal.Copy(new byte[] { 10, 20, 30, 40, 50, 60, 70, 80 }, 0, block, 8);

            ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
            ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

            hdr.Value.Data = (@unsafe.Pointer)(uintptr)(nuint)block;
            hdr.OnHeaderStore();
            hdr.Value.Cap = 8;
            hdr.OnHeaderStore();
            hdr.Value.Len = 4;
            hdr.OnHeaderStore();

            Assert.AreEqual(4, (int)len(alias));
            Assert.AreEqual(8, (int)cap(alias));
            CollectionAssert.AreEqual(new byte[] { 10, 20, 30, 40 }, alias.ToArray());

            alias[1] = 99;
            Assert.AreEqual((byte)99, System.Runtime.InteropServices.Marshal.ReadByte(block, 1), "the slice ALIASES the native memory");
        }
        finally
        {
            System.Runtime.InteropServices.Marshal.FreeHGlobal(block);
        }
    }

    [TestMethod]
    public void AZeroHeaderIsTheNilSlice()
    {
        ref slice<byte> alias = ref heap(new slice<byte>(new byte[] { 1, 2, 3 }), out ж<slice<byte>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value = default;
        hdr.OnHeaderStore();

        Assert.IsTrue(alias == nil, "a nil Data with Len and Cap 0 is Go's nil slice");
    }

    [TestMethod]
    public void AHeaderStoredWholeReachesTheSlice()
    {
        // `*(*sliceHeader)(unsafe.Pointer(&alias)) = o` (reflect2's UnsafeSliceType.UnsafeSet), as the converter emits it.
        slice<byte> s = Hello();
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);

        HeaderStore.Store(Ꮡalias.Reinterpret<slice<byte>, SliceHeader>(), new SliceHeader { Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), Len = 5, Cap = 16 });

        CollectionAssert.AreEqual(s.ToArray(), alias.ToArray());
        Assert.IsTrue(Ꮡ(alias, 0).Equals(Ꮡ(s, 0)), "alias shares s's backing");

        // On a pointer to an ordinary header variable the call is the plain store.
        ref SliceHeader plain = ref heap(default(SliceHeader), out ж<SliceHeader> Ꮡplain);
        HeaderStore.Store(Ꮡplain, new SliceHeader { Len = 3 });
        Assert.AreEqual(3, (int)plain.Len);
    }

    [TestMethod]
    public void AHeaderCopiedFromAnotherSlicesHeaderSharesItsBacking()
    {
        // The NUMBER shape, `*(*reflect.SliceHeader)(p) = *(*reflect.SliceHeader)(q)`: the number names q's backing only
        // through the box q's header minted it from, so Copy keeps that header alive until the commit has read it.
        slice<byte> s = Hello();
        ref slice<byte> source = ref heap(s, out ж<slice<byte>> Ꮡsource);
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);

        for (int i = 0; i < 20; i++)
        {
            alias = default;
            HeaderStore.Copy(Ꮡalias.Reinterpret<slice<byte>, NumberHeader>(), Ꮡsource.Reinterpret<slice<byte>, NumberHeader>());
            GC.Collect();

            CollectionAssert.AreEqual(s.ToArray(), alias.ToArray());
            Assert.IsTrue(Ꮡ(alias, 0).Equals(Ꮡ(source, 0)), "alias shares the source's managed backing, not a native view of its address");
        }
    }

    [TestMethod]
    public void AStringHeaderReadsTheStringsWords()
    {
        @string s = "Hello, checkptr!";
        ref @string src = ref heap(s, out ж<@string> Ꮡsrc);

        ж<StringHeader> hdr = Ꮡsrc.Reinterpret<@string, StringHeader>();

        Assert.IsFalse(hdr.Value.Data.IsNull, "a non-empty string's Data is non-nil");
        Assert.AreEqual(16, (int)hdr.Value.Len, "Len is the string's length");
    }

    [TestMethod]
    public void AStringHeaderStoredInGosOrderRebuildsTheString()
    {
        // TestWriteThroughHeader/String, statement for statement.
        @string s = "Hello, checkptr!";
        ref @string sv = ref heap(s, out ж<@string> Ꮡs);
        ref @string alias = ref heap(default(@string), out ж<@string> Ꮡalias);

        ж<StringHeader> hdr = Ꮡalias.Reinterpret<@string, StringHeader>();

        hdr.Value.Data = Ꮡs.Reinterpret<@string, StringHeader>().Value.Data;
        hdr.OnHeaderStore();
        hdr.Value.Len = len(s);
        hdr.OnHeaderStore();

        Assert.IsTrue(alias == s, "alias == s, as Go's TestWriteThroughHeader requires");
    }

    [TestMethod]
    public void AnElementOfAnotherElementTypeIsViewedInPlace()
    {
        // Go reads the int array's memory as bytes, and so does the slice: it shares the array in both directions.
        slice<int> ints = new slice<int>(new int[] { 1, 0x01020304, 3 });
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(ints, 1));
        hdr.OnHeaderStore();
        hdr.Value.Len = 4;
        hdr.OnHeaderStore();
        Assert.AreEqual(0, (int)len(alias), "Len is past Cap, so the variable keeps what it had");
        hdr.Value.Cap = 8;
        hdr.OnHeaderStore();

        Assert.AreEqual(4, (int)len(alias));
        Assert.AreEqual(8, (int)cap(alias), "to the array's end");
        CollectionAssert.AreEqual(new byte[] { 4, 3, 2, 1 }, alias.ToArray());

        alias[0] = 9;
        Assert.AreEqual(0x01020309, ints[1], "a write through the slice reaches the array");
        ints[1] = 7;
        Assert.AreEqual((byte)7, alias[0], "and a write to the array is seen through the slice");
    }

    [TestMethod]
    public void ANumberInAnArrayOfBytesIsViewedAsUint16s()
    {
        // fsnotify v1.5 to v1.9, backend_windows.go: the file's name, UTF-16 in the buffer ReadDirectoryChanges filled.
        slice<byte> buffer = new slice<byte>(new byte[] { 0xFF, 0xFF, (byte)'a', 0, (byte)'.', 0, (byte)'t', 0 });
        ref slice<ushort> name = ref heap(default(slice<ushort>), out ж<slice<ushort>> Ꮡname);
        ж<NumberHeader> hdr = Ꮡname.Reinterpret<slice<ushort>, NumberHeader>();

        StoreNumber(hdr, buffer);
        hdr.Value.Len = 3;
        hdr.OnHeaderStore();
        hdr.Value.Cap = 3;
        hdr.OnHeaderStore();

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);

        CollectionAssert.AreEqual(new ushort[] { 'a', '.', 't' }, name.ToArray());
        name[0] = 'b';
        Assert.AreEqual((byte)'b', buffer[2], "the slice shares the buffer");
        buffer[4] = (byte)'!';
        Assert.AreEqual((ushort)'!', name[1]);
        Assert.AreEqual(3, (int)hdr.Value.Len, "the header reads the slice it built");

        [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
        static void StoreNumber(ж<NumberHeader> hdr, slice<byte> buffer)
        {
            hdr.Value.Data = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 2));
            hdr.OnHeaderStore();
        }
    }

    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void ANumberInAStructLaidOverAnArrayIsInTheArray(bool throughPointer)
    {
        // fsnotify's own form: `raw := (*info)(unsafe.Pointer(&buf[2]))`, then `uintptr(unsafe.Pointer(&raw.Name))`, in a program
        // that took no number of the buffer before, so that nothing else has recorded the array.
        slice<byte> buffer = new slice<byte>(new byte[] { 0, 0, 0, 0, (byte)'a', 0, (byte)'.', 0 });
        ref slice<ushort> name = ref heap(default(slice<ushort>), out ж<slice<ushort>> Ꮡname);
        ж<NumberHeader> hdr = Ꮡname.Reinterpret<slice<ushort>, NumberHeader>();

        StoreNumber(hdr, buffer, throughPointer);
        hdr.Value.Len = 2;
        hdr.OnHeaderStore();
        hdr.Value.Cap = 2;
        hdr.OnHeaderStore();

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);

        CollectionAssert.AreEqual(new ushort[] { 'a', '.' }, name.ToArray());
        name[0] = 'b';
        Assert.AreEqual((byte)'b', buffer[4], "the slice shares the buffer");

        [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
        static void StoreNumber(ж<NumberHeader> hdr, slice<byte> buffer, bool throughPointer)
        {
            ж<uint> raw = Ꮡ(buffer, 4).Reinterpret<byte, uint>();
            Assert.AreNotEqual((nuint)0, ((IGoReflectBox)raw).NativeAddress, "the view is an address in the buffer");
            hdr.Value.Data = throughPointer ? (uintptr)@unsafe.Pointer.FromBox(raw) : (uintptr)raw;
            hdr.OnHeaderStore();
            GC.KeepAlive(raw);
        }
    }

    [TestMethod]
    public void AViewOfAnotherElementTypeEndsWithTheArray()
    {
        // 6 bytes from element 2 are 3 uint16s: a 4th is not the array's, so the store is held as one past an array of the
        // slice's own type is, and the variable keeps its last slice.
        slice<byte> buffer = new slice<byte>(new byte[8]);
        ref slice<ushort> name = ref heap(default(slice<ushort>), out ж<slice<ushort>> Ꮡname);
        ж<SliceHeader> hdr = Ꮡname.Reinterpret<slice<ushort>, SliceHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 2));
        hdr.OnHeaderStore();
        hdr.Value.Cap = 4;
        hdr.OnHeaderStore();
        Assert.AreEqual(0, (int)cap(name));
        hdr.Value.Cap = 3;
        hdr.OnHeaderStore();
        Assert.AreEqual(3, (int)cap(name));
    }

    [TestMethod]
    public void AnElementReadAsReferencesIsRefusedByName()
    {
        // L3: a string is a reference here, so no bytes can be read as one.
        slice<byte> buffer = new slice<byte>(new byte[64]);
        ref slice<@string> alias = ref heap(default(slice<@string>), out ж<slice<@string>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<@string>, SliceHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 0));

        PanicException refused = Assert.ThrowsException<PanicException>(hdr.OnHeaderStore);
        StringAssert.Contains(refused.Message, "slice header not committed");
        StringAssert.Contains(refused.Message, "Byte[]", "the refusal names what the Data names");
        Assert.IsTrue(alias == nil);
    }

    [TestMethod]
    public void AStringHeaderOverAHeapBoxIsRefusedByName()
    {
        ref @string alias = ref heap(default(@string), out ж<@string> Ꮡalias);
        ж<StringHeader> hdr = Ꮡalias.Reinterpret<@string, StringHeader>();

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(new StandardBox<byte>(7));

        PanicException refused = Assert.ThrowsException<PanicException>(hdr.OnHeaderStore);
        StringAssert.Contains(refused.Message, "string header not committed");
        Assert.AreEqual(0, (int)len(alias));
    }

    [TestMethod]
    public void AStringHeaderStoreThatBypassesTheSetterIsRefusedOnTheNextAccess()
    {
        // L1: the store lands on the header's copy and is never committed; the next access says so by name.
        @string s = "Hello";
        ref @string sv = ref heap(s, out ж<@string> Ꮡs);
        ж<StringHeader> hdr = Ꮡs.Reinterpret<@string, StringHeader>();

        hdr.Value.Len = 2;

        PanicException refused = Assert.ThrowsException<PanicException>(() => _ = hdr.Value.Len);
        StringAssert.Contains(refused.Message, "string header written through a reinterpretation");
        Assert.IsTrue(sv == "Hello");
    }

    [TestMethod]
    public void ADataOfAnotherElementTypeIsRefusedByName()
    {
        // L3: a Data naming an int, stored into a []byte's header, is not a slice the box can build.
        ref slice<byte> alias = ref heap(default(slice<byte>), out ж<slice<byte>> Ꮡalias);
        ж<SliceHeader> hdr = Ꮡalias.Reinterpret<slice<byte>, SliceHeader>();
        ж<int> other = new StandardBox<int>(7);

        hdr.Value.Data = @unsafe.Pointer.FromPinnedBox(other);

        PanicException refused = Assert.ThrowsException<PanicException>(hdr.OnHeaderStore);
        StringAssert.Contains(refused.Message, "slice header not committed", "the refusal names the header it could not commit");
        Assert.IsTrue(alias == nil, "the refused store never reached the variable");
        Assert.IsTrue(hdr.Value.Data.IsNull, "and the header reads the variable again");
    }
}

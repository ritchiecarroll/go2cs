using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// Guards a slice over native memory that has more elements than one .NET span holds (issue 99; before it,
/// CENSUS-golib-int32-narrowings-2026-09-29, S4, S4b and E1). Go's slice has a 64-bit length, and a program that maps a
/// file has one of 5 GB, so every operation that goes element by element, or over a part that fits a span, has Go's answer.
/// Two things stay bounds of .NET:
/// <list type="bullet">
/// <item>a span cannot be longer than Int32, so an operation that needs the whole window as one span refuses it BY NAME.
/// It narrowed the length with <c>(int)</c> once, so a bulk read of 2^32 + k elements saw k, silently.</item>
/// <item>an <c>append</c> whose grown length passes <see cref="Array.MaxLength"/> cannot allocate. The CLR's
/// OverflowException or OutOfMemoryException escaped <c>recover()</c>; Go's growslice raises its own
/// recoverable <c>growslice: len out of range</c> for a request it cannot allocate.</item>
/// </list>
/// </summary>
/// <remarks>
/// The windows that are read and written stand over 5 GB of reserved addresses, with memory only where a test goes
/// (<see cref="LongReservation"/>). The others stand over a 16-byte block and are never read past it: the refusals run
/// before any element is touched, and the growth fails at the length check.
/// </remarks>
[TestClass]
public class NativeWindowSpanCeilingTests
{
    private const int BlockBytes = 16;

    // 2^32 + k: the length the (int) narrowing wrapped to k.
    private const long K = 5;
    private const long WrappingLength = (1L << 32) + K;

    private const string GrowSliceText = "runtime error: growslice: len out of range";

    private static nuint AllocBlock()
    {
        nuint addr = (nuint)(nint)Marshal.AllocHGlobal(BlockBytes);

        unsafe
        {
            new Span<byte>((void*)addr, BlockBytes).Fill(0xA5);
        }

        return addr;
    }

    private static Exception? Capture(Action action)
    {
        try
        {
            action();
            return null;
        }
        catch (Exception ex)
        {
            return ex;
        }
    }

    private static void AssertNamedRefusal(Exception? thrown, string arm, string readNote)
    {
        Assert.IsNotNull(thrown, $"{arm}: a native window of 2^32+{K} elements must be refused by name, but {readNote}");
        Assert.IsInstanceOfType(thrown, typeof(PanicException), $"{arm}: must be a recoverable PanicException, was {thrown.GetType().Name}: {thrown.Message}");
        StringAssert.Contains(thrown.Message, "a platform bound of go2cs", $"{arm}: the refusal must name the platform bound");
    }

    /// <summary>
    /// 5 GB of addresses, and memory at the places a test names. Windows gives memory to the committed pages alone; Linux
    /// and macOS give it to a page when it is first written.
    /// </summary>
    private sealed unsafe class LongReservation : IDisposable
    {
        internal const long Size = 5L << 30;

        private const int PieceBytes = 1 << 16;

        internal readonly nuint Address;

        internal LongReservation(params long[] places)
        {
            if (OperatingSystem.IsWindows())
            {
                Address = (nuint)VirtualAlloc(0, (nuint)Size, 0x2000 /* MEM_RESERVE */, 0x04 /* PAGE_READWRITE */);
                Assert.AreNotEqual((nuint)0, Address, "VirtualAlloc could not reserve the addresses");
            }
            else
            {
                // MAP_PRIVATE | MAP_ANON | MAP_NORESERVE
                int flags = OperatingSystem.IsMacOS() ? 0x2 | 0x1000 | 0x40 : 0x2 | 0x20 | 0x4000;
                nint address = mmap(0, (nuint)Size, 0x1 | 0x2 /* PROT_READ | PROT_WRITE */, flags, -1, 0);
                Assert.AreNotEqual((nint)(-1), address, "mmap could not reserve the addresses");
                Address = (nuint)address;
            }

            foreach (long place in places)
            {
                if (OperatingSystem.IsWindows())
                {
                    long first = Math.Max(0, place - PieceBytes), last = Math.Min(Size, place + PieceBytes);
                    Assert.AreNotEqual((nint)0, VirtualAlloc((nint)Address + (nint)first, (nuint)(last - first), 0x1000 /* MEM_COMMIT */, 0x04));
                }
            }
        }

        internal global::go.slice<byte> Window => global::go.slice<byte>.OverNativeMemory(Address, (nint)Size);

        public void Dispose()
        {
            if (OperatingSystem.IsWindows())
                VirtualFree((nint)Address, 0, 0x8000 /* MEM_RELEASE */);
            else
                munmap((nint)Address, (nuint)Size);
        }

        [DllImport("kernel32", SetLastError = true)]
        private static extern nint VirtualAlloc(nint address, nuint size, uint type, uint protect);

        [DllImport("kernel32", SetLastError = true)]
        private static extern bool VirtualFree(nint address, nuint size, uint type);

        [DllImport("libc", SetLastError = true)]
        private static extern nint mmap(nint address, nuint length, int protection, int flags, int file, nint offset);

        [DllImport("libc", SetLastError = true)]
        private static extern int munmap(nint address, nuint length);
    }

    [TestMethod]
    public void AnElementPastInt32IsReadAndWrittenInItsPlace()
    {
        using LongReservation memory = new(0, 1L << 31, 1L << 32, LongReservation.Size - 1);
        global::go.slice<byte> window = memory.Window;
        nint[] places = [0, int.MaxValue, (nint)1 << 31, ((nint)1 << 32) - 1, (nint)1 << 32, (nint)WrappingLength, (nint)LongReservation.Size - 1];

        Assert.AreEqual((nint)LongReservation.Size, window.Length);
        Assert.AreEqual((nint)LongReservation.Size, window.Capacity);

        for (int i = 0; i < places.Length; i++)
            window[places[i]] = (byte)(i + 1);

        for (int i = 0; i < places.Length; i++)
        {
            Assert.AreEqual((byte)(i + 1), window[places[i]], $"element {places[i]}");
            Assert.AreEqual((byte)(i + 1), builtin.Ꮡ(window, places[i]).Value, $"the pointer to element {places[i]}");

            unsafe
            {
                Assert.AreEqual((byte)(i + 1), ((byte*)memory.Address)[places[i]], $"the memory of element {places[i]}");
            }
        }

        // Where a length or an index lost its upper half, k answered for 2^32 + k.
        Assert.AreEqual((byte)0, window[(nint)K]);

        Exception? thrown = Capture(() => _ = window[(nint)LongReservation.Size]);
        Assert.AreEqual($"runtime error: index out of range [{LongReservation.Size}] with length {LongReservation.Size}", thrown?.Message);
    }

    [TestMethod]
    public void ASliceAndACopyAcrossInt32ReachTheirMemory()
    {
        const long line = 1L << 31, far = 1L << 32;

        using LongReservation memory = new(line, far);
        global::go.slice<byte> window = memory.Window;
        global::go.slice<byte> across = window.Reslice((nint)line - 4, (nint)line + 4);

        "acrossit"u8.CopyTo(across.ToSpan());

        // A short source ends the copy, whatever the destination's length, and the other way round.
        Assert.AreEqual((nint)8, builtin.copy(window.Reslice((nint)far - 4, window.Length), across));

        global::go.slice<byte> small = new(8);
        Assert.AreEqual((nint)8, builtin.copy(small, window.Reslice((nint)far - 4, window.Length)));
        Assert.AreEqual("acrossit", new @string(small).ToString());
        Assert.AreEqual((nint)3, builtin.copy(window.Reslice((nint)far, window.Length), (@string)"abc"));
        Assert.AreEqual("acroabct", new @string(window.Reslice((nint)far - 4, (nint)far + 4)).ToString());

        // The full slice expression keeps a capacity past Int32.
        global::go.slice<byte> bounded = window.Reslice(1, 2, (nint)far + 1);
        Assert.AreEqual((nint)far, bounded.Capacity);
    }

    [TestMethod]
    public void AnAppendInPlacePastTheSpanCeilingWritesTheMemoryThere()
    {
        const long at = 1L << 32;

        using LongReservation memory = new(at);
        global::go.slice<byte> whole = memory.Window;
        global::go.slice<byte> window = whole.Reslice(0, (nint)at);

        global::go.slice<byte> longer = global::go.slice<byte>.Append(window, 1, 2, 3);
        Assert.AreEqual((nint)at + 3, longer.Length);
        Assert.AreEqual((byte)3, whole[(nint)at + 2]);

        // append(window, make([]byte, 2)...) clears the two it takes.
        longer = builtin.appendꓸꓸꓸ(window, builtin.makeꓸꓸꓸ<byte>(2));
        Assert.AreEqual((nint)at + 2, longer.Length);
        Assert.AreEqual((byte)0, whole[(nint)at]);
        Assert.AreEqual((byte)0, whole[(nint)at + 1]);
        Assert.AreEqual((byte)3, whole[(nint)at + 2]);

        // No room: the CLR has no array of that length, which is Go's own text for a request it cannot allocate.
        Exception? thrown = Capture(() => _ = global::go.slice<byte>.Append(whole, (byte)1));
        Assert.IsInstanceOfType(thrown, typeof(PanicException));
        Assert.AreEqual(GrowSliceText, thrown!.Message);
    }

    [TestMethod]
    public void AWholeWindowPastTheSpanCeilingIsRefusedByNameAndDoesNotReadKElements()
    {
        nuint addr = AllocBlock();

        try
        {
            global::go.slice<byte> window = global::go.slice<byte>.OverNativeMemory(addr, (nint)WrappingLength);
            Assert.AreEqual((nint)WrappingLength, window.Length);

            // The same from a short window over a long reservation (the header-slice rebase's (len, cap) shape).
            global::go.slice<byte> cut = global::go.slice<byte>.OverNativeMemory(addr, (nint)K, (nint)WrappingLength).Reslice(0, (nint)WrappingLength, (nint)WrappingLength);
            Assert.AreEqual((nint)WrappingLength, cut.Length);

            foreach (global::go.slice<byte> longWindow in new[] { window, cut })
            {
                int read = -1;

                AssertNamedRefusal(Capture(() => read = longWindow.ToSpan().Length), "ToSpan", $"a bulk read saw {read} elements");
                AssertNamedRefusal(Capture(() => read = ((System.Collections.Generic.ICollection<byte>)longWindow).Count), "Count", $"it was {read}");
                AssertNamedRefusal(Capture(() => read = new @string(longWindow).Length), "string(b)", $"it had {read} bytes");
                AssertNamedRefusal(Capture(() => _ = new global::go.array<byte>(longWindow, (nint)WrappingLength)), "[N]byte(b)", "it was made");
            }

            // What fits a span is read.
            Assert.AreEqual(BlockBytes, window.Reslice(0, BlockBytes).ToSpan().Length);
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void AnAppendThatGrowsPastArrayMaxLengthRaisesGosRecoverableGrowslicePanic()
    {
        nuint addr = AllocBlock();

        try
        {
            // len == cap == Array.MaxLength: the largest window a span can express, full, so any
            // append must grow to Array.MaxLength + 1 elements.
            global::go.slice<byte> full = global::go.slice<byte>.OverNativeMemory(addr, Array.MaxLength);

            Exception? thrown = Capture(() => _ = global::go.slice<byte>.Append(full, (byte)1));

            Assert.IsNotNull(thrown, "append past Array.MaxLength must panic");
            Assert.IsInstanceOfType(thrown, typeof(PanicException), $"append past Array.MaxLength must be recover()-able, was {thrown.GetType().Name}: {thrown.Message}");
            Assert.AreEqual(GrowSliceText, thrown.Message, "Go's own growslice text");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void AnAppendOfZeroesThatGrowsPastArrayMaxLengthRaisesGosRecoverableGrowslicePanic()
    {
        nuint addr = AllocBlock();

        try
        {
            global::go.slice<byte> full = global::go.slice<byte>.OverNativeMemory(addr, Array.MaxLength);

            // append(full, make([]byte, 1)...), the REC-C spread the converter emits for it.
            Exception? thrown = Capture(() => _ = builtin.appendꓸꓸꓸ(full, builtin.makeꓸꓸꓸ<byte>(1)));

            Assert.IsNotNull(thrown, "append of zeroes past Array.MaxLength must panic");
            Assert.IsInstanceOfType(thrown, typeof(PanicException), $"append of zeroes past Array.MaxLength must be recover()-able, was {thrown.GetType().Name}: {thrown.Message}");
            Assert.AreEqual(GrowSliceText, thrown.Message, "Go's own growslice text");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void GrowthThatFitsClampsItsCapacityToArrayMaxLength()
    {
        nuint addr = AllocBlock();

        try
        {
            // One short of the ceiling, full: the growth rule's capacity (1.25x) passes Array.MaxLength
            // while the needed length does not. Only the capacity is computed; nothing is allocated.
            global::go.slice<byte> nearlyFull = global::go.slice<byte>.OverNativeMemory(addr, Array.MaxLength - 1);

            Assert.AreEqual((nint)Array.MaxLength, global::go.slice<byte>.GrowCapacity(nearlyFull, Array.MaxLength), "a length that fits clamps to the ceiling");

            Exception? thrown = Capture(() => _ = global::go.slice<byte>.GrowCapacity(nearlyFull, (nint)Array.MaxLength + 1));
            Assert.IsInstanceOfType(thrown, typeof(PanicException));
            Assert.AreEqual(GrowSliceText, thrown!.Message);
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }

        // Control: below the ceiling the growth rule is untouched (len 4, cap 4, one more: 8).
        global::go.slice<byte> small = new(4);
        Assert.AreEqual((nint)8, global::go.slice<byte>.GrowCapacity(small, 5));
    }
}

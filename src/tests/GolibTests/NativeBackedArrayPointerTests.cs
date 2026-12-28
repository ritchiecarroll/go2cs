using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

/// <summary>
/// Guards the native-backed pointer-to-array (Q58 / increment 8's read half): Go's <c>*[N]T</c> over
/// off-heap storage, the shape the page allocator builds when it hangs a <c>sysAlloc</c>'d chunk
/// block off <c>p.chunks[l1]</c>. The element door reads and WRITES the real block, an index past the
/// minted length is refused by the door's own bounds check, and the two things that cannot be done
/// honestly — dereferencing an <c>array&lt;T&gt;</c> that has no header to read, and windowing the
/// block as some other element type — are refused by name rather than answered with garbage.
/// Driven over unmanaged heap memory (AllocHGlobal) so the arms are platform-neutral.
/// </summary>
[TestClass]
public class NativeBackedArrayPointerTests
{
    // A pallocData-shaped element: unmanaged, several words wide, so an off-by-one stride shows up.
    private struct Elem
    {
        public ulong A;
        public ulong B;
    }

    private const int N = 8;

    private static nuint AllocBlock()
    {
        nint bytes = N * Marshal.SizeOf<Elem>();
        nuint addr = (nuint)(nint)Marshal.AllocHGlobal(bytes);

        unsafe
        {
            new Span<byte>((void*)addr, (int)bytes).Clear();
        }

        return addr;
    }

    [TestMethod]
    public void TheElementDoorReadsTheRealBlockAtTheRightStride()
    {
        nuint addr = AllocBlock();

        try
        {
            // Seed the block natively, so anything the box reads came from THIS memory.
            unsafe
            {
                Elem* raw = (Elem*)addr;

                for (int i = 0; i < N; i++)
                    raw[i] = new Elem { A = (ulong)(0x1000 + i), B = (ulong)(0x2000 + i) };
            }

            ж<array<Elem>> p = NativeArrayBox<Elem>.Over(addr, N);

            for (nint i = 0; i < N; i++)
            {
                Assert.AreEqual((ulong)(0x1000 + i), p.at<Elem>(i).Value.A, $"element {i}.A");
                Assert.AreEqual((ulong)(0x2000 + i), p.at<Elem>(i).Value.B, $"element {i}.B");
            }
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void AWriteThroughTheElementPointerReachesTheNativeBlock()
    {
        nuint addr = AllocBlock();

        try
        {
            ж<array<Elem>> p = NativeArrayBox<Elem>.Over(addr, N);

            p.at<Elem>(3).Value = new Elem { A = 0xDEAD, B = 0xBEEF };

            // Read it back NATIVELY, not through the box: a box that quietly wrote into a copy
            // would satisfy a read-back through itself and fail here — which is the whole hazard
            // this kind exists to avoid.
            unsafe
            {
                Elem* raw = (Elem*)addr;
                Assert.AreEqual(0xDEADUL, raw[3].A, "the write did not reach the native block");
                Assert.AreEqual(0xBEEFUL, raw[3].B, "the write did not reach the native block");
            }
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void AnIndexPastTheMintedLengthIsRefused()
    {
        nuint addr = AllocBlock();

        try
        {
            // Minted SHORTER than the block: the refusal must follow the minted length, not the
            // memory that happens to be mapped after it.
            ж<array<Elem>> p = NativeArrayBox<Elem>.Over(addr, 4);

            Assert.AreEqual((ulong)0, p.at<Elem>(3).Value.A, "index 3 is inside the minted length");
            // Go's runtime.boundsError, which recover() sees, and its text names the MINTED length.
            PanicException past = Assert.ThrowsException<PanicException>(() => p.at<Elem>(4), "index 4 is past the minted length");
            StringAssert.Contains(past.Message, "index out of range [4] with length 4");
            PanicException negative = Assert.ThrowsException<PanicException>(() => p.at<Elem>(-1), "a negative index");
            StringAssert.Contains(negative.Message, "index out of range [-1]");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    // Go's *[0xFFFFFFFFFFFF]byte over a mapped file (bbolt's db.data): the length is a bound and not the mapping's size, and
    // &p[i] is an address. Red before the wide element door: every &p[i] built a slice over all N elements, which is refused.
    [TestMethod]
    public void AnElementOfAnArrayLongerThanASpanIsTakenAtItsAddress()
    {
        const long Wide = 0xFFFFFFFFFFFF;

        nuint addr = AllocBlock();

        try
        {
            ж<array<Elem>> p = NativeArrayBox<Elem>.Over(addr, (nint)Wide);
            ж<array<Elem>> narrow = NativeArrayBox<Elem>.Over(addr, 4);

            p.at<Elem>(3).Value.A = 303;
            p.at<Elem>(2UL).Value.B = 202;
            Assert.AreEqual(303UL, narrow.at<Elem>(3).Value.A, "the store reaches the block");
            Assert.AreEqual(202UL, narrow.at<Elem>(2).Value.B, "the store through an unsigned index reaches the block");

            Assert.AreEqual(narrow.at<Elem>(3).PointerOrderToken, p.at<Elem>(3).PointerOrderToken, "one address");
            Assert.IsTrue(narrow.at<Elem>(3) == p.at<Elem>(3), "one Go pointer, whichever array names it");
            Assert.IsTrue(p.Ꮡelem<Elem>(3) == narrow.Ꮡelem<Elem>(3), "one identity");
            Assert.IsFalse(p.at<Elem>(2) == p.at<Elem>(3), "two elements");
            Assert.AreEqual(addr + (nuint)(Wide - 1) * 16, p.at<Elem>((nint)Wide - 1).PointerOrderToken, "the last element's address");

            PanicException past = Assert.ThrowsException<PanicException>(() => p.at<Elem>((nint)Wide), "past the length");
            StringAssert.Contains(past.Message, "index out of range [281474976710655] with length 281474976710655");
            Assert.ThrowsException<PanicException>(() => p.at<Elem>(ulong.MaxValue), "an unsigned index past the length");
            Assert.ThrowsException<PanicException>(() => p.at<Elem>(-1), "a negative index");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void DereferencingTheArrayAnswersAnArrayOverTheMemory()
    {
        nuint addr = AllocBlock();

        try
        {
            ж<array<Elem>> p = NativeArrayBox<Elem>.Over(addr, N);

            // No array<Elem> lies at the address: reading the element bytes AS an array header would hand back a garbage
            // Elem[]. The one answered is over the memory (ArrayMemory.cs), so its elements are the pointer's.
            ref array<Elem> value = ref p.Value;

            Assert.AreEqual((nint)N, value.Length);

            for (nint i = 0; i < N; i++)
                Assert.IsTrue(Unsafe.AreSame(ref p.at<Elem>(i).Value, ref value[i]), $"element {i} is the memory's own");

            Assert.ThrowsException<PanicException>(() => p.Value[N], "the array's own bound");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }

    [TestMethod]
    public void AZeroAddressIsTheNilPointerAndANegativeLengthIsRefused()
    {
        ж<array<Elem>> nil = NativeArrayBox<Elem>.Over(0, N);
        Assert.IsTrue(nil.IsNilPointer, "a zero address is Go's nil pointer");

        Assert.ThrowsException<PanicException>(() => NativeArrayBox<Elem>.Over(0x1000, -1), "a negative length");
    }

    [TestMethod]
    public void AManagedReferenceElementTypeIsRefusedByTheNativeWindowDoor()
    {
        nuint addr = AllocBlock();

        try
        {
            // The element door delegates to golib's single native-window creation door, so its
            // refusal is inherited rather than re-implemented here.
            ж<array<string>> p = NativeArrayBox<string>.Over(addr, N);

            Assert.ThrowsException<PanicException>(() => p.at<string>(0), "a managed-reference element type");
        }
        finally
        {
            Marshal.FreeHGlobal((nint)addr);
        }
    }
}

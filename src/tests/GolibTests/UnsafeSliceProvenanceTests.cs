using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using @unsafe = go.unsafe_package;

namespace GolibTests;

[TestClass]
public unsafe class UnsafeSliceProvenanceTests
{
    // The slice consumer of the ratified pointer-provenance mechanism (DESIGN-pointer-provenance
    // §3; AUDIT-unsafe-slice-provenance). unsafe.Slice's native arm used to trust IsNative alone,
    // but IsNative answers "does this box carry a raw address", not "is that address native".
    //
    // The mechanism already closes the SAME-TYPED round trip upstream: `(ж<T>)(uintptr)` consults
    // Resolve and returns the ORIGINAL box — carriers intact, IsNative false — so that shape never
    // reaches the native arm at all (the first guard below pins that boundary, because this
    // consumer's correctness leans on it). What still reached the native arm was the CROSS-TYPED
    // round trip: `(ж<byte>)(uintptr)(address-of-pinned ж<ulong>)` resolves a box the `is ж<T>`
    // pattern cannot match, so the conversion built a native-flagged box over PINNED MANAGED
    // storage — whose pin is held only by the ORIGINAL box's liveness — and unsafe.Slice minted a
    // native-backed slice that dangles the moment that box is collected. The consult closes it: a
    // Resolve HIT of ANY type means managed-pinned, so the pointer falls through to the managed
    // arms. Those answered a copy, which lost every write; the slice now views the storage and is
    // ANCHORED on the box the number resolved to, so the pin lives as long as the slice does.

    [TestMethod]
    public void SameTypedRoundTripRecoversTheBoxBeforeTheNativeArm()
    {
        byte[] backing = { 10, 20, 30, 40, 50, 60 };
        slice<byte> source = new slice<byte>(backing);

        ж<byte> pointer = Ꮡ(source, 2);
        uintptr address = (uintptr)pointer;

        // The upstream half this consumer leans on: the reverse conversion resolves the pin and
        // hands back an aliasing box, so Slice takes the element-window arm.
        ж<byte> roundTripped = (ж<byte>)address;
        slice<byte> rebuilt = @unsafe.Slice(roundTripped, 3);

        Assert.IsFalse(rebuilt.IsNativeBacked, "the same-typed round trip must recover the managed box upstream");
        Assert.AreEqual(30, rebuilt[0]);

        rebuilt[1] = 99;
        Assert.AreEqual(99, backing[3], "the recovered window stopped aliasing the backing");
    }

    [TestMethod]
    public void CrossTypedRoundTripOverAPinnedBoxSharesItAndKeepsItsPin()
    {
        (slice<byte> view, WeakReference box) = CrossTypedViewOfABoxNothingElseHolds();

        // The slice is all that is left, and it holds the box: its pin is not released, nothing moves, and the bytes
        // written through it are the box's own.
        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, true, true);
            GC.WaitForPendingFinalizers();
            _ = new byte[1 << 16];
        }

        Assert.AreEqual((nint)8, view.Length);
        Assert.IsTrue(box.IsAlive, "the slice does not hold the box, so its pin can be released under the slice");

        view[0] = 0x99;
        Assert.AreEqual(0x1122334455667799UL, ((ж<ulong>)box.Target!).Value, "a write through the slice reaches the box");
        GC.KeepAlive(view.IsNativeBacked);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (slice<byte>, WeakReference) CrossTypedViewOfABoxNothingElseHolds()
    {
        // A heap box, pinned by its own uintptr conversion — the registration the mechanism makes
        // at the only moment the address is known to be managed-held-still.
        ж<ulong> box = new StandardBox<ulong>(0x1122334455667788UL);
        uintptr address = (uintptr)box;

        // The CROSS-TYPED rebuild: Resolve answers the ж<ulong>, the ж<byte> pattern cannot take
        // it, and the result is a native-flagged box over the pinned slot.
        ж<byte> reinterpreted = (ж<byte>)address;
        Assert.IsTrue(reinterpreted.IsNative, "premise: the cross-typed rebuild carries the raw address");

        slice<byte> view = @unsafe.Slice(reinterpreted, 8);
        GC.KeepAlive(box);

        return (view, new WeakReference(box));
    }

    // The two views that hold the variable for as long as they live, each with nothing else holding it: the slice over a
    // direct cast (RootSlice), and an array pointer made from one of that slice's elements (array<T>.AliasPointer). Without
    // the hold the variable's pin is released under the view, and it reads whatever the collector puts there, silently.
    [TestMethod]
    public void AViewOfAVariableHoldsTheVariable()
    {
        (slice<byte> bytes, WeakReference sliced) = SliceOverAVariableNothingElseHolds();
        (ж<array<byte>> array, WeakReference pointed) = ArrayPointerOverAVariableNothingElseHolds();

        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, true, true);
            GC.WaitForPendingFinalizers();
            _ = new byte[1 << 16];
        }

        Assert.IsTrue(sliced.IsAlive, "the slice does not hold the variable");
        Assert.IsTrue(pointed.IsAlive, "the array pointer does not hold the variable");
        Assert.AreEqual((byte)0x88, bytes[0]);
        Assert.AreEqual((byte)0x66, array.at<byte>(0).Value);
        GC.KeepAlive(array);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (slice<byte>, WeakReference) SliceOverAVariableNothingElseHolds()
    {
        ж<ulong> k = new StandardBox<ulong>(0x1122334455667788UL);
        return (@unsafe.Slice(k.Reinterpret<ulong, byte>(), 8), new WeakReference(k));
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (ж<array<byte>>, WeakReference) ArrayPointerOverAVariableNothingElseHolds()
    {
        ж<ulong> k = new StandardBox<ulong>(0x1122334455667788UL);
        slice<byte> bytes = @unsafe.Slice(k.Reinterpret<ulong, byte>(), 8);
        return (go.array<byte>.AliasPointer(Ꮡ(bytes, 2), 4), new WeakReference(k));
    }

    [TestMethod]
    public void GenuinelyNativeAddressStillTakesTheNativeArm()
    {
        // The MISS control: no pin ever registered this address, so Resolve answers null and the
        // mapping arm must proceed exactly as before the consult — the audit's 13 native sites,
        // mmap first among them, depend on it.
        IntPtr buffer = Marshal.AllocHGlobal(8);

        try
        {
            for (int i = 0; i < 8; i++)
                Marshal.WriteByte(buffer, i, (byte)(0x50 + i));

            ж<byte> pointer = (void*)buffer;
            slice<byte> view = @unsafe.Slice(pointer, 8);

            Assert.IsTrue(view.IsNativeBacked,
                "a resolve MISS means genuinely native — the mapping arm must not have moved");
            Assert.AreEqual(0x50, view[0]);

            view[3] = 0xAB;
            Assert.AreEqual(0xAB, Marshal.ReadByte(buffer, 3), "the native mapping stopped being written through");
        }
        finally
        {
            Marshal.FreeHGlobal(buffer);
        }
    }
}

// NativeStructMarshalTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.arrays;

namespace GolibTests;

/// <summary>
/// The linux keystone's layout remedy, driven through a FAKE kernel: a Go struct whose fixed array
/// makes it reference-bearing crosses as a Go-layout native copy and is decoded back, one with pointer
/// fields crosses with what they point to, one with a string is refused by name, and anything unresolved
/// or unprovable reaches the kernel exactly as before (the token, and so EFAULT).
/// </summary>
/// <remarks>
/// The real-kernel arms (TCGETS on a pty, unix.Uname, an EFAULT for a miss) run on linux; these pin
/// the encode and decode byte by byte on any host.
/// </remarks>
[TestClass]
public unsafe class NativeStructMarshalTests
{
    // x/sys/unix's linux/amd64 Termios: four uint32 flags, a uint8 line discipline, Cc [19]uint8, then
    // two uint32 speeds. Go's layout: flags at 0/4/8/12, Line at 16, Cc at 17..35, Ispeed at 36 (aligned
    // up from 36), Ospeed at 40; size 44.
    public struct Termios
    {
        public uint Iflag;
        public uint Oflag;
        public uint Cflag;
        public uint Lflag;
        public byte Line;
        public array<byte> Cc;
        public uint Ispeed;
        public uint Ospeed;

        public Termios() => Cc = new array<byte>(19);
    }

    // A nested struct inside a reference-bearing one (Stat_t's Timespec fields beside X__unused [3]int64).
    public struct Timespec
    {
        public long Sec;
        public long Nsec;
    }

    public struct Stamped
    {
        public Timespec When;
        public array<long> Unused;

        public Stamped() => Unused = new array<long>(3);
    }

    // x/sys/unix's Iovec on linux/amd64: a buffer's address and its length.
    public struct Iovec
    {
        public ж<byte> Base;
        public ulong Len;
    }

    // x/sys/unix's Msghdr on linux/amd64. Go's layout: Name 0, Namelen 8, Iov 16, Iovlen 24, Control 32,
    // Controllen 40, Flags 48; size 56.
    public struct Msghdr
    {
        public ж<byte> Name;
        public uint Namelen;
        public ж<Iovec> Iov;
        public ulong Iovlen;
        public ж<byte> Control;
        public ulong Controllen;
        public int Flags;
    }

    // x/net's mmsghdr, recvmmsg's record: a Msghdr and the byte count the kernel writes. Size 64.
    public struct Mmsghdr
    {
        public Msghdr Hdr;
        public uint Len;
    }

    // A connection whose FIRST field is the header its reads block on, and the socket address one is read into.
    // Accessors are named as the converter names them, so golib knows Message as the first field.
    public struct Connection
    {
        public Msghdr Message;
        public bool Closed;
        public nint Count;
        public RawSockaddrAny Peer;

        public Connection() => Peer = new RawSockaddrAny();
    }

    private static ref Msghdr ᏑMessage(object p) => ref ((ж<Connection>)p).Value.Message;

    // x/sys/unix's RawSockaddr, whose array the converter holds inline, and RawSockaddrAny over it. Size 112.
    public struct RawSockaddr
    {
        public ushort Family;
        public array14<sbyte> Data;
    }

    public struct RawSockaddrAny
    {
        public RawSockaddr Addr;
        public array<sbyte> Pad;

        public RawSockaddrAny() => Pad = new array<sbyte>(96);
    }

    // The same array beside a pointer, and beside an array that is not inline. Offsets 0, 8 and 0, 4.
    public struct Beside
    {
        public ж<byte> Base;
        public array4<ushort> Tag;
    }

    public struct TwoArrays
    {
        public array<byte> Head;
        public array4<ushort> Tag;

        public TwoArrays() => Head = new array<byte>(4);
    }

    // A string beside a pointer: no native image, whatever the pointer names.
    public struct Labeled
    {
        public ж<byte> Base;
        public @string Label;
    }

    // A field whose size overflows the address space ([2^62]int64 is 2^65 bytes), beside an array that makes
    // the struct reference-bearing: no Go layout to encode it at, so not provable. Go refuses the same type
    // inside StructOf. (An array field left unsized is NOT this case: it reads as a Go [0]T, a legal
    // zero-size field.) Until seat #40 the unprovable field was a C# char, which then classified as Struct
    // and reached "unknown" only through the layout walk's depth cap; a char is Go's uint16 now, and a
    // struct holding one has a layout.
    public struct NoDims
    {
        [GoArrayDims(1L << 62)] public array<long> Huge;
        public array<byte> B;

        public NoDims() => B = new array<byte>(4);
    }

    // x/sys's InotifyEvent shape: a zero-size LAST field (Name [0]uint8) takes a trailing byte in Go.
    // Measured on go1.24.13: unsafe.Offsetof(Name) = 16, unsafe.Sizeof = 20.
    public struct InotifyLike
    {
        public int Wd;
        public uint Mask;
        public uint Cookie;
        public uint Len;
        public array<byte> Name;

        public InotifyLike() => Name = new array<byte>(0);
    }

    // Types defined over those structs, as go2cs-gen writes `type T syscall.Termios`: the struct in one field (J676).
    [GoType("Termios")] public struct DefinedTermios
    {
        private Termios m_value;

        public DefinedTermios() => m_value = new Termios();

        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref uint Lflag => ref m_value.Lflag;
        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref array<byte> Cc => ref m_value.Cc;
        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref uint Ispeed => ref m_value.Ispeed;
    }

    [GoType("DefinedTermios")] public struct DefinedTwice
    {
        private DefinedTermios m_value;

        public DefinedTwice() => m_value = new DefinedTermios();

        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref array<byte> Cc => ref m_value.Cc;
    }

    [GoType("Msghdr")] public struct DefinedMsghdr
    {
        private Msghdr m_value;

        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref ж<byte> Name => ref m_value.Name;
        [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref uint Namelen => ref m_value.Namelen;
    }

    public struct HoldsDefined
    {
        public uint Head;
        public DefinedTwice Settings;

        public HoldsDefined() => Settings = new DefinedTwice();
    }

    private const uint InotifyLikeGoSizeof = 20;

    private static readonly uintptr Zero = new(0);

    [TestMethod]
    public void AZeroSizeTailIsRefusedOrGetsGoSizeofNeverLess()
    {
        // A buffer short of Go's sizeof would let the kernel write past it: heap corruption rather than
        // EFAULT. So either the struct is refused (while a layout omits the trailing byte) or it gets a
        // buffer of exactly Go's size (once the layout includes it); a smaller buffer is the defect.
        nuint? size = NativeStructMarshal.MarshalledSizeOf(typeof(InotifyLike));

        Assert.IsTrue(size is null || size == InotifyLikeGoSizeof,
            $"a trailing-zero-size struct got a {size}-byte buffer; Go's sizeof is {InotifyLikeGoSizeof}");

        if (size is not null)
            return;

        // Refused: the token reaches the kernel unchanged, which answers EFAULT.
        heap(new InotifyLike(), out ж<InotifyLike> box);
        uintptr token = box;
        uintptr received = Zero;

        NativeStructMarshal.Call(new uintptr(1), token, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            received = a1;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(token, received);
    }

    [TestMethod]
    public void AZeroSizeTailGetsExactlyGoSizeofOnceTheLayoutCarriesTheTrailingByte()
    {
        // reflect's Go size carries the trailing byte of a zero-size last field, so the refused branch above
        // is unreachable here: this arm pins the layout fix itself from the marshal's side (a regression
        // back to an omitted byte reads refused, which the arm above would still accept).
        Assert.AreEqual((nuint?)InotifyLikeGoSizeof, NativeStructMarshal.MarshalledSizeOf(typeof(InotifyLike)),
            "a trailing-zero-size struct must marshal at Go's sizeof");
    }

    [TestMethod]
    public void ATermiosCrossesAsItsGoLayoutAndComesBackDecoded()
    {
        ref Termios termios = ref heap(new Termios(), out ж<Termios> box);
        termios.Iflag = 0x11223344;
        termios.Line = 0x5A;
        termios.Cc[5] = 7;
        termios.Ispeed = 0xCAFE;

        uintptr token = box;
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken((nuint)token), "precondition: a reference-bearing box answers a token");
        Assert.IsTrue(NativeStructMarshal.AnyToken(Zero, Zero, token, Zero, Zero, Zero));

        nint seen = 0;

        NativeStructMarshal.Call(new uintptr(16), new uintptr(1), new uintptr(0x5401), token, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* p = (byte*)(nuint)a3;
            seen = (nint)p;

            // The copy the kernel sees is Go's layout, field by field.
            Assert.AreEqual(0x11223344u, *(uint*)(p + 0), "Iflag at 0");
            Assert.AreEqual((byte)0x5A, p[16], "Line at 16");
            Assert.AreEqual((byte)7, p[17 + 5], "Cc[5] at 22");
            Assert.AreEqual(0xCAFEu, *(uint*)(p + 36), "Ispeed at 36");

            // The kernel writes its answer.
            *(uint*)(p + 12) = 0x8A3B;
            p[17] = 3;

            return (Zero, Zero, Zero);
        });

        Assert.IsFalse(ManagedPointerTokens.IsTaggedToken((nuint)seen), "the kernel received an address, not the token");
        Assert.AreEqual(0x8A3Bu, box.Value.Lflag, "Lflag decoded back");
        Assert.AreEqual((byte)3, box.Value.Cc[0], "Cc[0] decoded back into the box's own array");
        Assert.AreEqual(0x11223344u, box.Value.Iflag, "a field the kernel did not touch keeps its value");
        Assert.AreEqual((byte)7, box.Value.Cc[5]);
    }

    [TestMethod]
    public void ANestedStructIsEncodedAndDecodedInPlace()
    {
        ref Stamped stamped = ref heap(new Stamped(), out ж<Stamped> box);
        stamped.When.Sec = 42;
        stamped.Unused[2] = -1;

        NativeStructMarshal.Call(new uintptr(1), box, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            long* p = (long*)(nuint)a1;

            Assert.AreEqual(42L, p[0], "When.Sec at 0");
            Assert.AreEqual(-1L, p[4], "Unused[2] at 32");

            p[1] = 999;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(999L, box.Value.When.Nsec);
        Assert.AreEqual(42L, box.Value.When.Sec);
    }

    [TestMethod]
    public void AStructWithAStringIsRefusedByName()
    {
        heap(new Labeled(), out ж<Labeled> box);
        bool invoked = false;

        PanicException panic = Assert.ThrowsException<PanicException>(() =>
            NativeStructMarshal.Call(new uintptr(1), box, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
            {
                invoked = true;
                return (Zero, Zero, Zero);
            }));

        StringAssert.Contains(panic.Message, "Labeled");
        Assert.IsFalse(invoked, "the call must not run");
    }

    [TestMethod]
    public void AMessageHeaderCrossesWithItsBuffersAndComesBackDecoded()
    {
        // recvmsg(s, &h, 0): two buffers, a name and no control data. The kernel writes through the header's
        // pointers and into the header itself.
        slice<byte> name = new slice<byte>(16), head = new slice<byte>(4), body = new slice<byte>(8);
        slice<Iovec> buffers = new slice<Iovec>(2);
        buffers[0].Base = new ElemRefBox<byte>(head, 0);
        buffers[0].Len = 4;
        buffers[1].Base = new ElemRefBox<byte>(body, 0);
        buffers[1].Len = 8;

        ref Msghdr h = ref heap(new Msghdr(), out ж<Msghdr> box);
        h.Name = new ElemRefBox<byte>(name, 0);
        h.Namelen = 16;
        h.Iov = new ElemRefBox<Iovec>(buffers, 0);
        h.Iovlen = 2;
        ж<Iovec> iov = h.Iov;

        // A token that resolves to nothing, beside the header, still reaches the kernel as it is.
        uintptr miss = new(unchecked((nuint)((1UL << 63) | (0x1234UL << 32))));

        NativeStructMarshal.Call(new uintptr(47), new uintptr(5), box, Zero, miss, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* m = (byte*)(nuint)a2;
            Assert.AreEqual((nuint)5, (nuint)a1);
            Assert.AreEqual(miss, a4, "a miss keeps the token");
            Assert.AreEqual(16u, *(uint*)(m + 8), "Namelen at 8");
            Assert.AreEqual(2ul, *(ulong*)(m + 24), "Iovlen at 24");
            Assert.AreEqual((nuint)0, *(nuint*)(m + 32), "a nil Control is 0");

            nuint* v = *(nuint**)(m + 16);
            Assert.AreEqual((nuint)4, v[1]);
            Assert.AreEqual((nuint)8, v[3], "the second buffer follows the first at 16");

            **(byte**)m = 2;
            *(byte*)v[0] = (byte)'h';
            ((byte*)v[2])[7] = (byte)'b';
            *(uint*)(m + 8) = 7;
            *(int*)(m + 48) = 0x20;
            return (new uintptr(12), Zero, Zero);
        });

        Assert.AreEqual((byte)2, name[0], "the name is written in place");
        Assert.AreEqual((byte)'h', head[0]);
        Assert.AreEqual((byte)'b', body[7]);
        Assert.AreEqual(7u, box.Value.Namelen);
        Assert.AreEqual(0x20, box.Value.Flags);
        Assert.AreSame(iov, box.Value.Iov, "a pointer the kernel left alone keeps its own box");
        Assert.AreEqual(8ul, buffers[1].Len);
    }

    [TestMethod]
    public void ANameWithAnInlineArrayCrossesAndComesBackDecoded()
    {
        // x/sys's recvmsgRaw: msg.Name = (*byte)(unsafe.Pointer(&rsa)), rsa a RawSockaddrAny.
        ref RawSockaddrAny rsa = ref heap(new RawSockaddrAny(), out ж<RawSockaddrAny> any);
        rsa.Addr.Data[1] = 5;
        rsa.Pad[95] = -3;

        ref Msghdr h = ref heap(new Msghdr(), out ж<Msghdr> box);
        h.Name = any.Reinterpret<RawSockaddrAny, byte>();
        h.Namelen = 112;

        NativeStructMarshal.Call(new uintptr(47), new uintptr(5), box, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* name = *(byte**)(nuint)a2;
            Assert.AreEqual((byte)5, name[3], "Data at 2");
            Assert.AreEqual(unchecked((byte)-3), name[111], "Pad at 16");
            *(ushort*)name = 2;
            name[2] = 0x1f;
            name[16] = 7;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual((ushort)2, any.Value.Addr.Family);
        Assert.AreEqual((sbyte)0x1f, any.Value.Addr.Data[0]);
        Assert.AreEqual((sbyte)5, any.Value.Addr.Data[1]);
        Assert.AreEqual((sbyte)7, any.Value.Pad[0]);
    }

    [TestMethod]
    public void AnInlineArrayBesideAPointerOrAnArrayCrossesAndComesBackDecoded()
    {
        slice<byte> data = new slice<byte>(4);
        ref Beside beside = ref heap(new Beside(), out ж<Beside> besideBox);
        beside.Base = new ElemRefBox<byte>(data, 0);
        beside.Tag[3] = 0x0403;
        ref TwoArrays two = ref heap(new TwoArrays(), out ж<TwoArrays> twoBox);
        two.Head[0] = 9;
        two.Tag[0] = 0x0201;

        NativeStructMarshal.Call(new uintptr(16), besideBox, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* at = (byte*)(nuint)a1;
            Assert.AreEqual((ushort)0x0403, *(ushort*)(at + 14));
            *(ushort*)(at + 8) = 11;
            return (Zero, Zero, Zero);
        });

        NativeStructMarshal.Call(new uintptr(16), twoBox, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* at = (byte*)(nuint)a1;
            Assert.AreEqual((byte)9, at[0]);
            Assert.AreEqual((ushort)0x0201, *(ushort*)(at + 4));
            *(ushort*)(at + 10) = 12;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual((ushort)11, besideBox.Value.Tag[0]);
        Assert.AreEqual((ushort)0x0403, besideBox.Value.Tag[3]);
        Assert.AreEqual((ushort)12, twoBox.Value.Tag[3]);
        Assert.AreEqual((ushort)0x0201, twoBox.Value.Tag[0]);
    }

    [TestMethod]
    public void AWholeArrayOfBuffersCrossesAsItsElementsDo()
    {
        // readv(fd, &iov, 2) for `iov [2]Iovec` (J439): the kernel got the token of the array value, and answered EFAULT.
        slice<byte> head = new slice<byte>(4), body = new slice<byte>(8);
        ref array<Iovec> iov = ref heap(new array<Iovec>(2), out ж<array<Iovec>> box);
        iov[0].Base = new ElemRefBox<byte>(head, 0);
        iov[0].Len = 4;
        iov[1].Base = new ElemRefBox<byte>(body, 0);
        iov[1].Len = 8;

        uintptr token = box;
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken((nuint)token), "precondition: an array of structs with pointers answers a token");

        // The same array through its second element, beside it: one copy.
        ж<Iovec> second = new ElemRefBox<Iovec>(iov, 1);

        NativeStructMarshal.Call(new uintptr(19), new uintptr(5), token, new uintptr(2), second, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            Assert.IsFalse(ManagedPointerTokens.IsTaggedToken((nuint)a2), "the kernel received an address, not the token");

            nuint* v = (nuint*)(nuint)a2;
            Assert.AreEqual((nuint)4, v[1]);
            Assert.AreEqual((nuint)8, v[3], "the second buffer follows the first at 16");
            Assert.AreEqual((nuint)a2 + 16, (nuint)a4, "an element of the array is an element of its copy");

            *(byte*)v[0] = (byte)'h';
            ((byte*)v[2])[7] = (byte)'b';
            v[3] = 6;
            return (new uintptr(12), Zero, Zero);
        });

        Assert.AreEqual((byte)'h', head[0]);
        Assert.AreEqual((byte)'b', body[7]);
        Assert.AreEqual(6ul, box.Value[1].Len, "what the kernel wrote lands in the array");
        Assert.AreEqual(4ul, iov[0].Len);
    }

    [TestMethod]
    public void AWholeArrayOfRecordsCrossesAsItsElementsDo()
    {
        // Records without a pointer take the flat form, and a record the kernel left alone is not written back.
        ref array<Stamped> records = ref heap(new array<Stamped>(3), out ж<array<Stamped>> box);

        for (nint i = 0; i < 3; i++)
            records[i] = new Stamped { When = { Sec = i } };

        slice<Stamped> view = new slice<Stamped>(records, 0, 3);

        NativeStructMarshal.Call(Zero, new uintptr(3), box, new uintptr(120), Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            long* p = (long*)(nuint)a2;
            Assert.AreEqual(1L, p[5], "the second record's When.Sec at 40");
            Assert.AreEqual(2L, p[10]);

            view[2].When.Nsec = 99;
            p[5 + 2] = 7;
            return (new uintptr(80), Zero, Zero);
        });

        Assert.AreEqual(7L, view[1].Unused[0], "decoded into the array a slice shares");
        Assert.AreEqual(99L, view[2].When.Nsec, "a write made during the call is kept");
        Assert.AreEqual(0L, view[0].Unused[0]);
    }

    [TestMethod]
    public void AnElementAnotherGoroutineWritesDuringTheCallKeepsItsValue()
    {
        // readv(fd, &shared[0], 1) while another reader fills shared[1]: the copy reaches the end of the slice, and what
        // the kernel left alone is not written back over the other reader's element.
        slice<byte> one = new slice<byte>(4), two = new slice<byte>(8);
        slice<Iovec> shared = new slice<Iovec>(2);
        shared[0].Base = new ElemRefBox<byte>(one, 0);
        shared[0].Len = 4;
        ж<Iovec> first = new ElemRefBox<Iovec>(shared, 0);

        NativeStructMarshal.Call(new uintptr(19), new uintptr(5), first, new uintptr(1), Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            shared[1].Base = new ElemRefBox<byte>(two, 0);
            shared[1].Len = 8;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(8ul, shared[1].Len, "a write made during the call is kept");
        Assert.IsNotNull(shared[1].Base);
    }

    [TestMethod]
    public void ARecordAnotherGoroutineFillsDuringTheCallKeepsItsValue()
    {
        // recvfrom(fd, p, 0, &addresses[0], &n) while another reader's own call fills addresses[1]: the copy reaches the
        // end of the slice, and only the record the kernel wrote is written back. Then a call that writes nothing, made
        // through one variable of its own.
        slice<RawSockaddrAny> addresses = new slice<RawSockaddrAny>(3);

        for (nint i = 0; i < 3; i++)
            addresses[i] = new RawSockaddrAny();

        ж<RawSockaddrAny> first = new ElemRefBox<RawSockaddrAny>(addresses, 0);

        NativeStructMarshal.Call(new uintptr(45), new uintptr(5), Zero, Zero, Zero, first, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* at = (byte*)(nuint)a5;

            addresses[1].Addr.Family = 2;
            addresses[1].Addr.Data[1] = 22;
            addresses[1].Pad[4] = 44;

            *(ushort*)at = 10;
            at[2 + 3] = 33;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual((ushort)10, addresses[0].Addr.Family);
        Assert.AreEqual((sbyte)33, addresses[0].Addr.Data[3]);
        Assert.AreEqual((ushort)2, addresses[1].Addr.Family, "a write made during the call is kept");
        Assert.AreEqual((sbyte)22, addresses[1].Addr.Data[1]);
        Assert.AreEqual((sbyte)44, addresses[1].Pad[4]);
        Assert.AreEqual((ushort)0, addresses[2].Addr.Family);

        heap(new RawSockaddrAny(), out ж<RawSockaddrAny> one);

        NativeStructMarshal.Call(new uintptr(45), new uintptr(5), Zero, Zero, Zero, one, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            one.Value.Addr.Family = 2;
            return (Zero, Zero, new uintptr(4));
        });

        Assert.AreEqual((ushort)2, one.Value.Addr.Family, "a failed call writes nothing back");
    }

    [TestMethod]
    public void AFieldAnotherGoroutineWritesDuringTheCallKeepsItsValue()
    {
        // recvmsg(fd, &c.Message, 0) with the header as the first field of c, which c.Closed and c.Count follow: the
        // header and c are one address, so all of c is copied, and what the kernel left alone is not written back.
        // Then the same through &c itself, where the kernel writes one element of each kind of array too.
        foreach (bool throughHeader in new[] { true, false })
        {
            slice<byte> data = new slice<byte>(8), later = new slice<byte>(8);
            slice<Iovec> buffers = new slice<Iovec>(1);
            buffers[0].Base = new ElemRefBox<byte>(data, 0);
            buffers[0].Len = 8;

            ref Connection c = ref heap(new Connection(), out ж<Connection> connection);
            c.Message.Iov = new ElemRefBox<Iovec>(buffers, 0);
            c.Message.Iovlen = 1;

            ж<Msghdr> message = connection.of(ᏑMessage);
            ж<byte> control = new ElemRefBox<byte>(later, 0);
            uintptr argument = throughHeader ? message : connection;

            NativeStructMarshal.Call(new uintptr(47), new uintptr(5), argument, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
            {
                byte* at = (byte*)(nuint)a2;

                // Another goroutine, while the call blocks.
                connection.Value.Closed = true;
                connection.Value.Count = 7;
                connection.Value.Peer.Addr.Data[3] = 33;
                connection.Value.Peer.Pad[4] = 44;

                if (!throughHeader)
                    connection.Value.Message.Control = control;

                // The kernel: Flags, and through the whole struct Peer.Addr.Data[1] and Peer.Pad[5] (Peer at 72).
                *(int*)(at + 48) = 0x20;

                if (!throughHeader)
                {
                    at[72 + 2 + 1] = 11;
                    at[72 + 16 + 5] = 55;
                }

                return (Zero, Zero, Zero);
            });

            string by = throughHeader ? "through the header" : "through the struct";
            Assert.AreEqual(0x20, connection.Value.Message.Flags, by);
            Assert.IsTrue(connection.Value.Closed, by);
            Assert.AreEqual((nint)7, connection.Value.Count, by);
            Assert.AreEqual((sbyte)33, connection.Value.Peer.Addr.Data[3], by);
            Assert.AreEqual((sbyte)44, connection.Value.Peer.Pad[4], by);

            if (throughHeader)
                continue;

            Assert.AreSame(control, connection.Value.Message.Control);
            Assert.AreEqual((sbyte)11, connection.Value.Peer.Addr.Data[1]);
            Assert.AreEqual((sbyte)55, connection.Value.Peer.Pad[5]);
        }
    }

    [TestMethod]
    public void ACallThatKeepsItsArgumentIsRefused()
    {
        // set_robust_list: the kernel reads the list after the call returns, when a copy is gone.
        heap(new Iovec(), out ж<Iovec> box);
        uint number = RuntimeInformation.ProcessArchitecture is Architecture.X64 ? 273u : 99u;
        bool invoked = false;

        PanicException panic = Assert.ThrowsException<PanicException>(() =>
            NativeStructMarshal.Call(new uintptr(number), box, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
            {
                invoked = true;
                return (Zero, Zero, Zero);
            }));

        StringAssert.Contains(panic.Message, "Iovec");
        StringAssert.Contains(panic.Message, "Base");
        Assert.IsFalse(invoked, "the call must not run");
    }

    [DllImport("libc", EntryPoint = "syscall", SetLastError = true)]
    private static extern nint linuxSyscall(nint number, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6);

    [DllImport("libc", EntryPoint = "socketpair")]
    private static extern int socketpair(int domain, int type, int protocol, int* sockets);

    [DllImport("libc", EntryPoint = "close")]
    private static extern int close(int fd);

    private static (uintptr, uintptr, uintptr) kernel(uintptr num, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6)
    {
        nint r = linuxSyscall((nint)(nuint)num, (nint)(nuint)a1, (nint)(nuint)a2, (nint)(nuint)a3, (nint)(nuint)a4, (nint)(nuint)a5, (nint)(nuint)a6);
        return (new uintptr((nuint)r), Zero, new uintptr(r < 0 ? (nuint)Marshal.GetLastPInvokeError() : 0));
    }

    [TestMethod]
    public void TheLinuxKernelSendsAndReceivesThroughMessageHeaders()
    {
        if (!OperatingSystem.IsLinux())
            Assert.Inconclusive("the real sendmsg and recvmmsg are Linux's");

        bool x64 = RuntimeInformation.ProcessArchitecture is Architecture.X64;
        uintptr sendmsg = new(x64 ? 46u : 211u), recvmmsg = new(x64 ? 299u : 243u);

        int* fds = stackalloc int[2];
        Assert.AreEqual(0, socketpair(1 /* AF_UNIX */, 2 /* SOCK_DGRAM */, 0, fds));

        try
        {
            foreach (string text in new[] { "first", "second!" })
            {
                // One message out of two buffers: its first letter, then the rest.
                slice<byte> data = new @string(text);
                slice<Iovec> parts = new slice<Iovec>(2);
                parts[0].Base = new ElemRefBox<byte>(data, 0);
                parts[0].Len = 1;
                parts[1].Base = new ElemRefBox<byte>(data, 1);
                parts[1].Len = (ulong)text.Length - 1;

                ref Msghdr h = ref heap(new Msghdr(), out ж<Msghdr> message);
                h.Iov = new ElemRefBox<Iovec>(parts, 0);
                h.Iovlen = 2;

                (uintptr sent, _, uintptr errno) = NativeStructMarshal.Call(sendmsg, new uintptr((uint)fds[0]), message, Zero, Zero, Zero, Zero, kernel);
                Assert.AreEqual(Zero, errno, $"sendmsg answered errno {errno}");
                Assert.AreEqual((nuint)text.Length, (nuint)sent);
            }

            // Both messages in one call, as x/net's ReadBatch makes it.
            slice<byte> one = new slice<byte>(16), two = new slice<byte>(16);
            slice<Iovec> into = new slice<Iovec>(2);
            into[0].Base = new ElemRefBox<byte>(one, 0);
            into[0].Len = 16;
            into[1].Base = new ElemRefBox<byte>(two, 0);
            into[1].Len = 16;

            slice<Mmsghdr> batch = new slice<Mmsghdr>(2);
            batch[0].Hdr.Iov = new ElemRefBox<Iovec>(into, 0);
            batch[0].Hdr.Iovlen = 1;
            batch[1].Hdr.Iov = new ElemRefBox<Iovec>(into, 1);
            batch[1].Hdr.Iovlen = 1;

            ж<Mmsghdr> first = new ElemRefBox<Mmsghdr>(batch, 0);
            (uintptr got, _, uintptr failed) = NativeStructMarshal.Call(recvmmsg, new uintptr((uint)fds[1]), first, new uintptr(2), Zero, Zero, Zero, kernel);

            Assert.AreEqual(Zero, failed, $"recvmmsg answered errno {failed}");
            Assert.AreEqual((nuint)2, (nuint)got);
            Assert.AreEqual("first", ((@string)one[..(int)batch[0].Len]).ToString());
            Assert.AreEqual("second!", ((@string)two[..(int)batch[1].Len]).ToString());
        }
        finally
        {
            close(fds[0]);
            close(fds[1]);
        }
    }

    [TestMethod]
    public void AnUnresolvedTokenReachesTheKernelUnchanged()
    {
        // Tagged by construction (bit 63 set, bit 47 clear) and never registered: a MISS.
        uintptr miss = new(unchecked((nuint)((1UL << 63) | (0x1234UL << 32))));
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken((nuint)miss));

        uintptr received = Zero;

        NativeStructMarshal.Call(new uintptr(1), miss, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            received = a1;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(miss, received, "a miss keeps the token, so the kernel answers EFAULT as before");
    }

    [TestMethod]
    public void AnUnprovableShapeReachesTheKernelUnchanged()
    {
        heap(new NoDims(), out ж<NoDims> box);
        uintptr token = box;
        uintptr received = Zero;

        NativeStructMarshal.Call(new uintptr(1), token, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            received = a1;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(token, received);
    }

    [TestMethod]
    public void OrdinaryArgumentsAreNotTokensAndTheSameTokenIsOneBuffer()
    {
        Assert.IsFalse(NativeStructMarshal.AnyToken(new uintptr(1), new uintptr(unchecked((nuint)(-1L))), new uintptr(0x5401),
                                                    new uintptr(unchecked((nuint)(-100L))), Zero, new uintptr((nuint)0x7FFF_FFFF_F000)));

        heap(new Termios(), out ж<Termios> box);
        uintptr token = box;

        NativeStructMarshal.Call(new uintptr(1), token, token, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            Assert.AreEqual(a1, a2, "one box, one buffer");
            *(uint*)(nuint)a2 = 5;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(5u, box.Value.Iflag);
    }

    [TestMethod]
    public void ATypeDefinedOverAStructCrossesAsThatStruct()
    {
        ref DefinedTermios termios = ref heap(new DefinedTermios(), out ж<DefinedTermios> box);
        termios.Cc[5] = 7;
        termios.Ispeed = 0xCAFE;

        Assert.AreEqual(NativeStructMarshal.MarshalledSizeOf(typeof(Termios)), NativeStructMarshal.MarshalledSizeOf(typeof(DefinedTermios)));

        NativeStructMarshal.Call(new uintptr(16), new uintptr(1), new uintptr(0x5401), box, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            Assert.IsFalse(ManagedPointerTokens.IsTaggedToken((nuint)a3), "the kernel receives an address");
            byte* p = (byte*)(nuint)a3;
            Assert.AreEqual((byte)7, p[17 + 5], "Cc[5] at 22");
            Assert.AreEqual(0xCAFEu, *(uint*)(p + 36), "Ispeed at 36");
            *(uint*)(p + 12) = 0x8A3B;
            p[17] = 3;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual(0x8A3Bu, box.Value.Lflag);
        Assert.AreEqual((byte)3, box.Value.Cc[0]);
        Assert.AreEqual((byte)7, box.Value.Cc[5]);
    }

    [TestMethod]
    public void AFieldOfADefinedTypeLiesAtGoOffsets()
    {
        ref HoldsDefined holder = ref heap(new HoldsDefined(), out ж<HoldsDefined> box);
        holder.Head = 1;
        holder.Settings.Cc[2] = 4;

        NativeStructMarshal.Call(new uintptr(1), box, Zero, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* p = (byte*)(nuint)a1;
            Assert.AreEqual(1u, *(uint*)p);
            Assert.AreEqual((byte)4, p[4 + 17 + 2]);
            p[4 + 17 + 18] = 9;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual((byte)9, box.Value.Settings.Cc[18]);
        Assert.AreEqual(1u, box.Value.Head);
    }

    [TestMethod]
    public void ADefinedMessageHeaderCrossesWithWhatItsPointersName()
    {
        slice<byte> name = new slice<byte>(16);
        ref DefinedMsghdr h = ref heap(new DefinedMsghdr(), out ж<DefinedMsghdr> box);
        h.Name = new ElemRefBox<byte>(name, 0);
        h.Namelen = 16;

        NativeStructMarshal.Call(new uintptr(47), new uintptr(5), box, Zero, Zero, Zero, Zero, (num, a1, a2, a3, a4, a5, a6) =>
        {
            byte* m = (byte*)(nuint)a2;
            Assert.AreEqual(16u, *(uint*)(m + 8), "Namelen at 8");
            **(byte**)m = 2;
            *(uint*)(m + 8) = 7;
            return (Zero, Zero, Zero);
        });

        Assert.AreEqual((byte)2, name[0]);
        Assert.AreEqual(7u, box.Value.Namelen);
    }

    [TestMethod]
    public void MemoryIsNotReadAsADefinedTypeWhoseStructHoldsReferences()
    {
        // (*termios)(unsafe.Pointer(p)) over bytes: the array is bytes there and a reference in the CLR value, so a read decodes.
        Assert.IsNotNull(GoReflect.ClrLayoutMismatch(typeof(Termios)));
        Assert.AreEqual(GoReflect.ClrLayoutMismatch(typeof(Termios)), GoReflect.ClrLayoutMismatch(typeof(DefinedTermios)));
        Assert.AreEqual(GoReflect.ClrLayoutMismatch(typeof(Termios)), GoReflect.ClrLayoutMismatch(typeof(DefinedTwice)));
    }
}

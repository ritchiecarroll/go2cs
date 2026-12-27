namespace go;

using fmt = fmt_package;
using os = os_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct iovec {
    internal @unsafe.Pointer @base;
    internal uint64 n;
}

partial struct raw /*global::go.unsafe_package.Pointer*/;

partial struct iovec2 {
    internal raw @base;
    internal uint64 n;
}

partial struct msghdr {
    internal @unsafe.Pointer name;
    internal uint32 namelen;
    internal @unsafe.Pointer iov;
    internal uint64 iovlen;
    internal @unsafe.Pointer control;
    internal uint64 conlen;
    internal int32 flags;
}

[global::go.golib.GoInlineLayout(Size = 40, Align = 1), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct ifreq {
    [FieldOffset(0)] internal array16<byte> name;
    [FieldOffset(16)] internal array24<byte> data;
}

partial struct ifconf {
    internal int32 size;
    internal @unsafe.Pointer req;
}

partial struct Δrecord {
    internal @string name;
    internal uint32 word;
    internal byte c;
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 2), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct header {
    [FieldOffset(0)] internal uint16 id;
    [FieldOffset(2)] internal array6<byte> body;
}

internal static uintptr check(@string name, uintptr trap, uintptr a, uintptr b, uintptr c) {
    var (r, _, e) = syscall.Syscall(trap, a, b, c);
    if (e != 0) {
        fmt.Println(name, "errno", e);
    }
    return r;
}

internal static void vectors(nint r, nint w) {
    ref var @fixed = ref heap(new array<byte>(5), out var Ꮡfixed);
    copy(@fixed[..], "fixed"u8);
    var list = slice<byte>("0123456789"u8);
    var rec = Ꮡ(new Δrecord(name: "a name", word: 0x64636261, c: (byte)'!'));
    var @out = slice<iovec>([
        new(@unsafe.Pointer.FromPinnedBox(Ꮡfixed), 5),
        new(@unsafe.Pointer.FromPinnedBox(Ꮡ(list, 3)), 4),
        new(default, 0),
        new(@unsafe.Pointer.FromPinnedBox(rec.Ꮡword), 4),
        new(@unsafe.Pointer.FromPinnedBox(rec.Ꮡc), 1)
    ]);
    fmt.Println("writev", check("writev", syscall.SYS_WRITEV, (uintptr)w, (uintptr)Ꮡ(@out, 0), (uintptr)len(@out)));
    var buf = new slice<byte>(64);
    var (n, err) = syscall.Read(r, buf);
    fmt.Printf("%q %v\n"u8, buf.slice(0, n), err);

    syscall.Write(w, slice<byte>("ABCDEFGHIJKLMNOP"u8));
    ref var @in = ref heap<array<iovec>>(array<iovec>([new(@unsafe.Pointer.FromPinnedBox(rec.Ꮡword), 4), new(@unsafe.Pointer.FromPinnedBox(Ꮡ(list, 1)), 2), new(@unsafe.Pointer.FromPinnedBox(Ꮡfixed), 5)]), out var Ꮡin);
    fmt.Println("readv", check("readv", syscall.SYS_READV, (uintptr)r, (uintptr)Ꮡin, 3));
    fmt.Printf("%x %q %q %q\n"u8, rec.word, list, @fixed, rec.name);
    fmt.Println("kept", @in[0].@base == @unsafe.Pointer.FromPinnedBox(rec.Ꮡword), @in[2].@base == @unsafe.Pointer.FromPinnedBox(Ꮡfixed));

    var h = Ꮡ(new header());
    ref var one = ref heap<iovec2>(new iovec2((raw)@unsafe.Pointer.FromPinnedBox(h), (uint64)/* unsafe.Sizeof(*h) */ (uintptr)8), out var Ꮡone);
    n = (nint)check("readv", syscall.SYS_READV, (uintptr)r, (uintptr)Ꮡone, 1);
    fmt.Printf("readv %d %x %q\n"u8, n, h.id, h.Ꮡbody.ΔInlineSlice<byte>().slice(0, n - 2));
}

internal static void messages() { GoFrame ᒐ = default; try {
    ref var pair = ref heap<array<nint>>(out var Ꮡpair);
    (pair, var err) = syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.Close, pair[0], ref ᒐ);
    defer(syscall.Close, pair[1], ref ᒐ);

    var sent = Ꮡ(new header(id: 0x4241, body: new array6<byte>((byte)'m', (byte)'s', (byte)'g', (byte)'1', (byte)'2', (byte)'3')));
    var tail = slice<byte>("tail"u8);
    ref var iov = ref heap<array<iovec>>(array<iovec>([new(@unsafe.Pointer.FromPinnedBox(sent), 8), new(@unsafe.Pointer.FromPinnedBox(Ꮡ(tail, 0)), 4)]), out var Ꮡiov);
    var m = Ꮡ(new msghdr(iov: @unsafe.Pointer.FromPinnedBox(Ꮡiov.at<iovec>(0)), iovlen: 2));
    fmt.Println("sendmsg", check("sendmsg", syscall.SYS_SENDMSG, (uintptr)pair[0], (uintptr)m, 0));

    var got = Ꮡ(new header());
    ref var rest = ref heap(new array<byte>(16), out var Ꮡrest);
    ref var from = ref heap(new array<byte>(110), out var Ꮡfrom);
    var back = slice<iovec>([new(@unsafe.Pointer.FromPinnedBox(got), 8), new(@unsafe.Pointer.FromPinnedBox(Ꮡrest), 16)]);
    m = Ꮡ(new msghdr(name: @unsafe.Pointer.FromPinnedBox(Ꮡfrom), namelen: 110, iov: @unsafe.Pointer.FromPinnedBox(Ꮡ(back, 0)), iovlen: 2, flags: -1));
    var n = check("recvmsg", syscall.SYS_RECVMSG, (uintptr)pair[1], (uintptr)m, 0);
    fmt.Printf("recvmsg %d %x %q %q flags %d name %d\n"u8, n, got.id, got.body.ΔCopy(), rest.slice(0, (nint)(n - 8)), m.flags, m.namelen);
    fmt.Println("kept", @unsafe.Pointer.ToArray<byte>(m.name, 110) == Ꮡfrom, m.control == nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void interfaces() { GoFrame ᒐ = default; try {
    var (s, err) = syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.Close, s, ref ᒐ);
    var list = new slice<ifreq>(32, () => new());
    ref var c = ref heap<ifconf>(new ifconf(size: (int32)((uintptr)len(list) * /* unsafe.Sizeof(list[0]) */ (uintptr)40), req: @unsafe.Pointer.FromPinnedBox(Ꮡ(list, 0))), out var Ꮡc);
    check("ifconf", syscall.SYS_IOCTL, (uintptr)s, syscall.SIOCGIFCONF, (uintptr)Ꮡc);
    nint count = (nint)c.size / (nint)/* unsafe.Sizeof(list[0]) */ (uintptr)40;
    fmt.Println("interfaces", count);
    foreach (var (_, vᴛ1) in range(list.slice(0, count))) {
        ref var r = ref heap(new ifreq(), out var Ꮡr);
        r = vᴛ1;

        nint n = 0;
        while (r.name[n] != 0) {
            n++;
        }
        fmt.Println((@string)(Ꮡr.Ꮡname.ΔInlineSlice<byte>().slice(0, n)), Ꮡr.Ꮡdata.ΔInlineSlice<byte>()[4..8]);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    array<nint> p = new(2);
    var err = syscall.Pipe(p[..]); if (err != nil) {
        throw panic(err);
    }
    vectors(p[0], p[1]);
    syscall.Close(p[0]);
    syscall.Close(p[1]);
    messages();
    interfaces();

    ref var bad = ref heap<iovec>(new iovec((@unsafe.Pointer)(uintptr)8, 4), out var Ꮡbad);
    var ᴋ0 = Ꮡbad;
        var (_, _, e) = syscall.Syscall(syscall.SYS_WRITEV, os.Stdout.Fd(), (uintptr)ᴋ0, 1);
    System.GC.KeepAlive(ᴋ0);
    fmt.Println("fault", e);
}

} // end main_package

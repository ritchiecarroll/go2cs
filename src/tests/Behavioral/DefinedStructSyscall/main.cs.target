namespace go;

using fmt = fmt_package;
using os = os_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct termios /*global::go.syscall_package.Termios*/;
public partial struct utsname /*global::go.syscall_package.Utsname*/;
partial struct again /*utsname*/;
partial struct sysinfo /*global::go.syscall_package.Sysinfo_t*/;
partial struct stat /*global::go.syscall_package.Stat_t*/;
public partial struct timeval /*global::go.syscall_package.Timeval*/;
partial struct iovec /*global::go.syscall_package.Iovec*/;
partial struct iovec2 /*iovec*/;
partial struct msghdr /*global::go.syscall_package.Msghdr*/;
partial struct epollEvent /*global::go.syscall_package.EpollEvent*/;
partial struct inet4 /*global::go.syscall_package.RawSockaddrInet4*/;
partial struct anyAddr /*global::go.syscall_package.RawSockaddrAny*/;

partial struct machine {
    public array<byte> Tag = new(4);
    public timeval Now;
    public utsname Name;
}
partial struct host /*machine*/;

partial struct written {
    public uint32 Iflag, Oflag, Cflag, Lflag;
    public uint8 Line;
    public array<uint8> Cc = new(32);
    public uint32 Ispeed, Ospeed;
}
partial struct own /*written*/;

internal static @string text<T>(slice<T> b)
    where T : /* int8 | uint8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    @string s = "";
    foreach (var (_, c) in range(b)) {
        if (AreEqual(c, builtin.ConvertToType<T>(0))) {
            break;
        }
        s += ((@string)(rune)builtin.ConvertToUInt64<T>(c));
    }
    return s;
}

internal static partial void section(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("section.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);
    fmt.Println("--", name);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static (uintptr, syscall.Errno) call(uintptr trap, uintptr a, uintptr b, uintptr c) {
    var (n, _, e) = syscall.Syscall(trap, a, b, c);
    return (n, e);
}

internal static void names() {
    var u = @new<utsname>();
    var ᴋ0 = u;
        var (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ0, 0, 0);
    System.GC.KeepAlive(ᴋ0);
    fmt.Println("new", e, text((~u).Sysname[..]));

    ref var v = ref heap(new utsname(), out var Ꮡv);
    var ᴋ1 = Ꮡv;
        (_, _, e) = syscall.RawSyscall(syscall.SYS_UNAME, (uintptr)ᴋ1, 0, 0);
    System.GC.KeepAlive(ᴋ1);
    fmt.Println("raw", e, text(v.Sysname[..]), v == u.Value);

    ref var a = ref heap(new again(), out var Ꮡa);
    var ᴋ2 = Ꮡa;
        (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ2, 0, 0);
    System.GC.KeepAlive(ᴋ2);
    fmt.Println("defined twice", e, text(a.Sysname[..]));

    var list = new slice<utsname>(2, () => new());
    var ᴋ3 = Ꮡ(list, 1);
        (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ3, 0, 0);
    System.GC.KeepAlive(ᴋ3);
    fmt.Println("element", e, text(list[1].Sysname[..]), list[0].Sysname[0]);

    ref var p = ref heap(new syscall.Utsname(), out var Ꮡp);
    var ᴋ4 = Ꮡp;
        (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ4, 0, 0);
    System.GC.KeepAlive(ᴋ4);
    fmt.Println("the struct itself", e, p == ((syscall.Utsname)v));

    ref var h = ref heap<host>(new host(new machine(Tag: array<byte>([1, 2, 3, 4]))), out var Ꮡh);
    var ᴋ5 = Ꮡh.of(host.ᏑName);
        (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ5, 0, 0);
    System.GC.KeepAlive(ᴋ5);
    var ᴋ6 = Ꮡh.of(host.ᏑNow);
        var (_, _, e2) = syscall.Syscall(syscall.SYS_GETTIMEOFDAY, (uintptr)ᴋ6, 0, 0);
    System.GC.KeepAlive(ᴋ6);
    fmt.Println("field", e, e2, text(h.Name.Sysname[..]), h.Now.Sec > 1000, h.Tag.Clone());
}

internal static void answers() { GoFrame ᒐ = default; try {
    ref var s = ref heap(new sysinfo(), out var Ꮡs);
    var ᴋ7 = Ꮡs;
        var (_, _, e) = syscall.Syscall(syscall.SYS_SYSINFO, (uintptr)ᴋ7, 0, 0);
    System.GC.KeepAlive(ᴋ7);
    fmt.Println("sysinfo", e, s.Totalram > 0, s.Unit > 0);

    var (f, err) = os.Open("/");
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    var fʗ1 = f;
    defer(() => fʗ1.Close(), ref ᒐ);
    ref var st = ref heap(new stat(), out var Ꮡst);
    var ᴋ8 = Ꮡst;
        (_, _, e) = syscall.Syscall(syscall.SYS_FSTAT, f.Fd(), (uintptr)ᴋ8, 0);
    System.GC.KeepAlive(ᴋ8);
    fmt.Println("fstat", e, (st.Mode & (uint32)syscall.S_IFMT) == syscall.S_IFDIR, st.Nlink > 0);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void terminal() { GoFrame ᒐ = default; try {
    var (f, err) = os.Open("/dev/ptmx");
    if (err != nil) {
        fmt.Println("no pseudo terminal");
        return;
    }
    var fʗ1 = f;
    defer(() => fʗ1.Close(), ref ᒐ);
    ref var t = ref heap(new termios(), out var Ꮡt);
    var (_, e) = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, (uintptr)Ꮡt);
    fmt.Println("get", e, t.Cflag, t.Cc.Clone());
    t.Cc[3] = 9;
    t.Lflag &= unchecked((uint32)~(uint32)(syscall.ECHO));
    (_, e) = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCSETS, (uintptr)Ꮡt);
    ref var plain = ref heap(new syscall.Termios(), out var Ꮡplain);
    var (_, e2) = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, (uintptr)Ꮡplain);
    fmt.Println("set", e, e2, plain.Cc.Clone(), plain.Lflag == t.Lflag);
    ref var o = ref heap(new own(), out var Ꮡo);
    (_, e) = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, (uintptr)Ꮡo);
    fmt.Println("written out", e, o.Cc == plain.Cc, o.Lflag == t.Lflag);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void vectors() {
    array<nint> p = new(2);
    var errΔ1 = syscall.Pipe(p[..]); if (errΔ1 != nil) {
        fmt.Println(errΔ1);
        return;
    }
    var (r, w) = ((uintptr)p[0], (uintptr)p[1]);
    var @out = slice<byte>("onetwothree"u8);
    var v = slice<iovec2>([new(new syscall.Iovec(Base: Ꮡ(@out, 0), Len: 3)), new(new syscall.Iovec(Base: Ꮡ(@out, 6), Len: 5))]);
    var (n, e) = call(syscall.SYS_WRITEV, w, (uintptr)Ꮡ(v, 0), 2);
    fmt.Println("writev", n, e);
    syscall.SetNonblock(p[0], true);
    var @in = new slice<byte>(10);
    ref var one = ref heap<iovec>(new iovec(new syscall.Iovec(Base: Ꮡ(@in, 1), Len: 9)), out var Ꮡone);
    (n, e) = call(syscall.SYS_READV, r, (uintptr)Ꮡone, 1);
    fmt.Println("readv", n, e, text(@in[1..]), one.Base == Ꮡ(@in, 1));

    syscall.Write(p[1], slice<byte>("release"u8));
    ref var u = ref heap(new utsname(), out var Ꮡu);
    (n, e) = call(syscall.SYS_READ, r, (uintptr)Ꮡu.at(utsname.ᏑRelease, 0), 65);
    fmt.Println("into an array of it", n, e, text(u.Release[..]));

    ref var h = ref heap<host>(new host(new machine(Tag: array<byte>([(byte)'t', (byte)'a', (byte)'g', (byte)'!']))), out var Ꮡh);
    h.Now.Sec = 7;
    h.Name.Sysname[1] = 5;
    (n, e) = call(syscall.SYS_WRITE, w, (uintptr)Ꮡh, 26);
    var got = new slice<byte>(30);
    var (m, err) = syscall.Read(p[0], got);
    fmt.Println("written as bytes", n, e, m, err, got);

    (var ep, err) = syscall.EpollCreate1(0);
    fmt.Println(err);
    ref var ev = ref heap<epollEvent>(new epollEvent(new syscall.EpollEvent(Events: syscall.EPOLLIN, Fd: 77)), out var Ꮡev);
    var ᴋ9 = Ꮡev;
        (_, _, e) = syscall.Syscall6(syscall.SYS_EPOLL_CTL, (uintptr)ep, syscall.EPOLL_CTL_ADD, r, (uintptr)ᴋ9, 0, 0);
    System.GC.KeepAlive(ᴋ9);
    syscall.Write(p[1], slice<byte>("x"u8));
    var evs = new slice<epollEvent>(3);
    var ᴋ10 = Ꮡ(evs, 0);
        (n, _, var e2) = syscall.Syscall6(syscall.SYS_EPOLL_PWAIT, (uintptr)ep, (uintptr)ᴋ10, 3, 0, 0, 0);
    System.GC.KeepAlive(ᴋ10);
    fmt.Println("epoll", e, n, e2, evs[0].Events, evs[0].Fd);
}

internal static void messages() {
    var (sp, err) = syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0);
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    var @out = slice<byte>("message"u8);
    ref var ov = ref heap<iovec>(new iovec(new syscall.Iovec(Base: Ꮡ(@out, 0), Len: 7)), out var Ꮡov);
    ref var oh = ref heap<msghdr>(new msghdr(new syscall.Msghdr(Iov: Ꮡov.Reinterpret<iovec, syscall.Iovec>(), Iovlen: 1)), out var Ꮡoh);
    var (n, e) = call(syscall.SYS_SENDMSG, (uintptr)sp[0], (uintptr)Ꮡoh, 0);
    fmt.Println("sendmsg", n, e);
    var @in = new slice<byte>(4);
    ref var iv = ref heap<syscall.Iovec>(new syscall.Iovec(Base: Ꮡ(@in, 0), Len: 4), out var Ꮡiv);
    ref var ih = ref heap<msghdr>(new msghdr(new syscall.Msghdr(Iov: Ꮡiv, Iovlen: 1)), out var Ꮡih);
    (n, e) = call(syscall.SYS_RECVMSG, (uintptr)sp[1], (uintptr)Ꮡih, 0);
    fmt.Println("recvmsg", n, e, (@string)@in, ih.Flags == syscall.MSG_TRUNC, ih.Iov == Ꮡiv);

    (var s, err) = syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0);
    fmt.Println(err);
    ref var sa = ref heap<inet4>(new inet4(new syscall.RawSockaddrInet4(Family: syscall.AF_INET, Addr: array<byte>([127, 0, 0, 1]))), out var Ꮡsa);
    (_, e) = call(syscall.SYS_BIND, (uintptr)s, (uintptr)Ꮡsa, syscall.SizeofSockaddrInet4);
    ref var got = ref heap(new inet4(), out var Ꮡgot);
    ref var l = ref heap<uint32>((uint32)syscall.SizeofSockaddrInet4, out var Ꮡl);
    var (_, e2) = call(syscall.SYS_GETSOCKNAME, (uintptr)s, (uintptr)Ꮡgot, (uintptr)Ꮡl);
    fmt.Println("bind", e, e2, got.Family, got.Port != 0, got.Addr.Clone(), l);
    ref var a = ref heap(new anyAddr(), out var Ꮡa);
    l = (uint32)/* unsafe.Sizeof(a) */ (uintptr)112;
    (_, e) = call(syscall.SYS_GETSOCKNAME, (uintptr)s, (uintptr)Ꮡa, (uintptr)Ꮡl);
    fmt.Println("getsockname", e, a.Addr.Family, a.Addr.Data[2], l);
}

internal static void bytes() {
    ref var t = ref heap(new termios(), out var Ꮡt);
    t.Cc[3] = 5;
    t.Iflag = 0x01020304;
    var b = new slice<byte>(60);
    nint n = copy(b, @unsafe.GoImage(Ꮡt).slice());
    fmt.Println("out", n, b[..4], b[20]);
    b[21] = 9;
    copy(@unsafe.GoImage(Ꮡt).slice(), b);
    fmt.Println("in", t.Cc[3], t.Cc[4]);

    ref var o = ref heap(new own(), out var Ꮡo);
    o.Cc[3] = 6;
    copy(b, @unsafe.GoImage(Ꮡo).slice());
    b[21] = 7;
    copy(@unsafe.GoImage(Ꮡo).slice(), b);
    fmt.Println("written out", b[20], o.Cc[3], o.Cc[4]);

    var c = new slice<byte>(64);
    var p = Ꮡ(c, 0).Reinterpret<byte, termios>();
    p.of(termios.ᏑCc).ElementRef(3) = 8;
    p.Ospeed = 0x0a0b0c0d;
    fmt.Println("over a slice", c[20..22], c[56..60], p.of(termios.ᏑCc).slice(0, 5));
}

internal static void mapped() { GoFrame ᒐ = default; try {
    var (mem, err) = syscall.Mmap(-1, 0, 4096, (nint)((nint)syscall.PROT_READ | (nint)syscall.PROT_WRITE), (nint)((nint)syscall.MAP_ANON | (nint)syscall.MAP_PRIVATE));
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    defer(syscall.Munmap, mem, ref ᒐ);
    copy(mem[65..], "node"u8);
    var u = Ꮡ(mem, 0).Reinterpret<byte, utsname>();
    fmt.Println("read", text(u.of(utsname.ᏑNodename).slice()), u.of(utsname.ᏑNodename).ElementRef(1));
    u.of(utsname.ᏑRelease).ElementRef(0) = (int8)'r';
    fmt.Println("field", mem[130]);
    var ᴋ11 = u;
        var (_, _, e) = syscall.Syscall(syscall.SYS_UNAME, (uintptr)ᴋ11, 0, 0);
    System.GC.KeepAlive(ᴋ11);
    fmt.Println("call", e, text(mem[..10]), text(u.of(utsname.ᏑSysname).slice()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    section("names", names);
    section("answers", answers);
    section("terminal", terminal);
    section("vectors", vectors);
    section("messages", messages);
    section("bytes", bytes);
    section("mapped", mapped);
}

} // end main_package

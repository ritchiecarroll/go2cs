namespace go;

using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using atomic = sync.atomic_package;
using syscall = syscall_package;
using time = time_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using sync;

partial class main_package {

partial struct pair {
    internal int64 sec, nsec;
}

partial struct T {
    internal @string s;
    internal uint32 word;
    internal array<byte> b = new(1);
    internal int32 n;
    internal uint32 size;
    internal pair ts;
    internal uint64 r;
    internal ж<T> next;
    internal byte c;
    internal inner stat;
}

partial struct inner {
    internal @string name;
    internal int32 val;
    internal uint16 last;
}

partial struct iovec {
    internal ж<byte> @base;
    internal uint64 len;
}

internal static UntypedInt futexWait => 128;
internal static UntypedInt futexWake => 129;
internal static UntypedInt fionread => 0x541B;

internal static void churn() {
    slice<slice<byte>> keep = default;
    for (nint i = 0; i < 200; i++) {
        keep = append(keep, new slice<byte>(4096));
    }
    runtime.GC();
    runtime.KeepAlive(keep);
}

internal static uintptr call(@string name, uintptr trap, uintptr a, uintptr b, uintptr c) {
    var (r, _, e) = syscall.Syscall(trap, a, b, c);
    if (e != 0) {
        fmt.Println(name, e);
    }
    return r;
}

internal static partial void doors(@string title, ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    array<nint> p = new(2);
    var errΔ1 = syscall.Pipe(p[..]); if (errΔ1 != nil) {
        throw panic(errΔ1);
    }
    t.c = (byte)'q';
    fmt.Println(title, "write", call("write", syscall.SYS_WRITE, (uintptr)p[1], (uintptr)Ꮡt.Ꮡc, 1));
    fmt.Println(title, "ioctl", call("ioctl", syscall.SYS_IOCTL, (uintptr)p[0], fionread, (uintptr)Ꮡt.Ꮡn), t.n);
    t.c = 0;
    fmt.Println(title, "read", call("read", syscall.SYS_READ, (uintptr)p[0], (uintptr)Ꮡt.Ꮡc, 1), (@string)t.c);

    call("clock", syscall.SYS_CLOCK_GETTIME, 0, (uintptr)Ꮡt.Ꮡts, 0);
    var d = time.Now().Unix() - t.ts.sec;
    fmt.Println(title, "clock", d >= 0 && d < 5, t.ts.nsec >= 0);

    t.size = 4;
    t.n = -1;
    var (s, err) = syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0);
    if (err != nil) {
        throw panic(err);
    }
    var ᴋ0 = Ꮡt.Ꮡn;
    var ᴋ1 = Ꮡt.Ꮡsize;
        var (_, _, e) = syscall.Syscall6(syscall.SYS_GETSOCKOPT, (uintptr)s, syscall.SOL_SOCKET, syscall.SO_TYPE, (uintptr)ᴋ0, (uintptr)ᴋ1, 0);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
    fmt.Println(title, "getsockopt", e, t.n, t.size);
    t.stat.val = 1;
    var ᴋ2 = Ꮡt.Ꮡstat.Ꮡval;
        (_, _, e) = syscall.RawSyscall6(syscall.SYS_SETSOCKOPT, (uintptr)s, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, (uintptr)ᴋ2, 4, 0);
    System.GC.KeepAlive(ᴋ2);
    var (got, _) = syscall.GetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_REUSEADDR);
    fmt.Println(title, "setsockopt", e, got);
    syscall.Close(s);

    t.c = (byte)'v';
    ref var io = ref heap<array<iovec>>(array<iovec>([new(Ꮡt.Ꮡc, 1), new(Ꮡt.Ꮡword.Reinterpret<uint32, byte>(), 4)]), out var Ꮡio);
    atomic.StoreUint32(Ꮡt.Ꮡword, 0x64636261);
    fmt.Println(title, "writev", call("writev", syscall.SYS_WRITEV, (uintptr)p[1], (uintptr)Ꮡio.at<iovec>(0), 2));
    var buf = new slice<byte>(5);
    syscall.Read(p[0], buf);
    fmt.Println(title, "writev", (@string)buf);
    var one = Ꮡ(new iovec(Ꮡt.Ꮡc, 1));
    syscall.Write(p[1], slice<byte>("w"u8));
    fmt.Println(title, "readv", call("readv", syscall.SYS_READV, (uintptr)p[0], (uintptr)one, 1), (@string)t.c);

    atomic.StoreUint32(Ꮡt.Ꮡword, 0);
    var done = new channel<uintptr>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("doors.func1")] () => {
        while (atomic.LoadUint32(Ꮡt.Ꮡword) == 0) {
            var ᴋ3 = Ꮡt.Ꮡword;
                        syscall.Syscall6(syscall.SYS_FUTEX, (uintptr)ᴋ3, futexWait, 0, 0, 0, 0);
            System.GC.KeepAlive(ᴋ3);
        }
        doneʗ1.ᐸꟷ(1);
    });
    time.Sleep(20 * time.Millisecond);
    churn();
    atomic.StoreUint32(Ꮡt.Ꮡword, 1);
    for (var woken = (uintptr)0; woken == 0; ) {
        var ᴋ4 = Ꮡt.Ꮡword;
                (woken, _, _) = syscall.Syscall(syscall.SYS_FUTEX, (uintptr)ᴋ4, futexWake, 1);
        System.GC.KeepAlive(ᴋ4);
        if (woken == 0) {
            var doneᴛ1 = done;
            switch (builtin.trySelect(ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
            case 0 when doneᴛ1.ꟷᐳ(out _): {
                fmt.Println(title, "futex done");
                goto next;
                break;
            }
            default: {
                break;
            }}
        }
    }
    ᐸꟷ(done);
    fmt.Println(title, "futex done");
next:
    t.n = 0;
    var word = (uintptr)Ꮡt.Ꮡword + /* unsafe.Offsetof(t.n) */ (uintptr)24 - /* unsafe.Offsetof(t.word) */ (uintptr)16;
    syscall.Write(p[1], slice<byte>("abcd"u8));
    fmt.Println(title, "moved", call("read", syscall.SYS_READ, (uintptr)p[0], word, 4), t.n);
    runtime.KeepAlive(Ꮡt.OrTypedNil());

    runtime.Pinner pin = new(nil);
    pin.Pin(Ꮡt.OrTypedNil());
    var n = (uintptr)Ꮡt.Ꮡn;
    churn();
    syscall.Write(p[1], slice<byte>("efgh"u8));
    fmt.Println(title, "pinned", call("read", syscall.SYS_READ, (uintptr)p[0], n, 4), t.n);
    pin.Unpin();

    t.r = 0;
    syscall.Write(p[1], slice<byte>("12345678"u8));
    (var m, err) = syscall.Read(p[0], @unsafe.Slice(Ꮡt.Ꮡr.Reinterpret<uint64, byte>(), 8)[1..7]);
    fmt.Printf("%s slice %d %v %x\n"u8, title, m, err, t.r);
    syscall.Read(p[0], @unsafe.Slice(Ꮡt.Ꮡn.Reinterpret<int32, byte>(), 4)[2..]);
    fmt.Printf("%s slice %x\n"u8, title, t.n);
    (var pair, err) = syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0);
    if (err != nil) {
        throw panic(err);
    }
    atomic.StoreUint32(Ꮡt.Ꮡword, 0x64636261);
    (m, err) = syscall.SendmsgN(pair[0], @unsafe.Slice(Ꮡt.Ꮡword.Reinterpret<uint32, byte>(), 4), default, default, 0);
    fmt.Println(title, "sendmsg", m, err);
    (m, _, _, _, err) = syscall.Recvmsg(pair[1], @unsafe.Slice(Ꮡt.Ꮡsize.Reinterpret<uint32, byte>(), 4)[1..], default, 0);
    fmt.Printf("%s recvmsg %d %v %x\n"u8, title, m, err, t.size);
    var f = os.NewFile((uintptr)pair[0], "pair");
    (m, err) = f.Write(@unsafe.Slice(Ꮡt.Ꮡword.Reinterpret<uint32, byte>(), 4)[2..]);
    fmt.Println(title, "file", m, err);
    (m, _, err) = syscall.Recvfrom(pair[1], @unsafe.Slice(Ꮡt.Ꮡts.Ꮡnsec.Reinterpret<int64, byte>(), 8)[..3], 0);
    fmt.Printf("%s recvfrom %d %v %x\n"u8, title, m, err, (uint64)t.ts.nsec & 0xffffff);
    f.Close();
    syscall.Close(pair[1]);

    var q = reflect.NewAt(reflect.TypeOf((int32)0), (@unsafe.Pointer)(uintptr)Ꮡt.Ꮡn);
    q.Elem().SetInt(77);
    reflect.NewAt(reflect.TypeOf((uint16)0), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt), /* unsafe.Offsetof(t.stat) */ (uintptr)72 + /* unsafe.Offsetof(t.stat.last) */ (uintptr)20)).Elem().SetUint(78);
    fmt.Println(title, "reflect", t.n, t.stat.last);
    var bytes = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)(uintptr)Ꮡt.Ꮡn), 4);
    copy(bytes, "\x01\x02\x03"u8);
    fmt.Println(title, "slice", t.n, @unsafe.String(@unsafe.Pointer.To<byte>((@unsafe.Pointer)(uintptr)Ꮡt.Ꮡc), 1));

    syscall.Write(p[1], slice<byte>("i"u8));
    (_, _, e) = syscall.Syscall(syscall.SYS_READ, (uintptr)p[0], 8, 1);
    fmt.Println(title, "fault", e);
    syscall.Close(p[0]);
    syscall.Close(p[1]);
}

partial struct first {
    internal int32 n;
    internal int32 last;
    internal @string name;
}

partial struct firstPlain {
    internal int32 n;
    internal int32 last;
    internal ж<firstPlain> next;
}

internal static void firsts() {
    array<nint> p = new(2);
    syscall.Pipe(p[..]);
    var (a, b) = (Ꮡ(new first(name: "a")), Ꮡ(new firstPlain()));
    b.next = b;
    syscall.Write(p[1], slice<byte>("abcdefghijklmnop"u8));
    call("first", syscall.SYS_READ, (uintptr)p[0], (uintptr)a.Ꮡn, 4);
    call("first", syscall.SYS_READ, (uintptr)p[0], (uintptr)b.Ꮡn, 4);
    fmt.Printf("first %x %x\n"u8, a.n, b.n);
    var (na, nb) = ((uintptr)a.Ꮡn, (uintptr)b.Ꮡn);
    ref var other = ref heap(new array<first>(16), out var Ꮡother);
    var sum = (uintptr)0;
    foreach (var i in range(len(other))) {
        sum += (uintptr)Ꮡother.at<first>(i) - (uintptr)Ꮡother.at<first>(0);
    }
    call("first", syscall.SYS_READ, (uintptr)p[0], na, 4);
    call("first", syscall.SYS_READ, (uintptr)p[0], nb, 4);
    fmt.Printf("first %x %x %d\n"u8, a.n, b.n, sum);
    var (_, _, e) = syscall.Syscall(syscall.SYS_FCNTL, (uintptr)p[0], syscall.F_GETFL, 0);
    fmt.Println("first", e, a.name, b.next == b, a.last, b.last);

    ref var ap = ref heap(new atomic.Pointer<int32>(), out var Ꮡap);
    Ꮡap.Store(a.Ꮡn);
    fmt.Println("atomic", Ꮡap.Load() == a.Ꮡn, Ꮡap.CompareAndSwap(a.Ꮡn, b.Ꮡn), Ꮡap.Swap(a.Ꮡlast) == b.Ꮡn, Ꮡap.CompareAndSwap(a.Ꮡn, nil));
    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    atomic.StorePointer(Ꮡup, @unsafe.Pointer.FromPinnedBox(a.Ꮡlast));
    fmt.Println("atomic", atomic.LoadPointer(Ꮡup) == @unsafe.Pointer.FromPinnedBox(a.Ꮡlast), atomic.CompareAndSwapPointer(Ꮡup, @unsafe.Pointer.FromPinnedBox(a.Ꮡlast), @unsafe.Pointer.FromPinnedBox(b.Ꮡlast)), @unsafe.Pointer.To<int32>(up) == b.Ꮡlast);
    ref var word = ref heap<uintptr>((uintptr)a.Ꮡlast, out var Ꮡword);
    atomic.CompareAndSwapUintptr(Ꮡword, (uintptr)a.Ꮡlast, (uintptr)b.Ꮡlast);
    (@unsafe.Pointer.To<int32>((@unsafe.Pointer)word)).Value = 5;
    fmt.Println("atomic", b.last, a.last);
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct packet_rows /*dyn*/ {
    [FieldOffset(0)] internal uint32 id;
    [FieldOffset(4)] internal array12<byte> data;
}

partial struct packet {
    internal @string name;
    internal array<packet_rows> rows = new(2, () => new());
    internal int64 tail;
}

internal static void rows() {
    array<nint> p = new(2);
    syscall.Pipe(p[..]);
    var k = Ꮡ(new packet(name: "k"));
    syscall.Write(p[1], slice<byte>("abcdefghijklmnopqrstuvwxyzABCDEF"u8));
    fmt.Println("rows", call("rows", syscall.SYS_READ, (uintptr)p[0], (uintptr)k.Ꮡrows, 8), k.rows.Clone());
    fmt.Println("rows", call("rows", syscall.SYS_READ, (uintptr)p[0], (uintptr)k.at(packet.Ꮡrows, 1), 16), k.rows.Clone());
    fmt.Println("rows", call("rows", syscall.SYS_READ, (uintptr)p[0], (uintptr)k.at(packet.Ꮡrows, 0).of(packet_rows.Ꮡdata).ΔInlineArray<byte>(), 2), k.rows[0].data.ΔCopy());
    var word = (uintptr)k.at(packet.Ꮡrows, 1).of(packet_rows.Ꮡdata).ΔInlineArray<byte>().at<byte>(8);
    fmt.Println("rows", call("rows", syscall.SYS_READ, (uintptr)p[0], word, 4), k.rows[1].data.ΔCopy());
    ref var io = ref heap<array<iovec>>(array<iovec>([new(k.at(packet.Ꮡrows, 1).Reinterpret<packet_rows, byte>(), 1), new(k.at(packet.Ꮡrows, 1).of(packet_rows.Ꮡdata).ΔInlineArray<byte>().at<byte>(8), 4)]), out var Ꮡio);
    fmt.Println("rows", call("rows", syscall.SYS_WRITEV, (uintptr)p[1], (uintptr)Ꮡio.at<iovec>(0), 2));
    var buf = new slice<byte>(7);
    syscall.Read(p[0], buf);
    fmt.Println("rows", (@string)buf, k.name, k.tail);
    syscall.Close(p[0]);
    syscall.Close(p[1]);
}

internal static void main() {
    firsts();
    rows();
    doors("new", Ꮡ(new T(s: strings.Repeat("s", 3))));
    ref var t = ref heap(new T(), out var Ꮡt);
    doors("var", Ꮡt);
    var ts = new slice<T>(3, () => new());
    doors("element", Ꮡ(ts, 1));
    fmt.Println(ts[0], ts[2]);
}

} // end main_package

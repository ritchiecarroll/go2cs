namespace go;

using errors = errors_package;
using fmt = fmt_package;
using runtime = runtime_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct tail {
    [FieldOffset(0)] public uint16 A;
    [FieldOffset(2)] public uint16 B;
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct Δrecord {
    [FieldOffset(0)] public uint32 Kind;
    [FieldOffset(4)] public uint16 Length;
    [FieldOffset(6)] public uint16 Off;
    [FieldOffset(8)] public array4<uint16> Path;
    [FieldOffset(16)] /*embed*/ internal tail tail;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct reparse {
    [FieldOffset(0)] public uint32 Tag;
    [FieldOffset(4)] public uint16 Length;
    [FieldOffset(6)] public uint16 Reserved;
    [FieldOffset(8)] public uint32 Flags;
    [FieldOffset(12)] public array1<uint16> Path;
}

partial struct outside {
    public uint32 Kind;
    public array<uint16> Path = new(4);
}

internal static void last(this ref outside o, slice<array<uint16>> paths) {
    foreach (var (_, vᴛ1) in range(paths)) {
        o.Path.Assign(vᴛ1);

    }
}

internal static slice<byte> sink;

internal static (ж<reparse>, error) readReparse(uint32 flags, bool fail) {
    ref var buf = ref heap(new array<byte>(64), out var Ꮡbuf);

    if (fail) {
        return (default, errors.New("no record"));
    }

    (buf[8], buf[9]) = ((byte)flags, (byte)(flags >> 8));
    buf[12] = (byte)'x';
    var rec = Ꮡbuf.at<byte>(0).Reinterpret<byte, reparse>();
    return (rec, default);
}

internal static ж<reparse> viewReparse(slice<byte> blob) { return Ꮡ(blob, 8).Reinterpret<byte, reparse>(); }

internal static void main() {
    var blob = new slice<byte>(24);
    var rec = Ꮡ(blob, 0).Reinterpret<byte, Δrecord>();

    rec.Kind = 0x01020304;
    rec.Length = 0x0506;
    rec.Off = 7;
    rec.Off += 1;
    rec.Path[1] = 0x0a0b;
    nint n = copy(ref rec.Path, 2, 4, slice<uint16>([0x0c0d]));
    rec.tail.B = 0x1112;

    var p = rec.ᏑLength;
    p.Value += 1;

    fmt.Println("bytes:", blob[..20]);
    fmt.Println("fields:", rec.Kind == 0x01020304, rec.Length, rec.Off, rec.Path[1], rec.Path[2], rec.tail.B, n);

    var other = new slice<byte>(12);
    var @out = Ꮡ(other, 0).Reinterpret<byte, outside>();
    var whole = @out.ᏑPath;
    @out.Kind = 0x01020304;
    @out.of(outside.ᏑPath).ElementRef(1) = 0x0a0b;
    nint m = copy(@out.of(outside.ᏑPath).slice(2), slice<uint16>([0x0c0d]));
    fmt.Println("array outside:", other, @out.of(outside.ᏑPath).ElementRef(1), @out.of(outside.ᏑPath).ElementRef(2), m, whole == @out.ᏑPath);
    var last = new outside();
    last.last(GoReflect.WithElemDims(new array<uint16>[]{array<uint16>(4, [1]), array<uint16>(4, [2, 3])}.slice(), 4));
    fmt.Println("array ranged:", last.Path);

    var raw = new slice<byte>(16);
    var sa = Ꮡ(raw, 0).Reinterpret<byte, syscall.RawSockaddrInet4>();
    sa.Port = 0x901f;
    fmt.Println("port bytes:", raw[2], raw[3], "port:", sa.Port);

    var (got, err) = readReparse(0x0201, false);

    for (nint i = 0; i < 1000; i++) {
        sink = new slice<byte>(1024);
    }

    runtime.GC();
    fmt.Println("returned:", got.Flags, got.Path[0], err);

    var view = viewReparse(blob);
    view.Flags = 0x0d0c0b0a;
    fmt.Println("view bytes:", blob[16..20]);

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("nil record:", recover());
        }, ref ᒐ);

        var (missing, errΔ1) = readReparse(0, true);
        fmt.Println("error:", errΔ1);
        fmt.Println(missing.Flags);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package

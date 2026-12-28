namespace go.InlineArrayWholeUses;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class views_package {

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct rec {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] public array4<uint32> A;
}

partial struct part {
    internal uint32 x, y;
}

internal static ж<rec> at(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, rec>(); }

internal static slice<uint32> window(@unsafe.Pointer p, nint n) { return @unsafe.Pointer.View<uint32>(p, 0, n, n, 1048576); }
internal static slice<uint32> words(ж<uint32> p, nint n) { return array<uint32>.AliasPointer(p, 1048576).slice(0, n, n); }
internal static uint32 load(@unsafe.Pointer p, nint i) { return @unsafe.Pointer.ElementRef<uint32>(p, i, 1048576); }
internal static void store(@unsafe.Pointer p, nint i) { @unsafe.Pointer.ElementRef<uint32>(p, i, 1048576) = 8; }
internal static /*[4]*/ array<uint32> whole(@unsafe.Pointer p) { return @unsafe.Pointer.LoadArray<uint32>(p, 4); }

internal static void assign(@unsafe.Pointer p, /*[4]*/ array<uint32> v) {
    v = v.Clone();

    @unsafe.Pointer.StoreArray<uint32>(p, 4, v);
}

internal static slice<byte> bytesOf(ж<part> p) { return @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(p), 0, 8); }

public static void Run() {
    var raw = new slice<byte>(40);
    raw[24] = 3;
    var rs = new slice<rec>(3, () => new());

    var evalᴛ1 = at(raw);
    var evalᴛ2 = raw[20..];
    var evalᴛ3 = at(evalᴛ2);
    foreach (var (i, r) in range(slice<ж<rec>>([Ꮡ(rs, 1), @new<rec>(), evalᴛ1, evalᴛ3]))) {
        var s = window(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>()), 4);
        s[2] = 5;
        fmt.Println(i, s, r.A.ΔCopy());

        s = window(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>().at<uint32>(1)), 2);
        s[1] = 6;
        fmt.Println(i, s, r.A.ΔCopy());

        s = words(r.ᏑA.ΔInlineArray<uint32>().at<uint32>(0), 4);
        s[0] = 7;
        store(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>()), 3);
        var evalᴛ4 = load(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>()), 2);
        var evalᴛ5 = whole(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>()));
        fmt.Println(i, s, r.A.ΔCopy(), evalᴛ4, evalᴛ5);

        assign(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>()), array<uint32>([9, 8, 7, 6]));
        var q = r.ᏑA.ΔInlineArray<uint32>().Reinterpret<array<uint32>, part>();
        q.y = 42;
        var b = bytesOf(q);
        b[0] = 1;
        fmt.Println(i, r.A.ΔCopy(), q.Value, b);

        var p = array<uint32>.AliasPointer(r.ᏑA.ΔInlineArray<uint32>().at<uint32>(0), 65535);
        var t = p.slice(1, 3);
        t[0]++;
        var u = r.ᏑA.ΔInlineArray<uint32>().slice(0, 3);
        u[2] = 11;
        fmt.Println(i, t, u, r.A.ΔCopy());
    }

    fmt.Println(rs, raw[24], raw[8]);
}

} // end views_package

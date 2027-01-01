namespace go.InlineArrayNamedTypes;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using ꓸꓸꓸbyte = variadic<byte>;

partial class wire_package {

partial struct Addr /*[4]byte*/;

internal static @string String⁔(/*this*/ Addr a) {
    a = a.Clone();

    return fmt.Sprintf("%d.%d.%d.%d"u8, a[0], a[1], a[2], a[3]);
}

internal static bool Is4⁔(/*this*/ Addr a) {
    a = a.Clone();

    return a != new Addr(new byte[4].array());
}

internal static void Set⁔(/*this*/ ref Addr a, params ꓸꓸꓸbyte sʗp) {
    var s = sʗp.sslice();

    copy(a.Value[..], s);
}

[global::go.golib.GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct P {
    [FieldOffset(0)] public int16 X;
    [FieldOffset(2)] public int16 Y;
}
partial struct Pts /*[2]P*/;

internal static nint /*s*/ Sum⁔(/*this*/ Pts p) {
    nint s = default;
    p = p.Clone();

    foreach (var (_, q) in range(p.ΔRangeSnapshot())) {
        s += (nint)q.X + (nint)q.Y;
    }
    return s;
}
internal static void Move⁔(/*this*/ ref Pts p, int16 d) {
    foreach (var i in range(/* p */ 2)) {
        p.Value[i].X += d;
    }
}

[global::go.golib.GoInlineLayout(Size = 28, Align = 4), StructLayout(LayoutKind.Explicit, Size = 28)] partial struct Header {
    [FieldOffset(0)] public uint32 Ver;
    [FieldOffset(4)] [GoInlineArrayNamed<Addr>] public array4<byte> Src;
    [FieldOffset(8)] [GoInlineArrayNamed<Addr>] public array4<byte> Dst;
    [FieldOffset(12)] [GoInlineArrayNamed<Pts>] public array2<P> P;
    [FieldOffset(20)] [GoInlineArrayNamed<array<Addr>>] public array2<array4<byte>> Tab;
}

public static ж<Header> Parse(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, Header>(); }
internal static void Swap⁔(/*this*/ ref Header h) { (h.Src, h.Dst) = (h.Dst, h.Src); }
internal static @string Describe⁔(/*this*/ Header h) { return new Addr(h.Src.ΔCopy()).String() + ">"u8 + new Addr(h.Dst.ΔCopy()).String(); }

} // end wire_package

namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

public partial struct inAddr /*[4]byte*/;
[global::go.golib.GoInlineLayout(Size = 10, Align = 2), StructLayout(LayoutKind.Explicit, Size = 10)] public partial struct inRows {
    [FieldOffset(0)] [GoInlineArrayNamed<array<inAddr>>] public array2<array4<byte>> Tab;
    [FieldOffset(8)] public uint16 N;
}
[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct inFrame {
    [FieldOffset(0)] public inRows In;
    [FieldOffset(10)] [GoInlineArrayNamed<inAddr>] public array4<byte> K;
    [FieldOffset(14)] public uint16 M;
}
partial struct inWords {
    public uint32 A, B;
    public uint16 C;
}
partial struct inWord {
    public uint32 A;
}
partial struct inBytes /*[4]byte*/;

internal static void inlineAt(ж<inFrame> Ꮡx) {
    ref var x = ref Ꮡx.DerefOrNull();

    var p = Ꮡx.ᏑIn;
    var o = p.Reinterpret<inRows, inWords>();
    fmt.Println(o.A, o.B, o.C);
    var q = p.Reinterpret<inRows, inWord>();
    q.A++;
    var w = @unsafe.Pointer.To<inBytes>(@unsafe.Pointer.FromPinnedBox(p));
    w.Value[1] = 77;
    var n = (uintptr)p;
    fmt.Println(q.A, w.Value, x.In.Tab.ΔSelect(static Δe1 => new inAddr(Δe1.ΔCopy())), new inAddr(x.K.ΔCopy()), x.M, p.Reinterpret<inRows, inWords>() == o, n == (uintptr)w);
    fmt.Println(p.Reinterpret<inRows, inFrame>() == Ꮡx, o.Reinterpret<inWords, inRows>() == p);
}

internal partial struct inline_box /*dyn*/ {
    public inFrame O;
}

internal static void inline() {
    var b = new slice<byte>(64);
    foreach (var i in range(len(b))) {
        b[i] = (byte)i;
    }
    inlineAt(Ꮡ(b, 0).Reinterpret<byte, inFrame>());
    inlineAt(Ꮡ(new inFrame()));
    var s = new slice<inFrame>(2, () => new());
    inlineAt(Ꮡ(s, 1));
    var z = Ꮡ(new inline_box());
    inlineAt(z.ᏑO);
    fmt.Println(b[..20], z.O);
}

} // end main_package

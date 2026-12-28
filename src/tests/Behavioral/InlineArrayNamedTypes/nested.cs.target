namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 14, Align = 2), StructLayout(LayoutKind.Explicit, Size = 14)] partial struct macs {
    [FieldOffset(0)] public uint16 N;
    [FieldOffset(2)] [GoInlineArrayNamed<array<mac>>] public array2<array6<byte>> Macs;
}

internal static void nested() {
    var b = new slice<byte>(14);
    foreach (var i in range(len(b))) {
        b[i] = (byte)i;
    }
    var t = Ꮡ(b, 0).Reinterpret<byte, macs>();
    fmt.Println(t.N, t.Macs[1][2], /* len(t.Macs) */ (nint)2, new mac(t.Macs[1].ΔCopy()));
    fmt.Println(t.Macs.ΔSelect(static Δe1 => new mac(Δe1.ΔCopy())));
    fmt.Println(new mac(t.Macs[0].ΔCopy()).String());
    foreach (var (_, vᴛ1) in range(t.Macs.ΔSelect(static Δe1 => new mac(Δe1.ΔCopy())))) {
        var m = vᴛ1.Clone();

        fmt.Println(m[1]);
    }
    fmt.Printf("%v\n"u8, t.Value);
    var c = slice<byte>([1, 0, 0, 0, 5, 6, 7, 8]);
    var u = Ꮡ(c, 0).Reinterpret<byte, grids>();
    fmt.Println(u.N, u.G[1][0], /* len(u.G) */ (nint)2);
    fmt.Println(new grid(u.G.ΔSelect(static Δe1 => Δe1.ΔCopy())));
    fmt.Println(new grid(u.G.ΔSelect(static Δe1 => Δe1.ΔCopy())).String());
    fmt.Printf("%v\n"u8, u.Value);
}

/*[2][2]*/ public partial struct grid /*[2]array<byte>*/;

public static @string String(this grid g) {
    g = g.Clone();

    return fmt.Sprint(g[0][0], "/", g[1][1]);
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct grids {
    [FieldOffset(0)] public uint32 N;
    [FieldOffset(4)] [GoInlineArrayNamed<grid>] public array2<array2<byte>> G;
}

} // end main_package

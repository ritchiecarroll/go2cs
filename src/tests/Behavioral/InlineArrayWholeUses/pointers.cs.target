namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] public partial struct cell {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] public array4<uint32> A;
}

partial struct owner {
    public uint32 N;
    public cell R;
}

internal static ж<cell> cellAt(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, cell>(); }

internal static /*[4]*/ ж<array<uint32>> arrayOf(ж<cell> c) { return c.ᏑA.ΔInlineArray<uint32>(); }

internal static uint32 /*t*/ total(/*[4]*/ ж<array<uint32>> p) {
    uint32 t = default;

    foreach (var (_, v) in @unsafe.ArrayPointer<uint32>.Elements(p, 4)) {
        t += v;
    }

    return t;
}

internal static readonly ж<cell> Ꮡshared = new StaticBox<cell>(new cell());
internal static ref cell shared => ref ((StaticBox<cell>)Ꮡshared).ValueSlot;

internal static void pointers() {
    _ = (Func<slice<byte>, ж<cell>>)(cellAt);

    var cs = new slice<cell>(2, () => new());
    var s = Ꮡ(cs, 1).ᏑA.ΔInlineSlice<uint32>()[..];
    var p = Ꮡ(cs, 1).ᏑA.ΔInlineArray<uint32>();
    p.Value[2] = 5;
    var evalᴛ1 = total(p);
    fmt.Println(p.Value.Clone(), s, p.Value[2], /* len(p) */ (nint)4, evalᴛ1);
    p.Assign(array<uint32>([1, 2, 3, 4]));
    fmt.Println(cs, s, ~Ꮡ(cs, 1).ᏑA.ΔInlineArray<uint32>());

    ref var ca = ref heap(new array<cell>(2, () => new()), out var Ꮡca);
    s = Ꮡca.at<cell>(1).ᏑA.ΔInlineSlice<uint32>()[..];
    p = Ꮡca.at<cell>(1).ᏑA.ΔInlineArray<uint32>();
    p.Value[2] = 6;
    fmt.Println(p.Value, s);

    var os = new slice<owner>(2, () => new());
    s = Ꮡ(os, 1).ᏑR.ᏑA.ΔInlineSlice<uint32>()[..];
    var q = Ꮡ(os, 1).ᏑR.ᏑA.ΔInlineArray<uint32>();
    q.Value[2] = 7;
    fmt.Println(q.Value, s);

    var m = new map<@string, ж<cell>>{["k"] = @new<cell>()};
    s = m["k"].ᏑA.ΔInlineSlice<uint32>()[..];
    q = m["k"].ᏑA.ΔInlineArray<uint32>();
    q.Value[2] = 8;
    fmt.Println(q.Value, s);

    var c = @new<cell>();
    p = arrayOf(c);
    p.Value[2] = 9;
    var evalᴛ2 = c.ᏑA.ΔInlineSlice<uint32>()[..];
    var evalᴛ3 = arrayOf(c);
    var evalᴛ4 = arrayOf(c);
    var evalᴛ5 = total(evalᴛ4);
    fmt.Println(p.Value.Clone(), evalᴛ2, evalᴛ3.Value.Clone(), evalᴛ5);

    p = Ꮡshared.ᏑA.ΔInlineArray<uint32>();
    p.Value[2] = 10;
    fmt.Println(p.Value, shared, ((any)p.OrTypedNil(4L))._<ж<array<uint32>>>(4).Value);

    var b = @unsafe.ArrayPointer<byte>.Of(Ꮡshared.ᏑA.ΔInlineArray<uint32>(), 16);
    b.ElementRef(0) = 200;
    fmt.Println(b.ElementRef(0), shared.A[0]);
}

} // end main_package

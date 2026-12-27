namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

public partial struct cell {
    public uint32 Id;
    public array<uint32> A = new(4);
}

partial struct owner {
    public uint32 N;
    public cell R;
}

internal static ж<cell> cellAt(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, cell>(); }

internal static /*[4]*/ ж<array<uint32>> arrayOf(ж<cell> c) { return c.ᏑA; }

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
    var s = cs[1].A[..];
    var p = Ꮡ(cs, 1).ᏑA;
    p.Value[2] = 5;
    var evalᴛ1 = total(p);
    fmt.Println(p.Value.Clone(), s, p.Value[2], /* len(p) */ (nint)4, evalᴛ1);
    p.Assign(array<uint32>([1, 2, 3, 4]));
    fmt.Println(cs, s, ~Ꮡ(cs, 1).ᏑA);

    ref var ca = ref heap(new array<cell>(2, () => new()), out var Ꮡca);
    s = ca[1].A[..];
    p = Ꮡca.at<cell>(1).ᏑA;
    p.Value[2] = 6;
    fmt.Println(p.Value, s);

    var os = new slice<owner>(2, () => new());
    s = os[1].R.A[..];
    var q = Ꮡ(os, 1).ᏑR.ᏑA;
    q.Value[2] = 7;
    fmt.Println(q.Value, s);

    var m = new map<@string, ж<cell>>{["k"] = @new<cell>()};
    s = m["k"].A[..];
    q = m["k"].ᏑA;
    q.Value[2] = 8;
    fmt.Println(q.Value, s);

    var c = @new<cell>();
    p = arrayOf(c);
    p.Value[2] = 9;
    var evalᴛ2 = c.A[..];
    var evalᴛ3 = arrayOf(c);
    var evalᴛ4 = arrayOf(c);
    var evalᴛ5 = total(evalᴛ4);
    fmt.Println(p.Value.Clone(), evalᴛ2, evalᴛ3.Value.Clone(), evalᴛ5);

    p = Ꮡshared.ᏑA;
    p.Value[2] = 10;
    fmt.Println(p.Value, shared, ((any)p.OrTypedNil(4L))._<ж<array<uint32>>>(4).Value);

    var b = @unsafe.ArrayPointer<byte>.Of(Ꮡshared.ᏑA, 16);
    b.ElementRef(0) = 200;
    fmt.Println(b.ElementRef(0), shared.A[0]);
}

} // end main_package

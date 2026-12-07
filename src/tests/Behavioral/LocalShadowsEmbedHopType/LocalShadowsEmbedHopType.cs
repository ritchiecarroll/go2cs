namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct inner {
    internal nint total;
}

internal static void Add(this ref inner g, slice<byte> p) {
    foreach (var (_, b) in range(p)) {
        g.total += (nint)b;
    }
}

internal static void Store(this ref inner g, /*[4]*/ ж<array<byte>> Ꮡout) {
    ref var @out = ref Ꮡout.DerefOrNull();

    @out[0] = (byte)g.total;
    @out[1] = (byte)(g.total >> 8);
    @out[2] = (byte)(g.total >> 16);
    @out[3] = (byte)(g.total >> 24);
}

partial struct acc {
    /*embed*/ internal inner inner;
}

partial struct deep {
    /*embed*/ internal acc acc;
}

partial struct Hash {
    /*embed*/ internal acc acc;
    internal bool finalized;
}

partial struct DeepHash {
    /*embed*/ internal deep deep;
}

partial struct side {
    internal nint inner;
}

partial struct TwinHash {
    /*embed*/ internal acc acc;
    /*embed*/ internal side side;
}

public static void Write(this ref Hash h, slice<byte> p) {
    h.acc.inner.Add(p);
}

public static slice<byte> Sum(this ref Hash h, slice<byte> b) {
    ref var acc = ref heap(new array<byte>(4), out var Ꮡacc);
    h.acc.inner.Store(Ꮡacc);
    h.finalized = true;
    return appendꓸꓸꓸ(b, acc[..]);
}

public static bool Verify(this ref DeepHash d, slice<byte> expected) {
    nint acc = 0;
    {
        ref var deep = ref heap(new array<byte>(4), out var Ꮡdeep);
        d.deep.acc.inner.Store(Ꮡdeep);
        foreach (var (i, b) in range(deep.ΔRangeSnapshot())) {
            if (i < len(expected) && b == expected[i]) {
                acc++;
            }
        }
    }
    return acc == len(expected);
}

internal static /*[4]*/ array<byte> resetVia(ж<DeepHash> p) {
    ref var acc = ref heap(new array<byte>(4), out var Ꮡacc);
    p.Ꮡdeep.of(deep.Ꮡinner).Store(Ꮡacc);
    return acc.Clone();
}

internal static /*[4]*/ array<byte> twinVia(ж<TwinHash> t) {
    ref var acc = ref heap(new array<byte>(4), out var Ꮡacc);
    t.of(TwinHash.Ꮡacc).of(main_package.acc.Ꮡinner).Store(Ꮡacc);
    return acc.Clone();
}

internal static void main() {
    var h = Ꮡ(new Hash());
    h.Write(slice<byte>("go2cs"u8));
    fmt.Println(h.Sum(default));
    fmt.Println(h.finalized);

    var d = Ꮡ(new DeepHash());
    d.Ꮡdeep.of(deep.Ꮡinner).Add(slice<byte>("go2cs"u8));
    ref var @out = ref heap(new array<byte>(4), out var Ꮡout);
    d.Ꮡdeep.of(deep.Ꮡinner).Store(Ꮡout);
    fmt.Println(@out);
    fmt.Println(d.Verify(@out[..]));
    fmt.Println(d.Verify([0, 0]));
    fmt.Println(resetVia(d));

    var t = Ꮡ(new TwinHash());
    t.of(TwinHash.Ꮡacc).of(acc.Ꮡinner).Add(slice<byte>("go"u8));
    fmt.Println(twinVia(t), t.side.inner);
}

} // end main_package

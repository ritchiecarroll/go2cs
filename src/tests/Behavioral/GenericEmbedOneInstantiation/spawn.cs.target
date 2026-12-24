namespace go;

using fmt = fmt_package;

partial class main_package {

internal static channel<@string> c = new channel<@string>(4);

partial struct cell<V> {
    internal V v;
}

internal static V get<V>(this ref cell<V> r) {
    c.ᐸꟷ("get");
    return r.v.ΔCopy();
}

internal static void nop<V>(this ref cell<V> r) { c.ᐸꟷ("nop"); }

internal static V val<V>(this cell<V> r) {
    r = r.ΔClone();

    c.ᐸꟷ("val");
    return r.v.ΔCopy();
}

internal static (V, error) pair<V>(this ref cell<V> r) {
    c.ᐸꟷ("pair");
    return (r.v.ΔCopy(), default);
}

internal static /*[2]*/ array<V> arr<V>(this ref cell<V> r) {
    c.ᐸꟷ("arr");
    return array<V>(2, [r.v.ΔCopy()]);
}

partial struct wrap {
    internal nint n;
    /*embed*/ internal cell<nint> cell;
}

partial struct ptrwrap {
    internal nint n;
    /*embed*/ internal ж<cell<@string>> cell;
}

partial struct twice {
    internal nint n;
    /*embed*/ internal wrap wrap;
}

partial struct over<T> {
    /*embed*/ internal cell<T> cell;
    internal @string k;
}

internal static partial void spawned() {
    ref var x = ref heap<wrap>(new wrap(9, new cell<nint>(1)), out var Ꮡx);
    goǃ(() => Ꮡx.of(wrap.Ꮡcell).get());
    fmt.Println(ᐸꟷ(c));
    goǃ(Ꮡx.of(wrap.Ꮡcell).nop);
    fmt.Println(ᐸꟷ(c));
    goǃ(ᴛ0 => ᴛ0.val(), Ꮡx.Value);
    fmt.Println(ᐸꟷ(c));
    goǃ(() => Ꮡx.of(wrap.Ꮡcell).pair());
    fmt.Println(ᐸꟷ(c));
    goǃ(() => Ꮡx.of(wrap.Ꮡcell).arr());
    fmt.Println(ᐸꟷ(c));
    ref var y = ref heap<ptrwrap>(new ptrwrap(1, Ꮡ(new cell<@string>("s"))), out var Ꮡy);
    var yʗ1 = y;
    goǃ(ᴛ0 => ᴛ0.get(), yʗ1.cell);
    fmt.Println(ᐸꟷ(c));
    var yʗ2 = y;
    goǃ(ᴛ0 => ᴛ0.val(), yʗ2.cell.Value);
    fmt.Println(ᐸꟷ(c));
    var d = Ꮡ(new twice(1, x));
    var dʗ1 = d;
    goǃ(() => dʗ1.of(twice.Ꮡcell).get());
    fmt.Println(ᐸꟷ(c));
    var dʗ2 = d;
    goǃ(ᴛ0 => ᴛ0.val(), dʗ2.Value.wrap.cell);
    fmt.Println(ᐸꟷ(c));
    ref var gg = ref heap<over<nint>>(new over<nint>(new cell<nint>(5), "k"), out var Ꮡgg);
    goǃ(() => Ꮡgg.of(over<nint>.Ꮡcell).get());
    fmt.Println(ᐸꟷ(c));
    var gp = Ꮡgg;
    var gpʗ1 = gp;
    goǃ(() => gpʗ1.of(over<nint>.Ꮡcell).pair());
    fmt.Println(ᐸꟷ(c));
}

} // end main_package

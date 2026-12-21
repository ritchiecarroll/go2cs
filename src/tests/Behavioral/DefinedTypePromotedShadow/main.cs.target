namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface counter {
    void set(nuint i);
    nint count();
    void bump();
}

internal static partial void main() {
    var t = Ꮡ(new tally());
    ref var d = ref heap<Data>(new Data(new data(tally: t)), out var Ꮡd);
    counter c = new Dataжcounter(Ꮡd);
    c.set(3);
    c.set(70);
    Ꮡd.Set(5);
    c.bump();
    c.bump();
    fmt.Println(c.count(), Ꮡd.of(Data.Ꮡmarks).count(), ((Func<Data, uint64>)(main_package.first))(d), t.hits);

    var set = ((Action<ж<Data>, nuint>)(main_package.set));
    var count = ((Func<ж<Data>, nint>)(main_package.count));
    var bump = ((Action<ж<Data>>)([GoWrapper("(*Data).bump")] (p0) => main_package.bump(builtin.wrapperRecv(p0).Value)));
    set(Ꮡd, 64);
    bump(Ꮡd);
    fmt.Println(count(Ꮡd), Ꮡd.of(Data.Ꮡmarks).count(), (Ꮡd.Reinterpret<Data, data>()).count(), t.hits);

    set(Ꮡd, 1);
    fmt.Println(count(Ꮡd), d.bits.Clone());

    elemShape();
}

} // end main_package

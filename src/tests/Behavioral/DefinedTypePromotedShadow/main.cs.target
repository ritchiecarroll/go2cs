namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    ref var d = ref heap<Data>(new Data(new data(tally: Ꮡ(new tally()))), out var Ꮡd);
    Ꮡd.of(Data.Ꮡbits).set(3);
    Ꮡd.of(Data.Ꮡbits).set(70);
    Ꮡd.Set(5);
    d.bump();
    d.bump();
    fmt.Println(Ꮡd.of(Data.Ꮡbits).count(), d.marks.count(), d.first(), d.hits);

    var p = Ꮡd;
    p.of(Data.Ꮡbits).set(64);
    p.bump();
    fmt.Println(p.of(Data.Ꮡbits).count(), p.of(Data.Ꮡmarks).count(), (p.Reinterpret<Data, data>()).count(), (~p).hits);

    var set = ((Action<ж<Data>, nuint>)(main_package.set));
    set(Ꮡd, 1);
    fmt.Println(Ꮡd.of(Data.Ꮡbits).count(), d.bits.Clone());
}

} // end main_package

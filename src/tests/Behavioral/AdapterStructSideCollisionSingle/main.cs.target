namespace go;

using fmt = fmt_package;
using autil = AdapterStructSideCollisionSingle.a.util_package;
using butil = AdapterStructSideCollisionSingle.b.util_package;
using ꓸꓸꓸShower = variadic<main_package.Shower>;

partial class main_package {

partial interface Shower {
    @string Show();
}

partial interface Namer {
    @string Name();
}

internal static partial void showAll(params ꓸꓸꓸShower showsʗp) {
    var shows = showsʗp.sslice();

    foreach (var (_, s) in range(shows)) {
        fmt.Println(s.Show());
    }
}

internal static partial void main() {
    showAll(new a_util_KindᴠShower(((autil.Kind)1)), new b_util_KindᴠShower(((butil.Kind)2)));

    var ac = Ꮡ(new autil.Clock(Ticks: 3));
    var bc = Ꮡ(new butil.Clock(Ticks: 4));
    Namer an = new a_util_ClockжNamer(ac), bn = new b_util_ClockжNamer(bc);
    ac.Ticks++;
    bc.Ticks++;
    fmt.Println(an.Name());
    fmt.Println(bn.Name());
}

} // end main_package

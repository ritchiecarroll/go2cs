namespace go.ForeignPromotionAtRunTime;

using fmt = fmt_package;
using lib = go.ForeignPromotionAtRunTime.tail.lib_package;
using go.ForeignPromotionAtRunTime.tail;

partial class tail_package {

partial struct gA {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.V V;
}
partial struct gB {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.V> V;
}

internal static void generic() {
    ref var s = ref heap<lib.V>(new lib.V(N: 1), out var Ꮡs);
    fmt.Println("S:", lib.Try<nint>(s, 5));
    fmt.Println("*S:", lib.Try<nint>(Ꮡs, 5));
    fmt.Println("A:", lib.Try<nint>(new gA(s), 5));
    fmt.Println("*A:", lib.Try<nint>(Ꮡ(new gA(s)), 5));
    fmt.Println("B:", lib.Try<nint>(new gB(Ꮡs), 5));
    fmt.Println("A string:", lib.Try(new gA(s), (@string)"x"));
}

} // end tail_package

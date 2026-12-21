namespace go;

using fmt = fmt_package;
using impl = ForeignGenericPointerEmbed.impl_package;
using ForeignGenericPointerEmbed;

partial class main_package {

partial interface Selfer {
    ж<impl.Box<nint>> Self();
}

partial struct W {
    /*embed*/ public ж<ForeignGenericPointerEmbed.impl_package.Box<nint>> Box;
}

internal static partial void main() {
    var w = new W(Ꮡ(new impl.Box<nint>(V: 7)));
    Selfer s = w;
    var evalᴛ1 = s.Self();
    var evalᴛ2 = s.Self();
    var evalᴛ3 = evalᴛ2 == w.Box;
    var evalᴛ4 = w.Box.Value.Get();
    fmt.Println(evalᴛ1.V, evalᴛ3, evalᴛ4);

    ref var n = ref heap<nint>(5, out var Ꮡn);
    var h = impl.NewHolder(Ꮡn);
    h.Box.Value.Get().Value = 6;
    var evalᴛ5 = h.Box.Self();
    fmt.Println(n, evalᴛ5.V == Ꮡn);
}

} // end main_package

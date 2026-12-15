namespace go;

using fmt = fmt_package;
using lib = PromotedPointerEmbedUnexportedTail.lib_package;
using PromotedPointerEmbedUnexportedTail;

partial class main_package {

partial struct events {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Client<@string>> Client;
}

internal static slice<@string> search(this ref events e, @string prefix) {
    slice<@string> @out = default;

    foreach (var (_, s) in range(e.Client.List())) {
        if (len(s) >= len(prefix) && s.slice(0, len(prefix)) == prefix) {
            @out = append(@out, s);
        }
    }

    return @out;
}

partial struct plainHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Plain> Plain;
}

partial struct deepHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Deep> Deep;
}

partial struct openHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Open> Open;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string podAˢ = "pod-a"u8;
private static readonly @string nodeBˢ = "node-b"u8;
private static readonly @string podCˢ = "pod-c"u8;
private static readonly @string podDˢ = "pod-d"u8;
private static readonly @string svcEˢ = "svc-e"u8;

internal static void main() {
    ref var e = ref heap<events>(new events(lib.NewClient<@string>("events")), out var Ꮡe);
    e.Client.Add(podAˢ);
    e.Client.Add(nodeBˢ);
    e.Client.Add(podCˢ);
    var evalᴛ1 = e.Client.Count();
    var evalᴛ2 = e.Client.List();
    var evalᴛ3 = e.search("pod");
    fmt.Println(e.Client.Name, evalᴛ1, evalᴛ2, evalᴛ3);

    var other = new events(e.Client);
    other.Client.Add(podDˢ);
    fmt.Println(e.Client.Count(), other.Client.Count(), e.search("pod"));

    var pe = Ꮡe;
    pe.Value.Client.Add(svcEˢ);
    fmt.Println(pe.Value.Client.Count(), len(pe.Value.Client.List()));

    var p = new plainHolder(Ꮡ(new lib.Plain()));
    p.Plain.Bump();
    fmt.Println(p.Plain.Bump());

    var d = new deepHolder(Ꮡ(new lib.Deep()));
    d.Deep.Bump();
    d.Deep.Bump();
    fmt.Println(d.Deep.Bump());

    var o = new openHolder(Ꮡ(new lib.Open()));
    o.Open.of(lib.Open.ᏑTally).Plus(2);
    fmt.Println(o.Open.of(lib.Open.ᏑTally).Plus(3));
}

} // end main_package

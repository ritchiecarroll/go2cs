namespace go;

using fmt = fmt_package;
using api = ForeignValueEmbedBoxReceiver.api_package;
using meta = ForeignValueEmbedBoxReceiver.meta_package;
using ForeignValueEmbedBoxReceiver;

partial class main_package {

internal static partial void show(meta.Object o) {
    fmt.Println("kind:", o.GetObjectKind().Kind());
}

internal static partial void both(meta.KindedObject o) {
    fmt.Println("both:", o.GetObjectKind().Kind(), o.Kind());
}

internal static partial void describe(meta.Describer d) {
    fmt.Println(d.Describe());
}

internal static partial void main() {
    var p = Ꮡ(new api.Pod(TypeMeta: new meta.TypeMeta(K: "Pod"), Name: "web"));
    show(new api_PodжObject(p));
    both(new api_PodжKindedObject(p));

    p.of(api.Pod.ᏑTypeMeta).GetObjectKind()._<meta.ObjectKind, ж<meta.TypeMeta>>().K = "Pod2";
    fmt.Println(p.of(api.Pod.ᏑTypeMeta).Kind(), p.Name);

    var b = Ꮡ(new api.Buf());
    b.of(api.Buf.ᏑBuffer).WriteString("hello");
    fmt.Stringer s = new api_BufжStringer(b);
    fmt.Println(s.String(), b.of(api.Buf.ᏑBuffer).Len());

    var t = Ꮡ(new api.Tagged(Label: new meta.Label(Text: "x"), N: 3));
    describe(new api_TaggedжDescriber(t));
    describe(new api_TaggedᴠDescriber(t.Value));

    var pr = Ꮡ(new api.Pair(X: Ꮡ(new meta.X(V: "named")), E: Ꮡ(new meta.E(V: "embed"))));
    meta.Mer m = new api_PairжMer(pr);
    fmt.Println(m.M(), AreEqual(meta.Last, ((any)pr.E.OrTypedNil())), pr.X.M());
}

} // end main_package

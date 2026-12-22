namespace go;

using fmt = fmt_package;
using lib = EmbeddedGenericPromotion.lib_package;
using EmbeddedGenericPromotion;

partial class main_package {

partial struct Pod {
    public @string Name;
}

public static @string Kind(this ref Pod p) { return "Pod"; }

partial struct local<T> {
    internal slice<T> items;
}

internal static T First<T>(this local<T> r) { return r.items[0].ΔCopy(); }

partial interface PodLister {
    (slice<ж<Pod>>, error) List(@string prefix);
    (ж<Pod>, error) Get(nint i);
}

partial struct podLister {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Indexer<ж<Pod>> Indexer;
}

partial interface IntLister {
    (slice<nint>, error) List(@string prefix);
}

partial struct intLister {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Indexer<nint> Indexer;
}

partial interface KindLister {
    slice<@string> KindNames();
}

partial struct podKinds {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Kinds<ж<Pod>, EmbeddedGenericPromotion.lib_package.ObjectΔshapeDyn<ж<Pod>>> Kinds;
}

partial interface Firster {
    @string First();
}

partial struct localLister {
    /*embed*/ internal local<@string> local;
}

partial interface PodFirster {
    ж<Pod> First();
}

partial struct podFirster {
    /*embed*/ internal local<ж<Pod>> local;
}

partial interface Adder {
    void Add(nint v);
    (slice<nint>, error) List(@string prefix);
}

partial struct ptrIndexer {
    /*embed*/ public ж<EmbeddedGenericPromotion.lib_package.Indexer<nint>> Indexer;
}

partial interface Getter {
    (nint, error) Get(nint i);
}

partial struct shadowLister {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Indexer<nint> Indexer;
}

internal static (nint, error) Get(this shadowLister s, nint i) { return (-1, default); }

partial struct genIndexer<T> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Indexer<T> Indexer;
}

partial struct genPtr<T> {
    /*embed*/ public ж<EmbeddedGenericPromotion.lib_package.Indexer<T>> Indexer;
}

internal static partial void main() {
    PodLister pl = new podLister(lib.New<ж<Pod>>("default", Ꮡ(new Pod(Name: "a")), Ꮡ(new Pod(Name: "b"))));
    var (pods, _) = pl.List("x");
    var (p, _) = pl.Get(1);
    var (_, err) = pl.Get(5);
    var evalᴛ1 = len(pods);
    var evalᴛ2 = p.Kind();
    fmt.Println(evalᴛ1, p.Name, evalᴛ2, err);

    IntLister il = new intListerжIntLister(Ꮡ(new intLister(lib.New<nint>("ints", 3, 4, 5))));
    var (ints, _) = il.List("y");
    fmt.Println(ints);

    var direct = new podLister(lib.New<ж<Pod>>("d", Ꮡ(new Pod(Name: "c"))));
    var (d, _) = direct.Indexer.Get(0);
    fmt.Println(d.Name);

    var (_, isLister) = ((any)direct)._<PodLister>(ᐧ);
    var (_, isIntLister) = ((any)(Ꮡ(new intLister())))._<IntLister>(ᐧ);
    fmt.Println(isLister, isIntLister);

    KindLister kl = new podKinds(lib.NewKinds<ж<Pod>, lib.ObjectΔshapeDyn<ж<Pod>>>(Ꮡ(new Pod(Name: "e")), Ꮡ(new Pod(Name: "f"))));
    fmt.Println(kl.KindNames());

    Firster f = new localLister(new local<@string>(items: ["first"]));
    fmt.Println(f.First());

    PodFirster pf = new podFirster(new local<ж<Pod>>(items: [Ꮡ(new Pod(Name: "g"))]));
    fmt.Println(pf.First().Name);

    var il2 = Ꮡ(new intLister(lib.New<nint>("ints2", 1)));
    il2.of(intLister.ᏑIndexer).Add(2);
    Adder a = new intListerжAdder(il2);
    a.Add(3);
    var (ᴛ1, ᴛ2) = il2.Value.Indexer.List("z");
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(il2.Label);

    ref var x = ref heap<lib.Indexer<nint>>(lib.New<nint>("ptr", 7), out var Ꮡx);
    var pi = new ptrIndexer(Ꮡx);
    pi.Indexer.Add(8);
    Adder a2 = pi;
    a2.Add(9);
    var (v, _) = pi.Indexer.Value.Get(0);
    var (ᴛ3, ᴛ4) = x.List("p");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(pi.Label, v);

    var sh = new shadowLister(lib.New<nint>("sh", 5));
    var (g1, _) = sh.Get(0);
    var (g2, _) = sh.Indexer.Get(0);
    Getter gl = sh;
    var (g3, _) = gl.Get(0);
    fmt.Println(g1, g2, g3);

    var gi = new genIndexer<nint>(lib.New<nint>("gen", 1));
    gi.Label += "!"u8;
    ref var gx = ref heap<lib.Indexer<@string>>(lib.New<@string>("genptr", (@string)"s"), out var Ꮡgx);
    var gp = new genPtr<@string>(Ꮡgx);
    gp.Label = "set:"u8 + gp.Label;
    fmt.Println(gi.Label, gp.Label, gx.Label);

    genericStructs();
    repeatedEmbeds();
}

} // end main_package

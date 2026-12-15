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

internal static void main() {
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
}

} // end main_package

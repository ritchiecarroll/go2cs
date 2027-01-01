namespace go;

using fmt = fmt_package;
using dom = DefinedForeignStructChain.dom_package;
using DefinedForeignStructChain;

partial class main_package {

partial struct own /*global::go.DefinedForeignStructChain.dom_package.PostUser*/;
partial struct ownDeep /*own*/;

partial struct plain {
    public @string Name;
    public slice<@string> Tags;
}

partial struct ownBox /*global::go.DefinedForeignStructChain.dom_package.Box*/;

internal static nint get(this ownBox b) { return ((dom.Box)b).Get(); }

partial struct ownNest /*global::go.DefinedForeignStructChain.dom_package.NestOver*/;

partial struct ownInt /*global::go.DefinedForeignStructChain.dom_package.GenInt*/;
partial struct ownInts /*ownInt*/;
partial struct ownStr /*global::go.DefinedForeignStructChain.dom_package.Gen<@string>*/;
partial struct ownGen<T> /*global::go.DefinedForeignStructChain.dom_package.Gen<T>*/;
partial struct ownPair<T> /*global::go.DefinedForeignStructChain.dom_package.Pair<T>*/;
partial struct box<T> {
    public T V;
}
partial struct ownDuo /*global::go.DefinedForeignStructChain.dom_package.DuoInt*/;
partial struct duo<K, V> {
    public K Key;
    public slice<V> Vals;
}

internal static void main() {
    foreign();
    local();
    unnamed();
    pointers();
    copies();
    hidden();
    generics();
}

internal static void foreign() {
    var u = new dom.User(Name: "a", Tags: ["x"]);
    var (b, p, d) = ((dom.Body)u, (dom.PostUser)(dom.Body)u, (dom.Deep)(dom.PostUser)(dom.Body)u);
    var (o, ob) = ((dom.Other)(dom.User)b, (dom.OtherBody)(dom.Other)(dom.User)(dom.Body)p);
    fmt.Println(b, p, d, o, ob);
    fmt.Println((dom.User)(dom.Body)p, (dom.User)(dom.Body)(dom.PostUser)d, (dom.Body)(dom.PostUser)d, (dom.PostUser)(dom.Body)(dom.User)(dom.Other)ob, (dom.Other)(dom.User)(dom.Body)(dom.PostUser)d, (dom.User)(dom.Other)ob, ((dom.User)(dom.Body)(dom.PostUser)d).Hello());

    var (t, tb) = (domꓸTwin(u), (dom.TwinBody)domꓸTwin(u));
    fmt.Println(t, tb, domꓸUser((dom.Twin)tb), (dom.Deep)(dom.PostUser)(dom.Body)domꓸUser((dom.Twin)tb), (dom.PostUser)(dom.Body)domꓸUser((dom.Twin)tb), (dom.PostUser)(dom.Body)domꓸUser(t));
    fmt.Printf("%T %T %T\n"u8, d, tb, (dom.PostUser)(dom.Body)domꓸUser((dom.Twin)tb));
}

internal static void local() {
    var u = new dom.User(Name: "b", Tags: ["y"]);
    var d = (dom.Deep)(dom.PostUser)(dom.Body)u;
    fmt.Println((own)(dom.PostUser)(dom.Body)u, (ownDeep)(own)(dom.PostUser)(dom.Body)u, (ownDeep)(own)(dom.PostUser)d, (ownDeep)(own)((dom.PostUser)(dom.Body)u), (dom.User)(dom.Body)(dom.PostUser)(own)((ownDeep)(own)(dom.PostUser)d), (dom.Deep)(dom.PostUser)((own)(dom.PostUser)(dom.Body)u));
    fmt.Println((plain)d, (dom.Deep)((plain)u), (dom.TwinBody)domꓸTwin((dom.User)(dom.Body)(dom.PostUser)((own)(dom.PostUser)(dom.Body)u)), (own)(dom.PostUser)(dom.Body)(dom.User)((plain)u), (plain)(dom.User)(dom.Body)(dom.PostUser)(own)((ownDeep)(own)(dom.PostUser)(dom.Body)u));
}

internal partial struct unnamed_lit /*dyn*/ {
    public @string Name;
    public slice<@string> Tags;
}

internal static void unnamed() {
    var lit = new unnamed_lit("lit", default);
    fmt.Println((dom.Deep)lit, (dom.PostUser)lit, (dom.OtherBody)lit, (own)((dom.PostUser)lit));

    dom.Deep d = lit;
    d.Name = "back";
    lit = d;
    fmt.Println(d, lit);
}

internal static partial void pointers() {
    ref var u = ref heap<dom.User>(new dom.User(Name: "c"), out var Ꮡu);
    [GoFunc("pointers.func1")] void rename(ж<dom.PostUser> p) {
        p.Name += "!"u8;
    }
    rename(Ꮡu.Reinterpret<dom.User, dom.PostUser>());

    var twin = Ꮡu.Reinterpret<dom.User, dom.TwinBody>();
    twin.Name += "?"u8;
    fmt.Println(u.Name, twin.Name, (Ꮡu.Reinterpret<dom.User, own>()).Value.Name);
}

internal static void copies() {
    var g = new dom.Grid(Cells: array<nint>([1, 2]));
    var over = ((dom.GridOver2)(dom.GridOver)g).ΔClone();
    var back = ((dom.Grid)(dom.GridOver)over).ΔClone();
    over.Cells[0] = 9;
    back.Cells[1] = 8;
    fmt.Println(g, over, back);

    var n = new dom.Nest();
    (n.In.A, n.In.B) = (3, 4);
    var n2 = (dom.NestOver2)(dom.NestOver)n;
    n2.In.A = 5;
    fmt.Println(n, n2, (dom.Nest)(dom.NestOver)n2, (ownNest)(dom.NestOver)n2, (dom.NestOver2)(dom.NestOver)((ownNest)(dom.NestOver)n));
}

internal static void hidden() {
    var b = new dom.Box(Text: "t").Set(4);
    fmt.Println((dom.BoxOver)b, (dom.BoxOver)((dom.BoxOver2)(dom.BoxOver)b), ((dom.Box)(dom.BoxOver)((dom.BoxOver2)(dom.BoxOver)b)).Get());
    fmt.Println(((ownBox)(dom.Box)((dom.BoxOver)b)).get(), (dom.BoxOver)(dom.Box)((ownBox)b), ((ownBox)(dom.Box)(dom.BoxOver)((dom.BoxOver2)(dom.BoxOver)b)).Text);
}

internal static void generics() {
    var g = new dom.GenInt(new dom.Gen<nint>(V: 6));
    fmt.Println((dom.GenInts)g, builtin.structcast<dom.GenInts, dom.Gen<nint>>(((dom.GenInts)g)), builtin.structcast<dom.Gen<nint>, dom.GenInts>(new dom.Gen<nint>(V: 7)), builtin.structcast<dom.Rival<nint>, dom.GenInts>(new dom.Rival<nint>(V: 8)));
    fmt.Println((ownInt)g, builtin.structcast<ownInt, dom.Gen<nint>>(((ownInt)g)), (dom.GenInts)(dom.GenInt)((ownInt)g), (ownInts)(ownInt)g, builtin.structcast<ownInts, dom.Gen<nint>>(((ownInts)(ownInt)g)));
    fmt.Println(builtin.structcast<dom.Gen<nint>, ownInts>(new dom.Gen<nint>(V: 9)), (ownInt)(dom.GenInt)((dom.GenInts)g), builtin.structcast<box<nint>, ownInt>(new box<nint>(V: 1)), builtin.structcast<ownInts, box<nint>>(((ownInts)(ownInt)g)));
    fmt.Println(builtin.structcast<box<nint>, dom.GenInts>(new box<nint>(V: 2)), builtin.structcast<dom.Rival<nint>, ownInt>(new dom.Rival<nint>(V: 3)), builtin.structcast<ownInts, dom.Rival<nint>>(((ownInts)(ownInt)g)));
    var s = (ownStr)new dom.Gen<@string>(V: "s");
    fmt.Println(s, builtin.structcast<ownStr, ownGen<@string>>(s), ((dom.Gen<@string>)builtin.structcast<ownStr, ownGen<@string>>(s)), builtin.structcast<dom.Gen<nint>, ownPair<nint>>(((dom.Gen<nint>)g)), builtin.structcast<ownPair<nint>, dom.Gen<nint>>(new ownPair<nint>(new dom.Gen<nint>(V: 4))));

    var o = builtin.structcast<duo<@string, nint>, ownDuo>(new duo<@string, nint>(Key: "k", Vals: [1, 2]));
    var (l, f) = (builtin.structcast<ownDuo, duo<@string, nint>>(o), builtin.structcast<ownDuo, dom.Duo<@string, nint>>(o));
    (l.Key, l.Vals[0]) = ("l", 5);
    fmt.Println(o, l, f, builtin.structcast<duo<@string, nint>, dom.DuoInt>(l), builtin.structcast<dom.Duo<@string, nint>, dom.DuoInts>(f), (dom.DuoInts)(dom.DuoInt)o, ((ownDuo)(dom.DuoInt)builtin.structcast<duo<@string, nint>, dom.DuoInts>(l)));
}

} // end main_package

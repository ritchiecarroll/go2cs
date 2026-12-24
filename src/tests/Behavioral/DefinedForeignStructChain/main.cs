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
    var (b, p, d) = ((dom.Body)u, domꓸPostUser(u), domꓸDeep(u));
    var (o, ob) = (domꓸOther(b), domꓸOtherBody(p));
    fmt.Println(b, p, d, o, ob);
    fmt.Println(domꓸUser(p), domꓸUser(d), domꓸBody(d), domꓸPostUser(ob), domꓸOther(d), domꓸUser(ob), domꓸUser(d).Hello());

    var (t, tb) = (domꓸTwin(u), domꓸTwinBody(u));
    fmt.Println(t, tb, domꓸUser(tb), domꓸDeep(tb), domꓸPostUser(tb), domꓸPostUser(t));
    fmt.Printf("%T %T %T\n"u8, d, tb, domꓸPostUser(tb));
}

internal static void local() {
    var u = new dom.User(Name: "b", Tags: ["y"]);
    var d = domꓸDeep(u);
    fmt.Println((own)u, (ownDeep)u, (ownDeep)d, (ownDeep)domꓸPostUser(u), (dom.User)((ownDeep)d), (dom.Deep)((own)u));
    fmt.Println((plain)d, (dom.Deep)((plain)u), (dom.TwinBody)((own)u), (own)((plain)u), (plain)((ownDeep)u));
}

internal partial struct unnamed_lit /*dyn*/ {
    public @string Name;
    public slice<@string> Tags;
}

internal static void unnamed() {
    var lit = new unnamed_lit("lit", default);
    fmt.Println((dom.Deep)lit, (dom.PostUser)lit, (dom.OtherBody)lit, (own)lit);

    dom.Deep d = lit;
    d.Name = "back";
    lit = d;
    fmt.Println(d, lit);
}

internal static void pointers() {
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
    var over = domꓸGridOver2(g).ΔClone();
    var back = domꓸGrid(over).ΔClone();
    over.Cells[0] = 9;
    back.Cells[1] = 8;
    fmt.Println(g, over, back);

    var n = new dom.Nest();
    (n.In.A, n.In.B) = (3, 4);
    var n2 = domꓸNestOver2(n);
    n2.In.A = 5;
    fmt.Println(n, n2, domꓸNest(n2), (ownNest)n2, (dom.NestOver2)((ownNest)n));
}

internal static void hidden() {
    var b = new dom.Box(Text: "t").Set(4);
    fmt.Println((dom.BoxOver)b, (dom.BoxOver)domꓸBoxOver2(b), domꓸBox(domꓸBoxOver2(b)).Get());
    fmt.Println(((ownBox)((dom.BoxOver)b)).get(), (dom.BoxOver)((ownBox)b), ((ownBox)domꓸBoxOver2(b)).Text);
}

internal static void generics() {
    var g = new dom.GenInt(new dom.Gen<nint>(V: 6));
    fmt.Println((dom.GenInts)g, builtin.structcast<dom.GenInts, dom.Gen<nint>>(((dom.GenInts)g)), builtin.structcast<dom.Gen<nint>, dom.GenInts>(new dom.Gen<nint>(V: 7)), builtin.structcast<dom.Rival<nint>, dom.GenInts>(new dom.Rival<nint>(V: 8)));
    fmt.Println((ownInt)g, builtin.structcast<ownInt, dom.Gen<nint>>(((ownInt)g)), (dom.GenInts)((ownInt)g), (ownInts)g, builtin.structcast<ownInts, dom.Gen<nint>>(((ownInts)g)));
    fmt.Println(builtin.structcast<dom.Gen<nint>, ownInts>(new dom.Gen<nint>(V: 9)), (ownInt)((dom.GenInts)g), (ownInt)new box<nint>(V: 1), (box<nint>)((ownInts)g));
    fmt.Println(builtin.structcast<box<nint>, dom.GenInts>(new box<nint>(V: 2)), (ownInt)new dom.Rival<nint>(V: 3), (dom.Rival<nint>)((ownInts)g));
    var s = (ownStr)new dom.Gen<@string>(V: "s");
    fmt.Println(s, (ownGen<@string>)s, (dom.Gen<@string>)((ownGen<@string>)s), builtin.structcast<dom.Gen<nint>, ownPair<nint>>(((dom.Gen<nint>)g)), builtin.structcast<ownPair<nint>, dom.Gen<nint>>(new ownPair<nint>(new dom.Gen<nint>(V: 4))));
}

} // end main_package

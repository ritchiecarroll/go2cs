namespace go;

using fmt = fmt_package;
using elem = ForeignSelfConstraintValue.elem_package;
using lib = ForeignSelfConstraintValue.lib_package;
using ForeignSelfConstraintValue;

partial class main_package {

partial struct S {
    internal nint n;
}

public static ж<S> Double(this ref S s) { return Ꮡ(new S(s.n * 2)); }
public static nint Value(this ref S s) { return s.n; }
public static @string Key(this ref S s) { return fmt.Sprint("k", s.n); }

internal static lib.Doubler<ж<S>> give(nint n) { return new SжDoubler(Ꮡ(new S(n))); }

internal static lib.Keyed<lib.жKeyed<S>> keyed() { return new lib.жKeyed<S>(Ꮡ(new S(10))); }

internal static partial void main() {
    lib.Doubler<ж<S>> d = new SжDoubler(Ꮡ(new S(1)));
    fmt.Println(d.Value(), d.Double().Value(), give(3).Double().n);

    lib.Doubler<ж<elem.Node>> e = new elem_NodeжDoubler(Ꮡ(new elem.Node(N: 5)));
    fmt.Println(e.Double().N);

    lib.Keyed<lib.жKeyed<S>> p = new lib.жKeyed<S>(Ꮡ(new S(7)));
    ж<S> r = ((ж<S>)(p.Double()));
    fmt.Println(p.Key(), r.Key(), r.n);

    lib.Keyed<lib.жKeyed<elem.Node>> k = new lib.жKeyed<elem.Node>(Ꮡ(new elem.Node(N: 6)));
    ж<elem.Node> n = ((ж<elem.Node>)(k.Double()));
    var evalᴛ1 = k.Key();
    var evalᴛ2 = keyed();
    var evalᴛ3 = evalᴛ2.Key();
    fmt.Println(evalᴛ1, n.N, evalᴛ3);
    var keys = new map<@string, lib.Keyed<lib.жKeyed<S>>>{["a"] = new lib.жKeyed<S>(Ꮡ(new S(8)))};
    fmt.Println(keys["a"].Key());

    lib.Loose<ж<S>> l = new SжLoose(Ꮡ(new S(9)));
    fmt.Println(l.Double().n);

    fmt.Println(lib.Twice<lib.жDoubler<S>>(Ꮡ(new S(2))), lib.Twice<lib.жDoubler<elem.Node>>(Ꮡ(new elem.Node(N: 3))));
    lib.Getter g = new lib_BoxᴠGetter(new lib.Box<ж<S>, lib.DoublerΔshapeDyn<ж<S>, ж<S>>>(V: Ꮡ(new S(4))));
    fmt.Println(g.Get());
    var (s, ok) = d._<ж<S>>(ᐧ);
    fmt.Println(s.n, ok);
    var list = slice<lib.Doubler<ж<S>>>([new SжDoubler(Ꮡ(new S(1))), d, default]);
    fmt.Println(len(list), AreEqual(list[1], d), list[2] == nil);
}

} // end main_package

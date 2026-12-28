namespace go;

using fmt = fmt_package;
using lib = GenericStructOfAForeignEmbed.lib_package;
using GenericStructOfAForeignEmbed;

partial class main_package {

partial struct direct<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Base Base;
    internal T v;
}
partial struct deep<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Mid Mid;
    internal T v;
}
partial struct linked<T> {
    /*embed*/ public ж<GenericStructOfAForeignEmbed.lib_package.Counter> Counter;
    internal T v;
}
partial struct counted<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Counter Counter;
    internal T v;
}
partial struct held<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Holder<T> Holder;
    internal slice<T> v;
}
partial struct own<T> {
    /*embed*/ internal direct<T> direct;
}

partial struct rival<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Base Base;
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Deep Deep;
    internal T v;
}

partial struct through<T> {
    /*embed*/ public GenericStructOfAForeignEmbed.lib_package.Linked Linked;
    internal T v;
}

internal static void all<N, NΔNamed>(@string name, N a, N b)
    where NΔNamed : struct, lib.NamedΔshape<N>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    var ns = slice<N>([a.ΔCopy(), b.ΔCopy()]);
    var s = Ꮡ(new lib.Shelf<N, NΔNamed>());
    s.Put(b);
    var nsʗ1 = ns;
    fmt.Println(name, lib.Show<N, NΔNamed>(ns), lib.Many<N, NΔNamed>(ns.ꓸꓸꓸ), lib.Many<N, NΔNamed>(b.ΔCopy(), a.ΔCopy()), s.Text(), lib.Loop<N, NΔNamed>(ns, [GoFunc("all[...].func1")] (nint i) => {
        assign(ref nsʗ1[i], b);
    }));
}

internal static void main() {
    var d = slice<direct<nint>>([new(new lib.Base(N: 1), 5), new(new lib.Base(N: 2), 6)]);
    var dʗ1 = d;
    fmt.Println(lib.Show<direct<nint>, lib.NamedΔshapeDyn<direct<nint>>>(d), lib.Many<direct<nint>, lib.NamedΔshapeDyn<direct<nint>>>(d.ꓸꓸꓸ), lib.Loop<direct<nint>, lib.NamedΔshapeDyn<direct<nint>>>(d, [GoFunc("main.func1")] (nint i) => {
        dʗ1[i].N += 10;
    }), d[1].N);
    var p = slice<ж<direct<@string>>>([Ꮡ(new direct<@string>(Base: new lib.Base(N: 3))), Ꮡ(new direct<@string>(Base: new lib.Base(N: 4)))]);
    var pʗ1 = p;
    fmt.Println(lib.Show<ж<direct<@string>>, lib.NamedΔshapeDyn<ж<direct<@string>>>>(p), lib.Many<ж<direct<@string>>, lib.NamedΔshapeDyn<ж<direct<@string>>>>(p.ꓸꓸꓸ), lib.Loop<ж<direct<@string>>, lib.NamedΔshapeDyn<ж<direct<@string>>>>(p, [GoFunc("main.func2")] (nint i) => {
        pʗ1[1] = pʗ1[0];
    }));

    all<direct<nint>, lib.NamedΔshapeDyn<direct<nint>>>("direct", d[0], d[1]);
    all<ж<direct<@string>>, lib.NamedΔshapeDyn<ж<direct<@string>>>>("pointer", p[0], Ꮡ(new direct<@string>(Base: new lib.Base(N: 8))));
    all<deep<nint>, lib.NamedΔshapeDyn<deep<nint>>>("deep", new deep<nint>(Mid: new lib.Mid(Base: new lib.Base(N: 1))), new deep<nint>(Mid: new lib.Mid(Base: new lib.Base(N: 2))));
    all<linked<bool>, lib.NamedΔshapeDyn<linked<bool>>>("linked", new linked<bool>(Counter: Ꮡ(new lib.Counter())), new linked<bool>(Counter: Ꮡ(new lib.Counter(N: 50))));
    all<ж<counted<bool>>, lib.NamedΔshapeDyn<ж<counted<bool>>>>("counted", Ꮡ(new counted<bool>()), Ꮡ(new counted<bool>(Counter: new lib.Counter(N: 50))));
    all<held<@string>, lib.NamedΔshapeDyn<held<@string>>>("held", new held<@string>(Holder: new lib.Holder<@string>(V: "x")), new held<@string>(Holder: new lib.Holder<@string>(V: "y")));
    all<own<nint>, lib.NamedΔshapeDyn<own<nint>>>("own", new own<nint>(d[0]), new own<nint>(d[1]));
    all<rival<nint>, lib.NamedΔshapeDyn<rival<nint>>>("rival", new rival<nint>(Base: new lib.Base(N: 1), Deep: lib.NewDeep(70)), new rival<nint>(Base: new lib.Base(N: 2), Deep: lib.NewDeep(80)));
    all<ж<rival<nint>>, lib.NamedΔshapeDyn<ж<rival<nint>>>>("rival's pointer", Ꮡ(new rival<nint>(Base: new lib.Base(N: 3), Deep: lib.NewDeep(70))), Ꮡ(new rival<nint>(Base: new lib.Base(N: 4), Deep: lib.NewDeep(80))));
    all<through<nint>, lib.NamedΔshapeDyn<through<nint>>>("through", new through<nint>(Linked: new lib.Linked(Counter: Ꮡ(new lib.Counter()))), new through<nint>(Linked: new lib.Linked(Counter: Ꮡ(new lib.Counter(N: 50)))));
    all<ж<through<nint>>, lib.NamedΔshapeDyn<ж<through<nint>>>>("through's pointer", Ꮡ(new through<nint>(Linked: new lib.Linked(Counter: Ꮡ(new lib.Counter())))), Ꮡ(new through<nint>(Linked: new lib.Linked(Counter: Ꮡ(new lib.Counter(N: 50))))));
    all<direct<direct<nint>>, lib.NamedΔshapeDyn<direct<direct<nint>>>>("of itself", new direct<direct<nint>>(Base: new lib.Base(N: 7), v: new(nil)), new direct<direct<nint>>(Base: new lib.Base(N: 9), v: d[0]));
}

} // end main_package

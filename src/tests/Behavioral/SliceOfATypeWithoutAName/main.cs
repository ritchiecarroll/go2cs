namespace go;

using fmt = fmt_package;
using lib = SliceOfATypeWithoutAName.lib_package;
using SliceOfATypeWithoutAName;

partial class main_package {

partial struct node {
    internal @string n;
}

internal static @string Name(this ref node n) { return n.n; }

partial struct leaf {
    internal @string n;
}

internal static @string Name(this leaf l) { return l.n; }

internal static partial @string /*r*/ own<T, TΔNamer>(slice<T> s, Action f)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    @string r = default;

    f();
    foreach (var (_, x) in range(s)) {
        r += TΔNamer.Name(x) + ";"u8;
    }
    return r;
}

internal static void all<T, TΔNamer>(@string name, slice<T> s)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    var sʗ1 = s;
    fmt.Println(name, lib.Join<T, TΔNamer>(s), own<T, TΔNamer>(s, [GoFunc("all[...].func1")] () => {
        assign(ref sʗ1[1], sʗ1[2]);
    }));
}

internal partial struct main_is /*dyn*/ {
    /*embed*/ public SliceOfATypeWithoutAName.lib_package.Namer Namer;
}

internal partial struct main_ns /*dyn*/ {
    /*embed*/ internal ж<node> node;
}

internal partial struct main_ls /*dyn*/ {
    /*embed*/ internal leaf leaf;
    internal nint k;
}

internal static partial void main() {
    var ps = lib.Plains("x", "y", "z");
    var psʗ1 = ps;

    fmt.Println(lib.Join<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(ps), lib.Many<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(ps.ꓸꓸꓸ), lib.Many<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(ps[1], ps[0]), lib.Loop<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(ps, [GoFunc("main.func1")] (nint i) => {
        psʗ1[i] = psʗ1[2];
    }), own<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(ps, [GoFunc("main.func2")] () => {
    }));
    all<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>("plains", lib.Plains("a", "b", "c"));

    var ss = lib.Smalls(3);
    lib.Fill(ss[..2], ss[2]);
    var ssʗ1 = ss;

    var ssʗ2 = ss;
    fmt.Println(lib.Join<lib.small, lib.NamerΔshapeOf<lib.small>>(ss), lib.Loop<lib.small, lib.NamerΔshapeOf<lib.small>>(ss, [GoFunc("main.func3")] (nint i) => {
        ssʗ1[i]++;
    }), own<lib.small, lib.NamerΔshapeOf<lib.small>>(ss, [GoFunc("main.func4")] () => {
        ssʗ2[0] = 9;
    }), lib.First(ss) == ss[0]);
    all<lib.small, lib.NamerΔshapeOf<lib.small>>("smalls", lib.Smalls(3));

    var bs = lib.Boxes((nint)7, (nint)8, (nint)9);
    var bsʗ1 = bs;
    fmt.Println(lib.Join<lib.box<nint>, lib.NamerΔshapeOf<lib.box<nint>>>(bs), lib.Many<lib.box<nint>, lib.NamerΔshapeOf<lib.box<nint>>>(bs[2]), own<lib.box<nint>, lib.NamerΔshapeOf<lib.box<nint>>>(bs, [GoFunc("main.func5")] () => {
        bsʗ1[0] = bsʗ1[1];
    }));

    var @is = slice<main_is>([new(new lib.ItemжNamer(Ꮡ(new lib.Item(N: "x")))), new(new lib_plainжNamer(ps[0])), new(ss[0])]);
    var isʗ1 = @is;
    fmt.Println(lib.Join<main_is, lib.NamerΔshapeDyn<main_is>>(@is), own<main_is, lib.NamerΔshapeDyn<main_is>>(@is, [GoFunc("main.func6")] () => {
        isʗ1[1] = isʗ1[0];
    }), lib.First(@is).Namer.Name());

    var ns = slice<main_ns>([new(Ꮡ(new node("a"))), new(Ꮡ(new node("b")))]);
    lib.Fill(ns[..1], new main_ns(ns[1].node));
    var nsʗ1 = ns;
    fmt.Println(lib.Join<main_ns, lib.NamerΔshapeDyn<main_ns>>(ns), ns[0].node == ns[1].node, own<main_ns, lib.NamerΔshapeDyn<main_ns>>(ns, [GoFunc("main.func7")] () => {
        nsʗ1[1].node = Ꮡ(new node("c"));
    }));

    var ls = slice<main_ls>([new(new leaf("l"), 1), new(new leaf("m"), 2)]);
    var lsʗ1 = ls;

    var lsʗ2 = ls;
    fmt.Println(lib.Loop<main_ls, lib.NamerΔshapeDyn<main_ls>>(ls, [GoFunc("main.func8")] (nint i) => {
        lsʗ1[i].leaf.n += "!"u8;
    }), own<main_ls, lib.NamerΔshapeDyn<main_ls>>(ls, [GoFunc("main.func9")] () => {
        lsʗ2[0] = lsʗ2[1];
    }), lib.First(ls).k);

    var qs = slice<ж<main_ns>>([Ꮡ(new main_ns(ns[0].node)), Ꮡ(new main_ns(Ꮡ(new node("q"))))]);
    var qsʗ1 = qs;
    fmt.Println(lib.Join<ж<main_ns>, lib.NamerΔshapeDyn<ж<main_ns>>>(qs), own<ж<main_ns>, lib.NamerΔshapeDyn<ж<main_ns>>>(qs, [GoFunc("main.func10")] () => {
        qsʗ1[0] = qsʗ1[1];
    }), lib.First(qs) == qs[1]);
}

} // end main_package

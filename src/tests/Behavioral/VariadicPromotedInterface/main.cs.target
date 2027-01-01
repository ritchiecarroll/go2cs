namespace go;

using fmt = fmt_package;
using logs = VariadicPromotedInterface.logs_package;
using VariadicPromotedInterface;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface Adder {
    nint Add(params ꓸꓸꓸnint xsʗp);
    @string Join(@string sep, params ꓸꓸꓸstring partsʗp);
}

partial struct sum {
    internal nint start;
}

internal static nint Add(this sum s, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        s.start += x;
    }
    return s.start;
}

internal static @string Join(this sum s, @string sep, params ꓸꓸꓸstring partsʗp) {
    var parts = partsʗp.slice();

    return fmt.Sprintf("%d%s%q"u8, len(parts), sep, parts);
}

partial struct @base {
    /*embed*/ public Adder Adder;
    internal nint id;
}

partial struct account {
    /*embed*/ internal @base @base;
    internal @string owner;
}

partial struct linked {
    /*embed*/ internal ж<@base> @base;
}

partial struct deep {
    /*embed*/ internal account account;
}

internal static partial nint total(this ref account a) { return a.Add(1, 2) + a.Add(); }

partial struct @out {
    internal @string prefix;
}

internal static void Logf(this @out o, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    fmt.Printf(o.prefix + format + "\n"u8, args.ꓸꓸꓸ);
}

internal static nint Count(this @out o, params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    return len(names);
}

partial struct server {
    /*embed*/ public VariadicPromotedInterface.logs_package.Base Base;
    internal nint port;
}

partial struct proxy {
    /*embed*/ internal ж<server> server;
}

internal static partial void start(this ref server s) {
    s.Logf("listening on %d, id %d", s.port, s.ID);
    s.Logf("ready");
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object twoˢ = (@string)"two"u8;

internal static partial void main() {
    ref var b = ref heap<@base>(new @base(new sum(100), 1), out var Ꮡb);
    fmt.Println(b.Adder.Add(1), b.Adder.Add(), b.Adder.Join("-", "x", "y"));

    var a = new account(b, "ann");
    fmt.Println(a.Add(1, 2, 3), a.Add(), a.Add(slice<nint>([4, 5]).ꓸꓸꓸ), a.total());
    fmt.Println(a.Join("+"), a.Join("+", "p", "q"));

    var p = Ꮡ(new account(b, "bob"));
    fmt.Println(p.Add(7), p.Add(), p.Join("/", "z"));

    ref var l = ref heap<linked>(new linked(Ꮡb), out var Ꮡl);
    fmt.Println(l.Add(8, 9), (Ꮡl).Add());

    var d = Ꮡ(new deep(a));
    fmt.Println(d.Add(1, 1), d.Join(","u8, slice<@string>(["s", "t"]).ꓸꓸꓸ));

    Funcꓸꓸꓸ<nint, nint> add = d.Value.account.@base.Adder.Add;
    fmt.Println(add(5, 6), add());

    Adder i = a;
    fmt.Println(i.Add(2, 2), i.Join(";"));

    var s = Ꮡ(new server(new logs.Base(Logger: new @out("[srv] "), ID: 7), 80));
    s.start();
    s.Logf("%v %v"u8, slice<any>([(nint)1, twoˢ]).ꓸꓸꓸ);
    fmt.Println(s.Count("a", "b"), s.Count());

    var x = new proxy(s);
    x.Logf("proxy %s", (@string)"on");
    fmt.Println(x.Count("a"));
}

} // end main_package

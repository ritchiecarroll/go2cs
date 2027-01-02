namespace go;

using fmt = fmt_package;
using ꓸꓸꓸpartial = variadic<main_package.Δpartial>;

partial class main_package {

partial interface matcher<T> {
    bool match(T _);
}

partial struct above {
    internal nint n;
}

internal static bool match(this above a, nint v) { return v > a.n; }

partial struct Δnot<T> {
    internal matcher<T> m;
}

internal static partial bool match<T>(this Δnot<T> n, T v) { return !n.m.match(v); }

partial struct Δfrom {
    internal nint n;
}

partial struct Δpartial {
    internal nint n;
}

partial struct Δwhere {
    internal nint n;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case Δnot<nint> t: {
        return fmt.Sprint("not ", t.match(1));
    }
    case Δfrom t: {
        return fmt.Sprint("from ", t.n);
    }
    case ж<Δpartial> t: {
        return fmt.Sprint("partial ", t.n);
    }
    case Δwhere t: {
        return fmt.Sprint("where ", t.n);
    }}
    return "none";
}

internal static partial void patterns() {
    var n = new Δnot<nint>(new above(3));
    matcher<nint> m = n;
    fmt.Println("not:", m.match(2), m.match(5), AreEqual(m, ((matcher<nint>)new Δnot<nint>(new above(3)))), n == new Δnot<nint>(new above(4)));

    [GoFunc("patterns.func1")] Δfrom start(nint nΔ1) => new Δfrom(nΔ1);
    [GoFunc("patterns.func2")] Δpartial some(params ꓸꓸꓸpartial xsʗp) {
        var xs = xsʗp.sslice();
        return xs[len(xs) - 1];
    }
    fmt.Println("from, partial:", start(2) == new Δfrom(2), some(new Δpartial(1), new Δpartial(6)).n);

    var seen = new map<any, nint>{[n] = 1, [new Δfrom(1)] = 2, [new Δwhere(1)] = 3};
    fmt.Println("keys:", seen[new Δnot<nint>(new above(3))], seen[new Δfrom(1)], seen[new Δwhere(1)], seen[new Δpartial(1)]);
    fmt.Println(kind(n), kind(start(8)), kind(Ꮡ(new Δpartial(9))), kind(new Δwhere(7)), kind(new Δpartial(9)));

    var Δwhere = new Δwhere(4);
    Δwhere.n++;
    fmt.Println("where:", Δwhere.n, Δwhere);
}

} // end main_package

namespace go.PromotedPointerEmbedUnexportedTail;

using far = go.PromotedPointerEmbedUnexportedTail.far_package;
using go.PromotedPointerEmbedUnexportedTail;

partial class lib_package {

partial struct lister<T> {
    internal slice<T> items;
}

internal static void Add⁔<T>(/*this*/ ref lister<T> l, T v) { l.items = append(l.items, v.ΔCopy()); }
internal static slice<T> List⁔<T>(/*this*/ ref lister<T> l) { return l.items; }
internal static nint Count⁔<T>(/*this*/ ref lister<T> l) { return len(l.items); }

partial struct Client<T> {
    /*embed*/ internal lister<T> lister;
    public @string Name;
}

public static ж<Client<T>> NewClient<T>(@string name) { return Ꮡ(new Client<T>(Name: name)); }

partial struct counter {
    internal nint n;
}

internal static nint Bump⁔(/*this*/ ref counter c) {
    c.n++;
    return c.n;
}

internal static nint Read⁔(/*this*/ counter c) { return c.n; }

partial struct Plain {
    /*embed*/ internal counter counter;
}

partial struct mid {
    /*embed*/ internal counter counter;
}

partial struct Deep {
    /*embed*/ internal mid mid;
}

partial struct Tally {
    internal nint total;
}

internal static nint Plus⁔(/*this*/ ref Tally t, nint n) {
    t.total += n;
    return t.total;
}

partial struct Open {
    /*embed*/ public Tally Tally;
}

partial struct Inner {
    /*embed*/ internal counter counter;
}

partial struct Outer {
    /*embed*/ public Inner Inner;
}

partial struct wrap {
    /*embed*/ public Tally Tally;
}

partial struct Rev {
    /*embed*/ internal wrap wrap;
}

partial struct Third {
    /*embed*/ public go.PromotedPointerEmbedUnexportedTail.far_package.Shell Shell;
}

} // end lib_package

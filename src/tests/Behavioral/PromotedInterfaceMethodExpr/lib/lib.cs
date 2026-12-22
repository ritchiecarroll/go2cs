namespace go.PromotedInterfaceMethodExpr;

partial class lib_package {

partial interface namer {
    @string Name();
    @string Greet(@string to);
}

partial interface Namer {
    @string Name();
    @string Greet(@string to);
}

partial struct impl {
    internal @string n;
}

internal static @string Name⁔(/*this*/ impl i) { return i.n; }
internal static @string Greet⁔(/*this*/ impl i, @string to) { return i.n + " greets "u8 + to; }

partial struct Hidden {
    /*embed*/ internal namer namer;
}

partial struct holder {
    /*embed*/ internal namer namer;
}

partial struct Deep {
    /*embed*/ internal holder holder;
}

partial struct mid {
    /*embed*/ public Namer Namer;
}

partial struct Open {
    /*embed*/ internal mid mid;
}

partial struct Shown {
    /*embed*/ public Namer Namer;
}

public static Hidden NewHidden(@string n) { return new Hidden(new impl(n)); }
public static Deep NewDeep(@string n) { return new Deep(new holder(new impl(n))); }
public static Open NewOpen(@string n) { return new Open(new mid(new impl(n))); }
public static Shown NewShown(@string n) { return new Shown(new impl(n)); }

} // end lib_package

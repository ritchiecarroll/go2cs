namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct @base {
    internal nint n;
}

internal static nint Inc(this ref @base b) {
    b.n++;
    return b.n;
}

partial struct @object {
    internal nint n;
}

internal static nint IncO(this ref @object b) {
    b.n++;
    return b.n;
}

partial struct @event {
    internal nint n;
}

internal static nint IncE(this ref @event b) {
    b.n++;
    return b.n;
}

partial struct @params {
    internal nint n;
}

internal static nint IncP(this ref @params b) {
    b.n++;
    return b.n;
}

partial struct @operator {
    internal nint n;
}

internal static nint IncR(this ref @operator b) {
    b.n++;
    return b.n;
}

partial struct @checked {
    internal nint n;
}

internal static nint IncC(this ref @checked b) {
    b.n++;
    return b.n;
}

partial struct @string {
    internal nint n;
}

internal static nint IncS(this ref @string b) {
    b.n++;
    return b.n;
}

partial struct Lexer {
    /*embed*/ internal @base @base;
    /*embed*/ internal @object @object;
    /*embed*/ internal @event @event;
    /*embed*/ internal @params @params;
    /*embed*/ internal @operator @operator;
    /*embed*/ internal @checked @checked;
    /*embed*/ internal @string @string;
}

internal static nint all(this ref Lexer l) {
    return l.@base.Inc() + l.@object.IncO() + l.@event.IncE() + l.@params.IncP() + l.@operator.IncR() + l.@checked.IncC() + l.@string.IncS();
}

internal static nint viaValue(this Lexer l) { return l.@base.Inc() + l.@string.IncS(); }

partial struct mid {
    /*embed*/ public Lexer Lexer;
}

internal static void main() {
    Lexer l = new(nil);
    fmt.Println("local:", l.@base.Inc(), l.@object.IncO(), l.@event.IncE(), l.@params.IncP(), l.@operator.IncR(), l.@checked.IncC(), l.@string.IncS());
    fmt.Println("recv:", l.all());
    fmt.Println("value:", l.viaValue(), l.@base.n);

    array<Lexer> arr = new(2, () => new(nil));
    fmt.Println("arr:", arr[1].@base.Inc(), arr[1].@string.IncS());

    mid m = new(nil);
    fmt.Println("two hops:", m.Lexer.@base.Inc(), m.Lexer.@object.IncO(), m.Lexer.@string.IncS());

    var p = Ꮡ(new Lexer());
    fmt.Println("ptr:", p.of(Lexer.Ꮡbase).Inc(), p.of(Lexer.Ꮡevent).IncE());
}

} // end main_package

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

partial struct Δstring {
    internal nint n;
}

internal static nint IncS(this ref Δstring b) {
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
    /*embed*/ internal Δstring @string;
}

internal static nint all(this ref Lexer l) {
    return l.@base.Inc() + l.@object.IncO() + l.@event.IncE() + l.@params.IncP() + l.@operator.IncR() + l.@checked.IncC() + l.@string.IncS();
}

internal static nint viaValue(this Lexer l) { return l.@base.Inc() + l.@string.IncS(); }

partial struct mid {
    /*embed*/ public Lexer Lexer;
}

partial struct @in {
    internal nint n;
}

internal static ж<@in> kept;

internal static nint Keep(this ж<@in> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.n++;
    kept = Ꮡi;
    return kept.n;
}

internal static nint Count(this @in i) { return i.n; }

partial interface keeper {
    nint Keep();
    nint Count();
}

partial struct holder {
    /*embed*/ internal @in @in;
}

partial struct @ref {
    /*embed*/ internal ж<holder> holder;
}

partial struct @fixed {
    /*embed*/ internal holder holder;
}

partial struct @out {
    /*embed*/ internal ж<@fixed> @fixed;
}

partial struct @is<T> {
    /*embed*/ internal @in @in;
    internal T v;
}

partial struct byGeneric {
    /*embed*/ internal ж<@is<nint>> @is;
}

internal static partial void keep(keeper k) { fmt.Println("keep:", k.Keep(), k.Count()); }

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

    var h = Ꮡ(new holder(new @in(10)));
    keep(new @ref(h));
    keep(new refжkeeper(Ꮡ(new @ref(h))));
    var f = Ꮡ(new @fixed(new holder(new @in(20))));
    keep(new @out(f));
    keep(new outжkeeper(Ꮡ(new @out(f))));
    var g = Ꮡ(new @is<nint>(new @in(30), 1));
    keep(new byGeneric(g));
    keep(new byGenericжkeeper(Ꮡ(new byGeneric(g))));
    fmt.Println("kept:", h.n, f.n, g.n, kept == g.Ꮡin);
}

} // end main_package

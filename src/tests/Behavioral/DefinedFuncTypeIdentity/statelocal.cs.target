namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string stateLocalName(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<stateFn>(out var _): {
        return "case stateFn";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<ж<lexer>, stateFn>>(out var _): {
        return "case unnamed";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<ping>(out var _): {
        return "case ping";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<ж<lexer>, pong>>(out var _): {
        return "case unnamed ping";
    }}

    return "other";
}

internal static @string takesState(stateFn s) { return s.Name(); }
internal static partial void takesUnnamed(Func<ж<lexer>, stateFn> s, ж<lexer> l) { s(l); }
internal static (stateFn, nint) nextState(ref lexer l) { return (lexEnd, 7); }

internal static Func<ж<lexer>, stateFn> returnsLocal() {
    var st = lexStart;
    return st;
}

internal static stateFn returnsNamed() {
    var st = lexStart;
    return (st is {} fnᴛ1 ? new stateFn(fnᴛ1) : null);
}

partial struct stateHolder {
    internal stateFn named;
    internal Func<ж<lexer>, stateFn> unnamed;
}

internal static partial void stateLocals() {
    var l = Ꮡ(new lexer());

    var st = lexStart;
    fmt.Printf("%T %s\n"u8, (st).OrTypedNilFunc(), stateLocalName((st).OrTypedNilFunc()));
    while (st != nil) {
        st = ((st(l)) is {} fnᴛ1 ? new Func<ж<lexer>, stateFn>(fnᴛ1) : null);
        fmt.Printf("%T %s %v\n"u8, (st).OrTypedNilFunc(), stateLocalName((st).OrTypedNilFunc()), st == nil);
    }

    var pp = pingStart;
    fmt.Printf("%T %s\n"u8, (pp).OrTypedNilFunc(), stateLocalName((pp).OrTypedNilFunc()));

    var arg = lexStart;
    fmt.Println(takesState((arg is {} fnᴛ2 ? new stateFn(fnᴛ2) : null)), (arg is {} fnᴛ3 ? new stateFn(fnᴛ3) : null).Name());
    takesUnnamed(arg, l);

    var h = new stateHolder((arg is {} fnᴛ4 ? new stateFn(fnᴛ4) : null), arg);
    fmt.Printf("%T %T %s\n"u8, (h.named).OrTypedNilFunc(), (h.unnamed).OrTypedNilFunc(), stateLocalName((h.unnamed).OrTypedNilFunc()));
    fmt.Println(stateLocalName((slice<stateFn>([(arg is {} fnᴛ5 ? new stateFn(fnᴛ5) : null)])[0]).OrTypedNilFunc()), stateLocalName((slice<Func<ж<lexer>, stateFn>>([arg])[0]).OrTypedNilFunc()));

    ref var captured = ref heap<Func<ж<lexer>, stateFn>>(lexStart, out var Ꮡcaptured);
    [GoFunc("stateLocals.func1")] @string show() => stateLocalName((Ꮡcaptured.ValueSlot).OrTypedNilFunc());
    captured = ((captured(l)) is {} fnᴛ6 ? new Func<ж<lexer>, stateFn>(fnᴛ6) : null);
    fmt.Println(show());

    ref var addressed = ref heap<Func<ж<lexer>, stateFn>>(lexStart, out var Ꮡaddressed);
    var p = Ꮡaddressed;
    p.ValueSlot = ((p.ValueSlot(l)) is {} fnᴛ7 ? new Func<ж<lexer>, stateFn>(fnᴛ7) : null);
    fmt.Println(stateLocalName((p.ValueSlot).OrTypedNilFunc()), addressed == nil);

    var tuple = lexStart;
    nint n = default;
    (var tupleᴛ1, n) = nextState(ref (l).DerefOrNull());
    tuple = (tupleᴛ1 is {} fnᴛ8 ? new Func<ж<lexer>, stateFn>(fnᴛ8) : null);
    fmt.Println(stateLocalName((tuple).OrTypedNilFunc()), n);

    stateFn quiet = lexStart;
    (quiet, n) = nextState(ref (l).DerefOrNull());
    quiet = quiet(l);
    fmt.Println(quiet == nil, n);
    Func<ж<lexer>, stateFn> unnamed = lexEnd;
    quiet = (unnamed is {} fnᴛ9 ? new stateFn(fnᴛ9) : null);
    fmt.Println(quiet(l) == nil);
    unnamed = default;
    quiet = (unnamed is {} fnᴛ10 ? new stateFn(fnᴛ10) : null);
    fmt.Println(quiet == nil);

    fmt.Println(stateLocalName((returnsLocal()).OrTypedNilFunc()), stateLocalName((returnsNamed()).OrTypedNilFunc()), l.steps);
}

} // end main_package

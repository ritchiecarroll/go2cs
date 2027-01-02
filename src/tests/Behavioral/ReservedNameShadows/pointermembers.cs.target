namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct table {
    internal nint rows;
}

internal static @string ΔGoValue⁔(/*this*/ ref table t) { return fmt.Sprint("GoValue of ", t.rows); }

internal static bool ΔIsPinnedAt⁔(/*this*/ ref table t, uintptr address) { return address == 7 && t.rows > 0; }

internal static bool ΔIsOrderTokenAt⁔(/*this*/ ref table t, uintptr address) { return address == 7 && t.rows > 0; }

internal static uintptr ΔReadPointerWord⁔(/*this*/ ref table t) { return (uintptr)t.rows; }

internal static uintptr ΔExchangePointerWord⁔(/*this*/ ref table t, uintptr word) {
    nint old = t.rows;
    t.rows = (nint)word;

    return (uintptr)old;
}

internal static bool ΔCompareExchangePointerWord⁔(/*this*/ ref table t, uintptr old, uintptr word) {
    if (t.rows != (nint)old) {
        return false;
    }

    t.rows = (nint)word;

    return true;
}

internal static @string ΔOnHeaderStore⁔(/*this*/ ref table t) { return fmt.Sprint("OnHeaderStore of ", t.rows); }

partial struct entry {
    internal @string key;
}

internal static @string ΔGoValue(this entry e) { return "GoValue of "u8 + e.key; }

internal static @string ΔReadPointerWord(this entry e) { return "ReadPointerWord of "u8 + e.key; }

partial struct holder {
    public @string ΔGoValue;
    internal ж<table> table;
}

public static @string ΔIsPinnedAt(uintptr address) { return fmt.Sprint("function IsPinnedAt ", address); }

internal delegate @string slot();

internal static partial @string ΔValue(this ж<slot> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    return "method Value of "u8 + s();
}

internal static partial @string ΔValueSlot(this ж<slot> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    return "method ValueSlot of "u8 + s();
}

internal delegate @string plain();

internal static partial @string Value(this plain p) { return "plain Value of "u8 + p(); }

partial interface valuer {
    @string Value();
}

partial struct slotted {
    /*embed*/ internal ж<slot> slot;
    internal @string name;
}

partial interface goValuer {
    @string ΔGoValue();
}

internal static void nested⁔(/*this*/ ж<table> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    func([GoFunc("(*table).nested.func1")] () => {
        fmt.Println("receiver in a literal:", Ꮡt.ΔGoValue(), Ꮡt.ΔIsPinnedAt(7), Ꮡt.ΔIsOrderTokenAt(7), Ꮡt.ΔReadPointerWord());
    })();
    fmt.Println("receiver:", t.ΔGoValue(), t.ΔIsPinnedAt(7), t.ΔIsOrderTokenAt(7), t.ΔReadPointerWord());
}

internal static void throughParameter(ж<table> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    func([GoFunc("throughParameter.func1")] () => {
        fmt.Println("parameter in a literal:", Ꮡt.ΔGoValue(), Ꮡt.ΔIsPinnedAt(7), Ꮡt.ΔIsOrderTokenAt(7), Ꮡt.ΔReadPointerWord(),
            Ꮡt.ΔExchangePointerWord(5), Ꮡt.ΔCompareExchangePointerWord(5, 6), Ꮡt.ΔOnHeaderStore());
    })();
    fmt.Println("parameter:", t.ΔGoValue(), t.ΔExchangePointerWord(8), t.ΔCompareExchangePointerWord(8, 9), t.ΔOnHeaderStore());
}

partial struct plained {
    /*embed*/ internal ж<plain> plain;
}

internal static void throughFuncParameter(ж<slot> s) {
    func([GoFunc("throughFuncParameter.func1")] () => {
        fmt.Println("func pointer in a literal:", s.ΔValue(), s.ΔValueSlot());
    })();
    fmt.Println("func pointer:", s.ΔValue(), s.ΔValueSlot());
}

internal static partial void funcPointers() { GoFrame ᒐ = default; try {
    ref var s = ref heap<slot>(new slot([GoFunc("funcPointers.func1")] () => "the func"), out var Ꮡs);
    ref var slotCopy = ref heap<slot>(s, out var ᏑslotCopy);
    var p = Ꮡs;
    throughFuncParameter(p);
    fmt.Println("variable and local:", Ꮡs.ΔValue(), p.ΔValue(), ((Func<ж<slot>, @string>)(main_package.ΔValue))(p));
    
    var pʗ1 = p;
    var m = [GoWrapper("(*slot).Value-fm")] () => pʗ1.ΔValue();
    fmt.Println("method value:", m());

    ref var h = ref heap<slotted>(new slotted(p, "h"), out var Ꮡh);
    fmt.Println("embedded:", Ꮡh.ΔValue(), h.slot.ΔValue(), (Ꮡh).ΔValue());

    ref var q = ref heap<plain>(new plain([GoFunc("funcPointers.func2")] () => "the func"), out var Ꮡq);
    fmt.Println("value receiver:", q.Value(), (~(Ꮡq)).Value());

    foreach (var (_, v) in range(slice<valuer>([new slotжvaluer(p), h, new slottedжvaluer(Ꮡh), new plainᴠvaluer(q), new plainжvaluer(Ꮡq)]))) {
        fmt.Println("interface:", v.Value());
    }

    ref var b = ref heap<plained>(new plained(Ꮡq), out var Ꮡb);
    fmt.Println("embedded, value receiver:", b.Value(), (~b.plain).Value(), (Ꮡb).Value(), ((Func<plained, @string>)(mainᴛplainedᴛpkg.Value))(b));

    foreach (var (_, v) in range(slice<any>([p.OrTypedNil(), h, Ꮡh, (q).OrTypedNilFunc(), Ꮡq, b, Ꮡb]))) {
        fmt.Println("asserted:", v._<valuer>().Value());
    }

    fmt.Println("peers:", peerOf<slotжpeer>(p, Ꮡs), peerOf<slotжpeer>(p, ᏑslotCopy), peerOf<plainжpeer>(Ꮡq, Ꮡq));
    fmt.Println("type parameter:", valueOf<ж<slot>, slotжvaluerΔshape>(p), valueOf<slotted, valuerΔshapeOf<slotted>>(h), valueOf<ж<slotted>, slottedжvaluerΔshape>(Ꮡh), valueOf<plain, plainᴠvaluerΔshape>(q), valueOf<ж<plain>, plainжvaluerΔshape>(Ꮡq), valueOf<plained, valuerΔshapeOf<plained>>(b), valueOf<ж<plained>, plainedжvaluerΔshape>(Ꮡb));

    defer([GoFunc("funcPointers.func3")] (@string text) => {
        fmt.Println("deferred:", text);
    }, p.ΔValue(), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string valueOf<T, TΔvaluer>(T v)
    where TΔvaluer : struct, valuerΔshape<T>
{ return TΔvaluer.Value(v); }

partial interface peer<T> {
    @string Value();
    bool Same(T other);
}

internal static bool Same(this ж<slot> Ꮡs, ж<slot> other) { return Ꮡs == other; }

internal static bool Same(this ж<plain> Ꮡp, ж<plain> other) { return Ꮡp == other; }

internal static partial @string peerOf<T>(T v, T w)
    where T : peer<T>
{
    v = v.ΔCopy();
    w = w.ΔCopy();

    return fmt.Sprint(v.Value(), " ", v.Same(w), " ", v.Same(v));
}

partial struct reached {
    internal nint n;
}

internal static @string ΔDerefOrNull(this ref reached r) { return fmt.Sprint("DerefOrNull of ", r.n); }

internal static @string ΔOrTypedNil(this ref reached r) { return fmt.Sprint("OrTypedNil of ", r.n); }

internal static @string ΔReinterpret(this ref reached r) { return fmt.Sprint("Reinterpret of ", r.n); }

internal static @string Δnilcheck(this ref reached r) { return fmt.Sprint("nilcheck of ", r.n); }

internal static ж<reached> self(this ж<reached> Ꮡr) { return Ꮡr; }

internal partial interface pointerExtensions_type /*dyn*/ {
    @string ΔOrTypedNil();
}

internal static partial void pointerExtensions() { GoFrame ᒐ = default; try {
    var (r, none) = (Ꮡ(new reached(5)), (ж<reached>)nil);
    fmt.Println("extensions:", r.ΔDerefOrNull(), r.ΔOrTypedNil(), r.ΔReinterpret(), r.Δnilcheck(), r.self() == r);

    var rʗ1 = r;
    func([GoFunc("pointerExtensions.func1")] () => {
        fmt.Println("in a literal:", rʗ1.ΔDerefOrNull(), rʗ1.ΔOrTypedNil(), rʗ1.Δnilcheck());
    })();

    any held = r.OrTypedNil();
    any typed = none.OrTypedNil();
    var (back, ok) = typed._<ж<reached>>(ᐧ);
    fmt.Println("held:", AreEqual(held, r.OrTypedNil()), typed == nil, back == nil, ok, held._<pointerExtensions_type>().ΔOrTypedNil());

    defer([GoFunc("pointerExtensions.func2")] () => {
        fmt.Println("nil:", recover());
    }, ref ᒐ);
    fmt.Println(none.Δnilcheck());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string goValueOf<T>(T v)
    where T : goValuer
{ return v.ΔGoValue(); }

internal static partial void pointerMembers() { GoFrame ᒐ = default; try {
    var p = Ꮡ(new table(3));
    fmt.Println("local:", p.ΔGoValue(), p.ΔIsPinnedAt(7), p.ΔIsOrderTokenAt(7), p.ΔReadPointerWord());
    fmt.Println("local, words:", p.ΔExchangePointerWord(4), p.ΔCompareExchangePointerWord(4, 3), p.ΔOnHeaderStore());
    throughParameter(Ꮡ(new table(3)));
    p.nested();

    table v = default;
    fmt.Println("variable:", v.ΔGoValue(), v.ΔIsPinnedAt(7), v.ΔExchangePointerWord(2), v.ΔGoValue());

    ref var h = ref heap<holder>(new holder("field GoValue", p), out var Ꮡh);
    var q = Ꮡh;
    var evalᴛ1 = h.table.ΔGoValue();
    var evalᴛ2 = q.table.ΔGoValue();
    var evalᴛ3 = ΔIsPinnedAt(1);
    fmt.Println("field:", h.ΔGoValue, q.ΔGoValue, evalᴛ1, evalᴛ2, evalᴛ3);

    var list = slice<ж<table>>([p]);
    var pʗ1 = p;
    [GoFunc("pointerMembers.func1")] ж<table> get() => pʗ1;
    fmt.Println("element and result:", list[0].ΔGoValue(), get().ΔGoValue());
    
    var pʗ2 = p;
    var m = [GoWrapper("(*table).GoValue-fm")] () => pʗ2.ΔGoValue();
    
    var x = ((Func<ж<table>, @string>)(mainᴛtable.ΔGoValue));
    fmt.Println("method value and expression:", m(), x(p));

    var e = Ꮡ(new entry("k"));
    fmt.Println("value receiver:", e.ΔGoValue(), e.ΔReadPointerWord(), new entry("j").ΔGoValue());

    foreach (var (_, g) in range(slice<goValuer>([new tableжgoValuer(p), new entryжgoValuer(e), e.Value]))) {
        fmt.Println("interface:", g.ΔGoValue());
    }

    foreach (var (_, g) in range(slice<any>([p.OrTypedNil(), e.OrTypedNil(), e.Value]))) {
        fmt.Println("asserted:", g._<goValuer>().ΔGoValue());
    }

    fmt.Println("type parameter:", goValueOf<tableжgoValuerᴾ>(p), goValueOf<entryжgoValuerᴾ>(e), goValueOf(e.Value));

    funcPointers();
    pointerExtensions();

    var pʗ3 = p;
    defer([GoFunc("pointerMembers.func2")] (@string text) => {
        fmt.Println("deferred:", text, pʗ3.ΔGoValue());
    }, p.ΔGoValue(), ref ᒐ);
    var pʗ4 = p;
    defer(pʗ4.ΔExchangePointerWord, (uintptr)11, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

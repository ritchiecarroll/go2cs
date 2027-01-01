namespace go;

using fmt = fmt_package;
using lib = ForeignAndUnnamedStructConversion.lib_package;
using other = ForeignAndUnnamedStructConversion.other_package;
using ForeignAndUnnamedStructConversion;
using ꓸꓸꓸconvLocal_x = variadic<main_package.convLocal_x>;
using ꓸꓸꓸlibꓸPitch = variadic<ForeignAndUnnamedStructConversion.lib_package.Pitch>;

partial class main_package {

public partial struct hertz {
    public nint Hz;
}

internal static nint half(this hertz h) { return h.Hz / 2; }

partial struct Hertz {
    public nint Hz;
}

partial struct boxed /*hertz*/;

partial struct note {
    public @string Name;
    public lib.Pitch Pitch;
    public slice<nint> Marks;
    public ж<lib.Note> Next;
    public float64 Weight;
}

internal static nint show(hertz h) { return h.Hz; }

internal static hertz made() { return (hertz)lib.Middle(); }

internal static void foreignToLocal() {
    ref var p = ref heap<lib.Pitch>(new lib.Pitch(Hz: 440), out var Ꮡp);

    ref var h = ref heap<hertz>((hertz)p, out var Ꮡh);
    h.Hz++;
    var evalᴛ1 = h.half();
    fmt.Println("foreign to local:", h.Hz, p.Hz, evalᴛ1);
    var H = (Hertz)p;
    H.Hz += 2;
    fmt.Println("foreign to exported local:", H.Hz, p.Hz);

    var back = (lib.Pitch)h;
    fmt.Println("local to foreign:", back.Hz, back.Double());

    var o = new other.Pitch(Hz: 7);
    fmt.Println("a second package's Pitch:", ((hertz)o).Hz, ((other.Pitch)h).Hz);

    var b = (boxed)p;
    fmt.Println("a type defined over the local:", b.Hz, ((lib.Pitch)b).Hz);

    fmt.Println("argument, result, call operand:", show((hertz)p), made().Hz, ((hertz)lib.Middle()).half());

    var n = new lib.Note(Name: "A", Pitch: p, Marks: [1, 2], Next: Ꮡ(new lib.Note(Name: "B")), Weight: 1.5D);
    var m = (note)n;
    m.Marks[0] = 9;
    m.Next.Name = "C";
    m.Name = "a";
    fmt.Println("several fields:", m.Name, n.Name, m.Pitch.Hz, n.Marks[0], n.Next.Name, m.Weight);
    var n2 = (lib.Note)m;
    fmt.Println("several fields back:", n2.Name, len(n2.Marks), n2.Next.Name);

    var ph = Ꮡp.Reinterpret<lib.Pitch, hertz>();
    ph.Hz = 100;
    var evalᴛ2 = ph.half();
    fmt.Println("pointer, foreign to local:", p.Hz, evalᴛ2);
    var pp = Ꮡh.Reinterpret<hertz, lib.Pitch>();
    pp.Hz = 200;
    var evalᴛ3 = pp.Double();
    fmt.Println("pointer, local to foreign:", h.Hz, evalᴛ3);
}

internal partial struct convLocal_x /*dyn*/ {
    public nint Hz;
}

internal static nint convLocal(hertz h) {
    var x = (convLocal_x)h;
    x.Hz++;
    return x.Hz + h.Hz;
}

internal static nint convForeign(lib.Pitch p) {
    var x = (convLocal_x)p;
    x.Hz++;
    return x.Hz + p.Hz;
}

internal static nint convOperand(lib.Pitch p) { return ((convLocal_x)p).Hz; }

internal static nint takeAnon(convLocal_x a) { return a.Hz; }


partial struct anonBox {
    public convLocal_x V;
}

internal static nint varLocal(hertz h) {
    convLocal_x x = h;
    return x.Hz;
}

internal static nint varForeign(lib.Pitch p) {
    convLocal_x x = p;
    return x.Hz;
}

internal static nint assignLocal(hertz h) {
    convLocal_x x = default;
    x = h;
    return x.Hz;
}
internal static nint assignForeign(lib.Pitch p) {
    convLocal_x x = default;
    x = p;
    return x.Hz;
}
internal static nint argLocal(hertz h) { return takeAnon(h); }
internal static nint argForeign(lib.Pitch p) { return takeAnon(p); }
internal static convLocal_x retLocal(hertz h) { return h; }
internal static convLocal_x retForeign(lib.Pitch p) { return p; }

internal static nint fieldLocal(hertz h) {
    var b = new anonBox(V: h);
    return b.V.Hz;
}

internal static nint fieldForeign(lib.Pitch p) {
    var b = new anonBox(V: p);
    return b.V.Hz;
}

internal static nint elemLocal(hertz h) {
    var s = slice<convLocal_x>([h]);
    return s[0].Hz;
}

internal static nint elemForeign(lib.Pitch p) {
    var s = slice<convLocal_x>([p]);
    return s[0].Hz;
}

internal static nint mapLocal(hertz h) {
    var m = new map<@string, convLocal_x>{["k"] = h};
    return m["k"].Hz;
}

internal static nint mapForeign(lib.Pitch p) {
    var m = new map<@string, convLocal_x>{["k"] = p};
    return m["k"].Hz;
}

internal static nint sendLocal(hertz h) {
    var c = new channel<convLocal_x>(1);
    c.ᐸꟷ(h);
    return (ᐸꟷ(c)).Hz;
}
internal static nint sendForeign(lib.Pitch p) {
    var c = new channel<convLocal_x>(1);
    c.ᐸꟷ(p);
    return (ᐸꟷ(c)).Hz;
}

internal static nint takeLocal(hertz h) { return h.Hz; }
internal static nint takeForeign(lib.Pitch p) { return p.Double(); }

partial struct localBox {
    public hertz V;
}
partial struct foreignBox {
    public lib.Pitch V;
}

internal static nint backConvLocal(convLocal_x a) { return ((hertz)a).half(); }
internal static nint backConvForeign(convLocal_x a) { return ((lib.Pitch)a).Double(); }

internal static nint backVarLocal(convLocal_x a) {
    hertz x = a;
    return x.half();
}

internal static nint backVarForeign(convLocal_x a) {
    lib.Pitch x = a;
    return x.Double();
}

internal static nint backAssignLocal(convLocal_x a) {
    hertz x = default;
    x = a;
    return x.half();
}
internal static nint backAssignForeign(convLocal_x a) {
    lib.Pitch x = default;
    x = a;
    return x.Double();
}
internal static nint backArgLocal(convLocal_x a) { return takeLocal(a); }
internal static nint backArgForeign(convLocal_x a) { return takeForeign(a); }
internal static hertz backRetLocal(convLocal_x a) { return a; }
internal static lib.Pitch backRetForeign(convLocal_x a) { return a; }

internal static nint backFieldLocal(convLocal_x a) {
    var b = new localBox(V: a);
    return b.V.half();
}

internal static nint backFieldForeign(convLocal_x a) {
    var b = new foreignBox(V: a);
    return b.V.Double();
}

internal static nint backElemLocal(convLocal_x a) {
    var s = slice<hertz>([a]);
    return s[0].half();
}

internal static nint backElemForeign(convLocal_x a) {
    var s = slice<lib.Pitch>([a]);
    return s[0].Double();
}

internal static nint backMapLocal(convLocal_x a) {
    var m = new map<@string, hertz>{["k"] = a};
    return m["k"].half();
}

internal static nint backMapForeign(convLocal_x a) {
    var m = new map<@string, lib.Pitch>{["k"] = a};
    return m["k"].Double();
}
internal static nint backSendLocal(convLocal_x a) {
    var c = new channel<hertz>(1);
    c.ᐸꟷ(a);
    return (ᐸꟷ(c)).half();
}
internal static nint backSendForeign(convLocal_x a) {
    var c = new channel<lib.Pitch>(1);
    c.ᐸꟷ(a);
    return (ᐸꟷ(c)).Double();
}

internal static (bool, bool) sameLocal(convLocal_x a, hertz h) { return ((hertz)a == h, h != (hertz)a); }
internal static (bool, bool) sameForeign(convLocal_x a, lib.Pitch p) { return ((lib.Pitch)a == p, p != (lib.Pitch)a); }

internal static hertz pkgHertz = new hertz(Hz: 3);
internal static convLocal_x pkgAnon = pkgHertz;

partial struct taker {
}

internal static nint anon(this taker _, convLocal_x a) { return a.Hz; }
internal static nint named(this taker _, lib.Pitch p) { return p.Double(); }

internal static nint takeAnons(params ꓸꓸꓸconvLocal_x xsʗp) {
    var xs = xsʗp.sslice();

    nint n = 0;
    foreach (var (_, x) in range(xs)) {
        n += x.Hz;
    }
    return n;
}

internal static nint setFieldLocal(hertz h) {
    anonBox b = default;
    b.V = h;
    return b.V.Hz;
}

internal static nint setElemForeign(lib.Pitch p) {
    var s = new slice<convLocal_x>(1);
    s[0] = p;
    return s[0].Hz;
}
internal static nint setMapLocal(hertz h) {
    var m = new map<@string, convLocal_x>{};
    m["k"] = h;
    return m["k"].Hz;
}
internal static nint setDerefForeign(lib.Pitch p) {
    ref var x = ref heap(new convLocal_x(), out var Ꮡx);
    var q = Ꮡx;
    q.Value = p;
    return x.Hz;
}
internal static nint variadicLocal(hertz h) { return takeAnons(h, h); }
internal static nint methodForeign(lib.Pitch p) { return new taker().anon(p); }

internal static partial nint funcValueLocal(hertz h) {
    var f = takeAnon;
    return f(h);
}

internal static nint /*n*/ deferForeign(lib.Pitch p) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("deferForeign.func1")] (convLocal_x a) => {
        n = a.Hz;
    }, p, ref ᒐ);
    n = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }
internal static partial nint goLocal(hertz h) {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("goLocal.func1")] (convLocal_x a) => {
        cʗ1.ᐸꟷ(a.Hz);
    }, h);
    return ᐸꟷ(c);
}
internal static (convLocal_x, error) twoForeign(lib.Pitch p) { return (p, default); }
internal static partial nint literalLocal(hertz h) {
    var hʗ1 = h;
    [GoFunc("literalLocal.func1")] convLocal_x f() => hʗ1;
    return f().Hz;
}

internal static nint positionalForeign(lib.Pitch p) {
    var b = new anonBox(p);
    return b.V.Hz;
}

internal static nint arrayLocal(hertz h) {
    var s = array<convLocal_x>([h, h]);
    return s[1].Hz;
}

internal static nint keyForeign(lib.Pitch p) {
    var m = new map<convLocal_x, nint>{[p] = 3};
    return m[new convLocal_x(Hz: p.Hz)];
}
internal static nint indexLocal(hertz h) {
    var m = new map<convLocal_x, nint>{[new(Hz: h.Hz)] = 4};
    return m[h];
}
internal static nint deleteForeign(lib.Pitch p) {
    var m = new map<convLocal_x, nint>{[new(Hz: p.Hz)] = 4, [new(Hz: 1)] = 5};
    delete(m, p);
    return len(m);
}
internal static nint appendLocal(hertz h) {
    slice<convLocal_x> s = default;
    s = append(s, h, h);
    return len(s) + s[1].Hz;
}
internal static nint selectForeign(lib.Pitch p) {
    var c = new channel<convLocal_x>(1);
    var cᴛ1 = c.ᐸꟷ(p, ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    return (ᐸꟷ(c)).Hz;
}
internal static nint receiveLocal(hertz h) {
    var c = new channel<hertz>(1);
    c.ᐸꟷ(h);
    convLocal_x x = default;
    x = ᐸꟷ(c);
    return x.Hz;
}
internal static nint receiveOkForeign(lib.Pitch p) {
    var c = new channel<lib.Pitch>(1);
    c.ᐸꟷ(p);
    convLocal_x x = default;
    bool ok = default;
    (x, ok) = ᐸꟷ(c, ꟷ);
    if (!ok) {
        return -1;
    }
    return x.Hz;
}
internal static nint mapOkLocal(hertz h) {
    var m = new map<@string, hertz>{["k"] = h};
    convLocal_x x = default;
    bool ok = default;
    (x, ok) = m["k", ꟷ];
    if (!ok) {
        return -1;
    }
    return x.Hz;
}
internal static (lib.Pitch, bool) pitchAndTrue(lib.Pitch p) { return (p, true); }
internal static nint resultsForeign(lib.Pitch p) {
    convLocal_x x = default;
    bool ok = default;
    (x, ok) = pitchAndTrue(p);
    if (!ok) {
        return -1;
    }
    return x.Hz;
}
internal static nint rangeLocal(hertz h) {
    convLocal_x x = default;
    foreach (var (_, vᴛ1) in range(slice<hertz>([h, new(Hz: h.Hz + 1)]))) {
        x = vᴛ1;

    }
    return x.Hz;
}
internal static nint assertForeign(lib.Pitch p) {
    any i = p;
    convLocal_x x = default;
    x = i._<lib.Pitch>();
    return x.Hz;
}

internal static convLocal_x pkgUnnamed = new convLocal_x(Hz: 4);
internal static lib.Pitch pkgPitch = pkgUnnamed;

internal static nint takePitches(params ꓸꓸꓸlibꓸPitch xsʗp) {
    var xs = xsʗp.sslice();

    nint n = 0;
    foreach (var (_, x) in range(xs)) {
        n += x.Hz;
    }
    return n;
}

internal static nint local(this taker _, hertz h) { return h.half(); }

internal static nint backSetFieldForeign(convLocal_x a) {
    foreignBox b = default;
    b.V = a;
    return b.V.Double();
}

internal static nint backSetElemLocal(convLocal_x a) {
    var s = new slice<hertz>(1);
    s[0] = a;
    return s[0].half();
}
internal static nint backSetMapForeign(convLocal_x a) {
    var m = new map<@string, lib.Pitch>{};
    m["k"] = a;
    return m["k"].Double();
}
internal static nint backSetDerefLocal(convLocal_x a) {
    ref var x = ref heap(new hertz(), out var Ꮡx);
    var q = Ꮡx;
    q.Value = a;
    return x.half();
}
internal static nint backVariadicForeign(convLocal_x a) { return takePitches(a, a); }
internal static nint backMethodLocal(convLocal_x a) { return new taker().local(a); }

internal static partial nint backFuncValueForeign(convLocal_x a) {
    var f = takeForeign;
    return f(a);
}

internal static nint /*n*/ backDeferLocal(convLocal_x a) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("backDeferLocal.func1")] (hertz h) => {
        n = h.half();
    }, a, ref ᒐ);
    n = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }
internal static partial nint backGoForeign(convLocal_x a) {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("backGoForeign.func1")] (lib.Pitch p) => {
        cʗ1.ᐸꟷ(p.Double());
    }, a);
    return ᐸꟷ(c);
}
internal static (hertz, error) backTwoLocal(convLocal_x a) { return (a, default); }
internal static partial nint backLiteralForeign(convLocal_x a) {
    var aʗ1 = a;
    [GoFunc("backLiteralForeign.func1")] lib.Pitch f() => aʗ1;
    return f().Double();
}

internal static nint backPositionalLocal(convLocal_x a) {
    var b = new localBox(a);
    return b.V.half();
}

internal static nint backArrayForeign(convLocal_x a) {
    var s = array<lib.Pitch>([a, a]);
    return s[1].Double();
}

internal static nint backKeyLocal(convLocal_x a) {
    var m = new map<hertz, nint>{[a] = 3};
    return m[new hertz(Hz: a.Hz)];
}
internal static nint backIndexForeign(convLocal_x a) {
    var m = new map<lib.Pitch, nint>{[new(Hz: a.Hz)] = 4};
    return m[a];
}
internal static nint backDeleteLocal(convLocal_x a) {
    var m = new map<hertz, nint>{[new(Hz: a.Hz)] = 4, [new(Hz: 1)] = 5};
    delete(m, a);
    return len(m);
}
internal static nint backAppendForeign(convLocal_x a) {
    slice<lib.Pitch> s = default;
    s = append(s, (lib.Pitch)(a), (lib.Pitch)(a));
    return len(s) + s[1].Double();
}
internal static nint backSelectLocal(convLocal_x a) {
    var c = new channel<hertz>(1);
    var cᴛ1 = c.ᐸꟷ(a, ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    return (ᐸꟷ(c)).half();
}
internal static nint backReceiveForeign(convLocal_x a) {
    var c = new channel<convLocal_x>(1);
    c.ᐸꟷ(a);
    lib.Pitch x = default;
    x = ᐸꟷ(c);
    return x.Double();
}
internal static nint backReceiveOkLocal(convLocal_x a) {
    var c = new channel<convLocal_x>(1);
    c.ᐸꟷ(a);
    hertz x = default;
    bool ok = default;
    (x, ok) = ᐸꟷ(c, ꟷ);
    if (!ok) {
        return -1;
    }
    return x.half();
}
internal static nint backMapOkForeign(convLocal_x a) {
    var m = new map<@string, convLocal_x>{["k"] = a};
    lib.Pitch x = default;
    bool ok = default;
    (x, ok) = m["k", ꟷ];
    if (!ok) {
        return -1;
    }
    return x.Double();
}
internal static (convLocal_x, bool) unnamedAndTrue(convLocal_x a) { return (a, true); }
internal static nint backResultsLocal(convLocal_x a) {
    hertz x = default;
    bool ok = default;
    (x, ok) = unnamedAndTrue(a);
    if (!ok) {
        return -1;
    }
    return x.half();
}
internal static nint backRangeForeign(convLocal_x a) {
    lib.Pitch x = default;
    foreach (var (_, vᴛ1) in range(slice<convLocal_x>([a, new(Hz: a.Hz + 1)]))) {
        x = vᴛ1;

    }
    return x.Double();
}
internal static nint backAssertLocal(convLocal_x a) {
    any i = a;
    hertz x = default;
    x = i._<convLocal_x>();
    return x.half();
}

internal static nint caseLocal(convLocal_x a, hertz h) {
    switch (h) {
    case var ᴛ when ᴛ == (hertz)a: {
        return 1;
    }}

    return 0;
}
internal static nint caseTagForeign(convLocal_x a, lib.Pitch p) {
    switch (a) {
    case var ᴛ when (lib.Pitch)ᴛ == p: {
        return 1;
    }}

    return 0;
}

internal static void everyOtherPlace() {
    var h = new hertz(Hz: 220);
    var p = new lib.Pitch(Hz: 440);
    var a = new convLocal_x(Hz: 8);

    var evalᴛ1 = pkgPitch.Double();
    fmt.Println("package variable:", pkgAnon.Hz, evalᴛ1);
    fmt.Println("assign to field, element, map entry, through pointer:", setFieldLocal(h), setElemForeign(p), setMapLocal(h), setDerefForeign(p));
    fmt.Println("variadic, method, function value:", variadicLocal(h), methodForeign(p), funcValueLocal(h));
    fmt.Println("deferred and go-statement argument:", deferForeign(p), goLocal(h));
    var (two, err) = twoForeign(p);
    fmt.Println("one of two results, a literal's result:", two.Hz, err, literalLocal(h));
    fmt.Println("positional field, array element:", positionalForeign(p), arrayLocal(h));
    fmt.Println("map key, index, delete, append:", keyForeign(p), indexLocal(h), deleteForeign(p), appendLocal(h));
    fmt.Println("select send, receive, comma-ok receive and map read:", selectForeign(p), receiveLocal(h), receiveOkForeign(p), mapOkLocal(h));
    fmt.Println("two results, range, assertion:", resultsForeign(p), rangeLocal(h), assertForeign(p));

    fmt.Println("named: assign to field, element, map entry, through pointer:", backSetFieldForeign(a), backSetElemLocal(a), backSetMapForeign(a), backSetDerefLocal(a));
    fmt.Println("named: variadic, method, function value:", backVariadicForeign(a), backMethodLocal(a), backFuncValueForeign(a));
    fmt.Println("named: deferred and go-statement argument:", backDeferLocal(a), backGoForeign(a));
    (var twoBack, err) = backTwoLocal(a);
    fmt.Println("named: one of two results, a literal's result:", twoBack.half(), err, backLiteralForeign(a));
    fmt.Println("named: positional field, array element:", backPositionalLocal(a), backArrayForeign(a));
    fmt.Println("named: map key, index, delete, append:", backKeyLocal(a), backIndexForeign(a), backDeleteLocal(a), backAppendForeign(a));
    fmt.Println("named: select send, receive, comma-ok receive and map read:", backSelectLocal(a), backReceiveForeign(a), backReceiveOkLocal(a), backMapOkForeign(a));
    fmt.Println("named: two results, range, assertion:", backResultsLocal(a), backRangeForeign(a), backAssertLocal(a));

    fmt.Println("switch:", caseLocal(a, h), caseLocal(a, new hertz(Hz: 8)), caseTagForeign(a, p), caseTagForeign(a, new lib.Pitch(Hz: 8)));
}

internal static void namedAndUnnamed() {
    ref var h = ref heap<hertz>(new hertz(Hz: 220), out var Ꮡh);
    ref var p = ref heap<lib.Pitch>(new lib.Pitch(Hz: 440), out var Ꮡp);
    ref var a = ref heap(new convLocal_x(), out var Ꮡa);
    a.Hz = 8;

    fmt.Println("convert to unnamed:", convLocal(h), convForeign(p), convOperand(p), h.Hz, p.Hz);
    fmt.Println("declare:", varLocal(h), varForeign(p));
    fmt.Println("assign:", assignLocal(h), assignForeign(p));
    fmt.Println("argument:", argLocal(h), argForeign(p));
    fmt.Println("result:", retLocal(h).Hz, retForeign(p).Hz);
    fmt.Println("field:", fieldLocal(h), fieldForeign(p));
    fmt.Println("element:", elemLocal(h), elemForeign(p));
    fmt.Println("map value:", mapLocal(h), mapForeign(p));
    fmt.Println("send:", sendLocal(h), sendForeign(p));

    fmt.Println("convert to named:", backConvLocal(a), backConvForeign(a));
    fmt.Println("declare named:", backVarLocal(a), backVarForeign(a));
    fmt.Println("assign named:", backAssignLocal(a), backAssignForeign(a));
    fmt.Println("argument named:", backArgLocal(a), backArgForeign(a));
    fmt.Println("result named:", backRetLocal(a).Hz, backRetForeign(a).Hz);
    fmt.Println("field named:", backFieldLocal(a), backFieldForeign(a));
    fmt.Println("element named:", backElemLocal(a), backElemForeign(a));
    fmt.Println("map value named:", backMapLocal(a), backMapForeign(a));
    fmt.Println("send named:", backSendLocal(a), backSendForeign(a));

    var (eq, ne) = sameLocal(a, h);
    fmt.Println("compare local:", eq, ne);
    (eq, ne) = sameLocal(a, new hertz(Hz: 8));
    fmt.Println("compare local, equal:", eq, ne);
    (eq, ne) = sameForeign(a, p);
    fmt.Println("compare foreign:", eq, ne);
    (eq, ne) = sameForeign(a, new lib.Pitch(Hz: 8));
    fmt.Println("compare foreign, equal:", eq, ne);

    var pa = Ꮡh.Reinterpret<hertz, convLocal_x>();
    pa.Value.Hz = 5;
    var pf = Ꮡp.Reinterpret<lib.Pitch, convLocal_x>();
    pf.Value.Hz = 6;
    fmt.Println("pointer to unnamed:", h.Hz, p.Hz);
    var ph = Ꮡa.Reinterpret<convLocal_x, hertz>();
    ph.Hz = 10;
    var pp = Ꮡa.Reinterpret<convLocal_x, lib.Pitch>();
    var evalᴛ1 = ph.half();
    var evalᴛ2 = pp.Double();
    fmt.Println("pointer to named:", a.Hz, evalᴛ1, evalᴛ2);
}

internal partial struct liftVar_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftVar() {
    liftVar_x x = laterTempo();
    x.Bpm++;
    return x.Bpm + laterTempo().Bpm;
}

internal partial struct liftAssign_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftAssign() {
    liftAssign_x x = default;
    x = laterTempo();
    return x.Bpm;
}

internal partial struct liftField_box_V /*dyn*/ {
    public nint Bpm;
}

internal partial struct liftField_box /*dyn*/ {
    public liftField_box_V V;
}

internal static nint liftField() {
    var b = new liftField_box(V: laterTempo());
    b.V.Bpm++;
    return b.V.Bpm + laterTempo().Bpm;
}

internal partial struct liftSetField_box_V /*dyn*/ {
    public nint Bpm;
}

internal partial struct liftSetField_box /*dyn*/ {
    public liftSetField_box_V V;
}

internal static nint liftSetField() {
    liftSetField_box b = default;
    b.V = laterTempo();
    return b.V.Bpm;
}

internal partial struct liftElements_s /*dyn*/ {
    public nint Bpm;
}

internal static nint liftElements() {
    var s = slice<liftElements_s>([laterTempo()]);
    var m = new map<liftElements_s, nint>{[laterTempo()] = 1};
    s = append(s, new liftElements_s(laterTempo().Bpm));
    var evalᴛ1 = laterTempo();
    return s[0].Bpm + m[evalᴛ1] + len(s);
}

internal partial struct liftRange_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftRange() {
    liftRange_x x = default;
    nint n = 0;

    foreach (var (_, vᴛ1) in range(laterTempos())) {
        x = vᴛ1;

        n += x.Bpm;
    }

    return n;
}

internal partial struct liftReceive_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftReceive() {
    liftReceive_x x = default;
    bool ok = default;
    (x, ok) = ᐸꟷ(laterChan(), ꟷ);

    if (!ok) {
        return -1;
    }

    return x.Bpm;
}

internal partial struct liftTuple_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftTuple() {
    liftTuple_x x = default;
    bool ok = default;
    (x, ok) = laterPair();

    if (!ok) {
        return -1;
    }

    return x.Bpm;
}

internal partial struct liftArgument_v /*dyn*/ {
    public nint Bpm;
}

internal static nint liftArgument() {
    liftArgument_v v = default;
    v.Bpm = 72;
    return laterTake(v);
}

internal partial struct liftCompare_x /*dyn*/ {
    public nint Bpm;
}

internal static (bool, bool) liftCompare(nint bpm) {
    liftCompare_x x = default;
    x.Bpm = bpm;
    return (x == (liftCompare_x)laterTempo(), (liftCompare_x)laterTempo() != x);
}

internal partial struct liftSwitch_x /*dyn*/ {
    public nint Bpm;
}

internal static nint liftSwitch(nint bpm) {
    liftSwitch_x x = default;
    x.Bpm = bpm;
    nint n = 0;

    switch (x) {
    case var ᴛ when ᴛ == (liftSwitch_x)laterTempo(): {
        n++;
        break;
    }}

    switch (laterTempo()) {
    case var ᴛ when (liftSwitch_x)ᴛ == x: {
        n += 2;
        break;
    }}

    return n;
}

internal partial struct laterTempo_r /*dyn*/ {
    public nint Bpm;
}

internal static laterTempo_r /*r*/ laterTempo() {
    laterTempo_r r = default;

    r.Bpm = 60;
    return r;
}

internal static slice<laterTempo_r> laterTempos() {
    return [new(Bpm: 1), new(Bpm: 2)];
}

internal static channel<laterTempo_r> laterChan() {
    var c = new channel<laterTempo_r>(1);
    c.ᐸꟷ(laterTempo());
    return c;
}

internal static (laterTempo_r r, bool ok) laterPair() {
    laterTempo_r r = default;

    r.Bpm = 61;
    return (r, true);
}

internal static nint laterTake(laterTempo_r x) { return x.Bpm; }

internal static void twoLifts() {
    fmt.Println("lifts: var, assign:", liftVar(), liftAssign());
    fmt.Println("lifts: field, set field:", liftField(), liftSetField());
    fmt.Println("lifts: elements, range:", liftElements(), liftRange());
    fmt.Println("lifts: receive, two results, argument:", liftReceive(), liftTuple(), liftArgument());
    var (eq, ne) = liftCompare(60);
    fmt.Println("lifts: compare, equal:", eq, ne);
    (eq, ne) = liftCompare(59);
    fmt.Println("lifts: compare:", eq, ne);
    fmt.Println("lifts: switch:", liftSwitch(60), liftSwitch(59));
    fmt.Println("lifts: declared map and pointer fields:", liftDeclared());
}

internal static void main() {
    foreignToLocal();
    namedAndUnnamed();
    everyOtherPlace();
    twoLifts();
}

internal static nint liftDeclared() {
    var c = new laterConfig(
        Profiles: new map<@string, laterConfig_Profiles>{["hourly"] = new(Period: 3600)},
        Retry: Ꮡ(new laterConfig_Retry(Authz: 3, Order: 5))
    );

    return (nint)c.Profiles["hourly"].Period + (~c.Retry).Authz + (~c.Retry).Order;
}

partial struct laterConfig_Profiles /*dyn*/ {
    public uint64 Period;
}

partial struct laterConfig_Retry /*dyn*/ {
    public nint Authz, Order;
}

partial struct laterConfig {
    public map<@string, laterConfig_Profiles> Profiles;
    public ж<laterConfig_Retry> Retry;
}

} // end main_package

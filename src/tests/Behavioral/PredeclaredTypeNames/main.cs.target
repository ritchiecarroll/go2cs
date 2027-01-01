global using fmtString = go.fmt_package.Stringer;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using sort = sort_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸerror = variadic<main_package.Δerror>;
using ꓸꓸꓸstring = variadic<main_package.Δstring>;

partial class main_package {

internal static readonly ж<Δstring> Ꮡtop = new StaticBox<Δstring>(((Δstring)slice<uint8>((@string)"top"u8)));
internal static ref Δstring top => ref ((StaticBox<Δstring>)Ꮡtop).ValueSlot;
internal static Δerror topErr;
internal static error stdErr = errors.New("std");

internal static readonly @string word = "word"u8;

internal static nint /*n*/ vari(params ꓸꓸꓸstring xsʗp) {
    nint n = default;
    var xs = xsʗp.sslice();

    foreach (var (i, x) in range(xs)) {
        n += (i + 1) * len(x);
    }
    return n;
}

internal static (Δstring r, Δerror e, Δbyte b) named(Δstring s) { Δstring r = default; Δerror e = default; Δbyte b = default; GoFrame ᒐ = default; try {
    defer([GoFunc("named.func1")] () => {
        r = append(r, (uint8)'!');
    }, ref ᒐ);
    (r, e, b) = (s, new text(s), new Δbyte(1));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, e, b); }

internal partial interface std_r_err /*dyn*/ {
    fmtString /*s1*/ Error();
}

internal partial struct std_r /*dyn*/ {
    internal std_r_err err;
}

internal static std_r /*r*/ std() {
    std_r r = default;

    return r;
}

internal partial struct main_local /*dyn*/ {
    internal Δstring s;
    internal Δerror e;
}

internal static partial void main() { GoFrame ᒐ = default; try {
    var l = new list(new Δstring[]{(Δstring)slice<uint8>((@string)"a"u8), default, top}.slice());
    var a = new errs(new Δerror[]{new text(top), default}.array());
    var t = new table(new map<nint, Δstring>{[1] = ((Δstring)slice<uint8>((@string)"one"u8))});
    var b = new back(new map<Δbyte, Δerror>{[new Δbyte(1)] = new text((Δstring)slice<uint8>((@string)"k"u8))});
    var p = new pipe(1);
    p.ᐸꟷ(l[0]);
    fmt.Println(len(l), a[1] == nil, len(t[1]), len(b[new Δbyte(1)].Fail()), len(ᐸꟷ<Δstring>(p)), vari(l.ꓸꓸꓸ), vari(top));
    fn f = [GoFunc("main.func1")] (Δstring sΔ1, params ꓸꓸꓸerror eΔ1ʗp) => {
        var eΔ1 = eΔ1ʗp.sslice();
        return (new Δbyte(len(eΔ1)), eΔ1[0]);
    };
    ref var x = ref heap<Δbyte>(out var Ꮡx);
    (x, var e) = f(top, new text(top), (Δerror)(default));
    var evalᴛ1 = e.Fail();
    fmt.Println(x.n, len(evalᴛ1));
    var q = new ptr(Ꮡx);
    var evalᴛ2 = x.Inc();
    fmt.Println((q.Value).n, evalᴛ2.n);
    var bo = new both(new pair<Δstring, Δerror>((Δstring)slice<uint8>((@string)"p"u8), new text((Δstring)(default))));
    fmt.Println(len(bo.a), bo.b.Fail() == nil);
    var pa = new pair<Δstring, slice<Δerror>>(b: [new text(), topErr]);
    fmt.Println(pa.a == nil, len(pa.b));
    var r = new rec(@string: top, @byte: Ꮡx, error: new text(top), f: ((Func<Δerror, Δstring>)([GoWrapper("error.Fail")] (p0) => builtin.wrapperRecv(p0).Fail())), al: 3, fl: [default]);
    r.next = [new map<nint, ж<Δstring>>{[2] = Ꮡtop}];
    r.an.s = (Δstring)slice<uint8>((@string)"an"u8);
    r.@string = append(r.@string, ((@string)"x").ꓸꓸꓸ);
    fmt.Println(r.Inc().n);
    var evalᴛ3 = len(r.@string);
    var evalᴛ4 = r.error.Fail();
    var evalᴛ5 = len(evalᴛ4);
    var evalᴛ6 = len(r.next[0][2].ValueSlot);
    var evalᴛ7 = r.f(r);
    var evalᴛ8 = len(evalᴛ7);
    var evalᴛ9 = len(r.an.s);
    var evalᴛ10 = len(r.fl);
    var evalᴛ11 = r.Head();
    fmt.Println(evalᴛ3, r.@byte.n, r.n, evalᴛ5, evalᴛ6, evalᴛ8, evalᴛ9, r.al, evalᴛ10, evalᴛ11);
    fmt.Printf("%T %T %T %T %T %T\n"u8, r, l, a.Clone(), bo, pa, (f).OrTypedNilFunc());
    fmt.Printf("%v %+v\n"u8, x, new pair<Δbyte, Δint64>(x, 4));
    maker m = new mk();
    var (e2, b2) = m.Make((Δstring)slice<uint8>(word));
    fmt.Println(len(e2.Fail()), b2.n, sum<list, Δstring>(l), sum<Δstring, uint8>(top), len(conv(slice<uint8>("abc"u8))), len(conv(top)));
    var (s, e3, b3) = named(top);
    fmt.Println(len(s), e3 != nil, b3.n);
    @string str = word + strings.Repeat("x", 2);
    @string str2 = fmt.Sprint(stdErr);
    fmt.Println(str, str2, AreEqual(slice<any>([str, stdErr])[0], (@string)("wordxx")), len(slice<uint8>(str)), fmt.Sprintf("%s"u8, (Δstring)slice<uint8>(str)));
    var ks = new map<any, nint>{[(@string)"b"] = 1, [(@string)"a"] = 2};
    var names = slice<any>([]);
    foreach (var (k, _) in ks) {
        var evalᴛ12 = fmt.Sprint(k);
        names = append(names, (any)(evalᴛ12));
    }
    var namesʗ1 = names;
    sort.Slice(names, [GoFunc("main.func2")] (nint i, nint j) => fmt.Sprint(namesʗ1[i]) < fmt.Sprint(namesʗ1[j]));
    fmt.Println((any)(names));
    var lo = slice<main_local>([new(top, default), new(e: e)]);
    fmt.Println(len(lo[0].s), lo[1].e != nil);
    var eʗ1 = e;
    [GoFunc("main.func3")] (Δerror, Δstring) g() => (eʗ1, top);
    var (e4, s4) = g();
    var (_, isText) = e4._<text>(ᐧ);
    var (c, isByte) = ((any)b2)._<Δbyte>(ᐧ);
    var (_, isStr) = ((any)str)._<Δstring>(ᐧ);
    fmt.Println(isText, len(s4), isByte, c.n, isStr);
    var pp = @new<Δstring>();
    pp.ValueSlot = top[1..];
    fmt.Println(len(pp.ValueSlot), len((pp.ValueSlot)[..1]), copy(top, "TO"u8), fmt.Sprintf("%s"u8, top));
    foreach (var (_, v) in range(slice<any>([default, top, (@string)"s", x, (uint8)1, e, stdErr, l]))) {
        switch (v.type()) {
        case Δstring _:
        case list _: {
            var vΔ1 = v;
            fmt.Printf("%T "u8, vΔ1);
            break;
        }
        case Δbyte vΔ1: {
            fmt.Print("byte", vΔ1.n, " ");
            break;
        }
        case {} ΔvΔ1 when ΔvΔ1._<Δerror>(out var vΔ1): {
            fmt.Print("err", len(vΔ1.Fail()), " ");
            break;
        }
        case null: {
            fmt.Print("nil ");
            break;
        }
        default: {
            var vΔ1 = v;
            fmt.Printf("%T "u8, vΔ1);
            break;
        }}
    }
    fmt.Println(std().err == nil);
    foreign();
    overInterfaces();
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        fmt.Println(recover() != nil, len(topErr.Fail()));
    }, ref ᒐ);
    topErr = new text((Δstring)slice<uint8>((@string)"later"u8));
    _ = ((any)(@string)("x"u8))._<Δstring>();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

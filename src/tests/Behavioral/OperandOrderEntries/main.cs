namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct arr /*[2]nint*/;
partial struct pt {
    internal nint a, b;
}

internal static nint x = 1;
internal static arr ax = new arr(new nint[]{1, 2}.array());
internal static slice<nint> sx = [1, 2, 3];
internal static ж<pt> px = Ꮡ(new pt(1, 2));
internal static map<@string, nint> mk = new map<@string, nint>{["k"] = 1};
internal static map<@string, pt> ms = new map<@string, pt>{["k"] = new(1, 2)};
internal static map<@string, map<nint, nint>> mm = new map<@string, map<nint, nint>>{["k"] = new map<nint, nint>{[1] = 1}};
internal static slice<nint> big = new slice<nint>(200);
internal static @string str = ((@string)new slice<byte>(200));
internal static readonly ж<array<nint>> Ꮡba = new StaticBox<array<nint>>(new array<nint>(200));
internal static ref array<nint> ba => ref ((StaticBox<array<nint>>)Ꮡba).ValueSlot;
internal static ж<array<nint>> bp = Ꮡba;
internal static pt t;

internal static void reset() {
    (x, var axᴛ1, sx, px, mk, ms, t) = (1, new arr(new nint[]{1, 2}.array()), slice<nint>([1, 2, 3]), Ꮡ(new pt(1, 2)), new map<@string, nint>{["k"] = 1}, new map<@string, pt>{["k"] = new(1, 2)}, new pt(1, 2));
    ax.Assign(axᴛ1);
    mm = new map<@string, map<nint, nint>>{["k"] = new map<nint, nint>{[1] = 1}};
}

internal static partial nint b() {
    x = 11;
    ax[0] = 11;
    sx = [2, 3, 4];
    px.a = 11;
    mk["k"] = 11;
    ms["k"] = new pt(11, 12);
    mm["k"] = new map<nint, nint>{[2] = 2};
    t.a = 11;
    return 100;
}

internal static partial nint bn() { return b(); }

internal static arr ba2() {
    b();
    return new arr(new nint[]{100, 100}.array());
}

internal static (A, B) retTwo<A, B>(A a, B b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (a, b);
}

internal static (nint, nint) ret2(nint a, nint b) { return (a, b); }

internal static void outs(params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    fmt.Println(v.ꓸꓸꓸ);
}

internal static void anyTwo(any a, any b) { fmt.Println(a, b); }
internal static void ptwo(pt a, nint n) { fmt.Println(a, n); }

internal static partial void @do(@string name, Action f) {
    reset();
    fmt.Print(name, ": ");
    f();
}

internal static void main() {
    @do("key", [GoFunc("main.func1")] () => {
        var evalᴛ1 = b();
        fmt.Println(new map<nint, nint>{[x] = evalᴛ1});
    });
    @do("key noinline", [GoFunc("main.func2")] () => {
        var evalᴛ2 = bn();
        fmt.Println(new map<nint, nint>{[x] = evalᴛ2});
    });
    @do("key field", [GoFunc("main.func3")] () => {
        var evalᴛ3 = b();
        fmt.Println(new map<nint, nint>{[px.a] = evalᴛ3});
    });
    @do("key expr", [GoFunc("main.func4")] () => {
        var evalᴛ4 = b();
        fmt.Println(new map<nint, nint>{[x + 1] = evalᴛ4});
    });
    @do("key any", [GoFunc("main.func5")] () => {
        fmt.Println(new map<any, nint>{[x] = b()});
    });
    @do("key struct", [GoFunc("main.func6")] () => {
        var evalᴛ5 = b();
        fmt.Println(new map<pt, nint>{[t] = evalᴛ5});
    });
    @do("key struct lit", [GoFunc("main.func7")] () => {
        fmt.Println(new map<pt, nint>{[new(x, x)] = b()});
    });
    @do("two entries", [GoFunc("main.func8")] () => {
        fmt.Println(new map<nint, nint>{[x] = 1, [7] = b(), [x + 1] = 3});
    });
    @do("value before", [GoFunc("main.func9")] () => {
        fmt.Println(new map<nint, nint>{[1] = x, [2] = b(), [3] = x});
    });
    @do("value in entry", [GoFunc("main.func10")] () => {
        fmt.Println(new map<nint, nint>{[b()] = x, [3] = x});
    });
    @do("value arith", [GoFunc("main.func11")] () => {
        var evalᴛ6 = b();
        fmt.Println(new map<nint, nint>{[1] = x + evalᴛ6, [3] = x});
    });
    @do("boxed value", [GoFunc("main.func12")] () => {
        fmt.Println(new map<@string, any>{["x"] = x, ["b"] = b()});
    });
    @do("boxed value noinline", [GoFunc("main.func13")] () => {
        fmt.Println(new map<@string, any>{["x"] = x, ["b"] = bn()});
    });
    @do("boxed bool", [GoFunc("main.func14")] () => {
        fmt.Println(new map<@string, any>{["x"] = x == 1, ["b"] = b()});
    });
    @do("boxed struct", [GoFunc("main.func15")] () => {
        fmt.Println(new map<@string, any>{["x"] = t, ["b"] = b()});
    });
    @do("boxed string", [GoFunc("main.func16")] () => {
        fmt.Println(new map<@string, any>{["x"] = px.a, ["b"] = b(), ["c"] = x});
    });
    @do("boxed reversed", [GoFunc("main.func17")] () => {
        fmt.Println(new map<@string, any>{["b"] = b(), ["x"] = x});
    });
    @do("boxed and int", [GoFunc("main.func18")] () => {
        fmt.Println(new map<@string, any>{["x"] = x, ["y"] = x + 1, ["b"] = b()});
    });
    @do("boxed explicit", [GoFunc("main.func19")] () => {
        fmt.Println(new map<@string, any>{["x"] = ((any)x), ["b"] = b()});
    });
    @do("boxed single call", [GoFunc("main.func20")] () => {
        var m = new map<@string, any>{["x"] = x, ["b"] = b()};
        fmt.Println(m["x"]);
    });
    @do("boxed small", [GoFunc("main.func21")] () => {
        fmt.Println(new map<nint, any>{[1] = x, [2] = b()});
    });
    @do("struct value", [GoFunc("main.func22")] () => {
        fmt.Println(new map<nint, pt>{[1] = t, [2] = new(b(), 1)});
    });
    @do("struct elided", [GoFunc("main.func23")] () => {
        fmt.Println(new map<nint, pt>{[1] = new(x, x), [2] = new(b(), x)});
    });
    @do("slice value", [GoFunc("main.func24")] () => {
        fmt.Println(new map<nint, slice<nint>>{[1] = [x], [2] = slice<nint>([b(), x])});
    });
    @do("string value", [GoFunc("main.func25")] () => {
        fmt.Println(new map<nint, @string>{[1] = str.slice(0, x - 1), [2] = fmt.Sprint(b())});
    });
    @do("literal then call", [GoFunc("main.func26")] () => {
        fmt.Println(new map<nint, nint>{[1] = x, [2] = 3}, b());
    });
    @do("literal with call then call", [GoFunc("main.func27")] () => {
        var evalᴛ7 = b();
        fmt.Println(new map<nint, nint>{[x] = evalᴛ7}, bn(), x);
    });
    @do("new", [GoFunc("main.func28")] () => {
        var evalᴛ8 = Ꮡ(x);
        var evalᴛ9 = b();
        fmt.Println(evalᴛ8.Value + evalᴛ9);
    });
    @do("rettwo generic", [GoFunc("main.func29")] () => {
        var evalᴛ10 = b();
        var (v, w) = retTwo(x, evalᴛ10);
        fmt.Println(v, w);
    });
    @do("rettwo plain", [GoFunc("main.func30")] () => {
        var evalᴛ11 = b();
        var (v, w) = ret2(x, evalᴛ11);
        fmt.Println(v, w);
    });
    @do("rettwo struct", [GoFunc("main.func31")] () => {
        var evalᴛ12 = b();
        var (v, w) = retTwo(t, evalᴛ12);
        fmt.Println(v, w);
    });
    @do("rettwo var", [GoFunc("main.func32")] () => {
        var evalᴛ13 = b();

        var (v, w) = retTwo(x, evalᴛ13);
        fmt.Println(v, w);
    });
    @do("rettwo assign", [GoFunc("main.func33")] () => {
        nint v = default, w = default;
        var evalᴛ14 = b();
        (v, w) = ret2(x, evalᴛ14);
        fmt.Println(v, w);
    });
    @do("rettwo map elem", [GoFunc("main.func34")] () => {
        var evalᴛ15 = b();
        var (v, w) = retTwo(ms["k"], evalᴛ15);
        fmt.Println(v, w);
    });
    @do("rettwo to elements", [GoFunc("main.func35")] () => {
        var evalᴛ16 = b();

        var (ᴛ1, ᴛ2) = ret2(x, evalᴛ16);
        (sx[0], sx[1]) = (ᴛ1, ᴛ2);
        fmt.Println(sx);
    });
    @do("rettwo to field", [GoFunc("main.func36")] () => {
        var evalᴛ17 = b();
        (t.a, t.b) = ret2(px.a, evalᴛ17);
        fmt.Println(t);
    });
    @do("rettwo if", [GoFunc("main.func37")] () => {
        var evalᴛ18 = b();
        var (v, w) = ret2(x, evalᴛ18); if (v > 0) {
            fmt.Println(v, w);
        }
    });
    @do("array elem of conv", [GoFunc("main.func38")] () => {
        var evalᴛ19 = b();
        fmt.Println((new array<nint>(sx, 2))[0] + evalᴛ19);
    });
    @do("switch array", [GoFunc("main.func39")] () => {
        switch (ax.Clone()) {
        case var ᴛ when ᴛ == ba2(): {
            fmt.Println("call");
            break;
        }
        case var ᴛ when ᴛ == new arr(new nint[]{1, 2}.array()): {
            fmt.Println("old");
            break;
        }
        default: {
            fmt.Println("default");
            break;
        }}

    });
    @do("switch struct", [GoFunc("main.func40")] () => {
        switch (t) {
        case var ᴛ when ᴛ == new pt(b(), 0): {
            fmt.Println("call");
            break;
        }
        case var ᴛ when ᴛ == new pt(1, 2): {
            fmt.Println("old");
            break;
        }
        default: {
            fmt.Println("default");
            break;
        }}

    });
    @do("switch array no call", [GoFunc("main.func41")] () => {
        switch (ax) {
        case var ᴛ when ᴛ == new arr(new nint[]{1, 2}.array()): {
            ax[0] = 5;
            fmt.Println("old");
            break;
        }}

    });
    @do("len slice", [GoFunc("main.func42")] () => {
        var evalᴛ20 = px.a;
        var evalᴛ21 = b();
        var evalᴛ22 = big.slice(evalᴛ20, evalᴛ21);
        var evalᴛ23 = len(evalᴛ22);
        var evalᴛ24 = b();
        var evalᴛ25 = big.slice(x, evalᴛ24);
        var evalᴛ26 = len(evalᴛ25);
        var evalᴛ27 = t.a;
        var evalᴛ28 = b();
        var evalᴛ29 = t.a + evalᴛ28;
        var evalᴛ30 = b();
        fmt.Println(evalᴛ23, evalᴛ26, cap(big.slice(evalᴛ27, evalᴛ29, t.a + evalᴛ30 + t.a)));
    });
    @do("len string", [GoFunc("main.func43")] () => {
        var evalᴛ31 = mk["k"];
        var evalᴛ32 = b();
        fmt.Println(len(str.slice(evalᴛ31, evalᴛ32)));
    });
    @do("len array", [GoFunc("main.func44")] () => {
        var evalᴛ33 = sx[0];
        var evalᴛ34 = b();
        fmt.Println(len(ba.slice(evalᴛ33, evalᴛ34)));
    });
    @do("len array pointer", [GoFunc("main.func45")] () => {
        var evalᴛ35 = px.a;
        var evalᴛ36 = b();
        var evalᴛ37 = (bp.Value).slice(evalᴛ35, evalᴛ36);
        var evalᴛ38 = len(evalᴛ37);
        var evalᴛ39 = px.a;
        var evalᴛ40 = b();
        fmt.Println(evalᴛ38, len(bp.slice(evalᴛ39, evalᴛ40)));
    });
    @do("elem of slice", [GoFunc("main.func46")] () => {
        (big[1], big[11]) = (1000, 11000);
        var evalᴛ41 = px.a;
        var evalᴛ42 = b();
        fmt.Println(big.slice(evalᴛ41, evalᴛ42)[0]);
    });
    @do("outs", [GoFunc("main.func47")] () => {
        outs(ms["k"], b(), ms["k"]);
    });
    @do("outs map", [GoFunc("main.func48")] () => {
        outs(mm["k"], b(), mm["k"]);
    });
    @do("anytwo", [GoFunc("main.func49")] () => {
        anyTwo(ms["k"], b());
    });
    @do("list any", [GoFunc("main.func50")] () => {
        fmt.Println((any)(slice<any>([ms["k"], b(), ms["k"]])));
    });
    @do("ptwo", [GoFunc("main.func51")] () => {
        var evalᴛ43 = b();
        ptwo(ms["k"], evalᴛ43);
    });
    @do("store key", [GoFunc("main.func52")] () => {
        var q = new map<pt, nint>{};
        q[ms["k"]] = b();
        fmt.Println(q);
    });
    @do("comma ok", [GoFunc("main.func53")] () => {
        var q = new map<nint, nint>{[1] = 5, [11] = 6};
        var evalᴛ44 = b();
        var evalᴛ45 = b();
        var (v, ok) = q[x + evalᴛ44 - evalᴛ45, ꟷ];
        fmt.Println(v, ok);
    });
}

internal partial struct init_h /*dyn*/ {
    internal arr a;
}

internal static void initΔ1() {
    @do("bytes to string", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.1.func1")] () => {
        var s = slice<byte>("abc"u8);
        var sʗ1 = s;
        [GoFunc("init.1.func1.1")] nint fill() {
            var s2 = sʗ1;
            s2[0] = (byte)'X';
            return 1;
        }
        var evalᴛ1 = fill();
        fmt.Println((@string)s, evalᴛ1);
        var l = slice<byte>("abc"u8);
        [GoFunc("init.1.func1.2")] nint p(slice<byte> q) {
            q[0] = (byte)'Y';
            return 1;
        }
        var evalᴛ2 = p(l);
        fmt.Println((@string)l, evalᴛ2);
        fmt.Println(len(((sstring)l) + "z"u8), ((sstring)l) == "Ybc"u8, p(l));
    });
    @do("slice to array local", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.1.func2")] () => {
        var l = slice<nint>([1, 2]);
        [GoFunc("init.1.func2.1")] nint p(slice<nint> q) {
            q[0] = 9;
            return 1;
        }
        var evalᴛ3 = p(l);
        fmt.Println((new array<nint>(l, 2))[0] + evalᴛ3, new array<nint>(l, 2));
    });
    @do("nested map literal", [GoFunc("init.1.func3")] () => {
        var evalᴛ4 = b();
        fmt.Println(new map<nint, map<nint, nint>>{[x] = new map<nint, nint>{[x] = evalᴛ4}, [3] = new map<nint, nint>{[4] = x}});
    });
    @do("literal in entry", [GoFunc("init.1.func4")] () => {
        var evalᴛ5 = b();
        fmt.Println(new map<nint, slice<nint>>{[x] = slice<nint>([x, evalᴛ5]), [5] = [x]});
    });
    @do("array value in entry", [GoFunc("init.1.func5")] () => {
        var evalᴛ6 = ax.Clone();
        var evalᴛ7 = ba2();
        var evalᴛ8 = x;
        var evalᴛ9 = ax.Clone();
        var evalᴛ10 = b();
        fmt.Println(GoReflect.WithMapElemDims(new map<nint, arr>{[1] = evalᴛ6.Clone(), [2] = evalᴛ7, [evalᴛ8] = evalᴛ9.Clone(), [7] = new nint[]{x, evalᴛ10}.array()}, 2));
    });
    @do("array values two calls", [GoFunc("init.1.func6")] () => {
        var evalᴛ11 = ba2();
        fmt.Println(GoReflect.WithMapElemDims(new map<nint, arr>{[x] = evalᴛ11, [2] = ax.Clone(), [3] = new nint[]{b(), x}.array(), [4] = ax.Clone()}, 2));
    });
    @do("entry after a call", [GoFunc("init.1.func7")] () => {
        var evalᴛ12 = b();
        var evalᴛ13 = b();
        fmt.Println(evalᴛ12, new map<nint, nint>{[x] = evalᴛ13, [2] = x}, x);
    });
    @do("two misordered", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.1.func8")] () => {
        nint n = 0;
        [GoFunc("init.1.func8.1")] nint f() {
            n++;
            return n;
        }
        var evalᴛ14 = f();
        var evalᴛ15 = n;
        var evalᴛ16 = f();
        var m = new map<nint, nint>{[evalᴛ15] = evalᴛ14, [n + 10] = evalᴛ16, [n + 20] = n};
        fmt.Println(m, n);
    });
    @do("assigned literal", [GoFunc("init.1.func9")] () => {
        var evalᴛ17 = b();
        var m = new map<nint, nint>{[x] = evalᴛ17};
        fmt.Println(m);
    });
    @do("returned literal", [GoFunc("init.1.func10")] () => {
        fmt.Println(func([GoFunc("init.1.func10.1")] map<nint, nint> () => {
            var evalᴛ18 = b();
            return new map<nint, nint>{[x] = evalᴛ18};
        })());
    });
    @do("ranged literal", [GoFunc("init.1.func11")] () => {
        var evalᴛ19 = b();
        foreach (var (k, v) in new map<nint, nint>{[x] = evalᴛ19}) {
            fmt.Println(k, v);
        }
    });
    @do("cond literal", [GoFunc("init.1.func12")] () => {
        var evalᴛ20 = b();
        if (len(new map<nint, nint>{[x] = evalᴛ20}) == 1 && x > 1) {
            fmt.Println("yes");
        }
    });
    @do("var literal", [GoFunc("init.1.func13")] () => {
        var evalᴛ21 = b();
        map<nint, any> m = new map<nint, any>{[x] = evalᴛ21, [3] = x};
        fmt.Println(m);
    });
    @do("defer literal", [GoFunc("init.1.func14")] () => { GoFrame ᒐ = default; try {
        var evalᴛ22 = b();
        defer(ᴛ1 => fmt.Println(ᴛ1), new map<nint, nint>{[x] = evalᴛ22}, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @do("literal spread", [GoFunc("init.1.func15")] () => {
        var (ᴛ3, ᴛ4) = two();
        var evalᴛ23 = sum(ᴛ3, ᴛ4);
        fmt.Println(new map<nint, nint>{[x] = evalᴛ23});
    });
    @do("pair conv", [GoFunc("init.1.func16")] () => {
        var evalᴛ24 = b();
        fmt.Println(pair(new array<nint>(sx, 2), array<nint>(2, [evalᴛ24])));
    });
    @do("switch struct with array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.1.func17")] () => {
        ref var v = ref heap<init_h>(new init_h(new arr(new nint[]{1, 2}.array())), out var Ꮡv);
        [GoFunc("init.1.func17.1")] init_h w() {
            Ꮡv.Value.a[0] = 7;
            return new init_h();
        }
        switch (Ꮡv.Value.ΔClone()) {
        case var ᴛ when ᴛ == w(): {
            fmt.Println("call");
            break;
        }
        case var ᴛ when ᴛ == new init_h(new arr(new nint[]{1, 2}.array())): {
            fmt.Println("old");
            break;
        }
        default: {
            fmt.Println("default");
            break;
        }}

        var exprᴛ2 = Ꮡv.Value.a.Clone();
        var matchᴛ1 = false;
        if (exprᴛ2 == w().a) {
            fmt.Println("call");
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ2 == new arr(new nint[]{7, 2}.array())) { matchᴛ1 = true;
            fmt.Println("seven");
        }

    });
}

internal static (nint, nint) two() {
    x = 11;
    return (1, 2);
}

internal static nint sum(nint a, nint b) { return a + b; }

internal static /*[2]*/ array<nint> pair(/*[2]*/ array<nint> a, /*[2]*/ array<nint> b) {
    a = a.Clone();
    b = b.Clone();

    return array<nint>([a[0], b[0]]);
}

} // end main_package

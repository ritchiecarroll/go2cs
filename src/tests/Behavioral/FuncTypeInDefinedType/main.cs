namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = FuncTypeInDefinedType.lib_package;
using FuncTypeInDefinedType;
using System.Runtime.CompilerServices;
using ꓸꓸꓸVarᴛ1 = variadic<main_package.Varᴛ1>;

partial class main_package {

public partial struct Fnsᴛ1 /*dyn*/ {
    public nint F;
}

partial struct Fns /*[]Func<Fnsᴛ1, nint>*/;
public partial struct Mᴛ1 /*dyn*/ {
    public nint G;
}

partial struct M /*map[@string, Func<Mᴛ1, nint>]*/;
public partial struct Retᴛ1 /*dyn*/ {
    public nint H;
}

partial struct Ret /*[]Func<Retᴛ1>*/;
public partial struct Chᴛ1 /*dyn*/ {
    public nint I;
}

partial struct Ch /*chan Action<ж<Chᴛ1>>*/;
public partial struct Arrᴛ1 /*dyn*/ {
    public nint J;
}

partial struct Arr /*[2]Func<Arrᴛ1, nint>*/;
partial struct Pᴛ1 /*dyn*/ {
    public nint K;
}

partial struct P /*ж<Func<Pᴛ1, nint>>*/;
public partial struct FNᴛ1 /*dyn*/ {
    public nint Y;
}

partial struct FN /*map[@string, Func<nint, FNᴛ1>]*/;
public delegate nint One(Fnsᴛ1 _);
public partial struct Nestedᴛ1 /*dyn*/ {
    public @string Z;
}

partial struct Nested /*[]map<@string, Func<Fnsᴛ1, Nestedᴛ1>>*/;
partial struct Iface /*[]Func<shapes_func_v, @string>*/;
public partial struct Varᴛ1 /*dyn*/ {
    public nint V;
}

partial struct Var /*map[@string, Funcꓸꓸꓸ<Varᴛ1, nint>]*/;
public partial struct Deepᴛ1 /*dyn*/ {
    public nint D;
}

partial struct Deep /*[]Func<Func<Deepᴛ1, nint>, nint>*/;

partial struct named {
    internal @string n;
}

internal static @string Name(this named n) { return n.n; }




partial struct holder {
    internal slice<Func<Fnsᴛ1, nint>> fs;
    internal map<@string, Func<nint, (FNᴛ1, error)>> cb;
    internal Func<Fnsᴛ1, nint> one;
}

internal static partial nint /*r*/ apply(Fns fs, Fnsᴛ1 v) {
    nint r = default;

    foreach (var (_, f) in range<Func<Fnsᴛ1, nint>>(fs)) {
        r += f(v);
    }
    return r;
}

public partial interface shapes_func_v /*dyn*/ {
    @string Name();
}

internal static partial void shapes() {
    var fs = new Fns(new Func<Fnsᴛ1, nint>[]{[GoFunc("shapes.func1")] (Fnsᴛ1 s) => s.F + 1, [GoFunc("shapes.func2")] (Fnsᴛ1 s) => s.F * 2}.slice());
    fmt.Println(apply(fs, new Fnsᴛ1(5)));
    fs = append(fs, ((new One([GoFunc("shapes.func3")] (Fnsᴛ1 s) => -s.F)) is {} fnᴛ1 ? new Func<Fnsᴛ1, nint>(fnᴛ1) : null));
    fmt.Println(len(fs), fs[2](new Fnsᴛ1(3)));
    var m = new M(new map<@string, Func<Mᴛ1, nint>>{["a"] = [GoFunc("shapes.func4")] (Mᴛ1 s) => s.G});
    fmt.Println(m["a"](new Mᴛ1(7)));
    var r = new Ret(new Func<Retᴛ1>[]{[GoFunc("shapes.func5")] () => new Retᴛ1(8)}.slice());
    fmt.Println(r[0](), r[0]().H);
    var ch = new Ch(1);
    ch.ᐸꟷ([GoFunc("shapes.func6")] (ж<Chᴛ1> pΔ1) => {
        pΔ1.Value.I++;
    });
    ref var x = ref heap<Chᴛ1>(new Chᴛ1(1), out var Ꮡx);
    (ᐸꟷ<Action<ж<Chᴛ1>>>(ch))(Ꮡx);
    fmt.Println(x);
    var a = new Arr(new Func<Arrᴛ1, nint>[]{[GoFunc("shapes.func7")] (Arrᴛ1 s) => s.J, default}.array());
    fmt.Println(a[0](new Arrᴛ1(9)), a[1] == nil);
    ref var f = ref heap<Func<Pᴛ1, nint>>([GoFunc("shapes.func8")] (Pᴛ1 s) => s.K * 3, out var Ꮡf);
    P p = Ꮡf;
    fmt.Println(p.ValueSlot(new Pᴛ1(4)));
    var fn = new FN(new map<@string, Func<nint, FNᴛ1>>{["y"] = [GoFunc("shapes.func9")] (nint iΔ1) => new FNᴛ1(iΔ1)});
    fmt.Println(fn["y"](6).Y);
    var n = new Nested(new map<@string, Func<Fnsᴛ1, Nestedᴛ1>>[]{new map<@string, Func<Fnsᴛ1, Nestedᴛ1>>{["k"] = [GoFunc("shapes.func10")] (Fnsᴛ1 s) => new Nestedᴛ1(fmt.Sprint(s.F))}}.slice());
    fmt.Println(n[0]["k"](new Fnsᴛ1(2)).Z);
    var i = new Iface(new Func<shapes_func_v, @string>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func11")] (shapes_func_v vΔ1) => vΔ1.Name()}.slice());
    fmt.Println(i[0](new named("nm")));
    var v = new Var(new map<@string, Funcꓸꓸꓸ<Varᴛ1, nint>>{["v"] = [GoFunc("shapes.func12")] (params ꓸꓸꓸVarᴛ1 sʗp) => {
        var s = sʗp.sslice();
        return len(s) + s[0].V;
    }});
    fmt.Println(v["v"](new Varᴛ1(1), new Varᴛ1(2)));
    var d = new Deep(new Func<Func<Deepᴛ1, nint>, nint>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func13")] (Func<Deepᴛ1, nint> g) => g(new Deepᴛ1(11))}.slice());
    fmt.Println(d[0]([GoFunc("shapes.func14")] (Deepᴛ1 s) => s.D));
    var h = new holder(fs: fs, cb: new map<@string, Func<nint, (FNᴛ1, error)>>{["c"] = [GoFunc("shapes.func15")] (nint iΔ2) => (new FNᴛ1(iΔ2), default)}, one: fs[0]);
    var (y, err) = h.cb["c"](12);
    fmt.Println(h.fs[1](new Fnsᴛ1(4)), y, err, h.one(new Fnsᴛ1(1)));
    fmt.Printf("%T %T %T\n"u8, fs, m, fn);
    any e = (fs[0]).OrTypedNilFunc();
    var (_, ok) = e._ᶠ<Func<Fnsᴛ1, nint>>(ᐧ);
    fmt.Println(ok);
}

partial struct stringers /*[]Func<main_func_s, @string>*/;
partial struct bothᴛ1 /*dyn*/ {
    public nint A;
}

partial struct bothᴛ2 /*dyn*/ {
    public @string B;
}

partial struct bothᴛ3 /*dyn*/ {
    public bool C;
}

partial struct both /*[]Func<bothᴛ1, bothᴛ2, (bothᴛ3, bothᴛ1)>*/;
partial struct same /*[]Func<bothᴛ1, nint>*/;
partial struct taggedᴛ1 /*dyn*/ {
    public nint A; /*`json:"a"`*/
}

partial struct tagged /*[]Func<taggedᴛ1, @string>*/;
partial struct nestedFieldsᴛ1_In /*dyn*/ {
    public nint Z;
}

partial struct nestedFieldsᴛ1 /*dyn*/ {
    public nestedFieldsᴛ1_In In;
}

partial struct nestedFields /*[]Func<nestedFieldsᴛ1, nint>*/;
partial struct g1ᴛ1 /*dyn*/ {
    public nint E;
}

partial struct g1 /*[]Func<g1ᴛ1, nint>*/;

partial struct g2 /*map[nint, Func<g1ᴛ1, nint>]*/;
partial struct outer {
    internal same fs;
}
partial struct name /*@string*/;

internal static @string String(this name n) { return (@string)n; }

internal partial struct local_fns /*dyn*/ {
    public nint L;
}

internal partial struct local_fnsᴛ1 /*[]Func<local_fns, nint>*/;

internal partial struct local_m /*dyn*/ {
    public nint R;
}

internal partial struct local_mᴛ1 /*map[@string, Func<local_m>]*/;

internal static partial void local() {
    var f = new local_fnsᴛ1(new Func<local_fns, nint>[]{[GoFunc("local.func1")] (local_fns s) => s.L}.slice());
    var g = new local_mᴛ1(new map<@string, Func<local_m>>{["a"] = [GoFunc("local.func2")] () => new local_m(3)});
    fmt.Println(f[0](new local_fns(4)), g["a"]().R);
    fmt.Printf("%T %T\n"u8, f, g);
}

internal partial struct generic_fns<T> /*[]Func<Chᴛ1, T, T>*/;

internal static partial T generic<T>(T v) {
    var f = new generic_fns<T>(new Func<Chᴛ1, T, T>[]{[GoFunc("generic[...].func1")] (Chᴛ1 s, T t) => {
        t = t.ΔCopy();
        return t;
    }}.slice());
    return f[0](new Chᴛ1(1), v);
}

internal partial interface main_func_s /*dyn*/ {
    @string String();
}

internal partial struct main_func_sᴛ1 /*dyn*/ {
    public nint W;
}

internal static partial void main() {
    shapes();
    var h = new lib.Hooks(new Func<FuncTypeInDefinedType.lib_package.Hooksᴛ1, @string>[]{[GoFunc("main.func1")] (FuncTypeInDefinedType.lib_package.Hooksᴛ1 s) => fmt.Sprint("a", s.ID)}.slice());
    h = append(h, [GoFunc("main.func2")] (FuncTypeInDefinedType.lib_package.Hooksᴛ1 s) => fmt.Sprint("b", s.ID));
    fmt.Println(h.Run(7), lib.Hidden(1));
    var t = new lib.Table(new map<@string, Func<@string, (FuncTypeInDefinedType.lib_package.Tableᴛ1, error)>>{["k"] = [GoFunc("main.func3")] (@string s) => (new FuncTypeInDefinedType.lib_package.Tableᴛ1(s + "!"u8), default),
        ["e"] = [GoFunc("main.func4")] (@string s) => {
            FuncTypeInDefinedType.lib_package.Tableᴛ1 r = default;
            return (r, errors.New("bad"));
        }});
    fmt.Println(lib.Lookup(t, "k"), lib.Lookup(t, "e"));
    lib.Movers mv = default;
    mv[1] = [GoFunc("main.func5")] (ж<lib.Point> p, FuncTypeInDefinedType.lib_package.Moversᴛ1 dΔ1) => {
        p.X += dΔ1.DX;
        return new FuncTypeInDefinedType.lib_package.Moversᴛ2(p.Value);
    };
    ref var pt = ref heap<lib.Point>(new lib.Point(X: 1), out var Ꮡpt);
    fmt.Println(mv[1](Ꮡpt, new FuncTypeInDefinedType.lib_package.Moversᴛ1(4)).P, pt, mv[0] == nil);
    var d = new lib.Done(1);
    d.ᐸꟷ([GoFunc("main.func6")] () => new FuncTypeInDefinedType.lib_package.Doneᴛ1(true));
    fmt.Println((ᐸꟷ<Func<FuncTypeInDefinedType.lib_package.Doneᴛ1>>(d))().OK);
    ref var q = ref heap<Func<FuncTypeInDefinedType.lib_package.Ptrᴛ1, nint>>([GoFunc("main.func7")] (FuncTypeInDefinedType.lib_package.Ptrᴛ1 s) => s.Q * 2, out var Ꮡq);
    lib.Ptr ptr = Ꮡq;
    fmt.Println(ptr.ValueSlot(new FuncTypeInDefinedType.lib_package.Ptrᴛ1(6)));
    fmt.Println(new stringers(new Func<main_func_s, @string>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] (main_func_s s) => s.String()}.slice())[0]((name)(@string)"nm"));
    var b = new both(new Func<bothᴛ1, bothᴛ2, (bothᴛ3, bothᴛ1)>[]{[GoFunc("main.func9")] (bothᴛ1 aΔ1, bothᴛ2 bΔ1) => (new bothᴛ3(len(bΔ1.B) > 1), aΔ1)
    }.slice());
    var (c, a) = b[0](new bothᴛ1(5), new bothᴛ2("xy"));
    fmt.Println(c, a);
    var sm = new same(new Func<bothᴛ1, nint>[]{[GoFunc("main.func10")] (bothᴛ1 s) => s.A}.slice());
    fmt.Println(sm[0](a), new outer(sm).fs[0](a));
    fmt.Println(new tagged(new Func<taggedᴛ1, @string>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] (taggedᴛ1 s) => reflect.TypeOf(s).Field(0).Tag.Get("json")
    }.slice())[0](new taggedᴛ1(1)));
    fmt.Println(new nestedFields(new Func<nestedFieldsᴛ1, nint>[]{[GoFunc("main.func12")] (nestedFieldsᴛ1 s) => s.In.Z}.slice())[0](new nestedFieldsᴛ1(new nestedFieldsᴛ1_In(8))));
    var x = new g1(new Func<g1ᴛ1, nint>[]{[GoFunc("main.func13")] (g1ᴛ1 s) => s.E}.slice());
    var y = new g2(new map<nint, Func<g1ᴛ1, nint>>{[1] = x[0]});
    fmt.Println(y[1](new g1ᴛ1(2)));
    local();
    fmt.Println(generic((@string)"t"), generic<nint>(2));
    ref var f = ref heap<Func<bothᴛ1, nint>>(sm[0], out var Ꮡf);
    var pf = Ꮡf;
    fmt.Println(pf.ValueSlot(a));
    ref var vf = ref heap<Func<main_func_sᴛ1, nint>>(out var Ꮡvf);

    vf = [GoFunc("main.func14")] (main_func_sᴛ1 s) => s.W;
    var pv = Ꮡvf;
    fmt.Println(pv.ValueSlot(new main_func_sᴛ1(9)));
    fmt.Println(reflect.TypeOf(h), reflect.TypeOf(h).Elem(), AreEqual(reflect.TypeOf(sm).Elem(), reflect.TypeOf((sm[0]).OrTypedNilFunc())), reflect.TypeOf(t).Elem());
    var conv = (lib.Hooks)((slice<Func<FuncTypeInDefinedType.lib_package.Hooksᴛ1, @string>>)h);
    fmt.Println(len(conv));
    var gn = new lib.Gen<nint>(new Func<nint, FuncTypeInDefinedType.lib_package.Genᴛ1, nint>[]{[GoFunc("main.func15")] (nint i, FuncTypeInDefinedType.lib_package.Genᴛ1 s) => i + s.N}.slice());
    fmt.Println(gn[0](1, new FuncTypeInDefinedType.lib_package.Genᴛ1(2)));
}

} // end main_package

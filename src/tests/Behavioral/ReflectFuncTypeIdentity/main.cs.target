global using Hash = System.Func<go.array<byte>, go.array<nint>>;
global using Watch = System.Func<go./*<-*/channel<nint>, go.array<nint>, go.channel/*<-*/<go.@string>>;
global using Nest = System.Func<System.Func<go.channel/*<-*/<nint>, go.array<nint>>, (System.Action<go./*<-*/channel<nint>>, go.error)>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸreflectꓸType = variadic<reflect_package.Type>;

partial class main_package {

internal static /*[2]*/ array<nint> /*r*/ hash(/*[4]*/ array<byte> _) {
    array<nint> r = new(2);

    return r;
}

internal static channel/*<-*/<@string> watch(/*<-*/channel<nint> c, /*[3]*/ array<nint> n) {
    n = n.Clone();

    return new channel<@string>(cap(c) + n[2]).AsSendOnly();
}

internal static (/*func(<-)*/ Action</*<-*/channel<nint>>, error) nest(/*func(->)([2])*/ Func<channel/*<-*/<nint>, array<nint>> _) { return (default, default); }

partial struct Module {
    internal nint n;
}

internal static /*[2]*/ array<nint> Hash⁔(/*this*/ ref Module m, /*[4]*/ array<byte> k) {
    k = k.Clone();

    return array<nint>([(nint)k[3], m.n]);
}

internal static channel/*<-*/<@string> Watch⁔(/*this*/ Module m, /*<-*/channel<nint> c, /*[3]*/ array<nint> n) {
    n = n.Clone();

    return new channel<@string>(m.n).AsSendOnly();
}

internal static (/*func(<-)*/ Action</*<-*/channel<nint>> r, error e) Nest⁔(/*this*/ ref Module m, /*func(->)([2])*/ Func<channel/*<-*/<nint>, array<nint>> _) {
    Action</*<-*/channel<nint>> r = default;
    error e = default;

    return (r, e);
}

internal static /*func([4])([2])*/ Hash Hasher⁔(/*this*/ ж<Module> Ꮡm) { return Ꮡm.Hash; }
internal static partial @string Use⁔(/*this*/ ref Module m, /*func([4])([2])*/ Hash h, /*func(<-,[3])(->)*/ Watch w) {
    return fmt.Sprint(h(new array<byte>(4){[3] = 9}), cap(w(default, new nint[]{}.array(3))));
}

partial struct App {
    /*embed*/ public ж<Module> Module;
}

partial interface Watcher {
    channel/*<-*/<@string> Watch(/*<-*/channel<nint> _Δp0, [GoArrayDims(3)] array<nint> _Δp1);
}

partial struct Fields {
    [GoSigDims("func([4])([2])")]
    public Hash H;
    [GoSigDims("func(<-,[3])(->)")]
    public Watch W, V;
    [GoSigDims("func(func(->)([2]))(func(<-),)")]
    public Nest N;
    [GoSigDims("func([4])([2])")]
    public slice<Hash> Hs;
    [GoSigDims("func(<-,[3])(->)")]
    public map<@string, Watch> Ws;
    [GoSigDims("func([4])([2])")]
    public ж<Hash> P;
    [GoSigDims("func(func(->)([2]))(func(<-),)")]
    public channel<Nest> C;
}

partial struct Pair<T> {
    public T A, B;
}

internal static void places(@string name, reflect.Type @base, params ꓸꓸꓸreflectꓸType othersʗp) {
    var others = othersʗp.sslice();

    fmt.Println(name, @base);
    foreach (var (i, t) in range(others)) {
        if (!AreEqual(t, @base)) {
            fmt.Println("  place", i, "is another type:", t);
        }
    }
}

internal static (/*func(func(->)([2]))(func(<-),)*/ map<@string, slice<Nest>>, error) chain(/*func([4])([2])*/ slice<Hash> hs, /*func(<-,[3])(->)*/ ж<Watch> p, /*func([4])([2])*/ channel<Hash> c) { return (default, default); }
internal static /*func(<-,[3])(->)*/ slice<Watch> Chain⁔(/*this*/ ref Module _, /*func([4])([2])*/ slice<Hash> hs, /*func(<-,[3])(->)*/ map<@string, ж<Watch>> m) { return default; }

internal static nint two(/*[2]*/ array<nint> a) {
    a = a.Clone();

    return 200 + a[0];
}

internal static nint three(/*[3]*/ array<nint> a) {
    a = a.Clone();

    return 300 + a[0];
}

internal partial struct structs_i /*dyn*/ {
    [GoSigDims("func([2])")]
    public Func<array<nint>, nint> F;
}

internal partial struct structs_iᴛ1 /*dyn*/ {
    [GoSigDims("func([3])")]
    public Func<array<nint>, nint> F;
}

internal static void structs() {
    var (written2, written3) = (reflect.TypeOf(new structs_i()), reflect.TypeOf(new structs_iᴛ1()));
    foreach (var (_, f) in range(slice<any>([two, three]))) {
        var t = reflect.TypeOf(f);
        var made = reflect.StructOf([new(Name: "F", Type: t)]);
        var v = reflect.New(made).Elem();
        v.Field(0).Set(reflect.ValueOf(f));
        var xΔ1 = v.Field(0).Interface();
        var (_, is2) = xΔ1._ᶠ<Func<array<nint>, nint>>(ᐧ, "func([2])");
        var (_, is3) = xΔ1._ᶠ<Func<array<nint>, nint>>(ᐧ, "func([3])");
        var (_, struct2) = v.Interface()._<structs_i>(ᐧ);
        fmt.Println(made, AreEqual(made, written2), AreEqual(made, written3), AreEqual(made.Field(0).Type, t), AreEqual(reflect.TypeOf(xΔ1), t), reflect.TypeOf(f), is2, is3, struct2);
        fmt.Println(v.Field(0).Call(slice<reflect.Value>([reflect.Zero(t.In(0))]))[0]);
    }
    var x = (any)three;
    fmt.Println(x._ᶠ<Func<array<nint>, nint>>("func([3])")(array<nint>(3, [1])));
}

internal static partial reflect.Type @in(any f, nint i) { return reflect.TypeOf(f).In(i); }
internal static partial reflect.Type @out(any f, nint i) { return reflect.TypeOf(f).Out(i); }

internal static void main() {
    var m = Ꮡ(new Module(7));
    var app = new App(m);
    Watcher w = new ModuleжWatcher(m);
    ref var h = ref heap<Hash>(out var Ꮡh);
    Nest n = default;
    ref var s = ref heap<Fields>(new Fields(H: hash, Hs: [default, hash], Ws: new map<@string, Watch>{["a"] = default}, P: Ꮡh, C: new channel<Nest>(1)), out var Ꮡs);
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(Ꮡs).Elem(), out var Ꮡv);
    var vʗ1 = v;
    [GoFunc("main.func1")] reflect.Type field(nint i) => vʗ1.Type().Field(i).Type;
    var rm = reflect.ValueOf(m.OrTypedNil());

    var recvʗ1 = app.Module;

    places("Hash", reflect.TypeOf(hash), reflect.TypeOf([GoFunc("main.func2")] [return: GoSigDims("func()([2])")] array<nint> ([GoArrayDims(4)] array<byte> _Δp0) => {
        array<nint> r = new(2);
        return r;
    }), reflect.TypeOf(((Func<array<byte>, array<nint>>)(m.Hash)).OrTypedNilFunc("func([4])([2])")), reflect.TypeOf(((Func<array<byte>, array<nint>>)(recvʗ1.Hash)).OrTypedNilFunc("func([4])([2])")),
        rm.MethodByName("Hash").Type(), reflect.TypeOf((h).OrTypedNilFunc("func([4])([2])")), reflect.TypeOf((((Hash)default)).OrTypedNilFunc("func([4])([2])")), reflect.TypeOf(ж<Hash>.NilBoxOfFunc("func([4])([2])")).Elem(),
        reflect.TypeOf(ж<Hash>.NilBoxOfFunc("func([4])([2])")).Elem(), reflect.TypeOf(Ꮡh.OrTypedNil("func([4])([2])")).Elem(), reflect.TypeOf(@new<Hash>().OrTypedNil("func([4])([2])")).Elem(), field(0), v.Field(0).Type(),
        reflect.TypeOf(v.Field(0).Interface()), v.Field(0).Addr().Type().Elem(), @in(((Func<Hash, Watch, @string>)(m.Use)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))"), 0), @out(((Func<Hash>)(m.Hasher)).OrTypedNilFunc("func()(func([4])([2]))"), 0), @out(((Func<ж<Module>, Hash>)(main_package.Hasher⁔)), 0),
        rm.MethodByName("Hasher").Call(default)[0].Type(), reflect.TypeOf((m.Hasher()).OrTypedNilFunc("func([4])([2])")), field(4).Elem(), v.Field(4).Index(0).Type(),
        reflect.TypeOf(s.Hs.OrTypedNil("func([4])([2])")).Elem(), reflect.TypeOf((slice<Hash>([])).OrTypedNil("func([4])([2])")).Elem(), reflect.TypeOf((slice<Hash>(default)).OrTypedNil("func([4])([2])")).Elem(), field(6).Elem(), v.Field(6).Elem().Type(),
        @in([GoFunc("main.func3")] ([GoSigDims("func([4])([2])")] map<@string, slice<Hash>> _Δp0) => {
        }, 0).Elem().Elem(), reflect.Zero(reflect.TypeOf((h).OrTypedNilFunc("func([4])([2])"))).Type(),
        reflect.New(reflect.TypeOf((h).OrTypedNilFunc("func([4])([2])"))).Elem().Type(), reflect.TypeOf(reflect.New(reflect.TypeOf((h).OrTypedNilFunc("func([4])([2])"))).Interface()).Elem(),
        reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(new byte[]{}.array(4))]), slice<reflect.Type>([reflect.TypeOf(new nint[]{}.array(2))]), false));
    var evalᴛ1 = reflect.TypeOf(watch);
    var evalᴛ2 = reflect.TypeOf([GoFunc("main.func4")] [return: GoSigDims("func(<-,)(->)")] channel/*<-*/<@string> (/*<-*/channel<nint> _Δp0, [GoArrayDims(3)] array<nint> _Δp1) => default);
    var recvʗ2 = ~m;
    var evalᴛ3 = reflect.TypeOf(((Func</*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)((/*<-*/channel<nint> p1, array<nint> p2) => recvʗ2.Watch(p1, p2))).OrTypedNilFunc("func(<-,[3])(->)"));
        var recvʗ3 = app.Module.Value;
    places("Watch", evalᴛ1, evalᴛ2, evalᴛ3,
        reflect.TypeOf(((Func</*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)((/*<-*/channel<nint> p1, array<nint> p2) => recvʗ3.Watch(p1, p2))).OrTypedNilFunc("func(<-,[3])(->)")), reflect.TypeOf(((Func</*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)(w.Watch)).OrTypedNilFunc("func(<-,[3])(->)")), rm.MethodByName("Watch").Type(), reflect.TypeOf((((Watch)default)).OrTypedNilFunc("func(<-,[3])(->)")), reflect.TypeOf(ж<Watch>.NilBoxOfFunc("func(<-,[3])(->)")).Elem(),
        reflect.TypeOf(ж<Watch>.NilBoxOfFunc("func(<-,[3])(->)")).Elem(), field(1), field(2), v.Field(2).Type(), @in(((Func<Hash, Watch, @string>)(m.Use)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))"), 1), field(5).Elem(), reflect.TypeOf(s.Ws.OrTypedNil("func(<-,[3])(->)")).Elem(),
        v.Field(5).MapIndex(reflect.ValueOf("a")).Type(), reflect.TypeOf(v.Field(5).Interface()).Elem(), reflect.MakeSlice(reflect.SliceOf(field(1)), 1, 1).Index(0).Type(),
        reflect.MapOf(reflect.TypeOf(""), field(1)).Elem(), reflect.PointerTo(field(1)).Elem(), reflect.TypeOf((slice<ж<Watch>>([])).OrTypedNil("func(<-,[3])(->)")).Elem().Elem());
    places("Nest", reflect.TypeOf(nest), reflect.TypeOf([GoFunc("main.func5")] [return: GoSigDims("func()(func(<-),)")] (Action</*<-*/channel<nint>> r, error e) ([GoSigDims("func(->)([2])")] Func<channel/*<-*/<nint>, array<nint>> _Δp0) => {
        Action</*<-*/channel<nint>> r = default;
        error e = default;
        return (r, e);
    }), reflect.TypeOf(((Func<Func<channel/*<-*/<nint>, array<nint>>, (Action</*<-*/channel<nint>>, error)>)(m.Nest)).OrTypedNilFunc("func(func(->)([2]))(func(<-),)")),
        reflect.TypeOf((n).OrTypedNilFunc("func(func(->)([2]))(func(<-),)")), reflect.TypeOf(ж<Nest>.NilBoxOfFunc("func(func(->)([2]))(func(<-),)")).Elem(), field(3), field(7).Elem(), reflect.TypeOf(s.C.OrTypedNil("func(func(->)([2]))(func(<-),)")).Elem(), reflect.ChanOf(reflect.BothDir, field(3)).Elem());
    places("func(chan<- int) [2]int", @in(nest, 0), @in(((Func<Func<channel/*<-*/<nint>, array<nint>>, (Action</*<-*/channel<nint>>, error)>)(m.Nest)).OrTypedNilFunc("func(func(->)([2]))(func(<-),)"), 0), reflect.TypeOf([GoFunc("main.func6")] [return: GoSigDims("func(->)([2])")] array<nint> (channel/*<-*/<nint> _Δp0) => {
        array<nint> r = new(2);
        return r;
    }), field(7).Elem().In(0));
    places("func(<-chan int)", @out(nest, 0), @out(((Func<Func<channel/*<-*/<nint>, array<nint>>, (Action</*<-*/channel<nint>>, error)>)(m.Nest)).OrTypedNilFunc("func(func(->)([2]))(func(<-),)"), 0), reflect.TypeOf([GoFunc("main.func7")] [return: GoSigDims("func(<-)")] (/*<-*/channel<nint> _Δp0) => {
    }), reflect.TypeOf((n).OrTypedNilFunc("func(func(->)([2]))(func(<-),)")).Out(0));

    fmt.Println(reflect.TypeOf(s.Hs.OrTypedNil("func([4])([2])")), reflect.TypeOf(s.Ws.OrTypedNil("func(<-,[3])(->)")), reflect.TypeOf(Ꮡh.OrTypedNil("func([4])([2])")), reflect.TypeOf(s.C.OrTypedNil("func(func(->)([2]))(func(<-),)")));

    fmt.Println(AreEqual(reflect.TypeOf(hash), reflect.TypeOf([GoFunc("main.func8")] [return: GoSigDims("func()([3])")] array<nint> ([GoArrayDims(4)] array<byte> _Δp0) => {
        array<nint> r = new(3);
        return r;
    })), AreEqual(reflect.TypeOf([GoFunc("main.func9")] (channel<nint> _Δp0) => {
    }), @out(nest, 0)));
    fmt.Println(reflect.TypeOf(((Func<ж<App>, /*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)([GoWrapper("(*App).Watch")] (p0, p1, p2) => builtin.wrapperRecv(p0).Watch(p1, p2)))), reflect.TypeOf(((Func<Watcher, /*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)(((Func<Watcher, /*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)([GoWrapper("Watcher.Watch")] (p0, p1, p2) => builtin.wrapperRecv(p0).Watch(p1, p2))))).OrTypedNilFunc("func(,<-,[3])(->)")), reflect.TypeOf(m.OrTypedNil()).Method(2).Type);

    var made = new map<reflect.Type, reflect.Value>{};
    var mʗ1 = m;


    foreach (var (_, f) in range(new any[]{((Func<Hash>)(m.Hasher)).OrTypedNilFunc("func()(func([4])([2]))"), [GoFunc("main.func10")] [return: GoSigDims("func()(func(<-,[3])(->))")] Watch () => {
        var recvʗ4 = ~mʗ1;
        return (/*<-*/channel<nint> p1, array<nint> p2) => recvʗ4.Watch(p1, p2);
    }, [GoFunc("main.func11")] [return: GoSigDims("func()(func(<-,[3])(->))")] slice<Watch> () => slice<Watch>([watch]), [GoFunc("main.func12")] [return: GoSigDims("func()(<-)")] /*<-*/channel<nint> () => new channel<nint>(3).AsRecvOnly()}.slice())) {
        foreach (var (_, r) in range(reflect.ValueOf(f).Call(default))) {
            made[r.Type()] = r;
        }
    }
    var madeʗ1 = made;
    [GoFunc("main.func13")] void call(any f) {
        slice<reflect.Value> args = default;
        foreach (var i in range(reflect.TypeOf(f).NumIn())) {
            var (a, ok) = madeʗ1[@in(f, i), ꟷ];
            if (!ok) {
                fmt.Println("no", @in(f, i));
                return;
            }
            args = append(args, a);
        }
        foreach (var (_, r) in range(reflect.ValueOf(f).Call(args))) {
            fmt.Println(r);
        }
    }
    call(((Func<Hash, Watch, @string>)(m.Use)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))"));
    call([GoFunc("main.func14")] [return: GoSigDims("func(,<-,)")] @string ([GoSigDims("func([4])([2])")] Hash hΔ1, /*<-*/channel<nint> c, [GoSigDims("func(<-,[3])(->)")] slice<Watch> ws) => fmt.Sprint(hΔ1(new array<byte>(4){[3] = 5}), cap(ws[0](c, new array<nint>(3){[2] = 4}))));
    call([GoFunc("main.func15")] ([GoSigDims("func([5])([2])")] Func<array<byte>, array<nint>> _Δp0) => {
    });
    call([GoFunc("main.func16")] ([GoSigDims("func(,[3])(->)")] Func<channel<nint>, array<nint>, channel/*<-*/<@string>> _Δp0) => {
    });

    foreach (var (_, x) in range(new any[]{(h).OrTypedNilFunc("func([4])([2])"), ((Func<array<byte>, array<nint>>)(m.Hash)).OrTypedNilFunc("func([4])([2])"), (((Watch)default)).OrTypedNilFunc("func(<-,[3])(->)"), [GoFunc("main.func17")] [return: GoSigDims("func(->)")] (channel/*<-*/<nint> _Δp0) => {
    }, ((Action</*<-*/channel<nint>>)(default)).OrTypedNilFunc("func(<-)")}.slice())) {
        switch (x.type()) {
        case {} Δf when Δf._ᶠ<Func<array<byte>, array<nint>>>(out var f, "func([5])([2])"): {
            fmt.Println("wrong length", f == nil);
            break;
        }
        case {} Δf when Δf._ᶠ<Hash>(out var f, "func([4])([2])"): {
            fmt.Println("Hash", f == nil);
            break;
        }
        case {} Δf when Δf._ᶠ<Action</*<-*/channel<nint>>>(out var f, "func(<-)"): {
            fmt.Println("receive", f == nil);
            break;
        }
        case {} Δf when Δf._ᶠ<Action<channel/*<-*/<nint>>>(out var f, "func(->)"): {
            fmt.Println("send", f == nil);
            break;
        }
        case {} Δf when Δf._ᶠ<Watch>(out var f, "func(<-,[3])(->)"): {
            fmt.Println("Watch", f == nil);
            break;
        }}
    }
    var mʗ2 = m;
    func([GoFunc("main.func18")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func18.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        var recvʗ5 = ~mʗ2;
        _ = ((any)(((Func</*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)((/*<-*/channel<nint> p1, array<nint> p2) => recvʗ5.Watch(p1, p2))).OrTypedNilFunc("func(<-,[3])(->)")))._ᶠ<Func<channel/*<-*/<nint>, array<nint>, channel/*<-*/<@string>>>("func(->,[3])(->)");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    structs();

    places("[]Hash", reflect.TypeOf((slice<Hash>([])).OrTypedNil("func([4])([2])")), @in(chain, 0), @in(((Func<slice<Hash>, map<@string, ж<Watch>>, slice<Watch>>)(m.Chain)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))(func(<-,[3])(->))"), 0), @in(((Func<ж<Module>, slice<Hash>, map<@string, ж<Watch>>, slice<Watch>>)(mainᴛModule.Chain)), 1), rm.MethodByName("Chain").Type().In(0));
    places("others", @in(chain, 1).Elem(), reflect.TypeOf(watch), @in(((Func<slice<Hash>, map<@string, ж<Watch>>, slice<Watch>>)(m.Chain)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))(func(<-,[3])(->))"), 1).Elem().Elem(), @out(((Func<slice<Hash>, map<@string, ж<Watch>>, slice<Watch>>)(m.Chain)).OrTypedNilFunc("func(func([4])([2]),func(<-,[3])(->))(func(<-,[3])(->))"), 0).Elem());
    fmt.Println(reflect.TypeOf(chain), AreEqual(@out(chain, 0).Elem().Elem(), reflect.TypeOf(nest)), AreEqual(@in(chain, 2).Elem(), reflect.TypeOf(hash)));

    [GoFunc("main.func19")] void set(any target, any value) {
        reflect.ValueOf(target).Elem().Set(reflect.ValueOf(value));
    }
    set(Ꮡh.OrTypedNil("func([4])([2])"), ((Func<array<byte>, array<nint>>)(m.Hash)).OrTypedNilFunc("func([4])([2])"));
    set(Ꮡs.ᏑV.OrTypedNil("func(<-,[3])(->)"), ((Func</*<-*/channel<nint>, array<nint>, channel/*<-*/<@string>>)(w.Watch)).OrTypedNilFunc("func(<-,[3])(->)"));
    fmt.Println(h(new array<byte>(4){[3] = 1}), cap(s.V(default, new nint[]{}.array(3))), reflect.TypeOf(new Pair<Hash>()).Field(1).Type.NumOut());
    fmt.Printf("%T %T %T\n"u8, (s.V).OrTypedNilFunc("func(<-,[3])(->)"), s.Ws.OrTypedNil("func(<-,[3])(->)"), new Pair<nint>());
}

} // end main_package

namespace go.SealedInterfaceHiddenField;

using fmt = fmt_package;
using lib = go.SealedInterfaceHiddenField.places.lib_package;
using go.SealedInterfaceHiddenField.places;
using ꓸꓸꓸlibꓸI = variadic<go.SealedInterfaceHiddenField.places.lib_package.I>;

partial class places_package {

partial struct U {
    /*embed*/ public go.SealedInterfaceHiddenField.places.lib_package.Wrap Wrap;
}

// Go method set entry for the promoted 'Wrap.Name()'
internal static @string Name⁔(/*this*/ U recvᴛ) => recvᴛ.Wrap.Name();

internal static @string m⁔(/*this*/ U _) { return "main.m"; }

partial struct X {
    /*embed*/ public go.SealedInterfaceHiddenField.places.lib_package.Wrap Wrap;
}

// Go method set entry for the promoted 'Wrap.Name()'
internal static @string Name⁔(/*this*/ X recvᴛ) => recvᴛ.Wrap.Name();
partial struct G {
    /*embed*/ public go.SealedInterfaceHiddenField.places.lib_package.Of<nint> Of;
}
partial struct W /*global::go.SealedInterfaceHiddenField.places.lib_package.Deep*/;

// Go method set entry for 'W.Name()', which Deep promotes from an embedded field; W is defined over it.
internal static @string Name⁔(/*this*/ W recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<W, lib.Deep>(ref recvᴛ).Name();

// Go method set entry for 'W.m()', which Deep promotes from an embedded field; W is defined over it.
internal static @string m⁔(/*this*/ W recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<W, lib.Deep>(ref recvᴛ).m();
partial struct H {
    public lib.I I;
}

internal static U n() { return new U(lib.NewWrap()); }
internal static lib.I ret() { return n(); }
internal static (U, error) two() { return (n(), default); }
internal static (U, U) pair() { return (n(), n()); }

internal static (lib.I, error) pass() {
    var (ᴛ1, ᴛ2) = two();
    return (ᴛ1, ᴛ2);
}

internal static @string take(lib.I a, lib.I b) { return lib.CallM(a) + lib.CallM(b); }
internal static partial @string /*r*/ many(params ꓸꓸꓸlibꓸI @isʗp) {
    @string r = default;
    var @is = @isʗp.sslice();

    foreach (var (_, i) in range(@is)) {
        r += lib.CallM(i) + i.Name() + " "u8;
    }
    return r;
}

partial interface J :
    lib.I
{
    new @string m();
}

public static partial void Run() {
    ref var u = ref heap<U>(n(), out var Ꮡu);
    fmt.Println(lib.CallM(u), lib.CallM(new UжI(Ꮡu)));
    lib.I i = u;
    fmt.Println(many(i, ret(), new H(I: u).I, (lib.I)u));
    i = new UжI(Ꮡu);
    fmt.Println(many(i, u, new UжI(Ꮡu)), many(slice<lib.I>([u, u]).ꓸꓸꓸ), many(new map<@string, lib.I>{["a"] = u}["a"]));
    var c = new channel<lib.I>(1);
    c.ᐸꟷ(u);
    fmt.Println(many(ᐸꟷ(c)), AreEqual(i, ((lib.I)u)), AreEqual(i, Ꮡu));
    [GoFunc("Run.func1")] lib.I f() => Ꮡu.Value;
    i = f();
    fmt.Println(AreEqual(i, u), AreEqual(i, new U()), many(i));
    var (ᴛ3, ᴛ4) = two();
    (i, var err) = (ᴛ3, ᴛ4);
    fmt.Println(many(i), err);

    var (jᴛ1, kᴛ1) = pair();
    lib.I j = jᴛ1;
    lib.I k = kᴛ1;
    var evalᴛ1 = many(j, k);
    var (ᴛ5, ᴛ6) = pair();
    fmt.Println(evalᴛ1, take(ᴛ5, ᴛ6));
    (i, err) = pass();
    fmt.Println(many(i), err);
    switch (i) {
    case var ᴛ when AreEqual(ᴛ, u): {
        fmt.Println("case");
        break;
    }}

    switch (u) {
    case var ᴛ when AreEqual(ᴛ, i): {
        fmt.Println("tag");
        break;
    }}

    var m = new map<lib.I, nint>{[u] = 1, [new UжI(Ꮡu)] = 2};
    fmt.Println(m[u], m[new UжI(Ꮡu)], len(m));
    delete(m, u);
    fmt.Println(len(m));
    var s = append(slice<lib.I>(default), (lib.I)(u));
    foreach (var (_, vᴛ1) in range(slice<U>([u]))) {
        i = vᴛ1;

    }
    fmt.Println(many(s.ꓸꓸꓸ), many(i), lib.F(u), lib.F<U>(u), lib.F<UжIᴾ>(Ꮡu));
    fmt.Println(many(new X(lib.NewWrap()), lib.NewWrap(), new XжI(Ꮡ(new X(lib.NewWrap())))));
    lib.Valuer<nint> v = new G(new lib.Of<nint>(V: 5));
    var (_, ok) = v._<lib.Counter>(ᐧ);
    fmt.Println(v != nil, ok);
    v = new lib_OfᴠValuer<nint>(new lib.Of<nint>(V: 6));
    fmt.Println(AreEqual(v, ((lib.Valuer<nint>)new lib_OfᴠValuer<nint>(new lib.Of<nint>(V: 6)))));
    var (g, o) = (Ꮡ(new G()), Ꮡ(new lib.Of<nint>()));
    lib.Put<nint, GжPutterᴾ>(g, 1);
    lib.Put<nint, OfжPutterᴾ<nint>>(o, 2);
    fmt.Println(g.V, o.V);
    fmt.Println(lib.PutZero<nint, ж<G>, lib.PutterΔshapeDyn<ж<G>, nint>>(g, 3), lib.PutZero<nint, ж<lib.Of<nint>>, lib.PutterΔshapeDyn<ж<lib.Of<nint>>, nint>>(o, 4), g.V, o.V);
    new lib.KeptPut<nint, ж<G>, lib.PutterΔshapeDyn<ж<G>, nint>>(V: g).Do(5);
    new lib.KeptPut<nint, ж<lib.Of<nint>>, lib.PutterΔshapeDyn<ж<lib.Of<nint>>, nint>>(V: o).Do(6);
    fmt.Println(g.V, o.V);
    lib.I w = new W(new lib.Deep());
    fmt.Println(w != nil);
    var wʗ1 = w;
    func([GoFunc("Run.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func2.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        fmt.Println(lib.CallM(wʗ1));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("Run.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func3.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        fmt.Println(lib.CallM(new U()));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    J jj = u;
    fmt.Println(jj.Name(), lib.CallM(jj), jj.m(), u.m());
}

} // end places_package

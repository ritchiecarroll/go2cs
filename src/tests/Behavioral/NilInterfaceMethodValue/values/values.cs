namespace go.NilInterfaceMethodValue;

using fmt = fmt_package;
using lib = go.NilInterfaceMethodValue.lib_package;
using go.NilInterfaceMethodValue;
using ꓸꓸꓸstring = variadic<@string>;

partial class values_package {

partial struct S {
    /*embed*/ public go.NilInterfaceMethodValue.lib_package.Speaker Speaker;
}
partial struct D {
    /*embed*/ public S S;
}
partial struct PD {
    /*embed*/ public ж<D> D;
}
partial struct Def /*S*/;

// Go method set entry for 'Def.Speak()', which S promotes from an embedded field; Def is defined over it.
internal static @string Speak⁔(/*this*/ Def recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Def, S>(ref recvᴛ).Speaker.Speak();
partial struct ODef {
    /*embed*/ public Def Def;
}
partial struct DH /*global::go.NilInterfaceMethodValue.lib_package.Hid*/;

// Go method set entry for 'DH.Speak()', which Hid promotes from an embedded field; DH is defined over it.
internal static @string Speak⁔(/*this*/ DH recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DH, lib.Hid>(ref recvᴛ).Speak();

// Go method set entry for 'DH.With()', which Hid promotes from an embedded field; DH is defined over it.
internal static @string With⁔(/*this*/ DH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => global::System.Runtime.CompilerServices.Unsafe.As<DH, lib.Hid>(ref recvᴛ).With(n, sʗp);
partial struct DHE {
    /*embed*/ public DH DH;
}

// Go method set entry for the promoted 'DH.Speak()'
internal static @string Speak⁔(/*this*/ DHE recvᴛ) => recvᴛ.DH.Speak();

// Go method set entry for the promoted 'DH.With()'
internal static @string With⁔(/*this*/ DHE recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => recvᴛ.DH.With(n, sʗp);
partial struct DG /*global::go.NilInterfaceMethodValue.lib_package.Gen<nint>*/;

// Go method set entry for 'DG.Speak()', which Gen promotes from an embedded field; DG is defined over it.
internal static @string Speak⁔(/*this*/ DG recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DG, lib.Gen<nint>>(ref recvᴛ).Speak();

// Go method set entry for 'DG.With()', which Gen promotes from an embedded field; DG is defined over it.
internal static @string With⁔(/*this*/ DG recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => global::System.Runtime.CompilerServices.Unsafe.As<DG, lib.Gen<nint>>(ref recvᴛ).With(n, sʗp);
partial struct DGE {
    /*embed*/ public DG DG;
}

// Go method set entry for the promoted 'DG.Speak()'
internal static @string Speak⁔(/*this*/ DGE recvᴛ) => recvᴛ.DG.Speak();

// Go method set entry for the promoted 'DG.With()'
internal static @string With⁔(/*this*/ DGE recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => recvᴛ.DG.With(n, sʗp);
partial struct OH {
    /*embed*/ public go.NilInterfaceMethodValue.lib_package.Hid Hid;
    internal nint n;
}

// Go method set entry for the promoted 'Hid.Speak()'
internal static @string Speak⁔(/*this*/ OH recvᴛ) => recvᴛ.Hid.Speak();

// Go method set entry for the promoted 'Hid.With()'
internal static @string With⁔(/*this*/ OH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => recvᴛ.Hid.With(n, sʗp);
partial struct OT {
    /*embed*/ public ж<go.NilInterfaceMethodValue.lib_package.Two> Two;
}

// Go method set entry for the promoted 'Two.Value.Speak()'
internal static @string Speak⁔(/*this*/ OT recvᴛ) => recvᴛ.Two.Value.Speak();

// Go method set entry for the promoted 'Two.Value.With()'
internal static @string With⁔(/*this*/ OT recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => recvᴛ.Two.Value.With(n, sʗp);
partial struct G<T> {
    /*embed*/ public S S;
    internal slice<T> v;
}
partial interface tie {
    @string Speak();
}
partial struct Own {
    /*embed*/ internal tie tie;
}

internal static void Set⁔(/*this*/ ref Own o, @string s) { o.tie = new lib_Sayᴠtie(new lib.Say(S: s)); }

internal static partial void @try(@string name, Func<Func<@string>> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, r);
        }
    }, ref ᒐ);
    var g = f();
    fmt.Print(name, " bound, ");
    fmt.Println(g());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void Run() {
    ref var a = ref heap<lib.Say>(new lib.Say(S: "a"), out var Ꮡa);
    @try("Pub", [GoFunc("Run.func1")] () => new lib.Pub().Speaker.Speak);
    var aʗ1 = a;
    @try("Pub a", [GoFunc("Run.func2")] () => {
        var p = new lib.Pub(Speaker: aʗ1.ΔClone());
        var fΔ1 = p.Speaker.Speak;
        p.Speaker = default;
        return fΔ1;
    });
    @try("Hid", [GoFunc("Run.func3")] () => builtin.nonnilEmbed(new lib.Hid(), "hidden").Speak);
    @try("Hid a", [GoFunc("Run.func4")] () => {
        var hΔ1 = lib.NewHid("a");
        var fΔ2 = builtin.nonnilEmbed(hΔ1, "hidden").Speak;
        hΔ1.Set("b");
        return fΔ2;
    });
    @try("*Hid", [GoFunc("Run.func5")] () => builtin.nonnilEmbed((Ꮡ(new lib.Hid())).Value, "hidden").Speak);
    @try("*Hid nil", [GoFunc("Run.func6")] () => {
        ж<lib.Hid> hΔ2 = default;
        return builtin.nonnilEmbed(hΔ2.Value, "hidden").Speak;
    });
    @try("*Hid a", [GoFunc("Run.func7")] () => {
        ref var hΔ3 = ref heap<lib.Hid>(lib.NewHid("a"), out var ᏑhΔ3);
        var p = ᏑhΔ3;
        var fΔ3 = builtin.nonnilEmbed(p.Value, "hidden").Speak;
        hΔ3.Set("b");
        return fΔ3;
    });
    @try("Deep", [GoFunc("Run.func8")] () => {
        lib.Deep d = new(nil);
        return builtin.nonnilEmbed(d.Hid, "hidden").Speak;
    });
    @try("Deep a", [GoFunc("Run.func9")] () => {
        var d = new lib.Deep(Hid: lib.NewHid("a"));
        var fΔ4 = builtin.nonnilEmbed(d.Hid, "hidden").Speak;
        d.Hid.Set("b");
        return fΔ4;
    });
    @try("*Deep", [GoFunc("Run.func10")] () => {
        var d = Ꮡ(new lib.Deep());
        return builtin.nonnilEmbed(d.Value.Hid, "hidden").Speak;
    });
    @try("Two", [GoFunc("Run.func11")] () => builtin.nonnilEmbed(new lib.Two(), "mid", "hidden").Speak);
    @try("Two a", [GoFunc("Run.func12")] () => {
        var t = lib.NewTwo("a");
        var fΔ5 = builtin.nonnilEmbed(t, "mid", "hidden").Speak;
        t.Set("b");
        return fΔ5;
    });
    @try("PTwo", [GoFunc("Run.func13")] () => builtin.boundEmbed(new lib.PTwo(), "mid", "hidden").Speak);
    @try("PTwo half", [GoFunc("Run.func14")] () => builtin.boundEmbed(lib.Half(), "mid", "hidden").Speak);
    @try("Wrapper", [GoFunc("Run.func15")] () => builtin.nonnilEmbed(new lib.Wrapper(), "inner", "Speaker").Speak);
    @try("Wrapper a", [GoFunc("Run.func16")] () => {
        var w = lib.NewWrapper("a");
        var fΔ6 = builtin.nonnilEmbed(w, "inner", "Speaker").Speak;
        w.Speaker = default;
        return fΔ6;
    });
    @try("*Wrapper", [GoFunc("Run.func17")] () => {
        var w = Ꮡ(new lib.Wrapper());
        return builtin.nonnilEmbed(w.Value, "inner", "Speaker").Speak;
    });
    @try("Gen", [GoFunc("Run.func18")] () => builtin.nonnilEmbed(new lib.Gen<@string>(), "hidden").Speak);
    @try("Gen a", [GoFunc("Run.func19")] () => {
        var g = lib.NewGen("a");
        var fΔ7 = builtin.nonnilEmbed(g, "hidden").Speak;
        g.Set("b");
        return fΔ7;
    });
    @try("S", [GoFunc("Run.func20")] () => new S().Speaker.Speak);
    var aʗ2 = a;
    @try("S a", [GoFunc("Run.func21")] () => {
        var s = new S(aʗ2.ΔClone());
        var fΔ8 = s.Speaker.Speak;
        s.Speaker = new lib.Say(S: "b");
        return fΔ8;
    });
    @try("D", [GoFunc("Run.func22")] () => {
        D d = new(nil);
        return d.S.Speaker.Speak;
    });
    var aʗ3 = a;
    @try("D a", [GoFunc("Run.func23")] () => {
        var d = new D(new S(aʗ3.ΔClone()));
        var fΔ9 = d.S.Speaker.Speak;
        d.Speaker = default;
        return fΔ9;
    });
    @try("PD", [GoFunc("Run.func24")] () => new PD(Ꮡ(new D())).D.Value.S.Speaker.Speak);
    @try("PD nil", [GoFunc("Run.func25")] () => new PD().D.Value.S.Speaker.Speak);
    @try("Def", [GoFunc("Run.func26")] () => new Def(new S()).Speaker.Speak);
    var aʗ4 = a;
    @try("Def a", [GoFunc("Run.func27")] () => {
        var d = new Def(new S(aʗ4.ΔClone()));
        var fΔ10 = d.Speaker.Speak;
        d.Speaker = default;
        return fΔ10;
    });
    @try("ODef", [GoFunc("Run.func28")] () => new ODef().Def.Speaker.Speak);
    var aʗ5 = a;
    @try("ODef a", [GoFunc("Run.func29")] () => new ODef(new Def(new S(aʗ5.ΔClone()))).Def.Speaker.Speak);
    @try("OH", [GoFunc("Run.func30")] () => builtin.nonnilEmbed(new OH().Hid, "hidden").Speak);
    @try("OH a", [GoFunc("Run.func31")] () => {
        var o = new OH(Hid: lib.NewHid("a"));
        var fΔ11 = builtin.nonnilEmbed(o.Hid, "hidden").Speak;
        o.Hid.Set("b");
        return fΔ11;
    });
    @try("OT", [GoFunc("Run.func32")] () => {
        ref var t = ref heap<lib.Two>(new lib.Two(), out var Ꮡt);
        return builtin.nonnilEmbed(new OT(Ꮡt).Two.Value, "mid", "hidden").Speak;
    });
    @try("OT nil", [GoFunc("Run.func33")] () => builtin.nonnilEmbed(new OT().Two.Value, "mid", "hidden").Speak);
    @try("OT a", [GoFunc("Run.func34")] () => {
        ref var t = ref heap<lib.Two>(lib.NewTwo("a"), out var Ꮡt);
        var fΔ12 = builtin.nonnilEmbed(new OT(Ꮡt).Two.Value, "mid", "hidden").Speak;
        Ꮡt.Value.Set("b");
        return fΔ12;
    });
    @try("G", [GoFunc("Run.func35")] () => new G<nint>().S.Speaker.Speak);
    var aʗ6 = a;
    @try("G a", [GoFunc("Run.func36")] () => {
        var g = new G<nint>(S: new S(aʗ6.ΔClone()));
        var fΔ13 = g.S.Speaker.Speak;
        g.Speaker = default;
        return fΔ13;
    });
    @try("Own", [GoFunc("Run.func37")] () => new Own().tie.Speak);
    var aʗ7 = a;
    @try("Own a", [GoFunc("Run.func38")] () => {
        var o = new Own(new lib_Sayᴠtie(aʗ7.ΔClone()));
        var fΔ14 = o.tie.Speak;
        o.Set("b");
        return fΔ14;
    });
    var h = lib.NewHid("w");
    Funcꓸꓸꓸ<nint, @string, @string> f = builtin.nonnilEmbed(h, "hidden").With;
    h.Set("z");
    fmt.Println(f(1, "x", "y"), h.With(2));
    func([GoFunc("Run.func39")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func39.1")] () => {
            fmt.Println(recover() != nil);
        }, ref ᒐ);
        Funcꓸꓸꓸ<nint, @string, @string> k = builtin.nonnilEmbed(new lib.Hid(), "hidden").With;
        _ = k;
        fmt.Println("no");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var fs = slice<Func<@string>>([builtin.nonnilEmbed(h, "hidden").Speak, new D(new S(a.ΔClone())).S.Speaker.Speak, builtin.nonnilEmbed(lib.NewTwo("t"), "mid", "hidden").Speak]);
    foreach (var (_, fΔ15) in range(fs)) {
        fmt.Print(fΔ15(), " ");
    }
    fmt.Println();
}

} // end values_package

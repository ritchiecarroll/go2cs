global using AH = go.NilInterfaceMethodValue.defined_package.DH;

namespace go.NilInterfaceMethodValue;

using fmt = fmt_package;
using lib = go.NilInterfaceMethodValue.lib_package;
using go.NilInterfaceMethodValue;
using ꓸꓸꓸstring = variadic<@string>;

partial class defined_package {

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

partial struct DH2 /*DH*/;
partial struct PDH {
    /*embed*/ public ж<DH> DH;
}

// Go method set entry for the promoted 'DH.Value.Speak()'
internal static @string Speak⁔(/*this*/ PDH recvᴛ) => recvᴛ.DH.Value.Speak();

// Go method set entry for the promoted 'DH.Value.With()'
internal static @string With⁔(/*this*/ PDH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => recvᴛ.DH.Value.With(n, sʗp);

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
    @try("DH", [GoFunc("Run.func1")] () => builtin.nonnilEmbed((lib.Hid)(new DH(new lib.Hid())), "hidden").Speak);
    @try("DH a", [GoFunc("Run.func2")] () => {
        var d = (DH)lib.NewHid("a");
        return builtin.nonnilEmbed((lib.Hid)(d), "hidden").Speak;
    });
    @try("DHE", [GoFunc("Run.func3")] () => builtin.nonnilEmbed((lib.Hid)(new DHE().DH), "hidden").Speak);
    @try("DGE a", [GoFunc("Run.func4")] () => builtin.nonnilEmbed((lib.Gen<nint>)(new DGE((DG)lib.NewGen("a")).DG), "hidden").Speak);
    @try("DGE", [GoFunc("Run.func5")] () => builtin.nonnilEmbed((lib.Gen<nint>)(new DGE().DG), "hidden").Speak);
    @try("DH2 a", [GoFunc("Run.func6")] () => builtin.nonnilEmbed((lib.Hid)((DH)(((DH2)(DH)lib.NewHid("a")))), "hidden").Speak);
    @try("DH2", [GoFunc("Run.func7")] () => builtin.nonnilEmbed((lib.Hid)((DH)(new DH2(new lib.Hid()))), "hidden").Speak);
    @try("PDH", [GoFunc("Run.func8")] () => builtin.nonnilEmbed((lib.Hid)(new PDH(Ꮡ(new DH(new lib.Hid()))).DH.Value), "hidden").Speak);
    @try("PDH nil", [GoFunc("Run.func9")] () => builtin.nonnilEmbed((lib.Hid)(new PDH().DH.Value), "hidden").Speak);
    @try("PDH a", [GoFunc("Run.func10")] () => {
        ref var d = ref heap<DH>((DH)lib.NewHid("a"), out var Ꮡd);
        return builtin.nonnilEmbed((lib.Hid)(new PDH(Ꮡd).DH.Value), "hidden").Speak;
    });
    @try("*DH", [GoFunc("Run.func11")] () => builtin.nonnilEmbed((lib.Hid)((Ꮡ(new DH(new lib.Hid()))).Value), "hidden").Speak);
    @try("*DH a", [GoFunc("Run.func12")] () => {
        ref var d = ref heap<DH>((DH)lib.NewHid("a"), out var Ꮡd);
        var p = Ꮡd;
        var f = builtin.nonnilEmbed((lib.Hid)(p.Value), "hidden").Speak;
        d = new DH(new lib.Hid());
        return f;
    });
    @try("AH a", [GoFunc("Run.func13")] () => builtin.nonnilEmbed((lib.Hid)(((AH)lib.NewHid("a"))), "hidden").Speak);
    @try("DHE a", [GoFunc("Run.func14")] () => {
        var d = new DHE((DH)lib.NewHid("a"));
        var f = builtin.nonnilEmbed((lib.Hid)(d.DH), "hidden").Speak;
        d = new DHE();
        return f;
    });
    @try("DG a", [GoFunc("Run.func15")] () => builtin.nonnilEmbed((lib.Gen<nint>)(((DG)lib.NewGen("a"))), "hidden").Speak);
    Funcꓸꓸꓸ<nint, @string, @string> w = builtin.nonnilEmbed((lib.Hid)(((DH)lib.NewHid("w"))), "hidden").With;
    fmt.Println(w(1, "a", "b"));
}

} // end defined_package

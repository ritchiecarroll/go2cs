namespace go.NilInterfaceMethodValue;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class bind_package {

partial interface Speaker1 {
    @string Speak();
}

partial struct hold {
    internal Func<@string> f;
}

internal static void ignore(Func<@string> f) { }
internal static partial void maybe(Func<@string> f, bool call) {
    if (call) {
        f();
    }
}
internal static Func<@string> give(Speaker1 s) { return s.Speak; }
internal static (Func<@string>, nint) two(Speaker1 s) { return (s.Speak, 1); }
internal static bool isNil(Func<@string> f) { return f == nil; }

internal static nint vari(params variadic<Func<@string>> fsʗp) {
    var fs = fsʗp.sslice();

    return len(fs);
}

[GoLocalName("fn")] internal delegate @string RunUses_fn();

public static void RunUses() {
    Speaker1 s = default;
    var sʗ1 = s;
    @try("argument ignored", [GoFunc("RunUses.func1")] () => {
        ignore(sʗ1.Speak);
    });
    var sʗ2 = s;
    @try("argument maybe", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("RunUses.func2")] () => {
        maybe(sʗ2.Speak, false);
    });
    var sʗ3 = s;
    @try("returned unused", [GoFunc("RunUses.func3")] () => {
        give(sʗ3);
    });
    var sʗ4 = s;
    @try("returned blank", [GoFunc("RunUses.func4")] () => {
        _ = give(sʗ4);
    });
    var sʗ5 = s;
    @try("two results", [GoFunc("RunUses.func5")] () => {
        var (_, n) = two(sʗ5);
        _ = n;
    });
    var sʗ6 = s;
    @try("compared", [GoFunc("RunUses.func6")] () => {
        fmt.Print(isNil(sʗ6.Speak));
    });
    var sʗ7 = s;
    @try("variadic", [GoFunc("RunUses.func7")] () => {
        vari(sʗ7.Speak);
    });
    var sʗ8 = s;
    @try("struct", [GoFunc("RunUses.func8")] () => {
        var h = new hold(sʗ8.Speak);
        _ = h;
    });
    var sʗ9 = s;
    @try("struct pointer", [GoFunc("RunUses.func9")] () => {
        var h = Ꮡ(new hold(sʗ9.Speak));
        _ = h;
    });
    var sʗ10 = s;
    @try("field", [GoFunc("RunUses.func10")] () => {
        hold h = default;
        var sʗ11 = sʗ10;
                h.f = sʗ11.Speak;
        _ = h;
    });
    var sʗ12 = s;
    @try("slice", [GoFunc("RunUses.func11")] () => {
        var h = slice<Func<@string>>([sʗ12.Speak]);
        _ = h;
    });
    var sʗ13 = s;
    @try("slice element", [GoFunc("RunUses.func12")] () => {
        var h = new slice<Func<@string>>(1);
        var sʗ14 = sʗ13;
                h[0] = sʗ14.Speak;
    });
    var sʗ15 = s;
    @try("map", [GoFunc("RunUses.func13")] () => {
        var h = new map<nint, Func<@string>>{[1] = sʗ15.Speak};
        _ = h;
    });
    var sʗ16 = s;
    @try("any", [GoFunc("RunUses.func14")] () => {
        var h = (any)builtin.nonnil(sʗ16).Speak;
        _ = h;
    });
    var sʗ17 = s;
    @try("closure", [GoFunc("RunUses.func15")] () => {
        
        var sʗ18 = sʗ17;
        var f = sʗ18.Speak;
        var fʗ1 = f;
        var h = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("RunUses.func15.1")] () => {
            fʗ1();
        };
        _ = h;
    });
    var sʗ19 = s;
    @try("array", [GoFunc("RunUses.func16")] () => {
        var h = array<Func<@string>>([sʗ19.Speak]);
        _ = h;
    });
    var sʗ20 = s;
    @try("live later", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("RunUses.func17")] () => {
        
        var sʗ21 = sʗ20;
        var f = sʗ21.Speak;
        if (len(fmt.Sprint((nint)1)) > 5) {
            f();
        }
    });
    var sʗ22 = s;
    @try("reassigned", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("RunUses.func18")] () => {
        
        var sʗ23 = sʗ22;
        var f = builtin.nonnil(sʗ23).Speak;
        f = [GoFunc("RunUses.func18.1")] @string () => "";
        f();
    });
    var sʗ24 = s;
    @try("branches", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("RunUses.func19")] () => {
        Func<@string> f = default;
        if (len(fmt.Sprint((nint)1)) == 1) {
            var sʗ25 = sʗ24;
                        f = builtin.nonnil(sʗ25).Speak;
        }
        f = [GoFunc("RunUses.func19.1")] @string () => "x";
        fmt.Print(f());
    });
    var sʗ26 = s;
    @try("compare", [GoFunc("RunUses.func20")] () => {
        fmt.Print(((Func<@string>)(sʗ26.Speak)) == nil);
    });
    var sʗ27 = s;
    @try("conversion", [GoFunc("RunUses.func21")] () => {
        var f = new RunUses_fn(builtin.nonnil(sʗ27).Speak);
        _ = f;
    });
    var sʗ28 = s;
    @try("channel", [GoFunc("RunUses.func22")] () => {
        var c = new channel<Func<@string>>(1);
        c.ᐸꟷ(sʗ28.Speak);
    });
    var sʗ29 = s;
    @try("parens", [GoFunc("RunUses.func23")] () => {
        var f = (builtin.nonnil(sʗ29).Speak);
        _ = f;
    });
    foreach (var _ᴛ1 in range(3)) {
        var sʗ30 = s;
        func([GoFunc("RunUses.func24")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("RunUses.func24.1")] () => {
                recover();
            }, ref ᒐ);
            ignore(sʗ30.Speak);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    }
}

} // end bind_package

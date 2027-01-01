namespace go.NilInterfaceMethodValue;

using fmt = fmt_package;
using lib = go.NilInterfaceMethodValue.lib_package;
using System.Runtime.CompilerServices;
using go.NilInterfaceMethodValue;
using ꓸꓸꓸstring = variadic<@string>;

partial class bind_package {

partial interface Speaker :
    lib.Speaker
{
    (nint, error) With(nint _Δp0, params ꓸꓸꓸstring ʗp);
}
partial struct S {
    /*embed*/ public Speaker Speaker;
}
partial struct Named {
    public Speaker Sp;
}
partial struct D {
    /*embed*/ public S S;
}
partial struct DP {
    /*embed*/ public ж<S> S;
}
partial struct G<T> {
    /*embed*/ public Speaker Speaker;
    internal T v;
}

partial struct M /*map[@string, Speaker]*/;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover();
        var (_, isErr) = r._<error>(ᐧ);
        fmt.Println(name, r != nil, isErr, r);
    }, ref ᒐ);
    f();
    fmt.Print("not at the bind: ");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static Func<@string> keep;
internal static Funcꓸꓸꓸ<nint, @string, (nint, error)> keepW;
internal static Speaker pkg;

internal static Speaker get() { return default; }
internal static void gen<T>(T t)
    where T : Speaker
{
    t = t.ΔCopy();

    var f = builtin.nonnil(t.ΔCopy()).Speak;
    _ = f;
}

internal static void genK<T>(T t)
    where T : Speaker
{
    t = t.ΔCopy();

    keep = t.ΔCopy().Speak;
}

public static void Run() {
    Speaker s = default;
    ref var n = ref heap(new Named(), out var Ꮡn);
    ref var st = ref heap(new S(), out var Ꮡst);
    ref var d = ref heap(new D(), out var Ꮡd);
    ref var g = ref heap(new G<nint>(), out var Ꮡg);

    ref var arr = ref heap<array<Speaker>>(new Speaker[]{}.array(2), out var Ꮡarr);
    var sl = slice<Speaker>([default]);
    var m = new M(new map<@string, Speaker>{});
    var sʗ1 = s;
    @try("var", [GoFunc("Run.func1")] () => {
        
        var sʗ2 = sʗ1;
        var f = builtin.nonnil(sʗ2).Speak;
        _ = f;
    });
    var sʗ3 = s;
    @try("var decl", [GoFunc("Run.func2")] () => {
        Func<@string> f = builtin.nonnil(sʗ3).Speak;
        _ = f;
    });
    var sʗ4 = s;
    @try("var typed", [GoFunc("Run.func3")] () => {
        Func<@string> f = builtin.nonnil(sʗ4).Speak;
        _ = f;
    });
    var sʗ5 = s;
    @try("two", [GoFunc("Run.func4")] () => {
        
        var sʗ6 = sʗ5;
        var f = builtin.nonnil(sʗ6).Speak;
        
        var sʗ7 = sʗ5;
        Funcꓸꓸꓸ<nint, @string, (nint, error)> h = builtin.nonnil(sʗ7).With;
        _ = f;
        _ = h;
    });
    var sʗ8 = s;
    @try("assign", [GoFunc("Run.func5")] () => {
        Func<@string> f = default;
        var sʗ9 = sʗ8;
                f = builtin.nonnil(sʗ9).Speak;
        _ = f;
    });
    var sʗ10 = s;
    @try("variadic", [GoFunc("Run.func6")] () => {
        
        var sʗ11 = sʗ10;
        Funcꓸꓸꓸ<nint, @string, (nint, error)> f = builtin.nonnil(sʗ11).With;
        _ = f;
    });
    var nʗ1 = n;
    @try("field", [GoFunc("Run.func7")] () => {
        
        var nʗ2 = nʗ1;
        var f = builtin.nonnil(nʗ2.Sp).Speak;
        _ = f;
    });
    var arrʗ1 = arr;
    @try("array", [GoFunc("Run.func8")] () => {
        
        var arrʗ2 = arrʗ1;
        var f = builtin.nonnil(arrʗ2[1]).Speak;
        _ = f;
    });
    var slʗ1 = sl;
    @try("slice", [GoFunc("Run.func9")] () => {
        
        var slʗ2 = slʗ1;
        var f = builtin.nonnil(slʗ2[0]).Speak;
        _ = f;
    });
    var mʗ1 = m;
    @try("map", [GoFunc("Run.func10")] () => {
        
        var mʗ2 = mʗ1;
        var f = builtin.nonnil(mʗ2["x"]).Speak;
        _ = f;
    });
    @try("call", [GoFunc("Run.func11")] () => {
        
        var f = builtin.nonnil(get()).Speak;
        _ = f;
    });
    @try("package", [GoFunc("Run.func12")] () => {
        
        var f = builtin.nonnil(pkg).Speak;
        _ = f;
    });
    var sʗ12 = s;
    @try("blank", [GoFunc("Run.func13")] () => {
        
        var sʗ13 = sʗ12;
        _ = (Func<@string>)(builtin.nonnil(sʗ13).Speak);
    });
    @try("named embed", [GoFunc("Run.func14")] () => {
        
        var f = builtin.nonnil(Ꮡst.Value.Speaker).Speak;
        _ = f;
    });
    var sʗ14 = s;
    @try("generic", [GoFunc("Run.func15")] () => {
        gen(sʗ14);
    });
    var sʗ15 = s;
    var slʗ3 = sl;
    @try("branch", [GoFunc("Run.func16")] () => {
        {
            
            var sʗ16 = sʗ15;
            var f = builtin.nonnil(sʗ16).Speak; if (len(slʗ3) == 1) {
                _ = f;
            }
        }
    });
    var sʗ17 = s;
    @try("overwritten", [GoFunc("Run.func17")] () => {
        
        var sʗ18 = sʗ17;
        var f = builtin.nonnil(sʗ18).Speak;
        f = default;
        _ = f;
    });
    var sʗ19 = s;
    @try("closure", [GoFunc("Run.func18")] () => {
        
        var sʗ20 = sʗ19;
        var f = sʗ20.Speak;
        var fʗ1 = f;
        var h = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func18.1")] () => {
            fʗ1();
        };
        _ = h;
    });
    @try("embed", [GoFunc("Run.func19")] () => {
        var f = builtin.nonnil(Ꮡst.Value.Speaker).Speak;
        _ = f;
    });
    @try("embed keep", [GoFunc("Run.func20")] () => {
        keep = Ꮡst.Value.Speaker.Speak;
    });
    @try("embed with", [GoFunc("Run.func21")] () => {
        keepW = Ꮡst.Value.Speaker.With;
    });
    @try("embed blank", [GoFunc("Run.func22")] () => {
        _ = (Func<@string>)(builtin.nonnil(Ꮡst.Value.Speaker).Speak);
    });
    @try("deep", [GoFunc("Run.func23")] () => {
        keep = Ꮡd.Value.S.Speaker.Speak;
    });
    @try("deep unused", [GoFunc("Run.func24")] () => {
        var f = builtin.nonnil(Ꮡd.Value.S.Speaker).Speak;
        _ = f;
    });
    @try("deep pointer nil", [GoFunc("Run.func25")] () => {
        keep = new DP().S.Value.Speaker.Speak;
    });
    @try("deep pointer", [GoFunc("Run.func26")] () => {
        keep = new DP(Ꮡst).S.Value.Speaker.Speak;
    });
    @try("generic embed", [GoFunc("Run.func27")] () => {
        keep = Ꮡg.Value.Speaker.Speak;
    });
    @try("generic pointer", [GoFunc("Run.func28")] () => {
        keep = (Ꮡg).Value.Speaker.Speak;
    });
    @try("pointer", [GoFunc("Run.func29")] () => {
        keep = (Ꮡst).Value.Speaker.Speak;
    });
    @try("pointer deep", [GoFunc("Run.func30")] () => {
        var p = Ꮡd;
        keep = p.Value.S.Speaker.Speak;
    });
    @try("nil pointer", [GoFunc("Run.func31")] () => {
        ж<S> p = default;
        keep = p.Value.Speaker.Speak;
    });
    @try("literal", [GoFunc("Run.func32")] () => {
        keep = new S().Speaker.Speak;
    });
    @try("lib", [GoFunc("Run.func33")] () => {
        keep = new lib.Pub().Speaker.Speak;
    });
    @try("lib hidden", [GoFunc("Run.func34")] () => {
        keep = builtin.nonnilEmbed(new lib.Hid(), "hidden").Speak;
    });
    @try("lib deep", [GoFunc("Run.func35")] () => {
        keep = builtin.nonnilEmbed(new lib.Deep().Hid, "hidden").Speak;
    });
    @try("lib pdeep", [GoFunc("Run.func36")] () => {
        keep = builtin.boundEmbed(new lib.PTwo(), "mid", "hidden").Speak;
    });
    @try("lib pointers", [GoFunc("Run.func37")] () => {
        keep = builtin.nonnilEmbed((Ꮡ(new lib.Hid())).Value, "hidden").Speak;
    });
    @try("lib deep pointer", [GoFunc("Run.func38")] () => {
        keep = builtin.nonnilEmbed((Ꮡ(new lib.Deep())).Value.Hid, "hidden").Speak;
    });
    @try("lib generic", [GoFunc("Run.func39")] () => {
        keep = builtin.nonnilEmbed(new lib.Gen<nint>(), "hidden").Speak;
    });
    var sʗ21 = s;
    @try("constraint", [GoFunc("Run.func40")] () => {
        genK(sʗ21);
    });
    @try("constraint embed", [GoFunc("Run.func41")] () => {
        genK(Ꮡst.Value);
    });
    @try("as value", [GoFunc("Run.func42")] () => {
        Speaker x = Ꮡst.Value;
        var xʗ1 = x;
                keep = xʗ1.Speak;
    });
    @try("argument", [GoFunc("Run.func43")] () => {
        func([GoFunc("Run.func43.1")] (Func<@string> f) => {
        })(Ꮡst.Value.Speaker.Speak);
    });
    @try("composite", [GoFunc("Run.func44")] () => {
        var x = slice<Func<@string>>([Ꮡst.Value.Speaker.Speak]);
        _ = x;
    });
    @try("return", [GoFunc("Run.func45")] () => {
        _ = func([GoFunc("Run.func45.1")] Func<@string> () => {
            return Ꮡd.Value.S.Speaker.Speak;
        })();
    });
    @try("defer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func46")] () => { GoFrame ᒐ = default; try {
        deferᶠ(Ꮡst.Value.Speaker.Speak, ref ᒐ);
        fmt.Print("after ");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var sʗ22 = s;
    @try("defer var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func47")] () => { GoFrame ᒐ = default; try {
        deferᶠ(sʗ22.Speak, ref ᒐ);
        fmt.Print("after ");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("expr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func48")] () => {
        
        var f = ((Func<S, @string>)((p0) => p0.Speaker.Speak()));
        _ = f(Ꮡst.Value);
    });
    @try("expr unused", [GoFunc("Run.func49")] () => {
        
        var f = ((Func<S, @string>)((p0) => p0.Speaker.Speak()));
        _ = f;
    });
    @try("iface expr", [GoFunc("Run.func50")] () => {
        
        var f = ((Func<Speaker, @string>)([GoWrapper("Speaker.Speak")] (p0) => builtin.wrapperRecv(p0).Speak()));
        _ = f;
    });
    fmt.Println(keep == nil, keepW == nil);
}

} // end bind_package

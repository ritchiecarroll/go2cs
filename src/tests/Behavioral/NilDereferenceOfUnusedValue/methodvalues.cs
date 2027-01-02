namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface Speaker {
    @string Speak();
    void Say(nint n, params ꓸꓸꓸstring sʗp);
}

partial struct H {
    /*embed*/ public Speaker Speaker;
}

partial struct D {
    internal ж<H> h;
}

partial struct Num /*num:nint*/;

public static nint Get(this Num n) { return (nint)n; }
public static void Set(this ref Num n, nint v) { n = (Num)v; }

partial struct S {
    internal nint a, b;
}

public static nint Sum(this S s) { return s.a + s.b; }

partial struct E {
    /*embed*/ public S S;
}
partial struct EP {
    /*embed*/ public ж<S> S;
}

internal static Speaker s0;

internal static Action inVar = [GoFunc("init.func1")] () => {
    var f = builtin.nonnil(s0).Speak;
    _ = f;
};
[GoLazy] partial class lazyᴛinNested { internal static Func<Action> inNested = [GoFunc("init.func2")] () => [GoFunc("init.func2.1")] () => {
        var f = builtin.nonnil(s0).Speak;
        _ = f;
    }; }

internal static void toParameter(Speaker s, Func<@string> f) { f = builtin.nonnil(s).Speak; }
internal static Func<@string> /*f*/ named(Speaker s) { Func<@string> f = default; GoFrame ᒐ = default; try {
    defer([GoFunc("named.func1")] () => {
        fmt.Println("named result", recover(), f == nil);
    }, ref ᒐ);
    f = s.Speak;
    f = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return f; }

internal static Speaker get(Speaker s) {
    fmt.Println("get");
    return s;
}

partial interface G<T> {
    T Get();
}

internal static void genIface<T>(G<T> g) {
    var f = builtin.nonnil(g).Get;
    _ = f;
}

[GoLocalName("F")] internal delegate @string methodValues_F();

internal static partial void methodValues() {
    Speaker s = default;
    ref var h = ref heap(new H(), out var Ꮡh);
    var p = Ꮡh;
    var sʗ1 = s;
    @try("local", [GoFunc("methodValues.func1")] () => {
        
        var sʗ2 = sʗ1;
        var f = builtin.nonnil(sʗ2).Speak;
        _ = f;
    });
    var sʗ3 = s;
    @try("local variadic", [GoFunc("methodValues.func2")] () => {
        
        var sʗ4 = sʗ3;
        Actionꓸꓸꓸ<nint, @string> f = builtin.nonnil(sʗ4).Say;
        _ = f;
    });
    var sʗ5 = s;
    @try("blank", [GoFunc("methodValues.func3")] () => {
        
        var sʗ6 = sʗ5;
        _ = (Func<@string>)(builtin.nonnil(sʗ6).Speak);
    });
    var sʗ7 = s;
    @try("blank paren", [GoFunc("methodValues.func4")] () => {
        _ = (Func<@string>)(builtin.nonnil(sʗ7).Speak);
    });
    var pʗ1 = p;
    @try("pointer", [GoFunc("methodValues.func5")] () => {
        var f = builtin.nonnil(pʗ1.Value.Speaker).Speak;
        _ = f;
    });
    var pʗ2 = p;
    @try("explicit", [GoFunc("methodValues.func6")] () => {
        
        var pʗ3 = pʗ2;
        var f = builtin.nonnil(pʗ3.Speaker).Speak;
        _ = f;
    });
    var pʗ4 = p;
    @try("deep", [GoFunc("methodValues.func7")] () => {
        var d = new D(pʗ4);
        var f = builtin.nonnil(d.h.Value.Speaker).Speak;
        _ = f;
    });
    @try("deep nil", [GoFunc("methodValues.func8")] () => {
        var d = new D();
        var f = builtin.nonnil(d.h.Value.Speaker).Speak;
        _ = f;
    });
    var sʗ8 = s;
    @try("var", [GoFunc("methodValues.func9")] () => {
        Func<@string> f = builtin.nonnil(sʗ8).Speak;
        _ = f;
    });
    var sʗ9 = s;
    @try("var typed", [GoFunc("methodValues.func10")] () => {
        Func<@string> f = builtin.nonnil(sʗ9).Speak;
        _ = f;
    });
    var sʗ10 = s;
    @try("var blank", [GoFunc("methodValues.func11")] () => {
        Func<@string> _ᴛ1 = builtin.nonnil(sʗ10).Speak;
    });
    var sʗ11 = s;
    @try("two", [GoFunc("methodValues.func12")] () => {
        
        var sʗ12 = sʗ11;
        var f = builtin.nonnil(sʗ12).Speak;
        nint g = 1;
        _ = f;
        _ = g;
    });
    var sʗ13 = s;
    @try("two used", [GoFunc("methodValues.func13")] () => {
        
        var sʗ14 = sʗ13;
        var f = builtin.nonnil(sʗ14).Speak;
        nint g = 1;
        _ = f;
        fmt.Println(g);
    });
    var sʗ15 = s;
    @try("assigned", [GoFunc("methodValues.func14")] () => {
        Func<@string> f = default;
        var sʗ16 = sʗ15;
                f = builtin.nonnil(sʗ16).Speak;
        _ = f;
    });
    var pʗ5 = p;
    var sʗ17 = s;
    @try("reassigned", [GoFunc("methodValues.func15")] () => {
        var f = pʗ5.Speaker;
        _ = f;
        
        var sʗ18 = sʗ17;
        var g = builtin.nonnil(sʗ18).Speak;
        g = default;
        _ = g;
    });
    var sʗ19 = s;
    @try("used", [GoFunc("methodValues.func16")] () => {
        
        var sʗ20 = sʗ19;
        var f = builtin.nonnil(sʗ20).Speak;
        fmt.Println(f != nil);
    });
    var sʗ21 = s;
    @try("compare", [GoFunc("methodValues.func17")] () => {
        var x = ((Func<@string>)(builtin.nonnil(sʗ21).Speak)) == nil;
        _ = x;
    });
    var sʗ22 = s;
    @try("conversion", [GoFunc("methodValues.func18")] () => {
        var f = new methodValues_F(builtin.nonnil(sʗ22).Speak);
        _ = f;
    });
    var sʗ23 = s;
    @try("any", [GoFunc("methodValues.func19")] () => {
        any a = builtin.nonnil(sʗ23).Speak;
        _ = a;
    });
    var sʗ24 = s;
    @try("call operand", [GoFunc("methodValues.func20")] () => {
        
        var sʗ25 = sʗ24;
        var f = builtin.nonnil(get(sʗ25)).Speak;
        _ = f;
    });
    @try("method expr", [GoFunc("methodValues.func21")] () => {
        
        var f = ((Func<Speaker, @string>)([GoWrapper("Speaker.Speak")] (p0) => builtin.wrapperRecv(p0).Speak()));
        _ = f;
        fmt.Println("ok");
    });
    @try("map", [GoFunc("methodValues.func22")] () => {
        var m = new map<@string, Speaker>{};
        
        var mʗ1 = m;
        var f = builtin.nonnil(mʗ1["a"]).Speak;
        _ = f;
    });
    @try("slice", [GoFunc("methodValues.func23")] () => {
        var m = slice<Speaker>([default]);
        
        var mʗ2 = m;
        var f = builtin.nonnil(mʗ2[0]).Speak;
        _ = f;
    });
    @try("error", [GoFunc("methodValues.func24")] () => {
        error eΔ1 = default;
        
        var eʗ1 = eΔ1;
        var f = builtin.nonnil(eʗ1).Error;
        _ = f;
    });
    @try("error ok", [GoFunc("methodValues.func25")] () => {
        var eΔ2 = errors.New("x");
        
        var eʗ2 = eΔ2;
        var f = builtin.nonnil(eʗ2).Error;
        _ = f;
    });
    @try("closer", [GoFunc("methodValues.func26")] () => {
        Δio.Closer c = default;
        
        var cʗ1 = c;
        var f = builtin.nonnil(cʗ1).Close;
        _ = f;
    });
    @try("assert", [GoFunc("methodValues.func27")] () => {
        any c = default;
        
        var cʗ2 = c;
        var f = builtin.nonnil(cʗ2._<Speaker>()).Speak;
        _ = f;
    });
    @try("package var", inVar);
    @try("nested", inNested());
    @try("param", [GoFunc("methodValues.func28")] () => {
        toParameter(default, default);
    });
    @try("named", [GoFunc("methodValues.func29")] () => {
        named(default);
    });
    @try("generic iface", [GoFunc("methodValues.func30")] () => {
        genIface<nint>(default);
    });
    var sʗ26 = s;
    @try("dead use", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func31")] () => {
        const bool debug = false;
        
        var sʗ27 = sʗ26;
        var f = builtin.nonnil(sʗ27).Speak;
        if (debug) {
            fmt.Println(f());
        }
    });
    var sʗ28 = s;
    @try("captured", [GoFunc("methodValues.func32")] () => {
        
        var sʗ29 = sʗ28;
        var f = sʗ29.Speak;
        var fʗ1 = f;
        var g = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func32.1")] () => {
            fʗ1();
        };
        _ = g;
    });
    var sʗ30 = s;
    @try("written by a closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func33")] () => {
        ref var f = ref heap<Func<@string>>(out var Ꮡf);
        var sʗ31 = sʗ30;
        [GoFunc("methodValues.func33.1")] void g() {
            var sʗ32 = sʗ31;
                        Ꮡf.ValueSlot = builtin.nonnil(sʗ32).Speak;
        }
        g();
        _ = Ꮡf.ValueSlot;
    });
    ж<Num> n = default;
    var nʗ1 = n;
    @try("pointer to value method", [GoFunc("methodValues.func34")] () => {
        var recvʗ1 = ~nʗ1;
        
        var nʗ2 = nʗ1;
        var f = [GoWrapper("Num.Get-fm")] () => recvʗ1.Get();
        _ = f;
    });
    var nʗ3 = n;
    @try("pointer method", [GoFunc("methodValues.func35")] () => {
        
        var nʗ4 = nʗ3;
        var f = [GoWrapper("(*Num).Set-fm")] (nint p1) => nʗ4.Set(p1);
        _ = f;
    });
    ж<S> sp = default;
    var spʗ1 = sp;
    @try("struct value method", [GoFunc("methodValues.func36")] () => {
        var recvʗ2 = ~spʗ1;
        
        var spʗ2 = spʗ1;
        var f = [GoWrapper("S.Sum-fm")] () => recvʗ2.Sum();
        _ = f;
    });
    ref var ep = ref heap(new EP(), out var Ꮡep);
    ж<E> e = default;
    var epʗ1 = ep;
    @try("promoted value method", [GoFunc("methodValues.func37")] () => {
        var recvʗ3 = epʗ1.S.Value;
        var f = [GoWrapper("S.Sum-fm")] () => recvʗ3.Sum();
        _ = f;
    });
    var eʗ3 = e;
    @try("promoted through nil", [GoFunc("methodValues.func38")] () => {
        var recvʗ4 = eʗ3.Value.S;
        var f = [GoWrapper("S.Sum-fm")] () => recvʗ4.Sum();
        _ = f;
    });
    var spʗ3 = sp;
    @try("blank value method", [GoFunc("methodValues.func39")] () => {
        var recvʗ5 = ~spʗ3;
        
        var spʗ4 = spʗ3;
        _ = (Func<nint>)([GoWrapper("S.Sum-fm")] () => recvʗ5.Sum());
    });
}

} // end main_package

namespace go;

using fmt = fmt_package;
using lib = PromotedNilEmbedded.lib_package;
using PromotedNilEmbedded;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct node {
    internal @string name;
    internal slice<ж<node>> kids;
}

internal static @string kind⁔(/*this*/ ref node n) { return "node"; }

internal static nint sum⁔(/*this*/ ref node n, params ꓸꓸꓸnint aʗp) {
    var a = aʗp.sslice();

    return len(a);
}

internal static (nint, @string) pair⁔(/*this*/ ref node n) { return (2, "p"); }
internal static void nop⁔(/*this*/ ref node n) { }
internal static @string label⁔(/*this*/ ref node n) { return n.name; }
internal static void set⁔(/*this*/ ref node n, @string s) { n.name = s; }
internal static @string byValue⁔(/*this*/ node n) { return "value"; }

partial struct inner {
    /*embed*/ internal node node;
}

partial struct box<T> {
    internal T v;
}

internal static @string tag⁔<T>(/*this*/ ref box<T> b) { return "box"; }
internal static T get⁔<T>(/*this*/ ref box<T> b) { return b.v.ΔCopy(); }

partial struct one {
    /*embed*/ internal ж<node> node;
}

partial struct two {
    /*embed*/ internal one one;
}

partial struct three {
    /*embed*/ internal ж<two> two;
}

partial struct deep {
    /*embed*/ internal ж<inner> inner;
}

partial struct generic {
    /*embed*/ internal ж<box<nint>> box;
}

partial struct service {
    /*embed*/ public ж<PromotedNilEmbedded.lib_package.Logger> Logger;
    internal nint id;
}

partial struct viaBase {
    /*embed*/ public ж<PromotedNilEmbedded.lib_package.Base> Base;
}

partial struct viaWrap {
    /*embed*/ public PromotedNilEmbedded.lib_package.Wrap Wrap;
}

partial interface kinder {
    @string kind();
}
partial interface enabler {
    bool Enabled();
}

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object ranˢ = (@string)"ran"u8;

internal static void main() {
    @try("one", [GoFunc("main.func1")] () => new one().node.kind());
    @try("one var", [GoFunc("main.func2")] () => {
        one o = new(nil);
        return o.sum(1, 2);
    });
    @try("one pointer", [GoFunc("main.func3")] () => (Ꮡ(new one())).sum(1));
    @try("one pair", [GoFunc("main.func4")] () => {
        var o = Ꮡ(new one());
        var (n, s) = o.pair();
        return fmt.Sprint(n, s);
    });
    @try("one nop", [GoFunc("main.func5")] () => {
        one o = new(nil);
        o.nop();
        return ranˢ;
    });
    @try("one label", [GoFunc("main.func6")] () => new one().node.label());
    @try("one set", [GoFunc("main.func7")] () => {
        one o = new(nil);
        o.set("x");
        return ranˢ;
    });
    @try("one byValue", [GoFunc("main.func8")] () => new one().byValue());
    @try("one filled", [GoFunc("main.func9")] () => {
        var o = new one(Ꮡ(new node(name: "a")));
        o.set("b");
        return o.label() + o.byValue();
    });
    @try("two", [GoFunc("main.func10")] () => new two().one.node.kind());
    @try("two pointer", [GoFunc("main.func11")] () => (Ꮡ(new two())).kind());
    @try("three", [GoFunc("main.func12")] () => new three().two.Value.one.node.kind());
    @try("three outer", [GoFunc("main.func13")] () => new three(Ꮡ(new two())).two.Value.one.node.kind());
    @try("deep", [GoFunc("main.func14")] () => new deep().inner.of(inner.Ꮡnode).kind());
    @try("deep filled", [GoFunc("main.func15")] () => new deep(Ꮡ(new inner())).inner.of(inner.Ꮡnode).kind());
    @try("generic", [GoFunc("main.func16")] () => new generic().box.tag());
    @try("generic get", [GoFunc("main.func17")] () => new generic().box.get());
    @try("nil outer", [GoFunc("main.func18")] () => {
        ж<one> o = default;
        return o.kind();
    });

    @try("interface", [GoFunc("main.func19")] () => {
        kinder k = new one();
        return k.kind();
    });
    @try("interface pointer", [GoFunc("main.func20")] () => {
        kinder k = new oneжkinder(Ꮡ(new one()));
        return k.kind();
    });
    @try("interface two", [GoFunc("main.func21")] () => ((any)new two())._<kinder>().kind());
    @try("method value", [GoFunc("main.func22")] () => {
        var o = new one();
        var recvʗ1 = o.node;
        var f = recvʗ1.kind;
        return f();
    });
    @try("method expr", [GoFunc("main.func23")] () => ((Func<one, @string>)([GoWrapper("one.kind")] (p0) => p0.kind()))(new one()));
    @try("method expr pointer", [GoFunc("main.func24")] () => ((Func<ж<one>, @string>)(mainᴛoneᴛpkg.kind))(Ꮡ(new one())));
    @try("deferred", [GoFunc("main.func25")] () => { GoFrame ᒐ = default; try {
        ref var o = ref heap<one>(new one(), out var Ꮡo);
        var oʗ1 = o;
        defer(oʗ1.node.nop, ref ᒐ);
        return ranˢ;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });

    @try("service enabled", [GoFunc("main.func26")] () => new service().Logger.Enabled());
    @try("service log", [GoFunc("main.func27")] () => {
        var s = Ꮡ(new service(id: 1));
        return s.Value.Logger.Log("abc", (nint)1, (nint)2);
    });
    @try("service prefix", [GoFunc("main.func28")] () => new service().Logger.Prefix());
    @try("service must", [GoFunc("main.func29")] () => new service().Logger.MustPrefix());
    @try("service copy", [GoFunc("main.func30")] () => new service().Logger.Value.Copy());
    @try("service interface", [GoFunc("main.func31")] () => {
        enabler e = new serviceжenabler(Ꮡ(new service()));
        return e.Enabled();
    });
    @try("via base", [GoFunc("main.func32")] () => new viaBase().Base.of(lib.Base.ᏑLogger).Enabled());
    @try("via wrap", [GoFunc("main.func33")] () => new viaWrap().Wrap.Logger.Enabled());

    promotedMethodValues();
}

partial struct pair {
    /*embed*/ internal ж<node> node;
    /*embed*/ public ж<PromotedNilEmbedded.lib_package.Logger> Logger;
}

internal partial interface init_b /*dyn*/ :
    kinder,
    enabler
{
    @string MustPrefix();
}

internal static void init() {
    @try("pair kind", [GoFunc("init.0.func1")] () => {
        pair p = new(nil);
        return p.kind();
    });
    @try("pair enabled", [GoFunc("init.0.func2")] () => {
        pair p = new(nil);
        return p.Logger.Enabled();
    });
    @try("pair kinder", [GoFunc("init.0.func3")] () => {
        kinder k = new pair();
        return k.kind();
    });
    @try("pair kinder pointer", [GoFunc("init.0.func4")] () => {
        kinder k = new pairжkinder(Ꮡ(new pair()));
        return k.kind();
    });
    @try("pair enabler", [GoFunc("init.0.func5")] () => {
        enabler e = new pair();
        return e.Enabled();
    });
    @try("pair both", [GoFunc("init.0.func6")] () => {
        init_b b = new pair();
        return fmt.Sprint(b.kind(), b.Enabled(), b.MustPrefix());
    });
}

internal static bool through⁔(/*this*/ ref service s) { return s.Logger.Enabled(); }

internal static nint through(ж<service> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    return s.Logger.Log("x");
}

internal static void initΔ1() {
    @try("receiver", [GoFunc("init.1.func1")] () => (Ꮡ(new service())).through());
    @try("parameter", [GoFunc("init.1.func2")] () => through(Ꮡ(new service())));
    @try("filled", [GoFunc("init.1.func3")] () => {
        var s = Ꮡ(new service(Logger: Ꮡ(new lib.Logger())));
        return s.Value.Logger.Prefix() + s.Value.Logger.MustPrefix() + s.Value.Logger.Value.Copy();
    });
}

} // end main_package

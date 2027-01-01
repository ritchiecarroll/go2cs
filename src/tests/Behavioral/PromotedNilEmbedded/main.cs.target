namespace go;

using fmt = fmt_package;
using lib = PromotedNilEmbedded.lib_package;
using PromotedNilEmbedded;
using System.Runtime.CompilerServices;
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

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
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

    @try("interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => {
        kinder k = new one();
        return k.kind();
    });
    @try("interface pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => {
        kinder k = new oneжkinder(Ꮡ(new one()));
        return k.kind();
    });
    @try("interface two", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => ((any)new two())._<kinder>().kind());
    @try("method value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => {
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
    @try("service interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => {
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
    @try("pair kinder", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func3")] () => {
        kinder k = new pair();
        return k.kind();
    });
    @try("pair kinder pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func4")] () => {
        kinder k = new pairжkinder(Ꮡ(new pair()));
        return k.kind();
    });
    @try("pair enabler", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func5")] () => {
        enabler e = new pair();
        return e.Enabled();
    });
    @try("pair both", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func6")] () => {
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

partial struct leaf {
    internal nint n;
}

internal static any self(this ж<leaf> Ꮡl) { return Ꮡl; }
internal static bool isNil(this ж<leaf> Ꮡl) { return Ꮡl == nil; }
internal static @string quiet(this ref leaf l) { return "quiet"; }
internal static nint value(this leaf l) { return l.n; }

partial struct branch {
    internal nint pad;
    /*embed*/ internal leaf leaf;
}
partial struct atStart {
    /*embed*/ internal leaf leaf;
}
partial struct tree {
    internal nint id;
    /*embed*/ internal ж<branch> branch;
}
partial struct treeAtStart {
    /*embed*/ internal ж<atStart> atStart;
}
partial struct forest {
    /*embed*/ internal tree tree;
    internal @string name;
}
partial struct grove {
    /*embed*/ internal ж<tree> tree;
}
partial struct plant<T> {
    internal T pad;
    /*embed*/ internal leaf leaf;
}
partial struct garden<T> {
    /*embed*/ internal ж<plant<T>> plant;
}
partial struct park /*tree*/;

// Go method set entry for 'park.isNil()', which tree promotes from an embedded field; park is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static bool isNil(this park recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<park, tree>(ref recvᴛ).branch.of(branch.Ꮡleaf).isNil();

// Go method set entry for 'park.quiet()', which tree promotes from an embedded field; park is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static @string quiet(this park recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<park, tree>(ref recvᴛ).branch.Value.leaf.quiet();

// Go method set entry for 'park.self()', which tree promotes from an embedded field; park is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static any self(this park recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<park, tree>(ref recvᴛ).branch.of(branch.Ꮡleaf).self();

// Go method set entry for 'park.value()', which tree promotes from an embedded field; park is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static nint value(this park recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<park, tree>(ref recvᴛ).branch.Value.leaf.value();
partial struct viaLib {
    internal nint id;
    /*embed*/ public ж<PromotedNilEmbedded.lib_package.Base> Base;
}

partial interface quieter {
    @string quiet();
}
partial interface selfer {
    any self();
}

internal static @string called(ref leaf l) { return "called"; }

internal static void initΔ2() {
    ref var t = ref heap(new tree(), out var Ꮡt);
    ref var s = ref heap(new treeAtStart(), out var Ꮡs);
    ref var f = ref heap(new forest(), out var Ꮡf);
    ref var g = ref heap(new garden<@string>(), out var Ꮡg);
    ref var p = ref heap(new park(), out var Ꮡp);
    ref var v = ref heap(new viaLib(), out var Ꮡv);
    ref var gr = ref heap<grove>(new grove(Ꮡ(new tree())), out var Ꮡgr);
    @try("tree self", [GoFunc("init.2.func1")] () => Ꮡt.Value.branch.of(branch.Ꮡleaf).self());
    @try("tree isNil", [GoFunc("init.2.func2")] () => Ꮡt.Value.branch.of(branch.Ꮡleaf).isNil());
    @try("tree quiet", [GoFunc("init.2.func3")] () => Ꮡt.Value.branch.of(branch.Ꮡleaf).quiet());
    @try("tree value", [GoFunc("init.2.func4")] () => Ꮡt.Value.value());
    @try("tree pointer", [GoFunc("init.2.func5")] () => (Ꮡt).Value.branch.of(branch.Ꮡleaf).isNil());
    @try("tree expr", [GoFunc("init.2.func6")] () => ((Func<tree, any>)([GoWrapper("tree.self")] (p0) => p0.self()))(Ꮡt.Value));
    @try("tree pointer expr", [GoFunc("init.2.func7")] () => ((Func<ж<tree>, bool>)(mainᴛtreeᴛpkg.isNil))(Ꮡt));
    @try("tree path", [GoFunc("init.2.func8")] () => Ꮡt.Value.branch.Ꮡleaf.isNil());
    @try("tree interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func9")] () => {
        quieter i = Ꮡt.Value;
        return i.quiet();
    });
    @try("tree interface pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func10")] () => {
        selfer i = new treeжselfer(Ꮡt);
        return i.self();
    });
    @try("tree address", [GoFunc("init.2.func11")] () => {
        var l = Ꮡt.Value.branch.Ꮡleaf;
        return l == nil;
    });
    @try("tree promoted address", [GoFunc("init.2.func12")] () => {
        var l = Ꮡt.of(tree.Ꮡleaf);
        return l == nil;
    });
    @try("tree field address", [GoFunc("init.2.func13")] () => {
        var n = Ꮡt.of(tree.Ꮡn);
        return n == nil;
    });
    @try("tree argument", [GoFunc("init.2.func14")] () => called(ref (Ꮡt.of(tree.Ꮡleaf)).DerefOrNull()));
    @try("tree value bound", [GoFunc("init.2.func15")] () => {
        var recvʗ1 = Ꮡt.Value.branch.of(branch.Ꮡleaf);
        var q = recvʗ1.quiet;
        return q != nil;
    });
    @try("tree deferred", [GoFunc("init.2.func16")] () => { GoFrame ᒐ = default; try {
        defer(() => fmt.Println("tree deferred before"), ref ᒐ);
        defer(ᴛ0 => ᴛ0.quiet(), Ꮡt.Value.branch.of(branch.Ꮡleaf), ref ᒐ);
        return (@string)"reached";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
    @try("tree spawned", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func17")] () => {
        goǃ(ᴛ0 => ᴛ0.quiet(), Ꮡt.Value.branch.of(branch.Ꮡleaf));
        return (@string)"reached";
    });
    @try("start self", [GoFunc("init.2.func18")] () => Ꮡs.Value.atStart.of(atStart.Ꮡleaf).self());
    @try("start isNil", [GoFunc("init.2.func19")] () => Ꮡs.Value.atStart.of(atStart.Ꮡleaf).isNil());
    @try("start value bound", [GoFunc("init.2.func20")] () => {
        var recvʗ2 = Ꮡs.Value.atStart.of(atStart.Ꮡleaf);
        var q = recvʗ2.isNil;
        return q != nil;
    });
    var fʗ1 = f;
    @try("forest isNil", [GoFunc("init.2.func21")] () => Ꮡf.isNil());
    var fʗ2 = f;
    @try("forest value bound", [GoFunc("init.2.func22")] () => {
        var recvʗ3 = fʗ2.tree.branch.of(branch.Ꮡleaf);
        var q = recvʗ3.quiet;
        return q != nil;
    });
    var grʗ1 = gr;
    @try("grove isNil", [GoFunc("init.2.func23")] () => Ꮡgr.isNil());
    var grʗ2 = gr;
    @try("grove deferred", [GoFunc("init.2.func24")] () => { GoFrame ᒐ = default; try {
        var grʗ3 = grʗ2;
        defer(ᴛ0 => ᴛ0.quiet(), grʗ3.tree.Value.branch.of(branch.Ꮡleaf), ref ᒐ);
        return (@string)"reached";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
    var grʗ4 = gr;
    @try("grove value bound", [GoFunc("init.2.func25")] () => {
        var recvʗ4 = grʗ4.tree.Value.branch.of(branch.Ꮡleaf);
        var q = recvʗ4.quiet;
        return q != nil;
    });
    var gʗ1 = g;
    @try("garden isNil", [GoFunc("init.2.func26")] () => gʗ1.plant.of(plant<@string>.Ꮡleaf).isNil());
    var gʗ2 = g;
    @try("garden value bound", [GoFunc("init.2.func27")] () => {
        var recvʗ5 = gʗ2.plant.of(plant<@string>.Ꮡleaf);
        var q = recvʗ5.quiet;
        return q != nil;
    });
    var pʗ1 = p;
    @try("park self", [GoFunc("init.2.func28")] () => pʗ1.branch.of(branch.Ꮡleaf).self());
    var pʗ2 = p;
    @try("park expr", [GoFunc("init.2.func29")] () => ((Func<park, bool>)(main_package.isNil))(pʗ2));
    var vʗ1 = v;
    @try("lib enabled", [GoFunc("init.2.func30")] () => vʗ1.Base.of(lib.Base.ᏑLogger).Enabled());
    var vʗ2 = v;
    @try("lib log", [GoFunc("init.2.func31")] () => vʗ2.Base.of(lib.Base.ᏑLogger).Log("abc"));
    var vʗ3 = v;
    @try("lib value bound", [GoFunc("init.2.func32")] () => {
        var recvʗ6 = vʗ3.Base.of(lib.Base.ᏑLogger);
        var q = recvʗ6.Enabled;
        return q != nil;
    });

    (t.branch, s.atStart) = (Ꮡ(new branch(leaf: new leaf(4))), Ꮡ(new atStart(new leaf(5))));
    @try("set tree", [GoFunc("init.2.func33")] () => fmt.Sprint(Ꮡt.Value.branch.of(branch.Ꮡleaf).isNil(), Ꮡt.Value.branch.of(branch.Ꮡleaf).quiet(), Ꮡt.Value.value(), AreEqual(Ꮡt.Value.branch.of(branch.Ꮡleaf).self(), ((any)(Ꮡt.of(tree.Ꮡleaf))))));
    @try("set start", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func34")] () => {
        var recvʗ7 = Ꮡs.Value.atStart.of(atStart.Ꮡleaf);
        var q = recvʗ7.isNil;
        return q();
    });
    @try("set deferred", [GoFunc("init.2.func35")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ0 => ᴛ0.quiet(), Ꮡt.Value.branch.of(branch.Ꮡleaf), ref ᒐ);
        return (@string)"reached";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
    @try("own method bound", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func36")] () => {
        one o = new(nil);
        var recvʗ8 = o.node;
        var q = recvʗ8.kind;
        return q();
    });
}

} // end main_package

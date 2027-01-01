namespace go;

using fmt = fmt_package;
using Δlog = log_package;
using slog = go.log.slog_package;
using sort = sort_package;
using strings = strings_package;
using lib = CallerThroughEveryForm.lib_package;
using CallerThroughEveryForm;
using System.Runtime.CompilerServices;
using go.log;
using Δio = io_package;

partial class main_package {

internal static partial nint sink(lib.Sink s) {
    nint n = s.Info("a");
    return n + 1;
}

internal static partial nint tail(lib.Sink s) { return s.Info("a"); }

internal static partial nint multi(lib.Multi s) {
    nint n = s.Infof("a", (nint)1);
    return n + 1;
}

internal static partial nint deep(lib.Deep s) {
    nint n = s.Outer("a");
    return n + 1;
}

internal static nint @ref(ж<lib.Ref> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.Info("a");
    return n + 1;
}

internal static nint refv(lib.Ref r) {
    nint n = r.Info("a");
    return n + 1;
}

internal static nint refd(ж<lib.Ref> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.Outer("a");
    return n + 1;
}

internal static nint box(ж<lib.Box> b) {
    nint n = b.Info("a");
    return n + 1;
}

internal static nint boxd(ж<lib.Box> b) {
    nint n = b.Outer("a");
    return n + 1;
}

internal static nint val(lib.Val v) {
    nint n = v.Info("a");
    return n + 1;
}

internal static nint valp(ж<lib.Val> v) {
    nint n = v.Info("a");
    return n + 1;
}

internal static nint vald(ж<lib.Val> v) {
    nint n = v.Outer("a");
    return n + 1;
}

internal static nint gen(ж<lib.Gen<@string>> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    nint n = g.Info("a");
    return n + 1;
}

internal static nint emb(ж<lib.Emb> e) {
    nint n = e.of(lib.Emb.ᏑRef).Info("a");
    return n + 1;
}

internal static nint embp(lib.EmbP e) {
    nint n = e.Box.Info("a");
    return n + 1;
}

internal static partial nint embi(lib.EmbI e) {
    nint n = e.Sink.Info("a");
    return n + 1;
}

internal static nint fn(lib.Fn f) {
    nint n = f.Info("a");
    return n + 1;
}

internal static nint str(lib.Str s) {
    nint n = s.Info("a");
    return n + 1;
}

internal static partial nint assertS(any v) {
    nint n = v._<lib.Sink>().Info("a");
    return n + 1;
}

internal partial interface anon_type /*dyn*/ {
    nint Info(@string _);
}

internal static partial nint anon(any v) {
    nint n = v._<anon_type>().Info("a");
    return n + 1;
}

internal static nint expr(ж<lib.Ref> r) {
    nint n = ((Func<ж<lib.Ref>, @string, nint>)(global::go.CallerThroughEveryForm.libᴛRef.Info))(r, "a");
    return n + 1;
}

internal static nint /*n*/ deferred(ж<lib.Ref> r) { nint n = default; GoFrame ᒐ = default; try {
    defer(r.Info, (@string)"a", ref ᒐ);
    n = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static @string text = "a";

internal static nint reft(ж<lib.Ref> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.Info(text);
    return n + 1;
}

internal static nint boxt(ж<lib.Box> b) {
    nint n = b.Info(text);
    return n + 1;
}

internal static nint valt(lib.Val v) {
    nint n = v.Info(text);
    return n + 1;
}

internal static nint valpt(ж<lib.Val> v) {
    nint n = v.Info(text);
    return n + 1;
}

internal static nint gent(ж<lib.Gen<@string>> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    nint n = g.Info(text);
    return n + 1;
}

internal static nint embt(ж<lib.Emb> e) {
    nint n = e.of(lib.Emb.ᏑRef).Info(text);
    return n + 1;
}

internal static nint fnt(lib.Fn f) {
    nint n = f.Info(text);
    return n + 1;
}

internal static nint refdt(ж<lib.Ref> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.Outer(text);
    return n + 1;
}

internal static nint valdt(ж<lib.Val> v) {
    nint n = v.Outer(text);
    return n + 1;
}

internal static nint stdslogt(ж<slog.Logger> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.Info(text);
    return 1;
}

internal static nint stdlog(ж<Δlog.Logger> l) {
    l.Println("x");
    return 1;
}

internal static nint stdslog(ж<slog.Logger> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.Info("x");
    return 1;
}

internal static partial void run(@string name, nint k, Func<nint> f) {
    lib.Shape = name;
    for (nint i = 0; i < k; i++) {
        f();
    }
}

internal static partial @string lines(ж<strings.Builder> Ꮡb, Func<@string, @string> cut) {
    ref var b = ref Ꮡb.DerefOrNull();

    var m = new map<@string, nint>{};
    foreach (var (_, l) in range(strings.Split(strings.TrimSpace(b.String()), "\n"))) {
        m[cut(l)]++;
    }
    return fmt.Sprint(m);
}

internal static void all(nint k) {
    nint many = k;
    if (k > 1) {
        many = 20000;
    }
    var r = Ꮡ(new lib.Ref());
    var b = Ꮡ(new lib.Box());
    ref var v = ref heap<lib.Val>(out var Ꮡv);
    v = new lib.Val();
    var g = Ꮡ(new lib.Gen<@string>());
    var e = Ꮡ(new lib.Emb());
    ref var eb = ref heap<lib.EmbP>(out var Ꮡeb);
    eb = new lib.EmbP(Ꮡ(new lib.Box()));
    ref var ei = ref heap<lib.EmbI>(out var Ꮡei);
    ei = new lib.EmbI(new lib.RefжSink(Ꮡ(new lib.Ref())));
    var f = new lib.Fn([GoFunc("all.func1")] (@string sΔ1) => 1);
    lib.Str s = (lib.Str)(@string)"y";
    var rʗ1 = r;
    run("ref", many, [GoFunc("all.func2")] () => @ref(rʗ1));
    var rʗ2 = r;
    run("refv", many, [GoFunc("all.func3")] () => refv(rʗ2.Value));
    var rʗ3 = r;
    run("ref deep", many, [GoFunc("all.func4")] () => refd(rʗ3));
    var bʗ1 = b;
    run("box", many, [GoFunc("all.func5")] () => box(bʗ1));
    var bʗ2 = b;
    run("box deep", many, [GoFunc("all.func6")] () => boxd(bʗ2));
    run("val", many, [GoFunc("all.func7")] () => val(Ꮡv.Value));
    run("valp", many, [GoFunc("all.func8")] () => valp(Ꮡv));
    run("val deep", many, [GoFunc("all.func9")] () => vald(Ꮡv));
    var gʗ1 = g;
    run("gen", many, [GoFunc("all.func10")] () => gen(gʗ1));
    var eʗ1 = e;
    run("emb", many, [GoFunc("all.func11")] () => emb(eʗ1));
    var ebʗ1 = eb;
    run("embp", many, [GoFunc("all.func12")] () => embp(ebʗ1));
    run("embi", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func13")] () => embi(Ꮡei.Value));
    var fʗ1 = f;
    run("fn", many, [GoFunc("all.func14")] () => fn(fʗ1));
    run("str", many, [GoFunc("all.func15")] () => str(s));
    var rʗ4 = r;
    run("expr", many, [GoFunc("all.func16")] () => expr(rʗ4));
    var rʗ5 = r;
    run("deferred", many, [GoFunc("all.func17")] () => deferred(rʗ5));
    var rʗ6 = r;
    run("ref variable", many, [GoFunc("all.func18")] () => reft(rʗ6));
    var bʗ3 = b;
    run("box variable", many, [GoFunc("all.func19")] () => boxt(bʗ3));
    run("val variable", many, [GoFunc("all.func20")] () => valt(Ꮡv.Value));
    run("valp variable", many, [GoFunc("all.func21")] () => valpt(Ꮡv));
    var gʗ2 = g;
    run("gen variable", many, [GoFunc("all.func22")] () => gent(gʗ2));
    var eʗ2 = e;
    run("emb variable", many, [GoFunc("all.func23")] () => embt(eʗ2));
    var fʗ2 = f;
    run("fn variable", many, [GoFunc("all.func24")] () => fnt(fʗ2));
    var rʗ7 = r;
    run("ref deep variable", many, [GoFunc("all.func25")] () => refdt(rʗ7));
    run("val deep variable", many, [GoFunc("all.func26")] () => valdt(Ꮡv));
    foreach (var (i, x) in range(append(lib.Hidden(), (lib.Sink)(new lib.RefжSink(r)), (lib.Sink)(new lib.BoxжSink(b)), (lib.Sink)(v), (lib.Sink)(new lib.ValжSink(Ꮡv)), (lib.Sink)(new lib_FnᴠSink(f)), (lib.Sink)(s), (lib.Sink)(new lib.GenжSink<@string>(g)), (lib.Sink)(new lib.EmbжSink(e)), (lib.Sink)(eb), (lib.Sink)(ei), (lib.Sink)(new lib_EmbIжSink(Ꮡei))))) {
        var xʗ1 = x;
        run(fmt.Sprintf("sink %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func27")] () => sink(xʗ1));
        var xʗ2 = x;
        run(fmt.Sprintf("tail %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func28")] () => tail(xʗ2));
        var xʗ3 = x;
        run(fmt.Sprintf("assert %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func29")] () => assertS(xʗ3));
        var xʗ4 = x;
        run(fmt.Sprintf("anon %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func30")] () => anon(xʗ4));
        var xʗ5 = x;
        run(fmt.Sprintf("own sink %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func31")] () => lib.OwnSink(xʗ5));
    }
    foreach (var (i, x) in range(append(lib.HiddenMulti(), (lib.Multi)(new lib.RefжMulti(r)), (lib.Multi)(new lib.BoxжMulti(b)), (lib.Multi)(v), (lib.Multi)(new lib.ValжMulti(Ꮡv))))) {
        var xʗ6 = x;
        run(fmt.Sprintf("multi %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func32")] () => multi(xʗ6));
        var xʗ7 = x;
        run(fmt.Sprintf("own multi %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func33")] () => lib.OwnMulti(xʗ7));
    }
    foreach (var (i, x) in range(append(lib.HiddenDeep(), (lib.Deep)(new lib.RefжDeep(r)), (lib.Deep)(new lib.BoxжDeep(b)), (lib.Deep)(v), (lib.Deep)(new lib.ValжDeep(Ꮡv))))) {
        var xʗ8 = x;
        run(fmt.Sprintf("deep %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func34")] () => deep(xʗ8));
        var xʗ9 = x;
        run(fmt.Sprintf("own deep %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func35")] () => lib.OwnDeep(xʗ9));
    }
    var rʗ8 = r;
    run("own ref", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func36")] () => lib.OwnRef(rʗ8));
    var bʗ4 = b;
    run("own box", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func37")] () => lib.OwnBox(bʗ4));
    run("own val", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func38")] () => lib.OwnVal(Ꮡv.Value));
    run("own valp", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func39")] () => lib.OwnValP(Ꮡv));
    run("own gen", many, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func40")] () => lib.OwnGen(Ꮡ(new lib.Gen<nint>())));
}

internal static void main() {
    all(1);
    slice<@string> names = default;
    foreach (var (n, _) in lib.Seen) {
        names = append(names, n);
    }
    sort.Strings(names);
    foreach (var (_, n) in range(names)) {
        fmt.Println("once", n, lib.Seen[n]);
    }
    clear(lib.Seen);
    all(400);
    foreach (var (_, n) in range(names)) {
        fmt.Println("many", n, lib.Seen[n]);
    }
    ref var lb = ref heap(new strings.Builder(), out var Ꮡlb);
    ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
    var (l, sl) = (Δlog.New(new strings_BuilderжWriter(Ꮡlb), "", Δlog.Lshortfile), slog.New(new slog.TextHandlerжHandler(slog.NewTextHandler(new strings_BuilderжWriter(Ꮡsb), Ꮡ(new slog.HandlerOptions(AddSource: true))))));
    for (nint i = 0; i < 20000; i++) {
        stdlog(l);
        stdslog(sl);
        stdslogt(sl);
    }
    fmt.Println("log", lines(Ꮡlb, [GoFunc("main.func1")] (@string s) => s));
    fmt.Println("slog", lines(Ꮡsb, [GoFunc("main.func2")] (@string s) => {
        nint i = strings.Index(s, "main.go");
        return s.slice(i);
    }));
}

} // end main_package

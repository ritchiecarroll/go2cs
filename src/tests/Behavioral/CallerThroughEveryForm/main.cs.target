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

internal static nint embi(lib.EmbI e) {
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

internal static nint stdlog(ж<Δlog.Logger> l) {
    l.Println("x");
    return 1;
}

internal static nint stdslog(ж<slog.Logger> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.Info("x");
    return 1;
}

internal static void run(@string name, nint k, Func<nint> f) {
    lib.Shape = name;
    for (nint i = 0; i < k; i++) {
        f();
    }
}

internal static @string lines(ж<strings.Builder> Ꮡb, Func<@string, @string> cut) {
    ref var b = ref Ꮡb.DerefOrNull();

    var m = new map<@string, nint>{};
    foreach (var (_, l) in range(strings.Split(strings.TrimSpace(b.String()), "\n"))) {
        m[cut(l)]++;
    }
    return fmt.Sprint(m);
}

internal static void all(nint k) {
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
    run("ref", k, [GoFunc("all.func2")] () => @ref(rʗ1));
    var rʗ2 = r;
    run("refv", k, [GoFunc("all.func3")] () => refv(rʗ2.Value));
    var rʗ3 = r;
    run("ref deep", k, [GoFunc("all.func4")] () => refd(rʗ3));
    var bʗ1 = b;
    run("box", k, [GoFunc("all.func5")] () => box(bʗ1));
    var bʗ2 = b;
    run("box deep", k, [GoFunc("all.func6")] () => boxd(bʗ2));
    run("val", k, [GoFunc("all.func7")] () => val(Ꮡv.Value));
    run("valp", k, [GoFunc("all.func8")] () => valp(Ꮡv));
    run("val deep", k, [GoFunc("all.func9")] () => vald(Ꮡv));
    var gʗ1 = g;
    run("gen", k, [GoFunc("all.func10")] () => gen(gʗ1));
    var eʗ1 = e;
    run("emb", k, [GoFunc("all.func11")] () => emb(eʗ1));
    var ebʗ1 = eb;
    run("embp", k, [GoFunc("all.func12")] () => embp(ebʗ1));
    run("embi", k, [GoFunc("all.func13")] () => embi(Ꮡei.Value));
    var fʗ1 = f;
    run("fn", k, [GoFunc("all.func14")] () => fn(fʗ1));
    run("str", k, [GoFunc("all.func15")] () => str(s));
    var rʗ4 = r;
    run("expr", k, [GoFunc("all.func16")] () => expr(rʗ4));
    var rʗ5 = r;
    run("deferred", k, [GoFunc("all.func17")] () => deferred(rʗ5));
    foreach (var (i, x) in range(append(lib.Hidden(), (lib.Sink)(new lib.RefжSink(r)), (lib.Sink)(new lib.BoxжSink(b)), (lib.Sink)(v), (lib.Sink)(new lib.ValжSink(Ꮡv)), (lib.Sink)(new lib_FnᴠSink(f)), (lib.Sink)(s), (lib.Sink)(new lib.GenжSink<@string>(g)), (lib.Sink)(new lib.EmbжSink(e)), (lib.Sink)(eb), (lib.Sink)(ei), (lib.Sink)(new lib_EmbIжSink(Ꮡei))))) {
        var xʗ1 = x;
        run(fmt.Sprintf("sink %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func18")] () => sink(xʗ1));
        var xʗ2 = x;
        run(fmt.Sprintf("tail %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func19")] () => tail(xʗ2));
        var xʗ3 = x;
        run(fmt.Sprintf("assert %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func20")] () => assertS(xʗ3));
        var xʗ4 = x;
        run(fmt.Sprintf("anon %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func21")] () => anon(xʗ4));
        var xʗ5 = x;
        run(fmt.Sprintf("own sink %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func22")] () => lib.OwnSink(xʗ5));
    }
    foreach (var (i, x) in range(append(lib.HiddenMulti(), (lib.Multi)(new lib.RefжMulti(r)), (lib.Multi)(new lib.BoxжMulti(b)), (lib.Multi)(v), (lib.Multi)(new lib.ValжMulti(Ꮡv))))) {
        var xʗ6 = x;
        run(fmt.Sprintf("multi %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func23")] () => multi(xʗ6));
        var xʗ7 = x;
        run(fmt.Sprintf("own multi %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func24")] () => lib.OwnMulti(xʗ7));
    }
    foreach (var (i, x) in range(append(lib.HiddenDeep(), (lib.Deep)(new lib.RefжDeep(r)), (lib.Deep)(new lib.BoxжDeep(b)), (lib.Deep)(v), (lib.Deep)(new lib.ValжDeep(Ꮡv))))) {
        var xʗ8 = x;
        run(fmt.Sprintf("deep %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func25")] () => deep(xʗ8));
        var xʗ9 = x;
        run(fmt.Sprintf("own deep %02d %T"u8, i, x), k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func26")] () => lib.OwnDeep(xʗ9));
    }
    var rʗ6 = r;
    run("own ref", k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func27")] () => lib.OwnRef(rʗ6));
    var bʗ3 = b;
    run("own box", k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func28")] () => lib.OwnBox(bʗ3));
    run("own val", k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func29")] () => lib.OwnVal(Ꮡv.Value));
    run("own valp", k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func30")] () => lib.OwnValP(Ꮡv));
    run("own gen", k, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all.func31")] () => lib.OwnGen(Ꮡ(new lib.Gen<nint>())));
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
    for (nint i = 0; i < 400; i++) {
        stdlog(l);
        stdslog(sl);
    }
    fmt.Println("log", lines(Ꮡlb, [GoFunc("main.func1")] (@string s) => s));
    fmt.Println("slog", lines(Ꮡsb, [GoFunc("main.func2")] (@string s) => {
        nint i = strings.Index(s, "main.go");
        return s.slice(i);
    }));
}

} // end main_package

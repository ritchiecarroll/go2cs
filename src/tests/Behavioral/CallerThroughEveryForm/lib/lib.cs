namespace go.CallerThroughEveryForm;

using fmt = fmt_package;
using runtime = runtime_package;
using strings = strings_package;
using ꓸꓸꓸany = variadic<any>;

partial class lib_package {

public static readonly ж<map<@string, map<@string, nint>>> ᏑSeen = new StaticBox<map<@string, map<@string, nint>>>(new map<@string, map<@string, nint>>{});
public static ref map<@string, map<@string, nint>> Seen => ref ((StaticBox<map<@string, map<@string, nint>>>)ᏑSeen).ValueSlot;
public static readonly ж<@string> ᏑShape = new StaticBox<@string>(default(@string));
public static ref @string Shape => ref ((StaticBox<@string>)ᏑShape).ValueSlot;

internal static void note(uintptr pc, @string @file, nint line, bool ok) {
    @string name = "?";
    var f = runtime.FuncForPC(pc); if (f != nil) {
        name = f.Name();
    }
    @string k = fmt.Sprintf("%s %s:%d %v"u8, name, @file.slice(strings.LastIndex(@file, "/") + 1), line, ok);
    if (Seen[Shape] == nil) {
        Seen[Shape] = new map<@string, nint>{};
    }
    builtin.MapRef(Seen[Shape])[k]++;
}

partial interface Sink {
    nint Info(@string msg);
}
partial interface Multi {
    nint Infof(@string format, params ꓸꓸꓸany argsʗp);
}
partial interface Deep {
    nint Outer(@string msg);
}

partial struct Ref {
    internal nint n;
}

internal static partial nint Info⁔(/*this*/ ref Ref r, @string msg) {
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = runtime.Caller(1);
    note(ᴛ1, ᴛ2, ᴛ3, ᴛ4);
    r.n += len(msg);
    return r.n;
}

internal static partial nint Infof⁔(/*this*/ ref Ref r, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (ᴛ5, ᴛ6, ᴛ7, ᴛ8) = runtime.Caller(1);
    note(ᴛ5, ᴛ6, ᴛ7, ᴛ8);
    r.n += len(args);
    return r.n;
}
internal static partial nint Outer⁔(/*this*/ ref Ref r, @string msg) { return r.inner(msg) + 1; }

internal static partial nint inner⁔(/*this*/ ref Ref r, @string msg) {
    var (ᴛ9, ᴛ10, ᴛ11, ᴛ12) = runtime.Caller(2);
    note(ᴛ9, ᴛ10, ᴛ11, ᴛ12);
    return len(msg);
}

partial struct Box {
    internal nint n;
    internal ж<Box> self;
    internal ж<nint> pn;
}

internal static partial nint Info⁔(/*this*/ ж<Box> Ꮡb, @string msg) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.self = Ꮡb;
    b.pn = Ꮡb.Ꮡn;
    var (ᴛ13, ᴛ14, ᴛ15, ᴛ16) = runtime.Caller(1);
    note(ᴛ13, ᴛ14, ᴛ15, ᴛ16);
    b.pn.Value += len(msg);
    return b.n;
}
internal static partial nint Infof⁔(/*this*/ ж<Box> Ꮡb, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();
    ref var b = ref Ꮡb.DerefOrNull();

    b.self = Ꮡb;
    b.pn = Ꮡb.Ꮡn;
    var (ᴛ17, ᴛ18, ᴛ19, ᴛ20) = runtime.Caller(1);
    note(ᴛ17, ᴛ18, ᴛ19, ᴛ20);
    return len(args);
}

internal static partial nint Outer⁔(/*this*/ ж<Box> Ꮡb, @string msg) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.self = Ꮡb;
    b.pn = Ꮡb.Ꮡn;
    return Ꮡb.inner(msg) + 1;
}

internal static partial nint inner⁔(/*this*/ ж<Box> Ꮡb, @string msg) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.pn = Ꮡb.Ꮡn;
    var (ᴛ21, ᴛ22, ᴛ23, ᴛ24) = runtime.Caller(2);
    note(ᴛ21, ᴛ22, ᴛ23, ᴛ24);
    return len(msg);
}

partial struct Val {
    internal nint n;
}

internal static partial nint Info⁔(/*this*/ Val v, @string msg) {
    var (ᴛ25, ᴛ26, ᴛ27, ᴛ28) = runtime.Caller(1);
    note(ᴛ25, ᴛ26, ᴛ27, ᴛ28);
    return v.n + len(msg);
}

internal static partial nint Infof⁔(/*this*/ Val v, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (ᴛ29, ᴛ30, ᴛ31, ᴛ32) = runtime.Caller(1);
    note(ᴛ29, ᴛ30, ᴛ31, ᴛ32);
    return v.n + len(args);
}

internal static partial nint Outer⁔(/*this*/ Val v, @string msg) { return v.inner(msg) + 1; }

internal static partial nint inner⁔(/*this*/ Val v, @string msg) {
    var (ᴛ33, ᴛ34, ᴛ35, ᴛ36) = runtime.Caller(2);
    note(ᴛ33, ᴛ34, ᴛ35, ᴛ36);
    return len(msg);
}

public delegate nint Fn(@string _);

internal static partial nint Info⁔(/*this*/ Fn f, @string msg) {
    var (ᴛ37, ᴛ38, ᴛ39, ᴛ40) = runtime.Caller(1);
    note(ᴛ37, ᴛ38, ᴛ39, ᴛ40);
    return f(msg);
}

partial struct Str /*@string*/;

internal static partial nint Info⁔(/*this*/ Str s, @string msg) {
    var (ᴛ41, ᴛ42, ᴛ43, ᴛ44) = runtime.Caller(1);
    note(ᴛ41, ᴛ42, ᴛ43, ᴛ44);
    return len(s) + len(msg);
}

partial struct Gen<T> {
    internal T v;
    internal nint n;
}

internal static partial nint Info⁔<T>(/*this*/ ref Gen<T> g, @string msg) {
    var (ᴛ45, ᴛ46, ᴛ47, ᴛ48) = runtime.Caller(1);
    note(ᴛ45, ᴛ46, ᴛ47, ᴛ48);
    g.n++;
    return g.n;
}

partial struct Emb {
    /*embed*/ public Ref Ref;
    internal nint x;
}
partial struct EmbP {
    /*embed*/ public ж<Box> Box;
}
partial struct EmbI {
    /*embed*/ public Sink Sink;
}

partial struct Front {
    internal Sink s;
}

internal static partial nint Info⁔(/*this*/ ref Front f, @string msg) {
    if (f.s == nil) {
        return 0;
    }
    return f.s.Info(msg) + 1;
}

public static slice<Sink> Hidden() {
    return new Sink[]{new RefжSink(Ꮡ(new Ref())), new BoxжSink(Ꮡ(new Box())), new Val(), new ValжSink(Ꮡ(new Val())), new FnᴠSink(new Fn([GoFunc("Hidden.func1")] (@string s) => len(s))), ((Str)(@string)"x"), new GenжSink<nint>(Ꮡ(new Gen<nint>())), new GenжSink<@string>(Ꮡ(new Gen<@string>())), new EmbжSink(Ꮡ(new Emb())), new EmbPжSink(Ꮡ(new EmbP(Ꮡ(new Box())))), new EmbI(new RefжSink(Ꮡ(new Ref())))}.slice();
}
public static slice<Multi> HiddenMulti() { return [new RefжMulti(Ꮡ(new Ref())), new BoxжMulti(Ꮡ(new Box())), new Val(), new ValжMulti(Ꮡ(new Val()))]; }
public static slice<Deep> HiddenDeep() { return [new RefжDeep(Ꮡ(new Ref())), new BoxжDeep(Ꮡ(new Box())), new Val(), new ValжDeep(Ꮡ(new Val()))]; }

public static partial nint OwnSink(Sink s) {
    nint n = s.Info("own");
    return n + 1;
}

public static partial nint OwnMulti(Multi s) {
    nint n = s.Infof("own", (nint)1, (nint)2);
    return n + 1;
}

public static partial nint OwnDeep(Deep s) {
    nint n = s.Outer("own");
    return n + 1;
}

public static partial nint OwnRef(ж<Ref> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.Info("own");
    return n + 1;
}

public static partial nint OwnBox(ж<Box> b) {
    nint n = b.Info("own");
    return n + 1;
}

public static partial nint OwnVal(Val v) {
    nint n = v.Info("own");
    return n + 1;
}

public static partial nint OwnValP(ж<Val> v) {
    nint n = v.Info("own");
    return n + 1;
}

public static partial nint OwnGen(ж<Gen<nint>> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    nint n = g.Info("own");
    return n + 1;
}

} // end lib_package

namespace go;

using fmt = fmt_package;
using Δlog = log_package;
using filepath = path.filepath_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using path;
using Δio = io_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static partial @string frames(nint skip) {
    var pc = new slice<uintptr>(20);
    var fs = runtime.CallersFrames(pc.slice(0, runtime.Callers(skip + 2, pc)));
    slice<@string> s = default;
    for (;;) {
        var (f, more) = fs.Next();
        if (strings.HasPrefix(f.Function, "runtime.")) {
            break;
        }
        s = append(s, fmt.Sprintf("%s:%s:%d"u8, f.Function, filepath.Base(f.File), f.Line));
        if (!more) {
            break;
        }
    }
    return strings.Join(s, " < ");
}

partial struct T {
    internal nint n;
}

public static void Ptr(this ref T t, nint a) {
    t.n += a;
    var evalᴛ1 = frames(0);
    fmt.Println("  ", t.n, evalᴛ1);
}

public static void Var(this ref T t, params ꓸꓸꓸnint aʗp) {
    var a = aʗp.sslice();

    t.n += len(a);
    var evalᴛ1 = frames(0);
    fmt.Println("  ", t.n, evalᴛ1);
}

public static void None(this ref T t) {
    t.n++;
    var evalᴛ1 = frames(0);
    fmt.Println("  ", t.n, evalᴛ1);
}

public static nint Ret(this ref T t, nint a, nint b) {
    fmt.Println("  ", frames(0));
    return t.n + a + b;
}

public static void Val(this T t, nint a) { fmt.Println("  ", t.n + a, frames(0)); }

public static partial void Line(this ж<T> Ꮡt, @string msg, params ꓸꓸꓸnint _ʗp) {
    var (_, @file, line, ok) = runtime.Caller(4); if (ok && Ꮡt != quiet) {
        fmt.Println("  ", strings.TrimSpace(msg), filepath.Base(@file), line);
    }
}

internal static ж<T> quiet = Ꮡ(new T());

partial struct writer {
    internal Actionꓸꓸꓸ<@string, nint> f;
}

internal static partial (nint, error) Write(this ref writer w, slice<byte> p) {
    w.f((@string)p);
    return (len(p), default);
}

partial interface I {
    void Ptr(nint _);
}

partial struct Outer_in /*dyn*/ {
    /*embed*/ public T T;
}

partial struct Outer {
    /*embed*/ public ж<T> T;
    internal Outer_in @in;
}

partial struct G<E> {
    internal E e;
}

public static void Set<E>(this ref G<E> g, E e) {
    assign(ref g.e, e);
    var evalᴛ1 = frames(0);
    fmt.Println("  ", (g.e.ΔCopy()).OrTypedNilOf(), evalᴛ1);
}

public static void Get<E>(this G<E> g, E e) {
    e = e.ΔCopy();

    fmt.Println("  ", (e).OrTypedNilOf(), frames(0));
}

partial struct holder {
    internal Action<nint> f;
    internal Action none;
}

internal static partial void call(Action<nint> f) { f(1); }

internal static @string name(any f) { return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name(); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object entryˢ = (@string)"entry"u8;
private static readonly object warmˢ = (@string)"warm"u8;

internal static void main() {
    var t = Ꮡ(new T());
    fmt.Println("variable");
    
    var tʗ1 = t;
    var f = [GoWrapper("(*T).Ptr-fm")] (nint p1) => tʗ1.Ptr(p1);
    f(1);
    call(f);
    fmt.Println("variable, ...");
    
    var tʗ2 = t;
    Actionꓸꓸꓸ<nint> v = [GoWrapper("(*T).Var-fm")] (params ꓸꓸꓸnint p1) => tʗ2.Var(p1);
    v(1, 2);
    v();
    fmt.Println("no parameter");
    
    var tʗ3 = t;
    var n = [GoWrapper("(*T).None-fm")] () => tʗ3.None();
    n();
    fmt.Println("result");
    
    var tʗ4 = t;
    var r = [GoWrapper("(*T).Ret-fm")] (nint p1, nint p2) => tʗ4.Ret(p1, p2);
    fmt.Println("  ", r(1, 2));
    fmt.Println("field");
    var h = new holder();
    var tʗ5 = t;
        h.f = [GoWrapper("(*T).Ptr-fm")] (nint p1) => tʗ5.Ptr(p1);
    var tʗ6 = t;
        h.none = [GoWrapper("(*T).None-fm")] () => tʗ6.None();
    h.f(1);
    h.none();
    var h2 = new holder(f: t.Ptr, none: t.None);
    h2.f(1);
    h2.none();
    fmt.Println("var declaration");
    Action<nint> d = t.Ptr;
    d(1);
    fmt.Println("argument");
    call(t.Ptr);
    fmt.Println("addressable value");
    ref var w = ref heap(new T(), out var Ꮡw);
    var wf = Ꮡw.Ptr;
    wf(1);
    fmt.Println("value receiver");
    var recvʗ1 = ~t;
    
    var tʗ7 = t;
    var vf = [GoWrapper("T.Val-fm")] (nint p1) => recvʗ1.Val(p1);
    vf(1);
    fmt.Println("interface");
    I i = new TжI(t);
    
    var iʗ1 = i;
    var ifn = iʗ1.Ptr;
    ifn(1);
    call(i.Ptr);
    fmt.Println("promoted");
    ref var o = ref heap<Outer>(new Outer(T: t), out var Ꮡo);
    var recvʗ2 = o.T;
    var of = recvʗ2.Ptr;
    of(1);
    var oi = Ꮡo.Ꮡin.Ptr;
    oi(1);
    var po = Ꮡo;
    var recvʗ3 = po.Value.T;
    
    var poʗ1 = po;
    var pf = [GoWrapper("(*T).Ptr-fm")] (nint p1) => recvʗ3.Ptr(p1);
    pf(1);
    fmt.Println("generic");
    var g = Ꮡ(new G<@string>());
    
    var gʗ1 = g;
    var gs = [GoWrapper("(*G[...]).Set-fm", TypeArguments = "string")] (@string p1) => gʗ1.Set(p1);
    gs("x");
    var recvʗ4 = ~g;
    
    var gʗ2 = g;
    var gg = [GoWrapper("G[...].Get-fm", TypeArguments = "string")] (@string p1) => recvʗ4.Get(p1);
    gg("y");
    fmt.Println("a writer that counts frames");
    var recvʗ5 = (Ꮡ(new T()));
    Actionꓸꓸꓸ<@string, nint> w1 = [GoWrapper("(*T).Line-fm")] (@string p1, params ꓸꓸꓸnint p2) => recvʗ5.Line(p1, p2);
    Δlog.New(new writerжWriter(Ꮡ(new writer(w1))), "", 0).Print(entryˢ);
    for (nint iΔ1 = 0; iΔ1 < 200; iΔ1++) {
        Δlog.New(new writerжWriter(Ꮡ(new writer(quiet.Line))), "", 0).Print(warmˢ);
    }
    Δlog.New(new writerжWriter(Ꮡ(new writer(w1))), "", 0).Print(entryˢ);
    fmt.Println("names");
    foreach (var (_, x) in range(slice<any>([(f).OrTypedNilFunc(), (Actionꓸꓸꓸ<nint>)((v).OrTypedNilFunc()), (n).OrTypedNilFunc(), (r).OrTypedNilFunc(), (d).OrTypedNilFunc(), (wf).OrTypedNilFunc(), (vf).OrTypedNilFunc(), (ifn).OrTypedNilFunc(), (of).OrTypedNilFunc(), (oi).OrTypedNilFunc(), (pf).OrTypedNilFunc(), (gs).OrTypedNilFunc(), (gg).OrTypedNilFunc()]))) {
        fmt.Println("  ", name(x));
    }
    
    var tʗ8 = t;
    var f2 = [GoWrapper("(*T).Ptr-fm")] (nint p1) => tʗ8.Ptr(p1);
    fmt.Println("one number", reflect.ValueOf((f).OrTypedNilFunc()).Pointer() == reflect.ValueOf((f2).OrTypedNilFunc()).Pointer(), reflect.ValueOf((f).OrTypedNilFunc()).Pointer() == reflect.ValueOf((n).OrTypedNilFunc()).Pointer());
}

} // end main_package

namespace go;

using context = context_package;
using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using errsink = InterfaceAsTypeArgument.errsink_package;
using proxysink = InterfaceAsTypeArgument.proxysink_package;
using InterfaceAsTypeArgument;

partial class main_package {

partial interface TraceSink {
    void Put(context.Context _Δp0, @string _Δp1);
}

partial struct trace {
    internal slice<@string> lines;
}

internal static void Put(this ref trace t, context.Context _, @string s) { t.lines = append(t.lines, s); }

partial struct count /*num:nint*/;

internal static void Put(this count c, context.Context _, @string s) { fmt.Println("count", (nint)c, s); }

internal static partial ж<proxysink.Proxy<T>> setupSink<T, S, SΔBackend>(context.Context ctx, S sink, Func<S, bool> isNop)
    where SΔBackend : struct, proxysinkꓸBackendΔshape<S, T>
{
    sink = sink.ΔCopy();

    if (isNop(sink)) {
        fmt.Printf("nop %T\n"u8, (sink.ΔCopy()).OrTypedNilOf());
        return default;
    }
    return proxysink.New<T>(((any)(sink).OrTypedNilOf())?._<proxysink.Backend<T>>());
}

internal static partial void putAll<T, S, SΔBackend>(context.Context ctx, S sink, params variadic<T> vsʗp)
    where SΔBackend : struct, proxysinkꓸBackendΔshape<S, T>
{
    var vs = vsʗp.sslice();
    sink = sink.ΔCopy();

    foreach (var (_, v) in range(vs)) {
        SΔBackend.Put(sink, ctx, v);
    }
    fmt.Printf("%T\n"u8, (sink).OrTypedNilOf());
}

internal partial interface readAll_R /*dyn*/ :
    Δio.Reader
{
}

internal static @string readAll<R, RΔreadAll_R>(R r)
    where RΔreadAll_R : struct, readAll_RΔshape<R>
{
    r = r.ΔCopy();

    var (b, err) = Δio.ReadAll(((any)(r.ΔCopy()).OrTypedNilOf())?._<Δio.Reader>());
    return fmt.Sprintf("%T %s %v"u8, (r).OrTypedNilOf(), b, err);
}

partial interface sized :
    Δio.Reader
{
    nint Len();
}

internal partial interface remaining_R /*dyn*/ {
    nint Len();
}

internal static partial nint remaining<R, RΔremaining_R>(R r)
    where RΔremaining_R : struct, remaining_RΔshape<R>
{ return RΔremaining_R.Len(r); }

partial struct sink<T, S, SΔBackend>
    where SΔBackend : struct, proxysinkꓸBackendΔshape<S, T>
{
    internal S s;
    internal nint n;
}

internal static partial void put<T, S, SΔBackend>(this ref sink<T, S, SΔBackend> k, context.Context ctx, T v)
    where SΔBackend : struct, proxysinkꓸBackendΔshape<S, T>
{
    v = v.ΔCopy();

    k.n++;
    SΔBackend.Put(k.s, ctx, v);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string concreteˢ = "concrete"u8;
private static readonly @string pointerˢ = "pointer"u8;

internal static partial void main() { GoFrame ᒐ = default; try {
    var ctx = context.Background();

    var p = setupSink<error, errsink.Interface, proxysinkꓸBackendΔshapeDyn<errsink.Interface, error>>(ctx, errsink.NewPrinter(), [GoFunc("main.func1")] (errsink.Interface s) => s == nil);
    p.Put(ctx, errors.New("one"));
    p.Put(ctx, (error)(default));
    fmt.Println(p.Run(ctx), p.Run(ctx));

    fmt.Println(setupSink<error, errsink.Interface, proxysinkꓸBackendΔshapeDyn<errsink.Interface, error>>(ctx, default, [GoFunc("main.func2")] (errsink.Interface s) => s == nil) == nil);
    fmt.Println(setupSink<error, errsink.Interface, proxysinkꓸBackendΔshapeDyn<errsink.Interface, error>>(ctx, errsink.NewNop(), [GoFunc("main.func3")] (errsink.Interface s) => {
        var (_, ok) = s._<errsink.Nop>(ᐧ);
        return ok;
    }) == nil);

    var tr = Ꮡ(new trace());
    var q = setupSink<@string, TraceSink, proxysinkꓸBackendΔshapeDyn<TraceSink, @string>>(ctx, new traceжTraceSink(tr), [GoFunc("main.func4")] (TraceSink s) => s == nil);
    q.Put(ctx, (@string)"a");
    fmt.Println(q.Run(ctx), tr.lines);

    putAll<@string, TraceSink, proxysinkꓸBackendΔshapeDyn<TraceSink, @string>>(ctx, new traceжTraceSink(tr), (@string)"b", (@string)"c");
    Actionꓸꓸꓸ<context.Context, TraceSink, @string> f = putAll<@string, TraceSink, proxysinkꓸBackendΔshapeDyn<TraceSink, @string>>;
    f(ctx, (count)3, "d");
    fmt.Println(len(tr.lines));

    putAll<@string, count, proxysinkꓸBackendΔshapeOf<count, @string>>(ctx, (count)7, concreteˢ);
    putAll<@string, ж<trace>, traceжproxysinkꓸBackendΔshape>(ctx, tr, pointerˢ);
    var r = setupSink<@string, count, proxysinkꓸBackendΔshapeOf<count, @string>>(ctx, (count)9, [GoFunc("main.func5")] (count c) => c == 0);
    r.Put(ctx, (@string)"e");
    fmt.Println(r.Run(ctx), tr.lines);

    Δio.Reader rd = new strings_ReaderжReader(strings.NewReader("text"));
    fmt.Println(readAll<Δio.Reader, readAll_RΔshapeDyn<Δio.Reader>>(rd));
    fmt.Println(readAll<ж<strings.Reader>, stringsꓸReaderжreadAll_RΔshape>(strings.NewReader("pointer")));
    sized sz = new strings_Readerжsized(strings.NewReader("sized"));
    fmt.Println(remaining<sized, remaining_RΔshapeDyn<sized>>(sz), readAll<sized, readAll_RΔshapeDyn<sized>>(sz), remaining<sized, remaining_RΔshapeDyn<sized>>(sz));

    var k = Ꮡ(new sink<@string, TraceSink, proxysinkꓸBackendΔshapeDyn<TraceSink, @string>>(s: ((count)11)));
    k.put(ctx, (@string)"f");
    k.s = new traceжTraceSink(tr);
    k.put(ctx, (@string)"g");
    fmt.Println(k.n, tr.lines);

    defer([GoFunc("main.func6")] () => {
        fmt.Println("nil", recover() != nil);
    }, ref ᒐ);
    putAll<@string, TraceSink, proxysinkꓸBackendΔshapeDyn<TraceSink, @string>>(ctx, default, (@string)"h");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

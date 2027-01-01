namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using reflect = reflect_package;
using strings = strings_package;
using lib = PointerArgumentContainers.lib_package;
using PointerArgumentContainers;

partial class main_package {

partial interface namer {
    @string Name();
}
partial struct p {
    public @string N;
}

internal static @string Name(this ref p x) { return x.N; }
internal static @string String(this ref p x) { return x.N; }

internal static bool Equal(this ref p x, ж<p> Ꮡy) {
    ref var y = ref Ꮡy.DerefOrNull();

    return x.N == y.N;
}

internal static bool Less(this ref p x, ж<p> Ꮡy) {
    ref var y = ref Ꮡy.DerefOrNull();

    return x.N < y.N;
}

partial interface equaler<T> {
    bool Equal(T _);
}
partial struct lister<T> /*[]T*/;
partial struct pairs<K, T> /*map[K, T]*/;
partial struct anyBox {
    public any A;
}

internal static partial any list<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔnamer.Name(x));
    return slice<T>([x]);
}

internal static partial any eq<T, TΔequaler>(T x)
    where TΔequaler : struct, equalerΔshape<T, T>
{
    x = x.ΔCopy();

    _ = TΔequaler.Equal(x, x);
    return slice<T>([x]);
}

internal static partial any eqPtr<T, TΔequaler>(T xʗp)
    where TΔequaler : struct, equalerΔshape<T, T>
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    _ = TΔequaler.Equal(x, x);
    return Ꮡx;
}

internal partial interface eqInline_T<T> /*dyn*/ {
    bool Equal(T _Δp0);
}

internal static partial any eqInline<T, TΔeqInline_T>(T x)
    where TΔeqInline_T : struct, eqInline_TΔshape<T, T>
{
    x = x.ΔCopy();

    _ = TΔeqInline_T.Equal(x, x);
    return slice<T>([x]);
}

internal partial interface less_T<T> /*dyn*/ {
    bool Less(T _);
}

internal static partial any less<T, TΔless_T>(T a, T b)
    where TΔless_T : struct, less_TΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (TΔless_T.Less(b, a)) {
        (a, b) = (b, a);
    }
    return array<T>([a, b]);
}

internal partial interface inline_T /*dyn*/ {
    @string Name();
}

internal static partial any inline<T, TΔinline_T>(T x)
    where TΔinline_T : struct, inline_TΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔinline_T.Name(x);
    return slice<T>([x]);
}

internal static partial any stringer<T, TΔStringer>(T x)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔStringer.String(x);
    return slice<T>([x]);
}

internal static partial any sliceElem<S, E, EΔnamer>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔnamer : struct, namerΔshape<E>
{
    _ = EΔnamer.Name(s[0]);
    return new slice<E>(builtin.subslice<S, E>(s, 0, 1));
}

internal static partial any generic<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔnamer.Name(x);
    return new lister<T>(new T[]{x}.slice());
}

internal static partial any genMap<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    return new pairs<@string, T>(new map<@string, T>{[TΔnamer.Name(x)] = x});
}

internal static partial any newT<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    _ = TΔnamer.Name(x);
    return @new<T>();
}

internal static partial any typeOf<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    _ = TΔnamer.Name(x);
    return reflect.TypeOf((ж<T>)nil).Elem();
}

internal static partial any variadic<T, TΔnamer>(params variadic<T> xsʗp)
    where TΔnamer : struct, namerΔshape<T>
{
    var xs = xsʗp.slice();

    _ = TΔnamer.Name(xs[0]);
    return xs;
}

internal static partial any field<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔnamer.Name(x);
    return new anyBox(slice<T>([x])).A;
}

internal static partial any assign<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    any a = default;
    _ = TΔnamer.Name(x);
    var xs = slice<T>([x]);
    a = xs;
    return a;
}

internal static partial any index<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    var m = new map<@string, any>{};
    var xs = slice<T>([x.ΔCopy()]);
    m[TΔnamer.Name(x)] = xs;
    return m[TΔnamer.Name(x)];
}

internal static partial any appended<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    var xs = slice<T>([x.ΔCopy()]);
    var @as = append(slice<any>([]), (any)(xs));
    _ = TΔnamer.Name(x);
    return @as[0];
}

internal static partial any sent<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    var xs = slice<T>([x.ΔCopy()]);
    var c = new channel<any>(1);
    c.ᐸꟷ(xs);
    _ = TΔnamer.Name(x);
    return ᐸꟷ(c);
}

internal static partial any /*r*/ panicked<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T> { any r = default; GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer([GoFunc("panicked[...].func1")] () => {
        r = recover();
    }, ref ᒐ);
    var xs = slice<T>([x.ΔCopy()]);
    _ = TΔnamer.Name(x);
    throw panic(xs);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static partial any closure<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    [GoFunc("closure[...].func1")] any f() => slice<T>([x.ΔCopy()]);
    _ = TΔnamer.Name(x);
    return f();
}

internal static any wrap<E>(E x) { return slice<E>([x.ΔCopy()]); }

internal static any wrapPtr<E>(E xʗp) {
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    return Ꮡx;
}

internal static partial any hands<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔnamer.Name(x);
    return wrap(x);
}

internal static partial any handsPtr<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔnamer.Name(x);
    return wrapPtr(x);
}

internal static partial any handsDeep<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{ return handsPtr<T, TΔnamer>(x); }

internal static partial any chans<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    _ = TΔnamer.Name(x);
    return /*<-*/channel<T>.RecvOnly;
}

internal static partial bool compare<T, TΔnamer>(T x, any a)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    _ = TΔnamer.Name(x);
    return AreEqual(a, ((any)array<T>([x])));
}

internal static partial @string typeSwitch<T, TΔnamer>(T x, any a)
    where TΔnamer : struct, namerΔshape<T>
{
    switch (a.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Action<T>>(out var _, ""): {
        return "func";
    }
    case {} ᴛ0 when ᴛ0._<map<@string, slice<T>>>(out var _, []): {
        return "map";
    }
    case {} ᴛ0 when ᴛ0._<ж<T>>(out var _, []): {
        return "ptr"u8 + TΔnamer.Name(x);
    }}

    return "none";
}

internal static partial any reads<R, RΔReader>(R r)
    where RΔReader : struct, ioꓸReaderΔshape<R>
{
    r = r.ΔCopy();

    var b = new slice<byte>(1);
    RΔReader.Read(r, b);
    return slice<R>([r]);
}

internal static partial any reflected<T, TΔnamer>(T xʗp)
    where TΔnamer : struct, namerΔshape<T>
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    _ = TΔnamer.Name(x);
    return reflect.ValueOf(Ꮡx).Elem().Type();
}

internal static partial (@string, bool) mine<T, TΔnamer>(any a)
    where TΔnamer : struct, namerΔshape<T>
{
    var (t, ok) = a._<T>(ᐧ);
    if (!ok) {
        return ("", false);
    }
    return (TΔnamer.Name(t), true);
}
internal static partial (nint n, bool ok) varOf<T, TΔnamer>(any a)
    where TΔnamer : struct, namerΔshape<T>
{
    nint n = default;
    bool ok = default;

    slice<T> xs = default;
    (xs, ok) = a._<slice<T>>(ᐧ, []);
    foreach (var (_, x) in range(xs)) {
        n += len(TΔnamer.Name(x));
    }
    return (n, ok);
}

partial interface failure :
    error
{
    nint Code();
}
partial struct apiError {
    internal nint c;
}

internal static @string Error(this ref apiError a) { return fmt.Sprint("api ", a.c); }
internal static nint Code(this ref apiError a) { return a.c; }

internal static partial @string find<E, EΔfailure>(E like, error err)
    where EΔfailure : struct, failureΔshape<E>
{
    like = like.ΔCopy();

    ref var e = ref heap<E>(like.ΔCopy(), out var Ꮡe);
    if (errors.As(err, Ꮡe)) {
        return EΔfailure.Error(e);
    }
    return EΔfailure.Error(like);
}

partial struct holds {
}

internal static ж<p> Out(this holds _) { return default; }

internal static void @is<W, Wᴀ>(@string name, any a)
    where Wᴀ : IGoArrayDims
{
    var (_, ok) = a._<W>(ᐧ, Wᴀ.Dims);
    fmt.Printf("%s %v %T\n"u8, name, ok, a);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void main() {
    ref var x = ref heap<ж<p>>(Ꮡ(new p("xx")), out var Ꮡx);
    var (ps, ok) = list<ж<p>, pжnamerΔshape>(x)._<slice<ж<p>>>(ᐧ);
    fmt.Println(len(ps), ok);
    @is<slice<ж<p>>, ᴀnone>("eq", eq<ж<p>, pжequalerΔshape>(x));
    @is<ж<ж<p>>, ᴀnone>("eqPtr", eqPtr<ж<p>, pжequalerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("eqInline", eqInline<ж<p>, pжeqInline_TΔshape>(x));
    @is<array<ж<p>>, ᴀ2>("less", less<ж<p>, pжless_TΔshape>(x, x));
    @is<slice<ж<p>>, ᴀnone>("inline", inline<ж<p>, pжinline_TΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("stringer", stringer<ж<p>, pжfmtꓸStringerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("sliceElem", sliceElem<lister<ж<p>>, ж<p>, pжnamerΔshape>(new lister<ж<p>>(new ж<p>[]{x}.slice())));
    @is<lister<ж<p>>, ᴀnone>("generic", generic<ж<p>, pжnamerΔshape>(x));
    @is<pairs<@string, ж<p>>, ᴀnone>("genMap", genMap<ж<p>, pжnamerΔshape>(x));
    @is<ж<ж<p>>, ᴀnone>("new", newT<ж<p>, pжnamerΔshape>(x));
    fmt.Println("typeOf", typeOf<ж<p>, pжnamerΔshape>(x), AreEqual(typeOf<ж<p>, pжnamerΔshape>(x), reflect.TypeOf(x.OrTypedNil())));
    @is<slice<ж<p>>, ᴀnone>("variadic", variadic<ж<p>, pжnamerΔshape>(x, x));
    @is<slice<ж<p>>, ᴀnone>("field", field<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("assign", assign<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("index", index<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("appended", appended<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("sent", sent<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("panicked", panicked<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("closure", closure<ж<p>, pжnamerΔshape>(x));
    @is<slice<ж<p>>, ᴀnone>("hands", hands<ж<p>, pжnamerΔshape>(x));
    @is<ж<ж<p>>, ᴀnone>("handsPtr", handsPtr<ж<p>, pжnamerΔshape>(x));
    @is<ж<ж<p>>, ᴀnone>("handsDeep", handsDeep<ж<p>, pжnamerΔshape>(x));
    @is</*<-*/channel<ж<p>>, ᴀnone>("chans", chans<ж<p>, pжnamerΔshape>(x));
    fmt.Println("compare", compare<ж<p>, pжnamerΔshape>(x, array<ж<p>>([x])), compare<ж<p>, pжnamerΔshape>(x, array<ж<p>>([Ꮡ(new p("y"))])));
    fmt.Println(typeSwitch<ж<p>, pжnamerΔshape>(x, [GoFunc("main.func1")] (ж<p> _) => {
    }), typeSwitch<ж<p>, pжnamerΔshape>(x, new map<@string, slice<ж<p>>>{}), typeSwitch<ж<p>, pжnamerΔshape>(x, Ꮡx), typeSwitch<ж<p>, pжnamerΔshape>(x, (nint)1));
    @is<slice<ж<strings.Reader>>, ᴀnone>("reads", reads<ж<strings.Reader>, stringsꓸReaderжioꓸReaderΔshape>(strings.NewReader("ab")));
    fmt.Println("reflected", reflected<ж<p>, pжnamerΔshape>(x), AreEqual(reflected<ж<p>, pжnamerΔshape>(x), reflect.TypeOf(x.OrTypedNil())));
    var (ᴛ1, ᴛ2) = mine<ж<p>, pжnamerΔshape>(x.OrTypedNil());
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = varOf<ж<p>, pжnamerΔshape>(slice<ж<p>>([x, x]));
    fmt.Println(ᴛ3, ᴛ4);
    @is<slice<ж<p>>, ᴀnone>("Uniq", lib.Uniq<ж<p>, lib.EqΔshapeDyn<ж<p>, ж<p>>>(x, x, Ꮡ(new p("y"))));
    @is<ж<ж<p>>, ᴀnone>("Hold", lib.Hold<ж<p>, lib.Hold_TΔshapeDyn<ж<p>>>(x).AsGoType(typeof(array<any>))._<array<any>>(2)[1]);
    @is<Func<ж<p>, @string>, ᴀnone>("Func", lib.Func<ж<p>, lib.Hold_TΔshapeDyn<ж<p>>>(x));
    fmt.Println(find<ж<apiError>, apiErrorжfailureΔshape>(Ꮡ(new apiError(1)), fmt.Errorf("wrapped: %w"u8, Ꮡ(new apiError(7)))), find<ж<apiError>, apiErrorжfailureΔshape>(Ꮡ(new apiError(1)), errors.New("other")));
    fmt.Println(lib.Is<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new holds()), lib.Which<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new holds()), lib.Is<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(x.OrTypedNil()), lib.Which<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(x.OrTypedNil()));

    siblings();
}

} // end main_package

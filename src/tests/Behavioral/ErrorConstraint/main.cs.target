namespace go;

using errors = errors_package;
using fmt = fmt_package;
using fs = io.fs_package;
using strconv = strconv_package;
using lib = ErrorConstraint.lib_package;
using mid = ErrorConstraint.lib.mid_package;
using ErrorConstraint;
using ErrorConstraint.lib;
using io;

partial class main_package {

partial struct APIError {
    public @string Msg;
}

public static @string Error(this ж<APIError> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    if (Ꮡa == nil) {
        return "nil api error";
    }
    return "api: "u8 + a.Msg;
}

public static error Unwrap(this ref APIError a) { return fs.ErrNotExist; }

partial struct Code /*num:nint*/;

public static @string Error(this Code c) { return "code "u8 + strconv.Itoa((nint)c); }

partial struct Wrapped {
    /*embed*/ public ж<APIError> APIError;
}

partial struct Emb {
    /*embed*/ internal error error;
}

internal static partial @string zero<T, TΔerror>()
    where TΔerror : struct, errorΔshape<T>
{
    T e = builtin.GoZero<T>();
    return TΔerror.Error(e);
}

internal static partial (T e, error err) parse<T, TΔerror>(Action<ж<T>> set)
    where TΔerror : struct, errorΔshape<T>
{
    ref var e = ref heap(builtin.GoZero<T>(), out var Ꮡe);

    set(Ꮡe);
    return (e.ΔCopy(), ((any)(e.ΔCopy()).OrTypedNilOf())?._<error>());
}

internal static partial @string /*s*/ text<T>(T e)
    where T : error
{
    e = e.ΔCopy();

    var f = e.ΔCopy().Error;
    return f() + "|"u8 + fmt.Sprintf("%T"u8, (e).OrTypedNilOf());
}

internal static bool same<T>(T e)
    where T : error
{
    e = e.ΔCopy();

    return AreEqual(((any)(e.ΔCopy()).OrTypedNilOf()), ((any)(e.ΔCopy()).OrTypedNilOf())) && AreEqual(((error)e.ΔCopy()), ((error)e));
}

internal static bool isNil<T>(T e) {
    e = e.ΔCopy();

    return ((any)(e).OrTypedNilOf()) == nil;
}

internal static T pick<T>(map<@string, T> es, @string k) { return es[k].ΔCopy(); }

internal static T first<T>(slice<T> es) { return es[0].ΔCopy(); }

internal static partial @string send<T, TΔerror>(channel<T> c, T e)
    where TΔerror : struct, errorΔshape<T>
{
    e = e.ΔCopy();

    c.ᐸꟷ(e.ΔCopy());
    return TΔerror.Error((ᐸꟷ(c)));
}

internal partial interface both_B /*dyn*/ :
    error
{
    error Unwrap();
}

internal static partial @string both<A, B>(A a, B b)
    where A : error
    where B : both_B
{
    b = b.ΔCopy();

    return a.Error() + b.Error() + b.Unwrap().Error();
}

internal static partial @string rec<T>(nint n, T e)
    where T : error
{
    e = e.ΔCopy();

    if (n == 0) {
        return e.Error();
    }
    return rec(n - 1, e) + "."u8;
}

partial struct list<E, EΔerror>
    where EΔerror : struct, errorΔshape<E>
{
    internal E e;
    internal ж<list<E, EΔerror>> next;
}

internal static partial @string all<E, EΔerror>(this ж<list<E, EΔerror>> Ꮡl)
    where EΔerror : struct, errorΔshape<E>
{
    ref var l = ref Ꮡl.DerefOrNull();

    if (Ꮡl == nil) {
        return "";
    }
    return EΔerror.Error(l.e) + ";"u8 + l.next.all();
}

partial interface Handler<E> 
    /* where E : error (not a C# clause: a pointer does not implement error) */{
    @string Handle(E _);
}

partial struct printer {
}

internal static @string Handle(this printer _, ж<APIError> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    return "handled "u8 + e.Msg;
}

internal static partial @string run<E, EΔerror>(Handler<E> h, E e)
    where EΔerror : struct, errorΔshape<E>
{
    e = e.ΔCopy();

    return h.Handle(e) + EΔerror.Error(e);
}

internal static @string /*s*/ deferred<T>(T e) { @string s = default; GoFrame ᒐ = default; try {
    e = e.ΔCopy();

    defer([GoFunc("deferred[...].func1")] () => {
        s = fmt.Sprint(recover());
    }, ref ᒐ);
    throw panic((e).OrTypedNilOf());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static void main() {
    var a = Ꮡ(new APIError("a"));
    fmt.Println(zero<ж<APIError>, APIErrorжerrorΔshape>(), zero<Code, errorΔshapeOf<Code>>(), lib.Zero<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(), lib.Zero<ж<lib.LibErr>, lib.errorΔshapeDyn<ж<lib.LibErr>>>(), lib.Zero<Code, lib.errorΔshapeDyn<Code>>(), lib.Zero<lib.Plain, lib.errorΔshapeOf<lib.Plain>>());
    var aʗ1 = a;
    var (e, err) = parse<ж<APIError>, APIErrorжerrorΔshape>([GoFunc("main.func1")] (ж<ж<APIError>> pΔ1) => {
        pΔ1.ValueSlot = aʗ1;
    });
    fmt.Println(e == a, AreEqual(err, ((error)new APIErrorжerror(a))), errors.Is(err, fs.ErrNotExist));
    (var c, err) = parse<Code, errorΔshapeOf<Code>>([GoFunc("main.func2")] (ж<Code> pΔ2) => {
        pΔ2.Value = 5;
    });
    fmt.Println(c, err);
    fmt.Println(text<APIErrorжerrorᴾ>(a), text((Code)2), text<Wrappedжerrorᴾ>(Ꮡ(new Wrapped(a))), text(new Wrapped(a)), text(new Emb(new APIErrorжerror(a))), text((error)new APIErrorжerror(a)));
    fmt.Println(same<APIErrorжerrorᴾ>(a), same((Code)1), isNil(a), isNil<ж<APIError>>(nil), isNil<error>(default));
    fmt.Println(pick(new map<@string, ж<APIError>>{["x"] = a}, "x") == a, pick(new map<@string, ж<APIError>>{["x"] = a}, "y") == nil, pick(new map<@string, Code>{["x"] = 3}, "x"));
    var es = slice<ж<APIError>>([a, Ꮡ(new APIError("b"))]);
    fmt.Println(first(es) == a, send<ж<APIError>, APIErrorжerrorΔshape>(new channel<ж<APIError>>(1), a), both<Code, APIErrorжboth_Bᴾ>((Code)1, a), rec<APIErrorжerrorᴾ>(3, a));
    fmt.Println((Ꮡ(new list<ж<APIError>, APIErrorжerrorΔshape>(a, Ꮡ(new list<ж<APIError>, APIErrorжerrorΔshape>(es[1], nil))))).all(), (Ꮡ(new list<Code, errorΔshapeOf<Code>>(4, nil))).all());
    fmt.Println(run<ж<APIError>, APIErrorжerrorΔshape>((Handler<ж<APIError>>)new printer(), a), run<ж<APIError>, APIErrorжerrorΔshape>(new printer(), a));
    fmt.Println(deferred(a), deferred((Code)9));

    fmt.Println(lib.Show<APIErrorжerrorᴾ>(a), lib.Show((Code)7), lib.Show<LibErrжerrorᴾ>(Ꮡ(new lib.LibErr(N: 1))), lib.Show(new lib.Plain(S: "p")), lib.Show<PathErrorжerrorᴾ>(Ꮡ(new fs.PathError(Op: "op", Path: "p", Err: new APIErrorжerror(a)))), lib.Show((error)new APIErrorжerror(a)));
    fmt.Println(lib.Parse<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(""), lib.Parse<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>("x"), lib.Parse<Code, lib.errorΔshapeDyn<Code>>("x"), lib.Parse<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>("x") == nil);
    var b = lib.NewBox<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(a);
    b.Add(es[1]);
    fmt.Println(b.Text(), b.Err == es[1], b.Seen[0] == a, lib.NewBox<Code, lib.errorΔshapeDyn<Code>>((Code)8).Text(), lib.NewBox<ж<lib.LibErr>, lib.errorΔshapeDyn<ж<lib.LibErr>>>(Ꮡ(new lib.LibErr(N: 2))).Text());
    var evalᴛ1 = lib.NewBox<Code, lib.errorΔshapeDyn<Code>>((Code)1);
    fmt.Printf("%T %T %T\n"u8, b.OrTypedNil(), b.Value, evalᴛ1.OrTypedNil());
    var (p, ok) = lib.Collect<nint, ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(new map<nint, ж<APIError>>{[1] = a}, 1);
    fmt.Println(p.Err == a, p.Key, ok);
    fmt.Println(lib.Join<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(a, es[1]), "/", lib.Join<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>(es.ꓸꓸꓸ), "/", lib.Join<Code, lib.errorΔshapeDyn<Code>>((Code)1, (Code)2), "/", lib.Join<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>() == nil);
    var grown = lib.Fill(es, a);
    fmt.Println(len(grown), es[0] == a, grown[2] == a);
    (var got, ok) = lib.As<ж<APIError>>(fmt.Errorf("w: %w"u8, a.OrTypedNil()));
    fmt.Println(got == a, ok);
    fmt.Println(mid.Via<ж<APIError>, mid.errorΔshapeDyn<ж<APIError>>, lib.errorΔshapeDyn<ж<APIError>>>(a), mid.Via<Code, mid.errorΔshapeDyn<Code>, lib.errorΔshapeDyn<Code>>((Code)6), mid.Own(), mid.Via<ж<mid.MidErr>, mid.errorΔshapeDyn<ж<mid.MidErr>>, lib.errorΔshapeDyn<ж<mid.MidErr>>>(Ꮡ(new mid.MidErr())));
    var h = Ꮡ(new mid.Holder<ж<APIError>, mid.errorΔshapeDyn<ж<APIError>>, lib.errorΔshapeDyn<ж<APIError>>>());
    fmt.Println(h.Put(a), h.Err == a);
}

} // end main_package

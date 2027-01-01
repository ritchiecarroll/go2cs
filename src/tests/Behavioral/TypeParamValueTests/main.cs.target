namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = TypeParamValueTests.lib_package;
using TypeParamValueTests;

partial class main_package {

partial interface failure {
    @string Error();
}

partial struct APIError {
    public @string Msg;
}

public static @string Error(this ref APIError a) { return "api "u8 + a.Msg; }

partial struct other {
}

internal static @string Error(this ref other _) { return "other"; }

partial struct code /*num:nint*/;

internal static @string Error(this code c) { return fmt.Sprint("code ", (nint)c); }

internal static partial @string sw<E, EΔfailure>(Func<E> f, any x)
    where EΔfailure : struct, failureΔshape<E>
{
    switch (x.type()) {
    case {} Δy when Δy._<E>(out var y): {
        y = y.ΔCopy();
        return "E "u8 + EΔfailure.Error(y);
    }
    case {} Δy when Δy._<slice<E>>(out var y, []): {
        return fmt.Sprint("[]E ", len(y));
    }}
    return "no "u8 + EΔfailure.Error(f());
}

internal static partial @string ctor<E, EΔfailure>(Func<(E, error)> f, any x)
    where EΔfailure : struct, failureΔshape<E>
{
    switch (x.type()) {
    case {} Δy when Δy._<E>(out var y): {
        y = y.ΔCopy();
        return "E "u8 + EΔfailure.Error(y);
    }}
    var (e, _) = f();
    return fmt.Sprintf("no %T %s"u8, (e.ΔCopy()).OrTypedNilOf(), EΔfailure.Error(e));
}

internal static partial @string @as<E, EΔfailure>(Func<E> mk, error err)
    where EΔfailure : struct, failureΔshape<E>
{
    ref var e = ref heap<E>(mk(), out var Ꮡe);
    if (errors.As(err, Ꮡe)) {
        return "as "u8 + EΔfailure.Error(e);
    }
    return "not";
}

partial interface emb :
    error
{
}

internal static partial @string asOwn<E, EΔfailure>(E v, error err)
    where EΔfailure : struct, failureΔshape<E>
{
    ref var e = ref heap<E>(v.ΔCopy(), out var Ꮡe);
    if (errors.As(err, Ꮡe)) {
        return "as "u8 + EΔfailure.Error(e);
    }
    return "not";
}

internal static partial @string asVar<E, EΔfailure>(E v, error err)
    where EΔfailure : struct, failureΔshape<E>
{
    v = v.ΔCopy();

    ref var e = ref heap(builtin.GoZero<E>(), out var Ꮡe);
    if (errors.As(err, Ꮡe)) {
        return "as "u8 + EΔfailure.Error(e);
    }
    return "not "u8 + EΔfailure.Error(v);
}

internal static partial @string asEmb<E, EΔemb>(E v, error err)
    where EΔemb : struct, embΔshape<E>
{
    ref var e = ref heap<E>(v.ΔCopy(), out var Ꮡe);
    if (errors.As(err, Ꮡe)) {
        return "as "u8 + EΔemb.Error(e);
    }
    return "not";
}

internal static partial @string swErr<E, EΔerror>(Func<E> f, any x)
    where EΔerror : struct, errorΔshape<E>
{
    switch (x.type()) {
    case {} Δy when Δy._<E>(out var y): {
        y = y.ΔCopy();
        return "E "u8 + EΔerror.Error(y);
    }}
    return "no "u8 + EΔerror.Error(f());
}

internal static @string swNone<E>(Func<(E, error)> f, any x) {
    var (_, ok) = x._<E>(ᐧ);
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<E>(out var _): {
        return fmt.Sprint("E ", ok);
    }}

    return fmt.Sprint("no ", ok);
}

internal static partial @string callOne<E>(Func<E> f)
    where E : failure
{ return f().Error(); }

internal static partial @string callTwo<E, C>(Func<C, (E, error)> f, C c)
    where E : failure
{
    var (e, _) = f(c);
    return e.Error();
}

internal static (ж<APIError>, error) newAPI() { return (Ꮡ(new APIError("c")), default); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string twoˢ = "two"u8;

internal static partial void main() {
    var mk = [GoFunc("main.func1")] () => Ꮡ(new APIError("x"));
    var mkc = [GoFunc("main.func2")] code () => 7;
    var mkf = [GoFunc("main.func3")] failure () => ((code)8);
    foreach (var (_, x) in range(slice<any>([mk().OrTypedNil(), Ꮡ(new other()), (code)3, slice<ж<APIError>>([default]), slice<ж<other>>([]), slice<code>([1]), slice<failure>([]), Ꮡ(new lib.Lib()), (nint)3, default]))) {
        fmt.Println(sw<ж<APIError>, APIErrorжfailureΔshape>(mk, x), "|", sw<code, failureΔshapeOf<code>>(mkc, x), "|", sw<failure, failureΔshapeOf<failure>>(mkf, x), "|", ctor<ж<APIError>, APIErrorжfailureΔshape>(newAPI, x), "|", lib.Kind<ж<APIError>, lib.FailureΔshapeDyn<ж<APIError>>>(mk, x), "|", lib.Kind<code, lib.FailureΔshapeDyn<code>>(mkc, x), "|", lib.Self(x));
    }
    var w = fmt.Errorf("w: %w"u8, mk().OrTypedNil());
    fmt.Println(@as<ж<APIError>, APIErrorжfailureΔshape>(mk, new otherжerror(Ꮡ(new other()))), @as<ж<APIError>, APIErrorжfailureΔshape>(mk, w), @as<code, failureΔshapeOf<code>>(mkc, w), @as<code, failureΔshapeOf<code>>(mkc, (code)1));
    fmt.Println(lib.Find<ж<APIError>, lib.FailureΔshapeDyn<ж<APIError>>>(newAPI, new otherжerror(Ꮡ(new other()))), lib.Find<ж<APIError>, lib.FailureΔshapeDyn<ж<APIError>>>(newAPI, w));
    var v = Ꮡ(new APIError("v"));
    foreach (var (_, err) in range(slice<error>([w, new otherжerror(Ꮡ(new other())), ((code)5)]))) {
        fmt.Println(asOwn<ж<APIError>, APIErrorжfailureΔshape>(v, err), "|", asVar<ж<APIError>, APIErrorжfailureΔshape>(v, err), "|", asEmb<ж<APIError>, APIErrorжembΔshape>(v, err), "|", asOwn<code, failureΔshapeOf<code>>((code)1, err), "|", asEmb<code, embΔshapeOf<code>>((code)1, err));
        fmt.Println(swErr<ж<APIError>, APIErrorжerrorΔshape>(mk, err), "|", swErr<code, errorΔshapeOf<code>>(mkc, err), "|", swNone<ж<APIError>>(newAPI, err));
    }
    fmt.Println(swErr<ж<APIError>, APIErrorжerrorΔshape>(mk, (any)v.OrTypedNil()), "|", swNone<ж<APIError>>(newAPI, v.OrTypedNil()));
    fmt.Println(sw<ж<APIError>, APIErrorжfailureΔshape>(mk, Ꮡ(new other())), "|", swNone<ж<APIError>>(newAPI, v.OrTypedNil()), "|", callOne<failure>(builtin.widen<ж<APIError>, failure>(mk, elemᴛ0 => new APIErrorжfailure(elemᴛ0))));
    fmt.Println(callTwo<failure, @string>(builtin.widen<@string, ж<APIError>, failure>([GoFunc("main.func4")] (@string m) => (Ꮡ(new APIError(m)), default), elemᴛ0 => new APIErrorжfailure(elemᴛ0)), twoˢ));
    var one = global::go.golib.GoFuncValue.Of<Func<Func<ж<APIError>>, @string>>("go2cs/TypeParamValueTests.callOne[*go2cs/TypeParamValueTests.APIError]", [GoWrapper("callOne[...]")] (Func<ж<APIError>> ᴛ0) => callOne<failure>(builtin.widen<ж<APIError>, failure>(ᴛ0, elemᴛ0 => new APIErrorжfailure(elemᴛ0))));
    fmt.Println(one(mk));
}

} // end main_package

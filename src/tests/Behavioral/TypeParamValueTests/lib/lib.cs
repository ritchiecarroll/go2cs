namespace go.TypeParamValueTests;

using errors = errors_package;
using fmt = fmt_package;

partial class lib_package {

partial interface Failure {
    @string Error();
}

partial struct Lib {
}

internal static @string Error⁔(/*this*/ ref Lib _) { return "lib"; }

public static partial @string Kind<E, EΔFailure>(Func<E> f, any x)
    where EΔFailure : struct, FailureΔshape<E>
{
    switch (x.type()) {
    case {} Δy when Δy._<E>(out var y): {
        y = y.ΔCopy();
        return "E "u8 + EΔFailure.Error(y);
    }
    case {} Δy when Δy._<slice<E>>(out var y, []): {
        return fmt.Sprint("[]E ", len(y));
    }}
    return "no "u8 + EΔFailure.Error(f());
}

public static partial @string Self(any x) { return Kind<ж<Lib>, LibжFailureΔshape>([GoFunc("Self.func1")] ж<Lib> () => Ꮡ(new Lib()), x); }

public static partial @string Find<E, EΔFailure>(Func<(E, error)> f, error err)
    where EΔFailure : struct, FailureΔshape<E>
{
    ref var e = ref heap<E>(out var Ꮡe);
    (e, _) = f();
    if (errors.As(err, Ꮡe)) {
        return "as "u8 + EΔFailure.Error(e);
    }
    return "not";
}

} // end lib_package

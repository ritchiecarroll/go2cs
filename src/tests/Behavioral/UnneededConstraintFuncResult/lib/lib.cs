namespace go.UnneededConstraintFuncResult;

using fmt = fmt_package;

partial class lib_package {

partial interface Failure {
    @string Error();
}

public static @string Zero<E>(Func<E> f) {
    E z = builtin.GoZero<E>();
    return fmt.Sprintf("%T %T"u8, (z).OrTypedNilOf(), slice<E>([]));
}

public static partial @string Two<E>(Func<(E, error)> f) {
    var (e, err) = f();
    return fmt.Sprintf("%T %v"u8, slice<E>([e]), err);
}

public static partial slice<any> Arg<A, E>(A a, Func<A, (E, error)> f) {
    ref var e = ref heap<E>(out var Ꮡe);
    (e, _) = f(a);
    return [(e.ΔCopy()).OrTypedNilOf(), Ꮡe, new map<@string, E>{}];
}

} // end lib_package

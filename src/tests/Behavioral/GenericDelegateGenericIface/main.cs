namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Value<T> {
    T Get();
}

internal delegate T valueFunc<T>();

internal static partial T Get<T>(this valueFunc<T> f) { return f(); }

public static Value<T> Func<T>(Func<T> fn) {
    return new valueFuncᴠValue<T>((fn is {} fnᴛ1 ? new valueFunc<T>(fnᴛ1) : null));
}

internal delegate U otherFunc<U>();

internal static partial U Get<U>(this otherFunc<U> f) { return f(); }

public static Value<V> Other<V>(Func<V> fn) {
    return new otherFuncᴠValue<V>((fn is {} fnᴛ1 ? new otherFunc<V>(fnᴛ1) : null));
}

partial interface Pair<K, E> {
    K Key();
    E Elem();
}

internal delegate (K, E) pairFunc<K, E>();

internal static partial K Key<K, E>(this pairFunc<K, E> f) {
    var (k, _) = f();
    return k;
}

internal static partial E Elem<K, E>(this pairFunc<K, E> f) {
    var (_, e) = f();
    return e;
}

public static Pair<K, E> MakePair<K, E>(Func<(K, E)> fn) {
    return new pairFuncᴠPair<K, E>((fn is {} fnᴛ1 ? new pairFunc<K, E>(fnᴛ1) : null));
}

internal static partial void main() {
    fmt.Println(Func<nint>([GoFunc("main.func1")] nint () => 42).Get());
    fmt.Println(Func<@string>([GoFunc("main.func2")] @string () => "s").Get());
    fmt.Println(Other<@string>([GoFunc("main.func3")] @string () => "u").Get());

    var p = MakePair<@string, nint>([GoFunc("main.func4")] (@string, nint) () => ("k", 7));
    fmt.Println(p.Key(), p.Elem());

    Value<nint> closed = new valueFuncᴠValue<nint>(new valueFunc<nint>([GoFunc("main.func5")] () => 5));
    fmt.Println(closed.Get());

    var (_, isFunc) = closed._ᶠ<valueFunc<nint>>(ᐧ);
    fmt.Println(isFunc);
}

} // end main_package

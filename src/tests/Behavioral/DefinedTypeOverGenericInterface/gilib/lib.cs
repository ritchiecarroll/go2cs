global using Limiter = go.go.gilib_package.TypedLimiter<object>;

namespace go.go;

partial class gilib_package {

partial interface TypedLimiter<T> {
    nint When(T item);
    void Forget(T item);
}

partial struct Counter<T> {
    internal map<T, nint> seen;
}

public static ж<Counter<T>> NewCounter<T>() { return Ꮡ(new Counter<T>(seen: new map<T, nint>{})); }

internal static nint When⁔<T>(/*this*/ ref Counter<T> c, T item) {
    item = item.ΔCopy();

    c.seen[item]++;
    return c.seen[item];
}

internal static void Forget⁔<T>(/*this*/ ref Counter<T> c, T item) {
    item = item.ΔCopy();

    delete(c.seen, item);
}

public static Limiter NewLimiter() { return new CounterжTypedLimiter<any>(NewCounter<any>()); }

} // end gilib_package

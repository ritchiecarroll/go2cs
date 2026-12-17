namespace go;

using fmt = fmt_package;

partial class main_package {

internal delegate T gf<T>();

internal delegate V pair<K, V>(K _);

internal static T plain<T>(Func<T> h) {
    gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f();
}

internal static T assign<T>(Func<T> h) {
    gf<T> f = default;
    f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f();
}

internal static T back<T>(gf<T> g) {
    Func<T> h = (g is {} fnᴛ1 ? new Func<T>(fnᴛ1) : null);
    return h();
}

internal static gf<T> ret<T>(Func<T> h) {
    return (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
}

internal static T callee<T>(gf<T> g) { return g(); }

internal static T arg<T>(Func<T> h) {
    return callee<T>((h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null));
}

internal static bool nilFunc<T>() {
    Func<T> h = default;
    gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f == nil;
}

internal static T inLiteral<T>(Func<T> h) {
    [GoFunc("inLiteral[...].func1")] T run() {
        gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
        return f();
    }
    return run();
}

partial struct box<T> {
    internal T v;
}

internal static gf<T> getter<T>(this box<T> b) {
    b = b.ΔClone();

    var bʗ1 = b;
    var h = [GoFunc("box[...].getter.func1")] () => bʗ1.v.ΔCopy();
    gf<T> f = default;
    f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f;
}

internal static pair<K, V> twoParams<K, V>(map<K, V> m) {

    var mʗ1 = m;
    pair<K, V> p = [GoFunc("twoParams[...].func1")] (K k) => mʗ1[k, builtin.GoZero<V>].ΔCopy();
    Func<K, V> plainP = (p is {} fnᴛ1 ? new Func<K, V>(fnᴛ1) : null);
    return (plainP is {} fnᴛ2 ? new pair<K, V>(fnᴛ2) : null);
}

internal static void main() {
    fmt.Println(plain([GoFunc("main.func1")] nint () => 7));
    fmt.Println(assign([GoFunc("main.func2")] @string () => "s"));
    fmt.Println(back(new gf<nint>([GoFunc("main.func3")] () => 3)));
    fmt.Println(ret<float64>([GoFunc("main.func4")] float64 () => 2.5D)());
    fmt.Println(arg([GoFunc("main.func5")] nint () => 11));
    fmt.Println(nilFunc<nint>());
    fmt.Println(inLiteral([GoFunc("main.func6")] @string () => "lit"));
    fmt.Println(new box<nint>(v: 42).getter()());
    fmt.Println(twoParams<@string, nint>(new map<@string, nint>{["a"] = 1})("a"));
}

} // end main_package

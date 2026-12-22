namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial struct key_key<T> /*dyn*/ {
}

internal static any key<T>() {
    return new key_key<T>();
}

internal partial struct num_num<T> /*num:nint*/;

internal static any num<T>(nint n) {
    return (num_num<T>)n;
}

internal partial struct used_box<T> /*dyn*/ {
    internal T v;
}

internal static any used<T>(T v) {
    return new used_box<T>(v.ΔCopy());
}

internal partial struct isMine_key<T> /*dyn*/ {
}

internal static bool isMine<T>(any v) {
    var (_, ok) = v._<isMine_key<T>>(ᐧ);
    return ok;
}

partial struct G<T> {
    internal T v;
}

internal partial struct mark_mark<T> /*dyn*/ {
    internal nint n;
}

internal static any mark<T>(this G<T> g) {
    return new mark_mark<T>(1);
}

internal partial struct twice_t<T> /*dyn*/ {
    internal nint n;
}

internal partial struct twice_tᴛ1<T> /*dyn*/ {
    internal nint n;
}

internal static (any, Func<any>) twice<T>(this G<T> g) {
    return (new twice_t<T>(1), [GoFunc("G[...].twice.func1")] () => {
        return new twice_tᴛ1<T>(1);
    });
}

internal partial interface iface_local<T> /*dyn*/ {
    T Get();
}

internal static @string iface<T>(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<iface_local<T>>(out var _): {
        return "local";
    }}

    return "no";
}

internal static partial void main() {
    fmt.Println(AreEqual(key<nint>(), key<nint>()), AreEqual(key<nint>(), key<@string>()));
    fmt.Println(AreEqual(num<nint>(1), num<nint>(1)), AreEqual(num<nint>(1), num<@string>(1)));
    fmt.Println(AreEqual(new G<nint>().mark(), new G<nint>().mark()), AreEqual(new G<nint>().mark(), new G<@string>().mark()));
    var m = new map<any, nint>{[key<nint>()] = 1, [key<@string>()] = 2, [key<bool>()] = 3};
    var evalᴛ1 = len(m);
    var evalᴛ2 = key<nint>();
    var evalᴛ3 = key<@string>();
    fmt.Println(evalᴛ1, m[evalᴛ2], m[evalᴛ3]);
    var (a, f) = new G<nint>().twice();
    fmt.Println(AreEqual(a, f()), AreEqual(f(), f()));
    fmt.Printf("%T %T %T %T\n"u8, key<nint>(), num<@string>(1), used<nint>(1), new G<bool>().mark());
    fmt.Printf("%T %T\n"u8, used((@string)"a"), used(new G<nint>()));
    fmt.Println(isMine<nint>(key<nint>()), isMine<@string>(default), iface<nint>((nint)3));
    kindsMain();
    usesMain();
}

} // end main_package

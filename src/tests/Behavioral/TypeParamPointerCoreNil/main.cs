namespace go;

using fmt = fmt_package;

partial class main_package {

partial class IntPtr /*ж<nint>*/;

public partial struct node {
    internal nint v;
}

partial class NodePtr /*ж<node>*/;

internal static bool isNil<T>(T p) { return GoReflect.IsNilGoValue(p); }

internal static bool notNil<T>(T p) { return !GoReflect.IsNilGoValue(p); }

internal static T none<T>() { return default; }

internal static bool assigned<T>(T p) {
    T z = default;
    if (GoReflect.IsNilGoValue(p)) {
        z = p;
    }
    return GoReflect.IsNilGoValue(z);
}

internal static bool either<T>(T p) { return !GoReflect.IsNilGoValue(p); }

internal static @string kind<T>(T p) {
    switch (p) {
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }}

    return "set";
}

internal static bool comparableNil<T>(T p) {
    return GoReflect.IsNilGoValue(p);
}

partial interface Cmp {
}

internal static bool namedCmpNil<T>(T p) {
    return GoReflect.IsNilGoValue(p);
}

internal static bool anyNil<T>(T p) {
    return !GoReflect.IsNilGoValue(p);
}

internal static bool parenNil<T>(T p) { return GoReflect.IsNilGoValue(p) || GoReflect.IsNilGoValue(p); }

partial struct holder<P> {
    internal P p;
}

internal static bool empty<P>(this holder<P> h) { return GoReflect.IsNilGoValue(h.p); }

internal static void main() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 3;
    ref var s = ref heap<@string>(out var Ꮡs);
    s = "s";
    IntPtr ip = default;
    fmt.Println(isNil(Ꮡx), isNil<ж<nint>>(nil), isNil(ip), isNil(new IntPtr(Ꮡx)));
    fmt.Println(notNil(Ꮡx), notNil(ip), none<ж<nint>>() == nil, none<IntPtr>() == nil, assigned(Ꮡx), assigned(ip));
    fmt.Println(either(Ꮡx), either<ж<@string>>(nil), either(Ꮡs), either<IntPtr>(nil));
    NodePtr np = default;
    fmt.Println(kind(np), kind(new NodePtr(Ꮡ(new node(1)))), kind(Ꮡ(new node(2))), kind<ж<node>>(nil));
    fmt.Println(new holder<ж<nint>>().empty(), new holder<IntPtr>(p: Ꮡx).empty());
    fmt.Println(isNil(slice<IntPtr>([default, Ꮡx])[0]), isNil(slice<IntPtr>([default, Ꮡx])[1]));
    fmt.Println(comparableNil(Ꮡx), comparableNil(ip), parenNil(Ꮡx), parenNil(ip), parenNil<ж<nint>>(nil));
    fmt.Println(namedCmpNil(Ꮡx), namedCmpNil(ip), anyNil(Ꮡx), anyNil(ip));
}

} // end main_package

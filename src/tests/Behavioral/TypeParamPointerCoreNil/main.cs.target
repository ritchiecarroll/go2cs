namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct IntPtr /*ж<nint>*/;

public partial struct node {
    internal nint v;
}

partial struct NodePtr /*ж<node>*/;

internal static bool isNil<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{ return GoReflect.IsNilGoValue(p); }

internal static bool notNil<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{ return !GoReflect.IsNilGoValue(p); }

internal static T none<T>()
    where T : /* ~*int */ ICorePointer<T, nint>
{ return default; }

internal static bool assigned<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{
    T z = default;
    if (GoReflect.IsNilGoValue(p)) {
        z = p;
    }
    return GoReflect.IsNilGoValue(z);
}

internal static bool either<T>(T p) { return !GoReflect.IsNilGoValue(p); }

internal static @string kind<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreNil.node */ ICorePointer<T, node>
{
    switch (p) {
    case var ᴛ when GoReflect.IsNilGoValue(ᴛ): {
        return "nil";
    }}

    return "set";
}

internal static bool comparableNil<T>(T p)
    where T : /* interface{~*int; comparable} */ ICorePointer<T, nint>
{
    return GoReflect.IsNilGoValue(p);
}

partial interface Cmp {
}

internal static bool namedCmpNil<T>(T p)
    where T : /* interface{~*int; go2cs/TypeParamPointerCoreNil.Cmp} */ ICorePointer<T, nint>
{
    return GoReflect.IsNilGoValue(p);
}

internal static bool anyNil<T>(T p)
    where T : /* interface{~*int; any} */ ICorePointer<T, nint>
{
    return !GoReflect.IsNilGoValue(p);
}

internal static bool parenNil<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{ return GoReflect.IsNilGoValue(p) || GoReflect.IsNilGoValue(p); }

partial struct holder<P>
    where P : /* ~*int */ ICorePointer<P, nint>
{
    internal P p;
}

internal static bool empty<P>(this holder<P> h)
    where P : /* ~*int */ ICorePointer<P, nint>
{ return GoReflect.IsNilGoValue(h.p); }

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

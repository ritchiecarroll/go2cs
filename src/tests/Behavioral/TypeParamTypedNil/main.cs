namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct P {
    internal nint x;
}

internal static @string show<E>(E e) {
    e = e.ΔCopy();

    return fmt.Sprintf("%T %v"u8, (e.ΔCopy()).OrTypedNilOf(), (e).OrTypedNilOf());
}

internal static any box<E>(E e) {
    e = e.ΔCopy();

    return (e).OrTypedNilOf();
}

internal static bool isNil<E>(E e) {
    e = e.ΔCopy();

    return ((any)(e).OrTypedNilOf()) == nil;
}

internal static any assign<E>(E e) {
    e = e.ΔCopy();

    any x = default;
    x = (e.ΔCopy()).OrTypedNilOf();
    return x;
}

internal static slice<any> slot<E>(E e) {
    e = e.ΔCopy();

    return [(e).OrTypedNilOf()];
}

internal static any send<E>(E e) {
    e = e.ΔCopy();

    var c = new channel<any>(1);
    c.ᐸꟷ((e.ΔCopy()).OrTypedNilOf());
    return ᐸꟷ(c);
}

partial interface compError :
    error
{
}

internal static @string nameOf<E>(E want) {
    want = want.ΔCopy();

    return fmt.Sprintf("%T"u8, (want).OrTypedNilOf());
}

partial struct myErr {
}

internal static @string Error(this ref myErr _) { return "myErr"; }

internal static any plain<T>(T t)
    where T : /* ~int | ~string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t; }

internal static void main() {
    ж<P> p = default;
    Action f = default;
    error e = default;

    fmt.Println(show(p));
    fmt.Println(box(p) == nil, isNil(p), assign(p) == nil, slot(p)[0] == nil, send(p) == nil);
    fmt.Printf("%T %T\n"u8, box(p), assign(p));
    fmt.Println(fmt.Sprintf("%T"u8, box(f)), box(f) == nil, isNil(f));
    fmt.Println(nameOf<ж<myErr>>(nil));
    fmt.Println(box(e) == nil, isNil(e));
    fmt.Println(show(Ꮡ(new P(1))), plain<nint>(3), plain((@string)"s"));
}

} // end main_package

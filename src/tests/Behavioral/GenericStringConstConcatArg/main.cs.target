namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Name /*@string*/;

internal static bool same<T>(T a, T b) { return AreEqual(a, b); }

internal static T pick<T>(T a) {
    a = a.ΔCopy();

    return a;
}

internal static T first<T>(params variadic<T> valuesʗp) {
    var values = valuesʗp.sslice();

    return values[0].ΔCopy();
}

internal static @string pair<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    return fmt.Sprintf("%v=%v %T %T"u8, (k.ΔCopy()).OrTypedNilOf(), (v.ΔCopy()).OrTypedNilOf(), (k).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static void main() {
    @string v = "ab";

    fmt.Println(same(v, (@string)("a" + "b")), same((@string)("a" + "b"), v), same(v, (@string)("a" + "c")), same(v, (@string)("a" + "b")));
    fmt.Println(same(v, (@string)"ab"), same(v, "a" + v), same((@string)("a" + "b"), (@string)"ab"));
    fmt.Println(pick((@string)("a" + "b")), pick((@string)("a" + "b" + "c")), first((@string)("x" + "y"), (@string)"z"), first(v, (@string)("x" + "y")));
    fmt.Printf("%T %T %T\n"u8, pick((@string)("a" + "b")), first((@string)("x" + "y"), (@string)"z"), pick((@string)"ab"));
    fmt.Println(pair<@string, nint>((@string)("k" + "1"), 1), pair<nint, @string>(1, (@string)("v" + "1")));

    Name n = (Name)(@string)"ab";

    fmt.Println(same(n, (Name)((@string)("a" + "b"))), same((Name)((@string)("a" + "b")), n), same(n, (Name)((@string)("a" + "c"))), same(n, (Name)((@string)"ab")), same(n, (Name)((@string)(("a" + "b") + ""))));
    fmt.Printf("%T %T\n"u8, first(n, (Name)((@string)("x" + "y"))), pick(n + "c"u8));
    fmt.Println(first(n, (Name)((@string)("x" + "y"))), first((Name)((@string)("x" + "y")), n), pair(n, (@string)("v" + "1")));
}

} // end main_package

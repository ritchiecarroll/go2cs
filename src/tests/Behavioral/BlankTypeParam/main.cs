namespace go;

using fmt = fmt_package;

partial class main_package {

internal static T first<_, T>(nint _, T v) {
    v = v.ΔCopy();

    return v;
}

internal static @string pair<_, _>() { return "pair"; }

partial struct Tag<_> {
    internal @string name;
}

public static @string Name<X>(this Tag<X> t) { return t.name; }

public delegate nint Fn<_>(nint _);

internal static void main() {
    fmt.Println(first<bool, @string>(1, (@string)"v"), pair<nint, @string>());
    fmt.Println(new Tag<nint>("tag").Name(), new Tag<@string>("other").Name());
    Fn<@string> f = [GoFunc("main.func1")] (nint i) => i + 1;
    fmt.Println(f(1));
}

} // end main_package

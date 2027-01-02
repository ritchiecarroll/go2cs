namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;

partial class main_package {

public delegate nint Fn(nint _);

partial struct T {
    internal nint n;
}

public static nint Add(this T t, nint x) { return t.n + x; }

internal static nint plain(nint x) { return x + 1; }

internal static nint other(nint x) { return x * 2; }

internal static V gen<V>(V x) {
    x = x.ΔCopy();

    return x;
}

internal static uintptr pc(any f) { return reflect.ValueOf(f).Pointer(); }

internal static @string name(any f) { return runtime.FuncForPC(pc(f)).Name(); }

[GoLocalName("Again")] internal delegate nint main_Again(nint _);

internal static partial void main() {
    var plainVar = plain;
    var otherVar = other;
    fmt.Println(pc(((plainVar is {} fnᴛ1 ? new Fn(fnᴛ1) : null)).OrTypedNilFunc()) == pc(plain), pc(((otherVar is {} fnᴛ2 ? new Fn(fnᴛ2) : null)).OrTypedNilFunc()) == pc(other));
    fmt.Println(pc(((plainVar is {} fnᴛ3 ? new Fn(fnᴛ3) : null)).OrTypedNilFunc()) == pc(((otherVar is {} fnᴛ4 ? new Fn(fnᴛ4) : null)).OrTypedNilFunc()));
    fmt.Println(name(((plainVar is {} fnᴛ5 ? new Fn(fnᴛ5) : null)).OrTypedNilFunc()), name(((otherVar is {} fnᴛ6 ? new Fn(fnᴛ6) : null)).OrTypedNilFunc()));
    var f = plainVar is {} fnᴛ7 ? new Fn(fnᴛ7) : null;
    fmt.Println(pc(((f is {} fnᴛ8 ? new Func<nint, nint>(fnᴛ8) : null)).OrTypedNilFunc()) == pc(plain), pc(((f is {} fnᴛ9 ? new main_Again(fnᴛ9) : null)).OrTypedNilFunc()) == pc(plain));

    var g = gen<nint>;
    var c = [GoFunc("main.func1")] (nint x) => x - 1;
    var m = [GoWrapper("T.Add-fm")] (nint p1) => new T(n: 3).Add(p1);
    fmt.Println(pc(((g is {} fnᴛ10 ? new Fn(fnᴛ10) : null)).OrTypedNilFunc()) == pc((g).OrTypedNilFunc()), pc(((c is {} fnᴛ11 ? new Fn(fnᴛ11) : null)).OrTypedNilFunc()) == pc((c).OrTypedNilFunc()), pc(((m is {} fnᴛ12 ? new Fn(fnᴛ12) : null)).OrTypedNilFunc()) == pc((m).OrTypedNilFunc()));

    var seen = new map<uintptr, @string>{};
    foreach (var (_, fΔ1) in range(slice<Fn>([plainVar is {} fnᴛ13 ? new Fn(fnᴛ13) : null, plain, otherVar is {} fnᴛ14 ? new Fn(fnᴛ14) : null, other]))) {
        seen[pc((fΔ1).OrTypedNilFunc())] = name((fΔ1).OrTypedNilFunc());
    }
    fmt.Println(len(seen));

    fmt.Println((plainVar is {} fnᴛ15 ? new Fn(fnᴛ15) : null)(4), (otherVar is {} fnᴛ16 ? new Fn(fnᴛ16) : null)(4), (g is {} fnᴛ17 ? new Fn(fnᴛ17) : null)(4), (c is {} fnᴛ18 ? new Fn(fnᴛ18) : null)(4), (m is {} fnᴛ19 ? new Fn(fnᴛ19) : null)(4));
}

} // end main_package

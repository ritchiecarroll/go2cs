namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial nint run(Func<nint, nint> f) { return f(10); }

internal static partial void main() {
    nint n = 100;

    nint r = run([GoFunc("main.func1")] (nint nΔ1) => {
        nΔ1 = nΔ1 * 2;
        return nΔ1 + 1;
    });

    fmt.Println(r, n);

    nint add = 7;
    [GoFunc("main.func2")] nint g(nint nΔ2) => nΔ2 + add;
    fmt.Println(g(n), n);
}

} // end main_package

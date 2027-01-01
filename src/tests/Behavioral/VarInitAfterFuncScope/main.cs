namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static nint lenBefore = func([GoFunc("init.func1")] nint () => {
    nint lenΔ1 = len("abcd");
    return lenΔ1;
})();

internal static nint helperBefore = func([GoFunc("init.func2")] nint () => {
    nint x = helper();
    nint helperΔ1 = 5;
    return x + helperΔ1;
})();

internal static nint helper() { return 7; }

partial struct box {
    internal nint n;
}

internal static nint add(this ref box s, nint by) {
    s.n += by;
    return s.n;
}

internal static nint reassigned = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func3")] nint () => {
    var f = [GoFunc("init.func3.1")] nint () => 1;
    var g = f;
    f = [GoFunc("init.func3.2")] nint () => 2;
    return f() * 10 + g();
})();

internal static bool elemCompare = func([GoFunc("init.func4")] bool () => {
    var xs = slice<nint>([1, 2, 3]);
    ref var elem = ref heap<nint>(0, out var Ꮡelem);
    var q = Ꮡelem;
    q.Value = 1;
    return Ꮡ(xs, elem) == Ꮡ(xs, 1);
})();

internal static nint lenAfter = func([GoFunc("init.func5")] nint () => {
    nint lenΔ1 = len("abc");
    return lenΔ1;
})();

internal static nint helperAfter = func([GoFunc("init.func6")] nint () => {
    nint x = helper();
    nint helperΔ1 = 6;
    return x + helperΔ1;
})();

internal static nint receiverName = func([GoFunc("init.func7")] nint () => {
    var s = Ꮡ(new box(n: 40));
    return s.add(2);
})();

internal static void main() {
    fmt.Println("lenBefore:", lenBefore);
    fmt.Println("helperBefore:", helperBefore);
    fmt.Println("reassigned:", reassigned);
    fmt.Println("elemCompare:", elemCompare);
    fmt.Println("lenAfter:", lenAfter);
    fmt.Println("helperAfter:", helperAfter);
    fmt.Println("receiverName:", receiverName);
}

} // end main_package

namespace go;

using fmt = fmt_package;
using lib = ExportedFuncOfUnexportedFuncType.lib_package;
using ExportedFuncOfUnexportedFuncType;
using ꓸꓸꓸcmpFunc = variadic<main_package.cmpFunc>;

partial class main_package {

public delegate nint cmpFunc(nint a, nint b);

public static partial nint Pick(nint a, nint b, params ꓸꓸꓸcmpFunc cmpsʗp) {
    var cmps = cmpsʗp.sslice();

    foreach (var (_, c) in range(cmps)) {
        nint r = c(a, b); if (r != 0) {
            return r;
        }
    }

    return 0;
}

internal static partial void main() {
    var byValue = [GoFunc("main.func1")] (nint a, nint b) => a < b;
    var byParity = [GoFunc("main.func2")] (nint a, nint b) => a % 2 == 0 && b % 2 != 0;

    var s = lib.OrderedBy((byParity is {} fnᴛ1 ? new lib.lessFunc(fnᴛ1) : null), (byValue is {} fnᴛ2 ? new lib.lessFunc(fnᴛ2) : null));
    fmt.Println(s.Less(2, 3), s.Less(3, 2), s.Less(4, 6), s.Less(6, 4));
    fmt.Println(lib.Apply((byValue is {} fnᴛ3 ? new lib.lessFunc(fnᴛ3) : null), 1, 2), lib.Apply((byValue is {} fnᴛ4 ? new lib.lessFunc(fnᴛ4) : null), 2, 1));

    var h = new lib.Holder(Less: lib.Reverse((byValue is {} fnᴛ5 ? new lib.lessFunc(fnᴛ5) : null)));
    fmt.Println(h.Less(1, 2), h.Less(2, 1));

    var same = [GoFunc("main.func3")] nint (nint a, nint b) => 0;
    var diff = [GoFunc("main.func4")] (nint a, nint b) => a - b;
    fmt.Println(Pick(5, 3, (same is {} fnᴛ6 ? new cmpFunc(fnᴛ6) : null), (diff is {} fnᴛ7 ? new cmpFunc(fnᴛ7) : null)), Pick(5, 5, (same is {} fnᴛ8 ? new cmpFunc(fnᴛ8) : null)));
}

} // end main_package

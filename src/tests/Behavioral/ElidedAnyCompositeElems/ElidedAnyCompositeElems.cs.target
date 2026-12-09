namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    ж<nint> p = default;
    var a = GoReflect.WithElemDims(new array<any>[]{array<any>([(nint)1, (nint)2]), array<any>([(@string)"a", (@string)"b"])}.slice(), 2);
    var b = array<slice<any>>([[1.5D, (rune)'x'], [(@string)("c"u8 + "d"u8), true]]);
    var c = GoReflect.WithElemDims(slice<ж<array<any>>>([Ꮡ(array<any>([(nint)1, (@string)"p"]))]), 2);
    var d = slice<slice<any>>([[p.OrTypedNil()]]);
    var (_, isInt) = a[0][0]._<nint>(ᐧ);
    var (_, isFloat) = b[0][0]._<float64>(ᐧ);
    var (_, isRune) = b[0][1]._<rune>(ᐧ);
    var (s, isString) = a[1][0]._<@string>(ᐧ);
    fmt.Println(a.OrTypedNil(2L), b.Clone(), c[0].Value.Clone(), isInt, isFloat, isRune, s, isString, d[0][0] != nil);
}

} // end main_package

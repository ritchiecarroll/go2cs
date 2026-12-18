namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct boolVal /*bool*/;

internal static bool isSet(this boolVal b) {
    return (bool)b;
}

partial interface Value {
    bool isSet();
}

internal static Value unary(Value x) {
    var y = x._<boolVal>();
    return ((boolVal)(!(bool)y));
}

internal static Value binary(@string op, Value x, Value y) {
    var a = x._<boolVal>();
    var b = y._<boolVal>();
    if (op == "and"u8) {
        return ((boolVal)((bool)a  &&  (bool)b));
    }
    return ((boolVal)((bool)a  ||  (bool)b));
}

internal static bool inTriangle(boolVal upper, nint i, nint j) {
    if (((boolVal)((bool)(((boolVal)((bool)upper  &&  (bool)(i > j))))  ||  (bool)(((boolVal)((bool)((boolVal)(!(bool)upper))  &&  (bool)(i < j))))))) {
        return true;
    }
    return false;
}

internal static boolVal chain(boolVal a, boolVal b, nint n) {
    return ((boolVal)((bool)((boolVal)((bool)((boolVal)((bool)a  &&  (bool)b))  &&  (bool)(n > 0)))  ||  (bool)(n < -5)));
}

internal static boolVal verbatim(boolVal f, @string s, @string t) { return ((boolVal)((bool)f  &&  (bool)((s + @"\"u8) != ("a\"b"u8 + t)))); }

internal static boolVal multiLine(boolVal f, @string s, @string t) {
    return ((boolVal)((bool)f  &&  (bool)((s + """
x
"y
"""u8.Raw()) != ("g\"h"u8 + t))));
}

internal static partial void main() {
    Value t = ((boolVal)true);
    Value f = ((boolVal)false);

    fmt.Println(unary(t).isSet());
    fmt.Println(unary(f).isSet());
    fmt.Println(binary("and", t, f).isSet());
    fmt.Println(binary("and", t, t).isSet());
    fmt.Println(binary("or", t, f).isSet());
    fmt.Println(binary("or", f, f).isSet());

    fmt.Println(inTriangle(true, 2, 1), inTriangle(true, 1, 2), inTriangle(false, 1, 2), inTriangle(false, 2, 1));
    fmt.Println(chain(true, true, 1), chain(true, true, 0), chain(false, false, -6), chain(false, true, 0));
    fmt.Println(verbatim(true, "a", ""), verbatim(true, "a\"b", "\\"), verbatim(false, "", ""));
    fmt.Println(multiLine(true, "", ""), multiLine(true, "x\n\"y", "\\"), multiLine(false, "", ""));
}

} // end main_package

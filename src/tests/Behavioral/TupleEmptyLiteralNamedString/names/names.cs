namespace go.TupleEmptyLiteralNamedString;

partial class names_package {

partial struct FullName /*@string*/;

partial struct Name /*@string*/;

internal static FullName Parent⁔(/*this*/ FullName n) {
    for (nint i = len(n) - 1; i >= 0; i--) {
        if (n[i] == '.') {
            return n.slice(0, i);
        }
    }
    return (@string)""u8;
}

} // end names_package

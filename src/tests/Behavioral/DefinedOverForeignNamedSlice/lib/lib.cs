namespace go.DefinedOverForeignNamedSlice;

partial class lib_package {

partial struct Entry {
    public @string K;
    public nint N;
}

partial struct Name /*@string*/;

partial struct Set /*[]Entry*/;

internal static nint Total⁔(/*this*/ Set s) {
    nint t = 0;
    foreach (var (_, e) in range<Entry>(s)) {
        t += e.N;
    }
    return t;
}

} // end lib_package

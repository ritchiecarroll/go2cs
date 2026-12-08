namespace go.DefinedOverForeignNamedMap;

partial class lib_package {

partial struct Header /*map[@string, slice<@string>]*/;

internal static void Add⁔(/*this*/ Header h, @string k, @string v) { h[k] = append(h[k], v); }

internal static @string Get⁔(/*this*/ Header h, @string k) {
    var v = h[k]; if (len(v) > 0) {
        return v[0];
    }
    return "";
}

partial struct Entry {
    public nint N;
}

partial struct Table /*map[nint, Entry]*/;

} // end lib_package

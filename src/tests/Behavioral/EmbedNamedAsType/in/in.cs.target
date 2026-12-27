namespace go.EmbedNamedAsType;

partial class in_package {

partial struct Header {
    internal slice<@string> kv;
}

internal static void Set⁔(/*this*/ ref Header h, @string k, @string v) { h.kv = append(h.kv, k + "="u8 + v); }
internal static nint Len⁔(/*this*/ ref Header h) { return len(h.kv); }
internal static slice<@string> All⁔(/*this*/ Header h) { return h.kv; }

partial struct Base {
    public nint N;
}

internal static nint Inc⁔(/*this*/ ref Base b) {
    b.N++;
    return b.N;
}

} // end in_package

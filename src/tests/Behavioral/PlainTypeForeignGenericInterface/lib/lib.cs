namespace go.PlainTypeForeignGenericInterface;

partial class lib_package {

partial struct Named {
    public @string N;
}

internal static @string Name⁔(/*this*/ Named n) { return "lib "u8 + n.N; }

partial struct Node {
    public nint N;
}

internal static @string Name⁔(/*this*/ ref Node n) {
    n.N++;
    return "node";
}

partial interface Option<T> {
    @string Name();
}

partial interface Keyed<K, V> {
    @string Name();
}

} // end lib_package

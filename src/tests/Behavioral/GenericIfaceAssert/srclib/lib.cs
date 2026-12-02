namespace go.go;

partial class genericifacesrc_package {

partial struct Ticker {
    public nint N;
}

internal static nint Next⁔(/*this*/ Ticker t) { return t.N; }
internal static @string Name⁔(/*this*/ Ticker t) { return "ticker"; }

partial interface Keyed<K> {
    K Key();
}

public static any NewTicker(nint n) { return new Ticker(N: n); }

} // end genericifacesrc_package

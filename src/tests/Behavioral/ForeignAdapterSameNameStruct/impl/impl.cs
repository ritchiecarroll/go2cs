namespace go.ForeignAdapterSameNameStruct;

partial class impl_package {

partial struct SinkImpl {
    public nint Base;
}

internal static ж<SinkImpl> kept;

internal static nint Create⁔(/*this*/ ref SinkImpl e, nint n) { return e.Base + n; }

internal static nint Update⁔(/*this*/ ref SinkImpl e, nint n) {
    e.Base += n;
    return e.Base;
}

internal static any Self⁔(/*this*/ ж<SinkImpl> Ꮡe) {
    kept = Ꮡe;
    return Ꮡe;
}

partial struct Box<T> {
    public T V;
}

internal static nint Create⁔<T>(/*this*/ ref Box<T> b, nint n) { return n + 100; }

internal static nint Update⁔<T>(/*this*/ ref Box<T> b, nint n) { return n + 200; }

internal static any Self⁔<T>(/*this*/ ж<Box<T>> Ꮡb) { return Ꮡb; }

} // end impl_package

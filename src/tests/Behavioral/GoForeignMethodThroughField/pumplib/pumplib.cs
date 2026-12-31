namespace go.GoForeignMethodThroughField;

partial class pumplib_package {

partial struct Pump {
    public nint N;
    public channel<nint> Done;
}

internal static void Stop⁔(/*this*/ ref Pump p) {
    p.N++;
    p.Done.ᐸꟷ(p.N);
}

internal static void StopN⁔(/*this*/ ref Pump p, nint n) {
    p.N += n;
    p.Done.ᐸꟷ(p.N);
}

internal static bool Halt⁔(/*this*/ ref Pump p) {
    p.N += 100;
    p.Done.ᐸꟷ(p.N);
    return true;
}

internal static bool HaltN⁔(/*this*/ ref Pump p, nint n) {
    p.N += 100 * n;
    p.Done.ᐸꟷ(p.N);
    return true;
}

partial struct Outer {
    public Pump In;
}

partial struct Box<T> {
    public T V;
    public channel<T> Done;
}

internal static void Put⁔<T>(/*this*/ ref Box<T> b, T v) {
    v = v.ΔCopy();

    assign(ref b.V, v);
    b.Done.ᐸꟷ(v.ΔCopy());
}

} // end pumplib_package

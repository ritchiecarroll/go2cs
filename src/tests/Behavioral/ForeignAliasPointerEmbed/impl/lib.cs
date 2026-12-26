namespace go.ForeignAliasPointerEmbed;

partial class impl_package {

partial struct Box<T> {
    public T V;
}

internal static T Get⁔<T>(/*this*/ ref Box<T> b) { return b.V.ΔCopy(); }

internal static void Set⁔<T>(/*this*/ ref Box<T> b, T v) { global::go.golib.GoValueAssign.CopyInto(ref b.V, v); }

internal static ж<Box<T>> Self⁔<T>(/*this*/ ж<Box<T>> Ꮡb) { return Ꮡb; }

internal static T Val⁔<T>(/*this*/ Box<T> b) { return b.V.ΔCopy(); }

partial struct Plain {
    public nint N;
}

internal static nint Get⁔(/*this*/ ref Plain p) { return p.N; }

internal static void Set⁔(/*this*/ ref Plain p, nint n) { p.N = n; }

internal static nint Val⁔(/*this*/ Plain p) { return p.N; }

} // end impl_package

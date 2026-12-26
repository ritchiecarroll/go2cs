namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Box<T> {
    internal T v;
}

internal static void setT<T>(ref T p, T val) { global::go.golib.GoValueAssign.CopyInto(ref p, val); }
internal static T getT<T>(ref T p) { return p.ΔCopy(); }

public static void Set<T>(this ж<Box<T>> Ꮡb, T val) {
    ref var b = ref Ꮡb.DerefOrNull();

    setT(ref builtin.nonnil(ref b).v, val);
}

public static T Get<T>(this ж<Box<T>> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return getT(ref builtin.nonnil(ref b).v);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string helloˢ = "hello"u8;

internal static void main() {
    ref var bi = ref heap(new Box<nint>(), out var Ꮡbi);
    Ꮡbi.Set(42);
    Ꮡbi.Set(Ꮡbi.Get() + 1);
    fmt.Println("int:", Ꮡbi.Get());

    ref var bs = ref heap(new Box<@string>(), out var Ꮡbs);
    Ꮡbs.Set(helloˢ);
    fmt.Println("string:", Ꮡbs.Get());
}

} // end main_package

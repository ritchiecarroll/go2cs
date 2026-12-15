namespace go;

using fmt = fmt_package;
using slices = slices_package;

partial class main_package {

internal static nint calls;

internal static void isComparable<T>() { calls++; }

internal static @string pair<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    return fmt.Sprint((k).OrTypedNilOf(), "=", (v).OrTypedNilOf());
}

internal static void plain() { }

internal static @string check<K>() {
    _ = (Action)(isComparable<K>);
    _ = (Func<K, nint, @string>)(pair<K, nint>);
    return fmt.Sprintf("%T"u8, (@new<K>().ValueSlot).OrTypedNilOf());
}

internal static void main() {
    _ = (Action)(isComparable<nint>);
    _ = (Func<@string, bool, @string>)(pair<@string, bool>);
    _ = (Action)(plain);
    _ = (Action)(isComparable<@string>);
    _ = (Func<slice<nint>, nint, nint>)(slices.Index<slice<nint>, nint>);
    fmt.Println(check<@string>(), check<nint>(), calls);
    isComparable<float64>();
    fmt.Println(pair<@string, nint>((@string)"a", 1), calls);
}

} // end main_package

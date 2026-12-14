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
    _ = isComparable<K>;
    _ = pair<K, nint>;
    return fmt.Sprintf("%T"u8, (@new<K>().ValueSlot).OrTypedNilOf());
}

internal static void main() {
    _ = isComparable<nint>;
    _ = pair<@string, bool>;
    _ = (Action)(plain);
    _ = isComparable<@string>;
    _ = slices.Index<slice<nint>, nint>;
    fmt.Println(check<@string>(), check<nint>(), calls);
    isComparable<float64>();
    fmt.Println(pair<@string, nint>((@string)"a", 1), calls);
}

} // end main_package

namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt five => 5;

internal static @string viaGen<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %v"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static @string viaPair<T>(T v, T w) {
    v = v.ΔCopy();
    w = w.ΔCopy();

    return fmt.Sprintf("%T %v %T %v"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf(), (w.ΔCopy()).OrTypedNilOf(), (w).OrTypedNilOf());
}

internal static @string viaAny(any v) {
    return fmt.Sprintf("%T %v"u8, v, v);
}

internal static void main() {
    fmt.Println("gen 5:", viaGen<nint>(5));
    fmt.Println("gen -5:", viaGen<nint>(-5));
    fmt.Println("gen (-5):", viaGen<nint>((-5)));
    fmt.Println("gen -(5):", viaGen<nint>(-(5)));
    fmt.Println("gen -(-5):", viaGen<nint>(-(-5)));
    fmt.Println("gen +(-5):", viaGen<nint>(+(-5)));
    fmt.Println("gen ^(-5):", viaGen<nint>(~(-5)));
    fmt.Println("gen -(+5):", viaGen<nint>(-(+5)));
    fmt.Println("gen -(^5):", viaGen<nint>(-(~5)));
    fmt.Println("gen -(-(-5)):", viaGen<nint>(-(-(-5))));
    fmt.Println("gen -(-(5)):", viaGen<nint>(-(-(5))));
    fmt.Println("gen (-(-5)):", viaGen<nint>((-(-5))));
    fmt.Println("gen - -5:", viaGen<nint>(- -5));
    fmt.Println("gen -five:", viaGen<nint>(-five));
    fmt.Println("gen -(-five):", viaGen<nint>(-(-five)));
    fmt.Println("gen -(1 + 2):", viaGen<nint>(-(1 + 2)));
    fmt.Println("gen -(-(1 + 2)):", viaGen<nint>(-(-(1 + 2))));
    fmt.Println("gen -(-5) + 1:", viaGen<nint>(-(-5) + 1));
    fmt.Println("gen 1 - -(-5):", viaGen<nint>(1 - -(-5)));
    fmt.Println("gen -(-5.5):", viaGen(-(-5.5D)));
    fmt.Println("gen -(-'a'):", viaGen(-(-(rune)'a')));
    fmt.Println("gen -(-0x7FFFFFFF):", viaGen<nint>(-(-0x7FFFFFFF)));
    fmt.Println("gen -(-0x80000000):", viaGen(-(-unchecked((nint)0x80000000L))));
    fmt.Println("gen -(-0x100000000):", viaGen(-(-unchecked((nint)0x100000000L))));
    fmt.Println("pair -(-5), -5:", viaPair<nint>(-(-5), -5));
    fmt.Println("pair int64(1), -(-5):", viaPair((int64)1, -(-5)));
    fmt.Println("any -(-5):", viaAny((nint)(-(-5))));
    fmt.Println("any +(-5):", viaAny((nint)(+(-5))));
    fmt.Println("any -(-(-5)):", viaAny((nint)(-(-(-5)))));
    fmt.Println("conv any(-(-5)):", fmt.Sprintf("%T"u8, (any)((nint)(-(-5)))));

    any held = (nint)(-(-5));
    fmt.Printf("held %T %v\n"u8, held, held);

    var values = slice<any>([(nint)(-(-5)), (nint)(+(-5)), (nint)(-(-five))]);
    fmt.Printf("values %T %T %T\n"u8, values[0], values[1], values[2]);
}

} // end main_package

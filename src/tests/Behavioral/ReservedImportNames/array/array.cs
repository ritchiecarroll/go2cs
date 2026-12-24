namespace go.ReservedImportNames;

partial class array_package {

partial struct Item {
    public nint N;
}

public static ж<Item> New(nint n) { return Ꮡ(new Item(N: n)); }

internal static nint Count⁔(/*this*/ ref Item i) {
    i.N++;
    return i.N;
}

} // end array_package

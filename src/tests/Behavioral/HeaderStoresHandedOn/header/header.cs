namespace go.HeaderStoresHandedOn;

using @unsafe = unsafe_package;

partial class header_package {

partial struct Eface {
    public @unsafe.Pointer Rtype, Data;
}

public static ж<Eface> Of(ж<any> i) { return i.Reinterpret<any, Eface>(); }

partial struct Plain {
    public @unsafe.Pointer A, B;
}

public static ж<Plain> PlainOf(ж<Plain> p) { return p; }

} // end header_package

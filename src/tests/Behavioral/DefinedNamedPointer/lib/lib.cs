namespace go.DefinedNamedPointer;

partial class lib_package {

partial struct T {
    public nint N;
}

partial struct P /*ж<T>*/;

public static P New(nint n) {
    return Ꮡ(new T(N: n));
}

} // end lib_package

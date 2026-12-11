namespace go.DefinedTypeOwnNamePromotedField;

partial class donlib_package {

partial struct Inner {
    public nint N;
}

partial struct Outer {
    /*embed*/ public Inner Inner;
    public nint Own;
}

} // end donlib_package

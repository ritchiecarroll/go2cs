namespace go;

using fmt = fmt_package;

partial class main_package {



partial struct PublicNestedShapeᴛ1 /*dyn*/ {
    public RegisterInternalShape_a A;
}
[GoLazy] partial class lazyᴛPublicNestedShape { public static PublicNestedShapeᴛ1 PublicNestedShape = new PublicNestedShapeᴛ1(A: new RegisterInternalShape_a(X: 7)); }


partial struct hiddenNestedShapeᴛ1_B /*dyn*/ {
    public nint Y;
}

partial struct hiddenNestedShapeᴛ1 /*dyn*/ {
    public hiddenNestedShapeᴛ1_B B;
}
[GoLazy] partial class lazyᴛhiddenNestedShape { internal static hiddenNestedShapeᴛ1 hiddenNestedShape = new hiddenNestedShapeᴛ1(B: new hiddenNestedShapeᴛ1_B(Y: 8)); }

internal static void main() {
    RegisterInternalShape();
    fmt.Println("public nested:", PublicNestedShape.A.X);
    fmt.Println("hidden nested:", hiddenNestedShape.B.Y);
}

} // end main_package

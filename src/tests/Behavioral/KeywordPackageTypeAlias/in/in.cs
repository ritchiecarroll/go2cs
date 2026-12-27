global using A = go.KeywordPackageTypeAlias.in_package.Aᴛ1;
global using B = go.KeywordPackageTypeAlias.in_package.Bᴛ1;

namespace go.KeywordPackageTypeAlias;

partial class in_package {

public partial struct Aᴛ1 /*dyn*/ {
    public nint X;
    public slice<@string> S;
}

public partial struct Bᴛ1 /*dyn*/ {
    public nint Y;
}

partial struct C {
    public B Z;
}

public static A Mk() { return new A(X: 1); }

public static C Of(B b) { return new C(b); }

} // end in_package

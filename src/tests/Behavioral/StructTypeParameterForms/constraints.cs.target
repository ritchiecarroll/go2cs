namespace go;

using fmt = fmt_package;
using lib = StructTypeParameterForms.lib_package;
using StructTypeParameterForms;

partial class main_package {

partial struct @in {
    public nint V;
}
partial struct emb {
    /*embed*/ internal @in @in;
    /*embed*/ internal ж<pt> pt;
    public slice<pt> Q;
}

internal static T farther<T>(nint x)
    where T : /* lib.XY */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(Y: x)); }
internal static ж<T> eitherOf<T>(nint x)
    where T : /* lib.Either = Pt | Vec */ new()
{ return Ꮡ(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(x, x + 1))); }
internal static T own<T>(nint x)
    where T : /* pt | lib.Pt */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: x)); }
internal partial struct embedded_type /*dyn*/ {
    /*embed*/ internal @in @in;
    /*embed*/ internal ж<pt> pt;
    public slice<pt> Q;
}

internal static T embedded<T>(nint x)
    where T : /* ~struct{StructTypeParameterForms.in; *StructTypeParameterForms.pt; Q []StructTypeParameterForms.pt} */ new()
{
    return builtin.structcast<embedded_type, T>(new embedded_type(@in: new @in(x), pt: Ꮡ(new pt(x, x)), Q: [new(1, 2)]));
}

internal static StructTypeParameterForms.lib_package.Make_type backTo<T>(T v)
    where T : /* lib.XY */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(v);
}

internal partial struct nested_type<T> /*dyn*/ {
    public T ΔT;
    public slice<T> L;
}

internal static S nested<T, S>(T v)
    where T : /* ~struct{X int; Y int} */ new()
    where S : /* ~struct{T T; L []T} */ new()
{
    return builtin.structcast<nested_type<T>, S>(new nested_type<T>(ΔT: v.ΔCopy(), L: [builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: 7)), v.ΔCopy()]));
}

partial struct nest {
    public pt T;
    public slice<pt> L;
}

internal static bool eq<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{ return AreEqual(v, builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2))) && AreEqual(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: 1, Y: 2)), v); }
internal static partial nint calls<T>(Func<T, nint> f)
    where T : /* ~struct{X int; Y int} */ new()
{
    return f(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: 3))) + f(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(4, 0)));
}

partial interface M<ΔT> {
    //  Type constraints: ~struct{ X, Y int }
    // Derived operators: none
    nint Sum();
}

public static nint Sum(this pt p) { return p.X + p.Y; }
internal static partial nint meth<T>(nint x)
    where T : M<T>, new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: x, Y: 1)).Sum() + builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(x, 1)).Sum(); }

internal static void constraints() {
    var evalᴛ1 = farther<pt>(1);
    var evalᴛ2 = farther<lib.Vec>(2);
    var evalᴛ3 = eitherOf<lib.Pt>(3);
    var evalᴛ4 = eitherOf<lib.Vec>(4);
    var evalᴛ5 = own<pt>(5);
    var evalᴛ6 = own<lib.Pt>(6);
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3.Value, evalᴛ4.Value, evalᴛ5, evalᴛ6);
    var e = embedded<emb>(7);
    var evalᴛ7 = backTo(new pt(8, 9));
    var evalᴛ8 = backTo(new lib.Vec(new lib.Pt(1, 2)));
    fmt.Println(e.V, e.pt.Value, e.Q, evalᴛ7, evalᴛ8);
    fmt.Println(nested<pt, nest>(new pt(5, 5)), eq(new pt(1, 2)), eq(new lib.Pt(2, 2)));
    fmt.Println(calls([GoFunc("constraints.func1")] (pt p) => p.X), meth<pt>(4));
    fmt.Println(farther<StructTypeParameterForms.lib_package.Make_type>(1), backTo(new StructTypeParameterForms.lib_package.Make_type(3, 3)), eq(new StructTypeParameterForms.lib_package.Make_type(1, 2)));
}

} // end main_package

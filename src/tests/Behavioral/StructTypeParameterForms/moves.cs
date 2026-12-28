namespace go;

using fmt = fmt_package;
using lib = StructTypeParameterForms.lib_package;
using StructTypeParameterForms;

partial class main_package {

internal static T ret<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2)); }
internal static (nint, nint) vari<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    StructTypeParameterForms.lib_package.Make_type u = builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(v);
    T t = builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(u);
    u.X = 9;
    t = builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(Y: 5));
    u = builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(t).ΔCopy();
    return (u.X, u.Y);
}

internal static T take<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    return v;
}

internal static T arg<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return take<T>(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(3, 4))); }
internal static bool cmpr<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{ return AreEqual(v, builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2))); }

internal static void moves() {
    fmt.Println(ret<pt>());
    var (ᴛ1, ᴛ2) = vari(new pt(1, 2));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(arg<pt>(), cmpr(new pt(1, 2)));
}

partial struct gr {
    public array<nint> A = new(2);
    public @string S;
}

internal static (bool, bool, bool) same<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    var u = new StructTypeParameterForms.lib_package.Make_type(1, 2);
    return (AreEqual(v, builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2))), AreEqual(builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(u), v), !AreEqual(v, builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(u)));
}
internal partial struct arr_type /*dyn*/ {
    public array<nint> A = new(2);
    public @string S;
}

internal static bool arr<T>(T v)
    where T : /* ~struct{A [2]int; S string} */ new()
{
    return AreEqual(v, builtin.structcast<arr_type, T>(new arr_type(array<nint>([1, 2]), "s")).ΔCopy());
}

internal static void compares() {
    var (ᴛ3, ᴛ4, ᴛ5) = same(new pt(1, 2));
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7, ᴛ8) = same(new StructTypeParameterForms.lib_package.Make_type(1, 2));
    fmt.Println(ᴛ6, ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10, ᴛ11) = same(new pt(2, 2));
    fmt.Println(ᴛ9, ᴛ10, ᴛ11);
    fmt.Println(arr(new gr(array<nint>([1, 2]), "s")));
}
internal static partial @string foreignNames<T>(T v)
    where T : /* ~struct{I interface{Name() string}; S struct{N int}; L []struct{N int}} */ new()
{
    v = v.ΔCopy();

    var n = builtin.structcast<T, named>(v);
    return fmt.Sprint(n.I.Name(), n.S.N, n.L);
}

internal static void fields() {
    fmt.Println(foreignNames(new named(I: ((nm)(@string)"n"))));
    fmt.Println(foreignNames(new lib.Named(I: ((nm)(@string)"n"), S: new StructTypeParameterForms.lib_package.Named_S(4), L: [new(1)])));
}

} // end main_package

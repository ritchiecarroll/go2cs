namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct point {
    public nint X, Y;
}
partial struct vec {
    public nint X, Y;
}
public partial struct cells {
    public array<nint> Cells = new(3);
}
partial struct temp {
    public array<nint> Cells = new(3);
}
partial struct anon {
    public StructTypeParameterForms.lib_package.Named_S A;
    public StructTypeParameterForms.lib_package.Named_I I;
}
partial struct anon2 {
    public StructTypeParameterForms.lib_package.Named_S A;
    public StructTypeParameterForms.lib_package.Named_I I;
}

internal static point a<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, point>(v);
}

internal static T b<T>(point p)
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<point, T>(p); }
internal static T c<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(X: 5)); }
internal static T d<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2)); }

internal static nint e<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(v).Y;
}

internal static T f<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(1, 2)); }

internal static cells g<T>(T v)
    where T : /* ~struct{Cells [3]int} */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, cells>(v).ΔCopy();
}

internal static T h<T>(cells v)
    where T : /* ~struct{Cells [3]int} */ new()
{
    v = v.ΔClone();

    return builtin.structcast<cells, T>(v).ΔCopy();
}

internal static anon i<T>(T v)
    where T : /* ~struct{A struct{N int}; I interface{Name() string}} */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, anon>(v);
}

internal static void main() {
    conversions();
    literals();
    constraints();
    elsewhere();
    moves();
    compares();
    fields();
}

internal static void conversions() {
    fmt.Println(a(new vec(1, 2)), b<vec>(new point(3, 4)), c<vec>(), d<vec>(), e(new vec(1, 7)), f<vec>());
    var x = new temp(array<nint>([1, 2, 3]));
    var y = g(x);
    y.Cells[0] = 9;
    var z = h<temp>(y);
    z.Cells[1] = 8;
    fmt.Println(x.ΔClone(), y.ΔClone(), z.ΔClone(), i(new anon2(A: new StructTypeParameterForms.lib_package.Named_S(4))));
}

} // end main_package
